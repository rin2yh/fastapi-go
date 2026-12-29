//go:build !arm64 && !amd64

package p103

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p102"
	"unsafe"
)

func Fn202(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, g, q, r, N, s, t, u, v, O, h, P, i, Q int32
	var R, S, T, w, U, V, x, y, W, X, Y, z, Z, A, aa, ab int32
	var ac, j, ad, ae, e, B, af, C, k, ag, l, D, n, E, F, f int32
	var G, ah, ai, aj, b, ak, H, al, I, am, J, an, K, c, L, ao int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != Q {
		goto f
	}
	R = Fn63(m, l0)
	a = m.M
	if -1 < R {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	c = 0
a:
	L = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, O, 16916446)
	a = m.M
	goto e
i:
	g = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(g) {
		v = 0
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if N != 0 {
		t = 1
		u = q
		goto l
	}
	Fn3721(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(g) <= uint32(s+r))
	u = s
l:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(g))
k:
	m.G0 = g
	if v == 0 {
		goto e
	}
	goto d
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(T+i<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(w+16)))
	V = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto m
	}
	W = Fn4804(m)
	a = m.M
	X = Fn3720(m, W, 1)
	a = m.M
	if X == 0 {
		goto n
	}
m:
	Fn94(m, l0)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		e = 0
		goto b
	}
	z = l0 + 8
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Fn408(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aa = Fn69(m, l0, 12)
	a = m.M
	if aa == 0 {
		goto c
	}
	ab = Fn409(m, l0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac != 0 {
		goto c
	}
	j = Fn97(m, l0, A, ab)
	a = m.M
	if j == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad == 0 {
		e = j
		goto b
	}
o:
	ae = Fn4116(m)
	a = m.M
	if ae == 0 {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	e = 0
b:
	B = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = af + -1
	if e == 0 {
		goto q
	}
	C = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+-1 < C {
		f = C
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = k<<2 + ag + -4
	D = k
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(E+-4) < 3 {
		goto s
	}
	if E != 0 {
		f = n
		goto h
	}
s:
	F = D + -1
	if 0 < F {
		l = l + -4
		D = F
		goto r
	}
	f = n
h:
	if f == 0 {
		c = h
		goto a
	}
	G = 20
	ah = *(*int32)(unsafe.Add(a, uint32(f+G)))
	ai = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	b = Fn4697(m, aj, 36)
	a = m.M
	if b == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+24))) = U
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
t:
	if b == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		c = b
		goto a
	}
u:
	H = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == H {
		J = H
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
v:
	if J == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S != 0 {
		c = h
		goto a
	}
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		c = h
		goto a
	}
	K = Fn407(m, l0)
	a = m.M
	if K != 0 {
		c = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	goto p
}
func Fn223(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, f, r, s, R, t, u, v, w, S, h, T, i, U int32
	var V, W, X, x, Y, y, Z, z, aa, ab, ac, j, ad, A, ae, B int32
	var C, af, ag, D, ah, ai, aj, k, ak, E, al, F, G, H, l, am int32
	var n, I, o, J, K, e, L, an, ao, ap, b, g, aq, N, ar, O int32
	var as, P, c, Q, at int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto h
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != U {
		goto e
	}
	V = Fn63(m, l0)
	a = m.M
	if -1 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	Q = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, S, 16916446)
	a = m.M
	goto d
h:
	f = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = 8192
	if uint32(r+s) < uint32(f) {
		w = 0
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if R != 0 {
		u = 1
		v = r
		goto k
	}
	Fn3721(m, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d+788)))
	u = base.B2i32(uint32(f) <= uint32(t+s))
	v = t
k:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(f))
j:
	m.G0 = f
	if w == 0 {
		goto d
	}
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(X+i<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(x+16)))
	y = 12
	Z = *(*int32)(unsafe.Add(a, uint32(x+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != aa {
		j = z
		goto l
	}
	ab = Fn63(m, l0)
	a = m.M
	if ab < 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = ac
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(ad+j<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae != 9 {
		B = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	B = A
n:
	C = B
o:
	if C == 0 {
		goto b
	}
	af = Fn306(m, l0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != ah {
		k = D
		goto p
	}
	ai = Fn63(m, l0)
	a = m.M
	if ai < 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = aj
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ak+k<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al != 10 {
		F = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	F = E
r:
	G = F
s:
	if G == 0 {
		goto b
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+-1 < H {
		e = H
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l<<2 + am + -4
	I = l
t:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(J+-4) < 3 {
		goto u
	}
	if J != 0 {
		e = o
		goto g
	}
u:
	K = I + -1
	if 0 < K {
		n = n + -4
		I = K
		goto t
	}
	e = o
g:
	if e == 0 {
		c = h
		goto a
	}
	L = 20
	an = *(*int32)(unsafe.Add(a, uint32(e+L)))
	ao = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	b = Fn4697(m, ap, 36)
	a = m.M
	if b != 0 {
		goto v
	}
	g = 0
w:
	if g == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq == 0 {
		c = g
		goto a
	}
x:
	N = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if O == N {
		P = N
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = as
y:
	if P == 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = h
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 27
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+28))) = an
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = af
	g = b
	goto w
}
func Fn290(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, f, q, r, R, s, t, u, v, S, g, T, h, U int32
	var V, W, X, w, Y, x, Z, y, aa, ab, ac, i, ad, z, ae, A int32
	var B, C, D, af, ag, ah, j, ai, E, aj, F, G, H, k, ak, l int32
	var I, n, J, K, e, L, al, am, an, b, ao, N, ap, O, aq, P int32
	var c, Q, ar int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto h
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != U {
		goto e
	}
	V = Fn63(m, l0)
	a = m.M
	if -1 < V {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	Q = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + -1
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, S, 16916446)
	a = m.M
	goto d
h:
	f = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(f) {
		v = 0
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if R != 0 {
		t = 1
		u = q
		goto k
	}
	Fn3721(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(f) <= uint32(s+r))
	u = s
k:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(f))
j:
	m.G0 = f
	if v == 0 {
		goto d
	}
	goto c
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+16)))
	x = 12
	Z = *(*int32)(unsafe.Add(a, uint32(w+x)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != aa {
		i = y
		goto l
	}
	ab = Fn63(m, l0)
	a = m.M
	if ab < 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ac
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ad+i<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae != 25 {
		A = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	A = z
n:
	B = A
o:
	if B == 0 {
		goto b
	}
	C = Fn306(m, l0)
	a = m.M
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != af {
		j = D
		goto p
	}
	ag = Fn63(m, l0)
	a = m.M
	if ag < 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = ah
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ai+j<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj != 26 {
		F = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	F = E
r:
	G = F
s:
	if G == 0 {
		goto b
	}
	H = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+-1 < H {
		e = H
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = k<<2 + ak + -4
	I = k
t:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(J+-4) < 3 {
		goto u
	}
	if J != 0 {
		e = n
		goto g
	}
u:
	K = I + -1
	if 0 < K {
		l = l + -4
		I = K
		goto t
	}
	e = n
g:
	if e == 0 {
		c = g
		goto a
	}
	L = 20
	al = *(*int32)(unsafe.Add(a, uint32(e+L)))
	am = *(*int32)(unsafe.Add(a, uint32(e+24)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	b = Fn4697(m, an, 36)
	a = m.M
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	*(*int32)(unsafe.Add(a, uint32(b+32))) = am
	*(*int32)(unsafe.Add(a, uint32(b+28))) = al
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+4))) = C
v:
	if b == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		c = b
		goto a
	}
w:
	N = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if O == N {
		P = N
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aq
x:
	if P == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = g
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
	goto s
}
func Fn299(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, c, h, z, A, am, B, C, D, E, an, o, ao, F, i int32
	var ap, aq, ar, p, as, G, at, H, I, au, d, J, K, av, j, aw int32
	var ax, L, q, ay, az, aA, N, aB, aC, aD, e, O, r, s, P, aE int32
	var k, aF, aG, aH, Q, R, aI, S, aJ, T, aK, U, aL, V, aM, aN int32
	var aO, t, aP, W, aQ, X, Y, Z, aR, f, aa, ab, aS, l, aT, aU int32
	var ac, u, aV, aW, aX, ad, aY, aZ, a0, g, ae, v, w, af, a1, n int32
	var a2, a3, a4, ag, ah, a5, ai, a6, aj, a7, ak, b, al, a8 int32
	_, _, _, _ = ay, aI, aV, a5
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto n
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		b = o
		goto a
	}
	F = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ap {
		p = i
		goto o
	}
	aq = Fn63(m, l0)
	a = m.M
	if aq < 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = ar
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(as+p<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if at != 54 {
		H = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	H = G
q:
	I = H
r:
	if I == 0 {
		goto h
	}
	au = Fn65(m, 1, 28, l0)
	a = m.M
	if au == 0 {
		goto h
	}
	d = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = 16868002
	av = m.G0
	j = av - 16
	m.G0 = j
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw == d {
		goto s
	}
	ax = Fn4116(m)
	a = m.M
	if ax != 0 {
		goto b
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	q = 0
	ay = Fn88(m, l0, J, q, q, q, -1, K, d)
	a = m.M
b:
	m.G0 = j + 16
	S = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if T == S {
		U = S
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aK
u:
	if U == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	al = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, an, 16916446)
	a = m.M
	goto g
n:
	h = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(h) {
		E = 0
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if am != 0 {
		C = 1
		D = z
		goto w
	}
	Fn3721(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(h) <= uint32(B+A))
	D = B
w:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(h))
v:
	m.G0 = h
	if E == 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		b = o
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if V != aM {
		t = V
		goto x
	}
	aN = Fn63(m, l0)
	a = m.M
	if aN < 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aO
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aP+t<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aQ != 54 {
		X = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	X = W
z:
	Y = X
A:
	if Y == 0 {
		goto i
	}
	Z = 0
	aR = Fn66(m, Z, 29, l0)
	a = m.M
	if aR == Z {
		goto i
	}
	f = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = 16868080
	aS = m.G0
	l = aS - 16
	m.G0 = l
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == f {
		goto B
	}
	aU = Fn4116(m)
	a = m.M
	if aU != 0 {
		goto c
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ac != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	u = 0
	aV = Fn88(m, l0, aa, u, u, u, -1, ab, f)
	a = m.M
c:
	m.G0 = l + 16
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if aj == ai {
		ak = ai
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a7
D:
	if ak == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto r
t:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az != L {
		goto j
	}
	aA = Fn63(m, l0)
	a = m.M
	if -1 < aA {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if O != -1 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != P {
		goto F
	}
	k = 0
d:
	aF = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+20)))
	Q = aF + 1
	if Q != 0 {
		goto G
	}
	R = -1
H:
	aI = Fn88(m, l0, J, aG, k, aH, R, K, d)
	a = m.M
	goto b
I:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+aB<<2)))
	e = aD
	goto k
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if N != 0 {
		e = N
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto I
E:
	k = O + 1
	goto d
F:
	if P == 0 {
		k = s - 0
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+2708)))
	k = s - aE
	goto d
G:
	R = Q
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = o
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Y = 0
	goto A
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aW != ac {
		goto l
	}
	aX = Fn63(m, l0)
	a = m.M
	if -1 < aX {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ae != -1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != af {
		goto K
	}
	n = 0
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ag = a2 + 1
	if ag != 0 {
		goto L
	}
	ah = -1
M:
	a5 = Fn88(m, l0, aa, a3, n, a4, ah, ab, f)
	a = m.M
	goto c
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+aY<<2)))
	g = a0
	goto m
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ad != 0 {
		g = ad
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto N
J:
	n = ae + 1
	goto e
K:
	if af == 0 {
		n = w - 0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	n = w - a1
	goto e
L:
	ah = ag
	goto M
}
func Fn304(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, c, h, z, A, am, B, C, D, E, an, o, ao, F, i int32
	var ap, aq, ar, p, as, G, at, H, I, au, d, J, K, av, j, aw int32
	var ax, L, q, ay, az, aA, N, aB, aC, aD, e, O, r, s, P, aE int32
	var k, aF, aG, aH, Q, R, aI, S, aJ, T, aK, U, aL, V, aM, aN int32
	var aO, t, aP, W, aQ, X, Y, Z, aR, f, aa, ab, aS, l, aT, aU int32
	var ac, u, aV, aW, aX, ad, aY, aZ, a0, g, ae, v, w, af, a1, n int32
	var a2, a3, a4, ag, ah, a5, ai, a6, aj, a7, ak, b, al, a8 int32
	_, _, _, _ = ay, aI, aV, a5
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto n
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		b = o
		goto a
	}
	F = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ap {
		p = i
		goto o
	}
	aq = Fn63(m, l0)
	a = m.M
	if aq < 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = ar
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(as+p<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if at != 54 {
		H = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	H = G
q:
	I = H
r:
	if I == 0 {
		goto h
	}
	au = Fn65(m, 1, 28, l0)
	a = m.M
	if au == 0 {
		goto h
	}
	d = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = 16868041
	av = m.G0
	j = av - 16
	m.G0 = j
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw == d {
		goto s
	}
	ax = Fn4116(m)
	a = m.M
	if ax != 0 {
		goto b
	}
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	q = 0
	ay = Fn88(m, l0, J, q, q, q, -1, K, d)
	a = m.M
b:
	m.G0 = j + 16
	S = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if T == S {
		U = S
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aK
u:
	if U == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	al = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, an, 16916446)
	a = m.M
	goto g
n:
	h = m.G0
	z = *(*int32)(unsafe.Add(a, uint32(c+788)))
	A = 8192
	if uint32(z+A) < uint32(h) {
		E = 0
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if am != 0 {
		C = 1
		D = z
		goto w
	}
	Fn3721(m, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c+788)))
	C = base.B2i32(uint32(h) <= uint32(B+A))
	D = B
w:
	E = C & base.B2i32(uint32(D+-16384) <= uint32(h))
v:
	m.G0 = h
	if E == 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		b = o
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if V != aM {
		t = V
		goto x
	}
	aN = Fn63(m, l0)
	a = m.M
	if aN < 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aO
x:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aP+t<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aQ != 54 {
		X = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	X = W
z:
	Y = X
A:
	if Y == 0 {
		goto i
	}
	Z = 0
	aR = Fn66(m, Z, 29, l0)
	a = m.M
	if aR == Z {
		goto i
	}
	f = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = 16868119
	aS = m.G0
	l = aS - 16
	m.G0 = l
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == f {
		goto B
	}
	aU = Fn4116(m)
	a = m.M
	if aU != 0 {
		goto c
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ac != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	u = 0
	aV = Fn88(m, l0, aa, u, u, u, -1, ab, f)
	a = m.M
c:
	m.G0 = l + 16
	ai = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if aj == ai {
		ak = ai
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a7
D:
	if ak == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto r
t:
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if az != L {
		goto j
	}
	aA = Fn63(m, l0)
	a = m.M
	if -1 < aA {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if O != -1 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != P {
		goto F
	}
	k = 0
d:
	aF = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+20)))
	Q = aF + 1
	if Q != 0 {
		goto G
	}
	R = -1
H:
	aI = Fn88(m, l0, J, aG, k, aH, R, K, d)
	a = m.M
	goto b
I:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+aB<<2)))
	e = aD
	goto k
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if N != 0 {
		e = N
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto I
E:
	k = O + 1
	goto d
F:
	if P == 0 {
		k = s - 0
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r+2708)))
	k = s - aE
	goto d
G:
	R = Q
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = o
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Y = 0
	goto A
C:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aW != ac {
		goto l
	}
	aX = Fn63(m, l0)
	a = m.M
	if -1 < aX {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
m:
	ae = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ae != -1 {
		goto J
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != af {
		goto K
	}
	n = 0
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ag = a2 + 1
	if ag != 0 {
		goto L
	}
	ah = -1
M:
	a5 = Fn88(m, l0, aa, a3, n, a4, ah, ab, f)
	a = m.M
	goto c
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+aY<<2)))
	g = a0
	goto m
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if ad != 0 {
		g = ad
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	goto N
J:
	n = ae + 1
	goto e
K:
	if af == 0 {
		n = w - 0
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v+2708)))
	n = w - a1
	goto e
L:
	ah = ag
	goto M
}
func Fn372(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, e, o, L, N, aM, O, P, Q, R, aN, t, aO, S, T int32
	var U, V, aP, aQ, f, aR, u, aS, aT, aU, aV, W, aW, aX, X, v int32
	var aY, w, Y, aZ, a0, a1, x, a2, a3, b, Z, a4, aa, ab, a5, a6 int32
	var a7, ac, ad, a8, y, a9, ba, ae, bb, af, z, bc, bd, be, bf, g int32
	var bg, ag, bh, bi, bj, bk, bl, bm, ah, bn, h, bo, A, ai, aj, ak int32
	var bp, bq, br, B, bs, al, bt, am, an, p, bu, q, ao, i, bv, ap int32
	var bw, aq, bx, ar, by, as, at, bz, bA, j, bB, C, bC, bD, bE, bF int32
	var au, bG, bH, av, D, bI, E, aw, bJ, bK, bL, F, bM, bN, c, ax int32
	var bO, ay, az, bP, bQ, bR, aA, aB, bS, G, bT, bU, aC, bV, aD, H int32
	var bW, bX, bY, bZ, k, b0, aE, b1, b2, b3, b4, b5, b6, aF, b7, l int32
	var b8, I, aG, b9, r, ca, s, aH, n, cb, aI, cc, aJ, cd, aK, d int32
	var aL, ce int32
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto r
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		d = t
		goto a
	}
	S = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto s
	}
	aP = Fn4804(m)
	a = m.M
	aQ = Fn3720(m, aP, 1)
	a = m.M
	if aQ == 0 {
		goto t
	}
s:
	Fn94(m, l0)
	a = m.M
t:
	f = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		b = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != aS {
		goto l
	}
	aT = Fn63(m, l0)
	a = m.M
	if -1 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = f
b:
	Z = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + -1
	if b == 0 {
		goto h
	}
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto v
	}
	a5 = Fn4804(m)
	a = m.M
	a6 = Fn3720(m, a5, 1)
	a = m.M
	if a6 == 0 {
		goto w
	}
v:
	Fn94(m, l0)
	a = m.M
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		h = 0
		goto d
	}
	ac = l0 + 8
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a8 = Fn69(m, l0, 22)
	a = m.M
	if a8 == 0 {
		goto m
	}
	y = Fn164(m, l0)
	a = m.M
	if y == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		h = y
		goto d
	}
	ba = Fn4116(m)
	a = m.M
	if ba == 0 {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	h = 0
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	A = h
	ai = bo
y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ai + -1
	if A == 0 {
		goto h
	}
	aj = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	if ak != bp {
		B = ak
		goto z
	}
	bq = Fn63(m, l0)
	a = m.M
	if bq < 0 {
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = br
z:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bs+B<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	if bt != aj {
		am = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	am = al
B:
	an = am
C:
	if an == 0 {
		goto h
	}
	p = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn4697(m, bu, 8)
	a = m.M
	if q == p {
		i = p
		goto n
	}
	ao = Fn117(m, l0, b, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		i = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = A
	i = q
n:
	if i == 0 {
		goto D
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		d = i
		goto a
	}
D:
	ap = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if aq == ap {
		ar = ap
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	ar = bx
E:
	if ar == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	aL = l0 + 88
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ce + -1
	return d
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aN, 16916446)
	a = m.M
	goto k
r:
	o = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(o) {
		R = 0
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if aM != 0 {
		P = 1
		Q = L
		goto G
	}
	Fn3721(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(o) <= uint32(O+N))
	Q = O
G:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(o))
F:
	m.G0 = o
	if R == 0 {
		goto k
	}
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		d = t
		goto a
	}
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto H
	}
	bz = Fn4804(m)
	a = m.M
	bA = Fn3720(m, bz, 1)
	a = m.M
	if bA == 0 {
		goto I
	}
H:
	Fn94(m, l0)
	a = m.M
I:
	j = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB != 0 {
		c = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != bC {
		goto o
	}
	bD = Fn63(m, l0)
	a = m.M
	if -1 < bD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = j
c:
	ax = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bO + -1
	if c == 0 {
		goto i
	}
	ay = l0 + 88
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + 1
	if az == 4000 {
		goto K
	}
	bP = Fn4804(m)
	a = m.M
	bQ = Fn3720(m, bP, 1)
	a = m.M
	if bQ == 0 {
		goto L
	}
K:
	Fn94(m, l0)
	a = m.M
L:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR != 0 {
		l = 0
		goto e
	}
	aA = l0 + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bS = Fn69(m, l0, 22)
	a = m.M
	if bS == 0 {
		goto p
	}
	G = Fn164(m, l0)
	a = m.M
	if G == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT == 0 {
		l = G
		goto e
	}
	bU = Fn4116(m)
	a = m.M
	if bU == 0 {
		l = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
M:
	l = 0
e:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	I = l
	aG = b8
N:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aG + -1
	if I == 0 {
		goto i
	}
	b9 = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if b9 == 0 {
		goto i
	}
	r = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn4697(m, ca, 8)
	a = m.M
	if s == r {
		n = r
		goto q
	}
	aH = Fn117(m, l0, c, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH == 0 {
		n = r
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = I
	n = s
q:
	if n == 0 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == 0 {
		d = n
		goto a
	}
O:
	aI = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aJ == aI {
		aK = aI
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = cd
P:
	if aK == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
l:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aV+u<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(W+12)))
	X = Fn73(m, l0)
	a = m.M
	if X == 0 {
		goto Q
	}
	v = Fn75(m, l0)
	a = m.M
	if v == 0 {
		b = f
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	w = 0
	Y = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(v+Y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	x = Fn3516(m, aY, w, w, aX, aW, aZ, a0, a1)
	a = m.M
	if x == w {
		goto R
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		b = x
		goto b
	}
R:
	a3 = Fn4116(m)
	a = m.M
	if a3 == 0 {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto b
u:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		b = f
		goto b
	}
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	b = f
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bb == ae {
		h = ae
		goto d
	}
	af = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		A = 0
		ai = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = z + 1
	if z == 4000 {
		goto S
	}
	bd = Fn4804(m)
	a = m.M
	be = Fn3720(m, bd, 1)
	a = m.M
	if be == 0 {
		goto T
	}
S:
	Fn94(m, l0)
	a = m.M
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto f
	}
	g = Fn69(m, l0, 22)
	a = m.M
	if g == 0 {
		goto f
	}
	bg = Fn65(m, 1, 32, l0)
	a = m.M
	if bg == 0 {
		goto f
	}
	ag = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bl = *(*int32)(unsafe.Add(a, uint32(g+24)))
	Fn197(m, l0, bh, bi, bj, bk, bl, 16888209, ag)
	a = m.M
	bm = Fn4116(m)
	a = m.M
	if bm == ag {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	ah = l0 + 88
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + -1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = 0
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	d = t
	goto a
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bF+C<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(au+16)))
	bH = *(*int32)(unsafe.Add(a, uint32(au+12)))
	av = Fn73(m, l0)
	a = m.M
	if av == 0 {
		goto U
	}
	D = Fn75(m, l0)
	a = m.M
	if D == 0 {
		c = j
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(av+4)))
	E = 0
	aw = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(D+aw)))
	bK = *(*int32)(unsafe.Add(a, uint32(D+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	F = Fn3516(m, bI, E, E, bH, bG, bJ, bK, bL)
	a = m.M
	if F == E {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM == 0 {
		c = F
		goto c
	}
V:
	bN = Fn4116(m)
	a = m.M
	if bN == 0 {
		c = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		c = j
		goto c
	}
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	c = j
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	aC = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bV == aC {
		l = aC
		goto e
	}
	aD = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(aD)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		I = 0
		aG = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = H + 1
	if H == 4000 {
		goto W
	}
	bX = Fn4804(m)
	a = m.M
	bY = Fn3720(m, bX, 1)
	a = m.M
	if bY == 0 {
		goto X
	}
W:
	Fn94(m, l0)
	a = m.M
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto g
	}
	k = Fn69(m, l0, 22)
	a = m.M
	if k == 0 {
		goto g
	}
	b0 = Fn65(m, 1, 32, l0)
	a = m.M
	if b0 == 0 {
		goto g
	}
	aE = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	b2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	Fn197(m, l0, b1, b2, b3, b4, b5, 16888209, aE)
	a = m.M
	b6 = Fn4116(m)
	a = m.M
	if b6 == aE {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aB
	aF = l0 + 88
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b7 + -1
	goto M
}
func Fn706(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, y, e, z, c, A, B, b, h, C, D, E, F, f, l, G int32
	var n, o, p, g, q, r, s, i, t, H, I, J, j, u, v, w int32
	var d, x int32
	k = 0
	y = m.G0
	e = y - 48
	m.G0 = e
	z = Fn515(m, l0, e+4, 284)
	a = m.M
	if z < k {
		x = k
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < c {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, B, 16908882)
	a = m.M
	d = A
a:
	Fn514(m, e+4)
	a = m.M
	x = d
d:
	m.G0 = e + 48
	return x
e:
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		d = 0
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	if -1 < c {
		goto f
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, D, 16908936)
	a = m.M
	g = C
b:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	if g != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r == 0 {
		w = h
		goto c
	}
	d = h
	goto a
f:
	if c == 0 {
		g = 20269984
		goto b
	}
	if !(uint32(c) < 2147483631) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, F, 16930143)
		a = m.M
		g = E
		goto b
	}
	f = Fn2371(m, c+17)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = l + 1
i:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(G)
	o = f
j:
	p = o
k:
	g = p
	goto b
h:
	n = Fn4136(m)
	a = m.M
	if n != 0 {
		o = n
		goto j
	}
	p = 0
	goto k
c:
	Fn2143(m, b)
	a = m.M
	d = w
	goto a
g:
	s = 16
	i = g + s
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	*(*int32)(unsafe.Add(a, uint32(b+s))) = i
	t = 8
	H = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+t))) = c
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = Fn2003(m, i, e+4, I, 67)
	a = m.M
	if !(J <= -1) {
		d = b
		goto a
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = j
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = j
		goto a
	}
	w = j
	goto c
}
func Fn745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, D, E, l, F, e, n, h, i, G, o, H, p, q, b, r int32
	var I, J, K, L, c, s, j, t, u, v, w, x, N, d, O, P int32
	var Q, R, S, f, y, T, z, A, B, g, C int32
	_ = E
	if l1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l1 < 0 {
		goto f
	}
	if k^2147483647 < l1 {
		goto g
	}
	e = k + l1
h:
	n = 256
	h = l0 + n
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		o = n
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+8)))
	o = G
i:
	if e <= o {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if H == 0 {
		b = e
		goto j
	}
	p = base.I32_div_s(e, int32(4))
	if p^2147483647 < e {
		goto k
	}
	q = p
l:
	b = q + e
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if i == 0 {
		goto m
	}
	if r == 0 {
		goto n
	}
	I = Fn643(m, i, b)
	a = m.M
	if I == 0 {
		goto b
	}
	return -1
d:
	return 0
f:
	l = k + l1
	if -1 < l {
		e = l
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, F, 16908772)
	a = m.M
	return -1
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn1131(m, D)
	a = m.M
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = e
	goto d
k:
	q = 0
	goto l
m:
	if r == 0 {
		goto o
	}
	if -1 < b {
		goto p
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, L, 16908882)
	a = m.M
	d = K
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	if d != 0 {
		goto q
	}
	return -1
n:
	J = Fn778(m, h, b)
	a = m.M
	if J == 0 {
		goto b
	}
	return -1
e:
	base.MemoryCopy(m, C, l0, int32(256))
	goto b
o:
	if -1 < b {
		goto r
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, Q, 16908936)
	a = m.M
	g = P
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if g != 0 {
		goto s
	}
	return -1
p:
	c = Fn2146(m, 20153280)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = s
	j = Fn739(m, s, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	if j != 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t <= 1073741823 {
		goto u
	}
	d = 0
	goto a
t:
	v = 16
	w = j + v
	*(*int32)(unsafe.Add(a, uint32(c+20))) = w
	*(*int32)(unsafe.Add(a, uint32(c+v))) = w
	x = 8
	N = *(*int32)(unsafe.Add(a, uint32(j+x)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = N
	*(*int32)(unsafe.Add(a, uint32(c+x))) = b
	d = c
	goto a
u:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		d = 0
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = 0
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(d+20)))
	C = O
	goto e
r:
	if b == 0 {
		g = 20269984
		goto c
	}
	if !(uint32(b) < 2147483631) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, S, 16930143)
		a = m.M
		g = R
		goto c
	}
	f = Fn2371(m, b+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = y + 1
w:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(T)
	A = f
x:
	B = A
y:
	g = B
	goto c
v:
	z = Fn4136(m)
	a = m.M
	if z != 0 {
		A = z
		goto x
	}
	B = 0
	goto y
s:
	C = g + 16
	goto e
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, e, f, B, C, k, l, g, n, o, D, E, p, q int32
	var d, r, F, b, s, t, u, v, w, x, h, y, G, z, H, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i <= 1073741823 {
		goto c
	}
	return c
b:
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	if f == j {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = C + -1
	Fn2196(m, f)
	a = m.M
	b = f
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | G&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	z = u + 3824
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	A = b
h:
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	return c
d:
	k = 20157160
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if g&4 == l {
		q = n
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(o+16)))
	E = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = D + E
	q = n + p<<2 + (p+3)&-4 + 4
i:
	d = Fn4220(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = r + 1
j:
	Fn2196(m, d)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if F&4 == 0 {
		goto a
	}
	Fn1892(m, d, k)
	a = m.M
a:
	if d == 0 {
		A = j
		goto h
	}
	b = d
	goto e
}
func Fn914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, f, u, ax, b, g, ay, az, v, c, d, n, C, aA, aB, aC int32
	var D, aD, aE, aF, E, aG, F, aH, k, G, aI, H, aJ, I, aK, J int32
	var aL, K, aM, L, aN, w, N, x, O, aO, P, aP, Q, aQ, R, aR int32
	var S, aS, T, aT, y, z, U, aU, V, aV, W, aW, X, aX, Y, aY int32
	var Z, aZ, A, h, o, aa, a0, p, a1, q, ab, ac, ad, ae, a2, af int32
	var i, ag, ah, ai, aj, ak, al, am, an, ao, a3, a4, r, ap, aq, j int32
	var ar, a5, a6, as, a7, at, a8, au, a9, ba, bb, bc, av, B, bd, e int32
	var s, be, bf, bg, t, l int32
	aw = m.G0
	f = aw - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2166(m, ax, 20281184)
	a = m.M
	if b == 0 {
		goto e
	}
	g = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 == g {
		h = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if v < 3 {
		h = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d = c & 32
	n = int32(uint32(c)>>2) & 7
	switch n + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if d == 0 {
		goto o
	}
	if c&64 != 0 {
		goto p
	}
	E = 28
q:
	F = b + E
r:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	k = aH
b:
	if k != 95 {
		h = g
		goto a
	}
	switch n + -1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	if d == 0 {
		goto u
	}
	if c&64 != 0 {
		goto v
	}
	K = 28
w:
	L = b + K
x:
	aN = *(*int32)(unsafe.Add(a, uint32(L+4)))
	w = aN
f:
	if w != 95 {
		h = g
		goto a
	}
	N = -1
	x = v + N
	switch n + N {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if d == 0 {
		goto A
	}
	if c&64 != 0 {
		goto B
	}
	S = 28
C:
	T = b + S
D:
	aT = *(*int32)(unsafe.Add(a, uint32(T+x<<2)))
	y = aT
g:
	if y != 95 {
		goto E
	}
	z = v + -2
	switch n + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if d == 0 {
		goto H
	}
	if c&64 != 0 {
		goto I
	}
	Y = 28
J:
	Z = b + Y
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(Z+z<<2)))
	A = aZ
h:
	if A == 95 {
		h = g
		goto a
	}
E:
	h = 1
a:
	if h != 0 {
		goto L
	}
	an = b
M:
	ao = 20291988
	a3 = 0
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if aq == a3 {
		goto N
	}
	j = aq
O:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(j+38))))
	if 2 < ar {
		goto P
	}
	if ar == 1 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	as = a6 & -2
	a7 = *(*int32)(unsafe.Add(a, uint32(as+120)))
	if uint32(as+a7<<1+128) <= uint32(a5) {
		goto i
	}
P:
	at = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if at != 0 {
		j = at
		goto O
	}
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	au = a8 + 3844
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	ba = Fn507(m, a9, ao, r+12)
	a = m.M
	if ba != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4110(m, bb, ao)
	a = m.M
R:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 16
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	av = 17038874
	B = 0
	bd = m.G0
	e = bd - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	s = Fn4647(m, av, B)
	a = m.M
	if s < B {
		t = B
		goto d
	}
	if s != 0 {
		goto S
	}
	t = 20199788
d:
	m.G0 = e + 16
	l = t
c:
	m.G0 = f + 16
	return l
e:
	l = 0
	goto c
L:
	o = 0
	aa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if a0 < o {
		goto T
	}
	p = aa
U:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if a1&2 == 0 {
		goto V
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+432)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		af = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
	i = q
W:
	if i != 0 {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		l = o
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		l = o
		goto c
	}
	Fn2143(m, b)
	a = m.M
	l = o
	goto c
n:
	if d == 0 {
		goto Y
	}
	if c&64 != 0 {
		goto Z
	}
	D = 28
aa:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b+D))))
	k = aD
	goto b
m:
	if d == 0 {
		goto ab
	}
	if c&64 != 0 {
		goto ac
	}
	C = 28
ad:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	k = aA
	goto b
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	k = aC
	goto b
ac:
	C = 20
	goto ad
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	k = aF
	goto b
Z:
	D = 20
	goto aa
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	F = aG
	goto r
p:
	E = 20
	goto q
t:
	if d == 0 {
		goto ae
	}
	if c&64 != 0 {
		goto af
	}
	I = 28
ag:
	J = b + I
ah:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(J+2))))
	w = aL
	goto f
s:
	if d == 0 {
		goto ai
	}
	if c&64 != 0 {
		goto aj
	}
	G = 28
ak:
	H = b + G
al:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	w = aJ
	goto f
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = aI
	goto al
aj:
	G = 20
	goto ak
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	J = aK
	goto ah
af:
	I = 20
	goto ag
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	L = aM
	goto x
v:
	K = 20
	goto w
z:
	if d == 0 {
		goto am
	}
	if c&64 != 0 {
		goto an
	}
	Q = 28
ao:
	R = b + Q
ap:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(R+x<<1))))
	y = aR
	goto g
y:
	if d == 0 {
		goto aq
	}
	if c&64 != 0 {
		goto ar
	}
	O = 28
as:
	P = b + O
at:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P+x))))
	y = aP
	goto g
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = aO
	goto at
ar:
	O = 20
	goto as
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	R = aQ
	goto ap
an:
	Q = 20
	goto ao
A:
	aS = *(*int32)(unsafe.Add(a, uint32(b+28)))
	T = aS
	goto D
B:
	S = 20
	goto C
G:
	if d == 0 {
		goto au
	}
	if c&64 != 0 {
		goto av
	}
	W = 28
aw:
	X = b + W
ax:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(X+z<<1))))
	A = aX
	goto h
F:
	if d == 0 {
		goto ay
	}
	if c&64 != 0 {
		goto az
	}
	U = 28
aA:
	V = b + U
aB:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(V+z))))
	A = aV
	goto h
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	V = aU
	goto aB
az:
	U = 20
	goto aA
au:
	aW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	X = aW
	goto ax
av:
	W = 20
	goto aw
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Z = aY
	goto K
I:
	Y = 20
	goto J
X:
	ai = Fn4997(m, i, b)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto k
	}
	Fn2143(m, b)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto l
	}
	Fn2143(m, i)
	a = m.M
l:
	if ai != 0 {
		an = ai
		goto M
	}
	goto e
T:
	p = u
	goto U
j:
	i = af
	goto W
V:
	ac = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ad = Fn12691(m, ac, 46)
	a = m.M
	if ad != 0 {
		goto aC
	}
	ae = ac
aD:
	a2 = Fn3051(m, ae)
	a = m.M
	af = a2
	goto j
aC:
	ae = ad + 1
	goto aD
i:
	au = j + 16
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	if s == 1 {
		bf = Fn4648(m, e+8, e+4)
		a = m.M
		t = bf
		goto d
	}
	bg = Fn4649(m, e+8, e+4, 0, s)
	a = m.M
	t = bg
	goto d
}
func Fn942(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, g, o, h, L, N, i, u, v, l, w, O, c, P, Q, R int32
	var S, T, d, x, U, y, j, p, b, z, e, k, n, q, V, W int32
	var A, B, X, Y, Z, aa, C, ab, ac, r, ad, ae, af, s, D, ag int32
	var E, ah, F, ai, t, G, H, I, f int32
	var J int64
	_ = N
	K = m.G0
	g = K - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if o != 0 {
		goto f
	}
	h = Fn2361(m, 16)
	a = m.M
	if h == 0 {
		goto g
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = h
	v = h
h:
	l = l0 + 128
	w = l0 + 8
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	c = O << 1
	if -1 < c {
		goto i
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, Q, 16908936)
	a = m.M
	b = P
a:
	if b != 0 {
		goto j
	}
	f = 0
b:
	m.G0 = g + 16
	return f
f:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if i == 0 {
		v = o
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	f = i
	goto b
g:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = Fn1131(m, L)
	a = m.M
	f = 0
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if z < 1 {
		goto k
	}
	e = 0
l:
	k = g + 14
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0+e<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(n)
	q = n & 255
	if 232 < uint32(q) {
		goto m
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	F = e << 1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*uint16)(unsafe.Add(a, uint32(b+16+F))) = uint16(ai)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[16]))))
	if t == 0 {
		goto e
	}
	G = t << 1
	if G == 0 {
		goto e
	}
	base.MemoryFill(m, b+18+F, int32(0), G)
e:
	H = e + t + 1
	if H < z {
		e = H
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	f = b
	goto b
i:
	if l == 0 {
		goto n
	}
	if c == 1 {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		b = R*24 + 20270004
		goto a
	}
n:
	if c == 0 {
		b = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, T, 16930143)
		a = m.M
		b = S
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = x + 1
p:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(U)
	j = d
q:
	if l == 0 {
		p = j
		goto c
	}
	if c == 0 {
		p = j
		goto c
	}
	base.MemoryCopy(m, j+16, l, c)
	b = j
	goto a
c:
	b = p
	goto a
o:
	y = Fn4136(m)
	a = m.M
	if y != 0 {
		j = y
		goto q
	}
	p = 0
	goto c
m:
	switch n&255 + -253 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		r = q
	}
t:
	if r != 237 {
		s = r
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+76)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+e))))
	s = af
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))))
	if D != 0 {
		E = D
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))))
	E = ag
v:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
	goto d
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	C = *(*int32)(unsafe.Add(a, uint32(aa+68)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+e*ab+1))))
	r = ac
	goto t
s:
	W = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(W+int32(uint32(n)>>(uint(A)%32))<<2+A)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B+17))))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	goto d
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, p, e, d, f, g, q, r, s, h, t, A, u, i, j int32
	var k, B, l, C, D, v, E, w, F, G, H, I, n, J, K, L int32
	var N, x, o, O, P, Q, y, R, c int32
	_ = I
	z = m.G0
	b = z - 32
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 1073741823 {
		goto f
	}
	c = l0
a:
	m.G0 = b + 32
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == d {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != d {
		goto i
	}
	j = 1
d:
	if j != 0 {
		goto c
	}
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == k {
		v = k
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	v = D << 3 >> 31 & l
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+w)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+w)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	I = Fn4102(m, B, 16801503, b+16)
	a = m.M
	c = k
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	c = l0
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	if J&2 == 0 {
		y = n
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	L = 0
	N = m.G0
	x = 16
	o = N - x
	m.G0 = o
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	P = Fn5017(m, O, 16966357, 16848931, b)
	a = m.M
	m.G0 = o + x
	if P < 0 {
		c = L
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Q
k:
	R = Fn4955(m, l1, y)
	a = m.M
	c = R
	goto a
b:
	j = i
	goto d
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if s < 1 {
		i = r
		goto b
	}
	h = f + 16
	t = s
l:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == d {
		goto m
	}
	u = t + -1
	if u == 0 {
		i = r
		goto b
	}
	h = h + 4
	t = u
	goto l
n:
	i = base.B2i32(d == 20218840)
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if q != 0 {
		g = q
		goto h
	}
	goto n
m:
	j = 1
	goto d
}
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+52)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+60)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0+68)))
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
	v = Fn1112(m, l0, l1, l2)
	a = m.M
	b = v
a:
	return b
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, g, X, h, t, Y, Z, aa, ab, ac, i, u, v, ad, d, e int32
	var w, ae, b, x, af, ag, y, ah, f, ai, j, k, aj, ak, z, c int32
	var A, o, B, C, D, l, al, am, p, E, F, G, H, I, J, q int32
	var K, an, L, ao, n, N, O, P, r, Q, R, s, S, ap, aq, ar int32
	var T, U, V int32
	_ = ac
	W = m.G0
	g = W - 16
	m.G0 = g
	if l2 == 0 {
		goto e
	}
	X = m.G0
	h = X - 16
	m.G0 = h
	t = 1
	if l2 == 0 {
		i = t
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 20191392 {
		goto f
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	i = 0
b:
	m.G0 = h + 16
	if i == 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u == 2 {
		goto g
	}
	v = 2
	ad = Fn4244(m, 16848817, u, v, v)
	a = m.M
	if ad == 0 {
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	w = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, w)
	a = m.M
	if b == w {
		goto a
	}
	x = 4
	af = *(*int32)(unsafe.Add(a, uint32(d+x)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&x != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	y = 1
	ah = m.G0
	f = ah - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	ai = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if k == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = ak + -1
	Fn2196(m, k)
	a = m.M
	c = k
j:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	A = y
	o = c + 16
	B = 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C + 4
	D = 1
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	if B&D != 0 {
		p = D
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+85))))
	p = int32(uint32(am&64) >> 6)
l:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
m:
	*(*int32)(unsafe.Add(a, uint32(o))) = l
	F = A + -1
	if F != 0 {
		A = F
		o = o + 4
		B = p
		goto k
	}
	if p == 0 {
		n = c
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	K = c + -4
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | an&3
	L = G + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	n = c
d:
	m.G0 = f + 16
	if n != 0 {
		r = n
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	V = 0
n:
	m.G0 = g + 16
	return V
c:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
o:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	R = 8
	*(*int32)(unsafe.Add(a, uint32(b+R))) = e
	s = 0
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(S+85))))
	if ap&R == s {
		T = s
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(S+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(e+aq)))
	T = ar
p:
	if T != 0 {
		goto q
	}
	U = s
r:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	V = b
	goto n
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		r = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	r = d
	goto c
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		i = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16848817
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	ac = Fn4102(m, ab, 16806929, h)
	a = m.M
	i = aa
	goto b
s:
	n = 0
	goto d
i:
	z = Fn4221(m, 20217248, y)
	a = m.M
	if z != 0 {
		c = z
		goto j
	}
	goto s
q:
	U = 460
	goto r
}
func Fn1276(m *base.Module, l0 int32) {
	a := m.M
	var G, h, f, H, i, j, k, l, I, n, J, o, K, L, p, b int32
	var q, r, c, s, t, d, u, v, e, w, x, N, y, z, g, A int32
	var O, B, P, C, Q, R, D, S, T, E, F int32
	G = Fn2149(m, l0)
	a = m.M
	if G != 0 {
	} else {
		h = -4
		f = l0 + h
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		i = H & h
		j = l0 + -8
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(i))) = k
		l = k + 4
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = I&3 | i
		n = 0
		*(*int32)(unsafe.Add(a, uint32(j))) = n
		J = *(*int32)(unsafe.Add(a, _consts[7]))
		o = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = K + -1
		L = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = L & 1
		p = l0 + 8
		b = *(*int32)(unsafe.Add(a, uint32(p)))
		if b == n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(p))) = 0
			q = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < q {
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = r
				if r != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if c == 0 {
		} else {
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
		d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if d == 0 {
		} else {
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
		e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if e == 0 {
		} else {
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
		N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		y = *(*int32)(unsafe.Add(a, uint32(N+84)))
		z = l0 + -8
		g = *(*int32)(unsafe.Add(a, uint32(z)))
		if g == 0 {
		} else {
			A = -4
			O = *(*int32)(unsafe.Add(a, uint32(l0+A)))
			B = O & A
			*(*int32)(unsafe.Add(a, uint32(B))) = g
			P = 0
			*(*int32)(unsafe.Add(a, uint32(z))) = P
			C = g + 4
			Q = *(*int32)(unsafe.Add(a, uint32(C)))
			*(*int32)(unsafe.Add(a, uint32(C))) = Q&3 | B
			R = *(*int32)(unsafe.Add(a, _consts[7]))
			D = R + 3824
			S = *(*int32)(unsafe.Add(a, uint32(D)))
			*(*int32)(unsafe.Add(a, uint32(D))) = S + -1
		}
		T = *(*int32)(unsafe.Add(a, _consts[7]))
		E = T + 3752
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		if F < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
		}
		Fn2374(m, l0+(y<<17>>31-base.B2i32(y&24 != 0))<<3)
		a = m.M
	}
	return
}
func Fn1314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, J, K, l, n, L, N, O, o, p, P, Q, q, c, f int32
	var R, r, s, d, t, u, e, v, w, x, S, g, T, U, V, h int32
	var i, W, b, y, z, X, Y, Z, aa, ab, ac, ad, ae, af, A, B int32
	var ag, ah, j, C, D, E, k, F, ai, G int32
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	switch H {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = I
i:
	if uint32(l2+-1) < 3 {
		goto c
	}
	P = Fn4244(m, 16785927, l2, 1, 3)
	a = m.M
	if P != 0 {
		goto c
	}
	b = 0
d:
	y = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != 0 {
		goto j
	}
	X = Fn4116(m)
	a = m.M
	if X != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn4113(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = Fn4121(m, Z)
	a = m.M
	if aa != 0 {
		goto l
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	ad = Fn4121(m, ac)
	a = m.M
	if ad == ab {
		goto a
	}
l:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(z+33))) = uint8(ae)
a:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(z+34))) = uint8(E)
	k = E
m:
	if k != 0 {
		G = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	F = 0
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(ai+34))) = uint8(F)
	G = F
n:
	return G
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = l + 34
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, O, 16905009)
	a = m.M
	return N
h:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, K, 17041073)
	a = m.M
	return J
o:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
	p = l
	goto i
c:
	if l2 < 2 {
		goto p
	}
	Q = 0
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	c = Fn3051(m, 17019442)
	a = m.M
	if c != 0 {
		goto q
	}
	x = -1
r:
	if x < 0 {
		b = Q
		goto d
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	switch l2 + -2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		h = g
		i = g
	}
e:
	W = Fn1284(m, p, 1, S, h, i)
	a = m.M
	b = W
	goto d
q:
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	if q != 0 {
		goto u
	}
	r = R
v:
	s = 0
	d = Fn3415(m, c, r, 1, s, s)
	a = m.M
	if d != 0 {
		goto w
	}
	e = -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	x = e
	goto r
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = f
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = f
		goto b
	}
	Fn2143(m, d)
	a = m.M
	e = f
	goto b
u:
	r = q
	goto v
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = V
	i = g
	goto e
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = U
	i = T
	goto e
j:
	af = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if af != 20182660 {
		k = b
		goto m
	}
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if B != 0 {
		goto x
	}
	ag = Fn848(m, A)
	a = m.M
	j = ag
y:
	if j == 0 {
		goto z
	}
	Fn4104(m, j)
	a = m.M
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
x:
	ah = Fn861(m, A, B)
	a = m.M
	j = ah
	goto y
}
func Fn1402(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, l, P, r, Q, n, s, o, t, R, c, S, p, u, v, d int32
	var h, w, x, y, T, i, j, U, V, z, b, A, B, C, D, E int32
	var q, F, W, G, X, k, e, H, I, f, Y, g, J, K, L, Z int32
	var N int32
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = O & -2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	if P&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+48)))
	if r < 1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l+76)))
	n = Q + 16
	s = r
	o = l0 + 40
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if t&16 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	c = R & -2
	if c == 0 {
		goto c
	}
	if t&64 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if S != 20156808 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u < 1073741824 {
		d = u
		h = p
		goto f
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I != 0 {
		L = I
		goto g
	}
	f = Fn4124(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn1400(m, Y&-2)
	a = m.M
	if g != 0 {
		goto k
	}
	if f == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
l:
	if g != 0 {
		L = g
		goto g
	}
	return 0
h:
	return N
d:
	x = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		e = y
		goto i
	}
	T = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == T {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = V + -1
	Fn2196(m, j)
	a = m.M
	b = j
n:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = b + -4
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | W&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	G = B + 3824
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	k = b
o:
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	if k != 0 {
		e = k
		goto i
	}
	return 0
c:
	w = s + -1
	if w != 0 {
		n = n + 1
		s = w
		o = o + 4
		goto j
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = d + 1
	if 1073741822 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	if d != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	d = v
	h = c
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		N = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	return e
m:
	z = Fn4219(m, 20191392)
	a = m.M
	if z != 0 {
		b = z
		goto n
	}
	Fn1776(m, 20194596)
	a = m.M
	k = 0
	goto o
g:
	Z = Fn1394(m, L)
	a = m.M
	N = Z
	goto h
b:
	goto l
k:
	Fn4104(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l0
	goto b
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, i, R, S, q, T, c, b, n, r, s, t, U, j, u, e int32
	var V, k, o, W, X, Y, Z, p, aa, v, w, g, ab, x, y, ac int32
	var z, ad, A, B, ae, C, D, E, F, af, f, G, H, I, J, K int32
	var l, L, N, ag, ah, h, ai, O, P, d int32
	_ = ae
	Q = m.G0
	i = Q - 16
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto j
	}
	R = Fn4244(m, 16875025, l2, 1, 2)
	a = m.M
	if R == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = S
	b = 0
g:
	n = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn1413(m, r, c, n, n)
	a = m.M
	if s == -2 {
		d = n
		goto a
	}
	t = 0
	if s < t {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, U, 16781418)
	a = m.M
	d = t
a:
	m.G0 = i + 16
	return d
f:
	d = 0
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 2 {
		c = q
		b = 0
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = q
	b = T
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(r+28)))
	if j != 0 {
		goto l
	}
	if b == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto m
	}
	d = b
	goto a
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = J + 88
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = I
	if l == I {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto c
	}
	Fn2143(m, l)
	a = m.M
c:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	h = Fn861(m, ah, c)
	a = m.M
	if h == ag {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn4106(m, J, ai, h)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	goto f
l:
	e = i + 12
	V = m.G0
	k = V - 16
	m.G0 = k
	o = *(*int32)(unsafe.Add(a, uint32(j+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if W&32 != 0 {
		goto n
	}
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
o:
	if o == 20194384 {
		goto p
	}
	X = Fn2626(m, o, 20194384)
	a = m.M
	if X == 0 {
		goto q
	}
p:
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, Y, 16880755)
	a = m.M
	f = -1
b:
	m.G0 = k + 16
	if f < 0 {
		d = 0
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G != 0 {
		d = G
		goto a
	}
	if b == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto r
	}
	d = b
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	d = b
	goto a
n:
	Z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if Z != 0 {
		goto s
	}
	p = 0
	if e == p {
		f = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = p
	goto b
q:
	Fn4146(m, 16961811, 3288)
	a = m.M
	f = -1
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aa != 20226624 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v != -1 {
		F = v
		goto i
	}
t:
	w = Fn2164(m, c)
	a = m.M
	if w != -1 {
		F = w
		goto i
	}
	g = Fn4124(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if ab == x {
		goto u
	}
	Fn4104(m, g)
	a = m.M
e:
	E = -1
	if e == 0 {
		f = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = E
	goto b
i:
	af = Fn1820(m, j, c, F, e)
	a = m.M
	f = af
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if y != 20194384 {
		goto v
	}
	A = 17038132
	B = x
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	ae = Fn4102(m, B, A, k)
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
	Fn2143(m, g)
	a = m.M
	goto e
v:
	ac = Fn2626(m, y, 20194384)
	a = m.M
	if ac != 0 {
		goto x
	}
	z = 17038173
y:
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	A = z
	B = ad
	goto w
x:
	z = 17038132
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	d = b
	goto a
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, x, y, z, i, A, I, J, K, b, L, N, O, P, j int32
	var k, Q, R, B, e, S, C, o, c, p, D, f, q, g, E, F int32
	var l, d, G, h, r, s, H int32
	var t, T, u, n int64
	_, _ = O, S
	v = l3
	w = 29 - l2
	x = -1
e:
	y = w + l2
	z = 1
	i = x + z
	A = v >> (uint(z) % 32)
	if A != 0 {
		v = A
		w = y
		x = i
		goto e
	}
	I = base.I32_div_s(int32(2147483618), i)
	if !(l2 <= I) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, K, 16789635)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4))) = J
		return
	}
	b = base.I32_div_s(y, int32(30))
	if b < 536870909 {
		goto f
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, N, 16871289)
	a = m.M
	c = L
a:
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		return
	}
	p = c + 12
	D = l1 + -1
	if uint32(D) < uint32(l0) {
		h = p
		goto b
	}
	f = 0
	q = D
	g = p
	t = 0
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if E == 95 {
		l = f
		d = g
		n = t
		goto c
	}
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[32]))))
	u = T<<(uint(base.I64_extend_i32_u(f))%64) | t
	F = i + f
	if 30 <= F {
		goto h
	}
	l = F
	d = g
	n = u
c:
	G = q + -1
	if uint32(l0) <= uint32(G) {
		f = l
		q = G
		g = d
		t = n
		goto g
	}
	if l == 0 {
		h = d
		goto b
	}
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(n)
	h = d + 4
b:
	if b <= (h-p)>>2 {
		goto i
	}
	r = h
	s = h - c + -8
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	H = 4
	if s>>2 < b {
		r = r + H
		s = s + H
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	return
f:
	O = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto d
	}
	P = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if k == P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = R + -1
	Fn2196(m, k)
	a = m.M
	o = k
k:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b<<3 | base.B2i32(b == 0)
	c = o
	goto a
d:
	if 1 < uint32(b) {
		goto l
	}
	B = 1
m:
	e = Fn2371(m, B<<2+12)
	a = m.M
	if e == 0 {
		S = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	C = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = C + 1
n:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto k
l:
	B = b
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = base.I32_wrap_i64(u) & 1073741823
	l = i + f + -30
	d = g + 4
	n = int64(uint64(u) >> 30)
	goto c
}
func Fn1782(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, i, y, z, j, k, l, c, n, o, p, e, q, g, A int32
	var r, h, f, B, s, C, t, u, v, w, b int32
	x = m.G0
	d = x - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if i != -1 {
		j = i
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = z
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
f:
	l = Fn1780(m, l0, l1, j, d+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p != 0 {
		goto c
	}
	Fn2143(m, l0)
	a = m.M
c:
	if l != -3 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if e&q != 0 {
		b = -1
		goto a
	}
	g = -1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	r = A + g
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		v = g
		w = e
		goto d
	}
	b = g
a:
	m.G0 = d + 16
	return b
d:
	Fn2143(m, w)
	a = m.M
	b = v
	goto a
g:
	h = 0
	if l < h {
		b = h
		goto a
	}
	if c == 0 {
		b = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(1073741823 < B) | c
	s = 1
	if f&s != 0 {
		b = s
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	t = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = 1
	if t != 0 {
		b = u
		goto a
	}
	v = u
	w = f
	goto d
}
func Fn1834(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, f, p, a4, ae, D, E, af, ag, ah, F, ai, a5, aj, G, H int32
	var a6, a7, ak, l, a8, a9, ba, al, I, i, am, q, r, bb, bc, an int32
	var b, ao, ap, aq, bd, ar, as, at, au, av, J, aw, be, ax, bf, s int32
	var j, ay, bg, az, aA, k, aB, t, u, bh, bi, aC, c, aD, aE, aF int32
	var bj, aG, aH, aI, aJ, aK, K, aL, bk, aM, bl, v, aN, aO, L, bm int32
	var bn, d, N, O, bo, aP, bp, bq, br, bs, n, w, P, bt, aQ, bu int32
	var x, Q, bv, aR, bw, y, R, bx, aS, by, S, T, g, aT, U, V int32
	var aU, bz, aV, aW, aX, W, bA, bB, e, X, Y, bC, aY, bD, bE, bF int32
	var bG, o, z, Z, bH, aZ, bI, A, aa, bJ, a0, bK, B, ab, bL, a1 int32
	var bM, ac, ad, h, a2, C int32
	_, _ = a6, ba
	a3 = m.G0
	f = a3 - 16
	m.G0 = f
	if l0 == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20194384 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if a4&536870912 != 0 {
		goto c
	}
	ae = 20194384
	D = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if D != 0 {
		goto s
	}
	E = p
t:
	if E != ae {
		goto u
	}
	H = 1
h:
	if H != 0 {
		goto c
	}
r:
	a6 = 0
	a7 = m.G0
	ak = 16
	l = a7 - ak
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3817
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = Fn4107(m, a8, a9, 16881121, l)
	a = m.M
	m.G0 = l + ak
	C = 0
d:
	m.G0 = f + 16
	return C
c:
	al = 0
	I = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < i {
		goto v
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	s = 0
i:
	if s == 0 {
		C = al
		goto d
	}
	j = s
	ay = i
w:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if ay == bg {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto j
	}
	Fn2143(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < k {
		goto y
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	v = 0
k:
	if v != 0 {
		j = v
		ay = k
		goto w
	}
	C = al
	goto d
e:
	H = G
	goto h
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ah < 1 {
		G = ag
		goto e
	}
	F = D + 16
	ai = ah
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 == ae {
		goto A
	}
	aj = ai + -1
	if aj == 0 {
		G = ag
		goto e
	}
	F = F + 4
	ai = aj
	goto z
B:
	G = 0
	goto e
u:
	af = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if af != 0 {
		E = af
		goto t
	}
	goto B
A:
	H = 1
	goto h
v:
	am = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	if r == am {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = bc + -1
	Fn2196(m, r)
	a = m.M
	b = r
D:
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
F:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	J = b + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = J
	aw = b + -4
	be = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | be&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	ax = as + 3824
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bf + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	s = b
	goto i
l:
	s = ar
	goto i
C:
	an = Fn4219(m, 20188816)
	a = m.M
	if an == 0 {
		ar = am
		goto l
	}
	b = an
	goto D
E:
	ao = Fn2362(m, i, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ao
	if ao != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto m
	}
	Fn2143(m, b)
	a = m.M
m:
	bd = Fn4136(m)
	a = m.M
	ar = bd
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aN = f + 12
	aO = f + 8
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 20194384 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if bm&536870912 != 0 {
		goto f
	}
	bn = Fn2626(m, L, 20194384)
	a = m.M
	if bn != 0 {
		goto f
	}
	aT = 0
G:
	if aT == 0 {
		goto H
	}
	U = 0
I:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
J:
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(bz+U))) = V
	aV = 4
	aW = f + 12
	aX = f + 8
	W = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	if W == 20194384 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bA&536870912 != 0 {
		goto g
	}
	bB = Fn2626(m, W, 20194384)
	a = m.M
	if bB != 0 {
		goto g
	}
	a2 = 0
K:
	if a2 != 0 {
		U = U + aV
		goto I
	}
H:
	C = j
	goto d
y:
	aB = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	if u == aB {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36]))) = bi + -1
	Fn2196(m, u)
	a = m.M
	c = u
M:
	if k != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
O:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	K = c + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	aL = c + -4
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bk&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	aM = aH + 3824
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	v = c
	goto k
n:
	v = aG
	goto k
L:
	aC = Fn4219(m, 20188816)
	a = m.M
	if aC == 0 {
		aG = aB
		goto n
	}
	c = aC
	goto M
N:
	aD = Fn2362(m, k, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aD
	if aD != 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto o
	}
	Fn2143(m, c)
	a = m.M
o:
	bj = Fn4136(m)
	a = m.M
	aG = bj
	goto n
f:
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if N == 0 {
		goto P
	}
	O = 0
	if d < O {
		g = O
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bo <= d {
		g = O
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aP+5))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N+4+bq<<2+d))))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(int64(aP)+int64(int32(1)<<(uint(bp)%32)))+br<<3+20)))
	S = d
	T = bs
p:
	*(*int32)(unsafe.Add(a, uint32(aN))) = S + 1
	if aO == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = T
Q:
	g = 1
a:
	aT = g
	goto G
P:
	n = 0
	if d < n {
		g = n
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	P = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if P <= d {
		g = n
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	aQ = int32(int64(w)+int64(int32(1)<<(uint(bt)%32))) + 20
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	if bu == 0 {
		goto R
	}
	x = aQ + d<<3
	Q = d
S:
	bv = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bv != 0 {
		goto T
	}
	aR = Q + 1
	if P != aR {
		x = x + 8
		Q = aR
		goto S
	}
	g = n
	goto a
R:
	y = aQ + d*12
	R = d
U:
	bx = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if bx != 0 {
		goto V
	}
	aS = R + 1
	if P != aS {
		y = y + 12
		R = aS
		goto U
	}
	g = n
	goto a
T:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	S = Q
	T = bw
	goto p
V:
	by = *(*int32)(unsafe.Add(a, uint32(y+4)))
	S = R
	T = by
	goto p
g:
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if X == 0 {
		goto W
	}
	Y = 0
	if e < Y {
		h = Y
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bC <= e {
		h = Y
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aY+5))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X+4+bE<<2+e))))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(int64(aY)+int64(int32(1)<<(uint(bD)%32)))+bF<<3+20)))
	ac = e
	ad = bG
q:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ac + 1
	if aX == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ad
X:
	h = 1
b:
	a2 = h
	goto K
W:
	o = 0
	if e < o {
		h = o
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if Z <= e {
		h = o
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	aZ = int32(int64(z)+int64(int32(1)<<(uint(bH)%32))) + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(z+6))))
	if bI == 0 {
		goto Y
	}
	A = aZ + e<<3
	aa = e
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bJ != 0 {
		goto aa
	}
	a0 = aa + 1
	if Z != a0 {
		A = A + 8
		aa = a0
		goto Z
	}
	h = o
	goto b
Y:
	B = aZ + e*12
	ab = e
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bL != 0 {
		goto ac
	}
	a1 = ab + 1
	if Z != a1 {
		B = B + 12
		ab = a1
		goto ab
	}
	h = o
	goto b
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = aa
	ad = bK
	goto q
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(B+4)))
	ac = ab
	ad = bM
	goto q
}
func Fn1835(m *base.Module, l0 int32) int32 {
	a := m.M
	var a9, f, p, ba, ae, z, A, af, ag, ah, B, ai, bb, aj, C, D int32
	var bc, bd, ak, l, be, bf, bg, al, E, i, am, q, r, bh, bi, an int32
	var b, ao, ap, aq, bj, ar, as, at, au, av, F, aw, bk, ax, bl, s int32
	var j, ay, bm, az, aA, k, aB, t, u, bn, bo, aC, c, aD, aE, aF int32
	var bp, aG, aH, aI, aJ, aK, G, aL, bq, aM, br, v, aN, aO, H, bs int32
	var bt, d, I, J, bu, aP, bv, aQ, bw, bx, n, w, K, by, aR, bz int32
	var L, N, aS, aT, O, P, aU, aV, Q, R, g, aW, S, T, aX, bA int32
	var aY, aZ, a0, U, bB, bC, e, V, W, bD, a1, bE, a2, bF, bG, o int32
	var x, X, bH, a3, bI, Y, Z, a4, a5, aa, ab, a6, a7, ac, ad, h int32
	var a8, y int32
	_, _ = bc, bg
	a9 = m.G0
	f = a9 - 16
	m.G0 = f
	if l0 == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20194384 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if ba&536870912 != 0 {
		goto c
	}
	ae = 20194384
	z = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if z != 0 {
		goto s
	}
	A = p
t:
	if A != ae {
		goto u
	}
	D = 1
h:
	if D != 0 {
		goto c
	}
r:
	bc = 0
	bd = m.G0
	ak = 16
	l = bd - ak
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3866
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = Fn4107(m, be, bf, 16881121, l)
	a = m.M
	m.G0 = l + ak
	y = 0
d:
	m.G0 = f + 16
	return y
c:
	al = 0
	E = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < i {
		goto v
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	s = 0
i:
	if s == 0 {
		y = al
		goto d
	}
	j = s
	ay = i
w:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if ay == bm {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto j
	}
	Fn2143(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < k {
		goto y
	}
	Fn4146(m, 16961758, 265)
	a = m.M
	v = 0
k:
	if v != 0 {
		j = v
		ay = k
		goto w
	}
	y = al
	goto d
e:
	D = C
	goto h
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ah < 1 {
		C = ag
		goto e
	}
	B = z + 16
	ai = ah
z:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if bb == ae {
		goto A
	}
	aj = ai + -1
	if aj == 0 {
		C = ag
		goto e
	}
	B = B + 4
	ai = aj
	goto z
B:
	C = 0
	goto e
u:
	af = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if af != 0 {
		A = af
		goto t
	}
	goto B
A:
	D = 1
	goto h
v:
	am = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	if r == am {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))) = bi + -1
	Fn2196(m, r)
	a = m.M
	b = r
D:
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
F:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	F = b + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	aw = b + -4
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | bk&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	ax = as + 3824
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bl + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	s = b
	goto i
l:
	s = ar
	goto i
C:
	an = Fn4219(m, 20188816)
	a = m.M
	if an == 0 {
		ar = am
		goto l
	}
	b = an
	goto D
E:
	ao = Fn2362(m, i, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ao
	if ao != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq != 0 {
		goto m
	}
	Fn2143(m, b)
	a = m.M
m:
	bj = Fn4136(m)
	a = m.M
	ar = bj
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aN = f + 12
	aO = f + 8
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 20194384 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if bs&536870912 != 0 {
		goto f
	}
	bt = Fn2626(m, H, 20194384)
	a = m.M
	if bt != 0 {
		goto f
	}
	aW = 0
G:
	if aW == 0 {
		goto H
	}
	S = 0
I:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aX + 1
J:
	bA = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(bA+S))) = T
	aY = 4
	aZ = f + 12
	a0 = f + 8
	U = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	if U == 20194384 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bB&536870912 != 0 {
		goto g
	}
	bC = Fn2626(m, U, 20194384)
	a = m.M
	if bC != 0 {
		goto g
	}
	a8 = 0
K:
	if a8 != 0 {
		S = S + aY
		goto I
	}
H:
	y = j
	goto d
y:
	aB = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	if u == aB {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36]))) = bo + -1
	Fn2196(m, u)
	a = m.M
	c = u
M:
	if k != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
O:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	G = c + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	aL = c + -4
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | bq&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	aM = aH + 3824
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	v = c
	goto k
n:
	v = aG
	goto k
L:
	aC = Fn4219(m, 20188816)
	a = m.M
	if aC == 0 {
		aG = aB
		goto n
	}
	c = aC
	goto M
N:
	aD = Fn2362(m, k, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aD
	if aD != 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto o
	}
	Fn2143(m, c)
	a = m.M
o:
	bp = Fn4136(m)
	a = m.M
	aG = bp
	goto n
f:
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if I == 0 {
		goto P
	}
	J = 0
	if d < J {
		g = J
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bu <= d {
		g = J
		goto a
	}
	aP = I + 4
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aQ = 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aP+bv<<(uint(aQ)%32)+d))))
	bx = *(*int32)(unsafe.Add(a, uint32(aP+bw<<(uint(aQ)%32))))
	Q = d
	R = bx
p:
	*(*int32)(unsafe.Add(a, uint32(aN))) = Q + 1
	if aO == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = R
Q:
	g = 1
a:
	aW = g
	goto G
P:
	n = 0
	if d < n {
		g = n
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	K = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if K <= d {
		g = n
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	aR = int32(int64(w)+int64(int32(1)<<(uint(by)%32))) + 20
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	if bz == 0 {
		goto R
	}
	L = aR + d<<3
	N = d
S:
	aS = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aS != 0 {
		goto T
	}
	aT = N + 1
	if K != aT {
		L = L + 8
		N = aT
		goto S
	}
	g = n
	goto a
R:
	O = aR + d*12
	P = d
U:
	aU = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aU != 0 {
		goto V
	}
	aV = P + 1
	if K != aV {
		O = O + 12
		P = aV
		goto U
	}
	g = n
	goto a
T:
	Q = N
	R = aS
	goto p
V:
	Q = P
	R = aU
	goto p
g:
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if V == 0 {
		goto W
	}
	W = 0
	if e < W {
		h = W
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bD <= e {
		h = W
		goto b
	}
	a1 = V + 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	a2 = 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(a1+bE<<(uint(a2)%32)+e))))
	bG = *(*int32)(unsafe.Add(a, uint32(a1+bF<<(uint(a2)%32))))
	ac = e
	ad = bG
q:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac + 1
	if a0 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ad
X:
	h = 1
b:
	a8 = h
	goto K
W:
	o = 0
	if e < o {
		h = o
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if X <= e {
		h = o
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	a3 = int32(int64(x)+int64(int32(1)<<(uint(bH)%32))) + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	if bI == 0 {
		goto Y
	}
	Y = a3 + e<<3
	Z = e
Z:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if a4 != 0 {
		goto aa
	}
	a5 = Z + 1
	if X != a5 {
		Y = Y + 8
		Z = a5
		goto Z
	}
	h = o
	goto b
Y:
	aa = a3 + e*12
	ab = e
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if a6 != 0 {
		goto ac
	}
	a7 = ab + 1
	if X != a7 {
		aa = aa + 12
		ab = a7
		goto ab
	}
	h = o
	goto b
aa:
	ac = Z
	ad = a4
	goto q
ac:
	ac = ab
	ad = a6
	goto q
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, n, U, i, o, g, t, u, v, w, V, x, y, W, X, Y int32
	var Z, p, b, z, d, q, aa, h, ab, A, ac, B, C, ad, ae, af int32
	var D, ag, ah, ai, c, E, F, aj, j, k, ak, al, G, H, I, r int32
	var J, K, e, am, an, ao, ap, L, N, O, P, s, Q, aq, R, ar int32
	var l, S, f int32
	T = m.G0
	n = T - 16
	m.G0 = n
	if l3 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = U
e:
	g = 0
	t = Fn4243(m, l1, l2, g, l3, 20196548, g, 1, g, g, n+12)
	a = m.M
	if t == g {
		f = g
		goto a
	}
	u = t
	v = o
i:
	w = 0
	if l2 == w-v {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	x = Fn2162(m, V)
	a = m.M
	if x < 0 {
		f = w
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if y == 0 {
		goto f
	}
	if x == 0 {
		p = y
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	p = Z
k:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
m:
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = m.G0
	h = aa - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ab == d {
		goto d
	}
	A = Fn1959(m, l0, b, q)
	a = m.M
	if A < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	B = *(*int32)(unsafe.Add(a, uint32(ac+A<<2)))
	if B == 0 {
		goto d
	}
	C = 0
	ad = Fn1958(m, l0, B, b, q)
	a = m.M
	if ad < C {
		c = C
		goto b
	}
	ae = Fn1820(m, l0, b, q, h+12)
	a = m.M
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = af
b:
	m.G0 = h + 16
	if c != 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		f = d
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		f = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	f = d
a:
	m.G0 = n + 16
	return f
h:
	i = 0
	if l1 == i {
		o = i
		goto e
	}
	if uint32(l2) < 2 {
		u = l1
		v = i
		goto i
	}
	o = i
	goto e
f:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4115(m, Y, 16781549)
	a = m.M
	f = X
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if W != 0 {
		goto l
	}
	goto f
o:
	aj = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	if k == aj {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = al + -1
	Fn2196(m, k)
	a = m.M
	e = k
q:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = b
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+85))))
	if an&64 != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+85))))
	if ap&64 == 0 {
		l = e
		goto c
	}
r:
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = e + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	Q = e + -4
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aq&3
	R = L + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	S = e
s:
	f = S
	goto a
d:
	ag = Fn4116(m)
	a = m.M
	if ag != 0 {
		c = d
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4110(m, ai, b)
	a = m.M
	c = ah
	goto b
n:
	D = *(*int32)(unsafe.Add(a, 0))
	if !(D <= 1073741823) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, 0)) = D + 1
	c = d
	goto b
c:
	S = l
	goto s
p:
	G = Fn4221(m, 20217248, 2)
	a = m.M
	if G != 0 {
		e = G
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	r = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		l = r
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		l = r
		goto c
	}
	Fn2143(m, c)
	a = m.M
	l = r
	goto c
}
func Fn2040(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, e, f, h, i, j, d, k, y, l, n, o, p, g, z int32
	var q, r, s, t, A, u, B, C, v, D, E, w, F, G, H, I int32
	var J, b int32
	_ = H
	x = m.G0
	c = x - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e != 0 {
		if e < 1 {
			I = 0
			J = *(*int32)(unsafe.Add(a, _consts[4]))
			Fn4115(m, J, 16790810)
			a = m.M
			b = I
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e == 1 {
				w = 17064835
			} else {
				w = 16860558
			}
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
			F = 0
			G = *(*int32)(unsafe.Add(a, _consts[39]))
			H = Fn4102(m, G, 16857781, c)
			a = m.M
			b = F
		}
	} else {
		f = 20199788
		h = l0 + 20
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if i&1 != 0 {
			b = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = i | 1
			j = 12
			d = *(*int32)(unsafe.Add(a, uint32(l0+j)))
			k = d + j
			y = *(*int32)(unsafe.Add(a, uint32(k)))
			l = y + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = l
			if l != 0 {
				b = f
			} else {
				n = d + 8
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				if o&1 != 0 {
					b = f
				} else {
					p = -4
					g = d + p
					z = *(*int32)(unsafe.Add(a, uint32(g)))
					q = z & p
					r = d + -8
					s = *(*int32)(unsafe.Add(a, uint32(r)))
					*(*int32)(unsafe.Add(a, uint32(q))) = s
					t = s + 4
					A = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(t))) = A&3 | q
					u = 1
					*(*int32)(unsafe.Add(a, uint32(n))) = o | u
					B = 0
					*(*int32)(unsafe.Add(a, uint32(r))) = B
					C = *(*int32)(unsafe.Add(a, _consts[7]))
					v = C + 3824
					D = *(*int32)(unsafe.Add(a, uint32(v)))
					*(*int32)(unsafe.Add(a, uint32(v))) = D + -1
					E = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = E & u
					Fn514(m, d+16)
					a = m.M
					b = f
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn2043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, i, al, am, an, ao, ap, r, aq, b, B, ar, as, at, au, av int32
	var aw, e, s, ax, j, C, D, k, ay, c, az, E, l, t, F, G int32
	var aA, H, I, aB, aC, J, aD, K, u, v, L, N, aE, aF, O, aG int32
	var P, Q, n, R, f, o, g, aH, aI, d, aJ, w, S, T, U, V int32
	var W, p, x, X, Y, aK, Z, aa, aL, aM, ab, aN, ac, ad, y, z int32
	var ae, af, aO, aP, ag, aQ, ah, ai, aj, A, q, h int32
	_ = aw
	ak = m.G0
	i = ak - 16
	m.G0 = i
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if al&1 != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+8))))
	if an&1 == 0 {
		goto l
	}
k:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ap, 16798968)
	a = m.M
	h = ao
a:
	m.G0 = i + 16
	return h
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	b = r + base.B2i32(aq == 64)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B == 0 {
		goto b
	}
	if B != 90 {
		goto m
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if ar == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if as != 0 {
		goto b
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch s {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if s != 1 {
		goto p
	}
	aH = Fn2044(m, l0, e, f, o, g, b)
	a = m.M
	q = aH
c:
	h = q
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = Fn4102(m, av, 16859662, i)
	a = m.M
	h = au
	goto a
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if at == 0 {
		goto e
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	k = 0
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Fn1557(m, ay)
	a = m.M
	if c == k {
		n = k
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az < 1 {
		goto f
	}
	if D == 0 {
		goto q
	}
	E = 0
	l = e
	t = E
	F = E
r:
	G = *(*int32)(unsafe.Add(a, uint32(D)))
	if G < 0 {
		H = l
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	H = aA + G
s:
	I = Fn2008(m, l0, H, b)
	a = m.M
	if I == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aB+t))) = I
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	J = F + 1
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if J < aD {
		l = l + aC
		t = t + 4
		F = J
		goto r
	}
f:
	n = c
d:
	R = n
t:
	h = R
	goto a
n:
	ax = Fn2008(m, l0, e, b)
	a = m.M
	h = ax
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		n = k
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		n = k
		goto d
	}
	Fn2143(m, c)
	a = m.M
	R = 0
	goto t
q:
	K = 0
	u = e
	v = K
	L = K
u:
	N = Fn2008(m, l0, u, b)
	a = m.M
	if N == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aE+v))) = N
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	O = L + 1
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if O < aG {
		u = u + aF
		v = v + 4
		L = O
		goto u
	}
	goto f
p:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Fn1557(m, aI)
	a = m.M
	if d == 0 {
		q = 0
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ < 1 {
		goto h
	}
	w = 4
	S = g + w
	T = o + w
	U = f + w
	V = s + -1
	if g == 0 {
		goto v
	}
	W = 0
	p = e
	x = W
	X = W
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y < 0 {
		Z = p
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aK + Y
x:
	aa = Fn2045(m, l0, Z, V, U, T, S, b)
	a = m.M
	if aa == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aL+x))) = aa
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = X + 1
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab < aN {
		p = p + aM
		x = x + 4
		X = ab
		goto w
	}
h:
	A = d
j:
	q = A
	goto c
i:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		A = ah
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		A = ah
		goto j
	}
	Fn2143(m, d)
	a = m.M
	q = 0
	goto c
v:
	if g != 0 {
		goto y
	}
	ac = 0
z:
	ad = 0
	y = e
	z = ad
	ae = ad
A:
	af = Fn2045(m, l0, y, V, U, T, ac, b)
	a = m.M
	if af == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aO+z))) = af
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = ae + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag < aQ {
		y = y + aP
		z = z + 4
		ae = ag
		goto A
	}
	goto h
y:
	ac = S
	goto z
}
func Fn2074(m *base.Module, l0 int32) {
	a := m.M
	var i, f, j, g, G, k, l, H, I, J, n, K, L, N, o, O int32
	var P, p, c, q, r, d, s, t, e, u, v, Q, b, w, R, x int32
	var S, T, y, z, h, A, U, B, V, C, W, X, D, Y, Z, E int32
	var F int32
	i = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto d
	}
	j = -4
	g = l0 + j
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	k = G & j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	l = f + 4
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H&3 | k
	I = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	n = J + 3824
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K + -1
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L & 1
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if N == 0 {
		goto e
	}
	Fn3366(m, l0)
	a = m.M
e:
	o = 8
	O = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	P = *(*int32)(unsafe.Add(a, uint32(O+o)))
	p = P & 512
	if p == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	Fn2143(m, c)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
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
	Fn2143(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	Q = 0
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	if p == Q {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if !(15 < uint32(w)) {
		R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = w + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = l0
		return
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(T+84)))
	z = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	if h == 0 {
		goto h
	}
	A = -4
	U = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	B = U & A
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	V = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	C = h + 4
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = W&3 | B
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	D = X + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + -1
h:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	E = Z + 3752
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
i:
	Fn2374(m, l0+(y<<17>>31-base.B2i32(y&24 != 0))<<3)
	a = m.M
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if 15 < uint32(x) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = l0
	return
}
func Fn2172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, i, r, s, t, u, f, h, j, v, w, x, y, b, z int32
	var A, B, C, D, E, k, l, F, G, n, H, I, J, K, L, g int32
	var N, O, P, Q, c, R, S, T, U, V, W, o, p, X, e int32
	_, _ = u, J
	q = m.G0
	d = q - 32
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if r&16 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = Fn4102(m, t, 17045246, d)
	a = m.M
	e = 1
a:
	m.G0 = d + 32
	return e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if h != 977 {
		goto g
	}
	j = Fn2675(m, l0, l1, 0)
	a = m.M
	if j != 1 {
		e = j
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = Fn4121(m, w)
	a = m.M
	if x == v {
		goto b
	}
	y = 0
	b = Fn4124(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	A = Fn4117(m, b, z)
	a = m.M
	if A == y {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if C != 0 {
		goto c
	}
	D = Fn2170(m, b, 20296084, l1)
	a = m.M
	if D != 0 {
		goto h
	}
	E = Fn2170(m, b, 20296680, l0)
	a = m.M
	if E == 0 {
		goto c
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
i:
	e = 1
	goto a
g:
	if h == 0 {
		goto j
	}
	F = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	g = F
k:
	if g != 0 {
		goto l
	}
m:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	P = Fn4121(m, O)
	a = m.M
	if P == N {
		goto d
	}
	Q = 0
	c = Fn4124(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	S = Fn4117(m, c, R)
	a = m.M
	if S == Q {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if T != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if U != 0 {
		goto e
	}
	V = Fn2170(m, c, 20296084, l1)
	a = m.M
	if V != 0 {
		goto n
	}
	W = Fn2170(m, c, 20296680, l0)
	a = m.M
	if W == 0 {
		goto e
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
o:
	e = 1
	goto a
b:
	goto i
c:
	Fn4104(m, b)
	a = m.M
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	e = base.B2i32(1073741823 < X) | g
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if G == 0 {
		goto p
	}
	n = Fn3113(m, l1, 0)
	a = m.M
	if n == 0 {
		e = 1
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+32)))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	g = L
	goto k
p:
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	J = Fn4102(m, I, 17050787, d+16)
	a = m.M
	goto m
d:
	goto o
e:
	Fn4104(m, c)
	a = m.M
	goto d
}
func Fn2247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, b, c, C, f, U, D, V, W, s, E, t, X, F, G, d int32
	var e, u, H, I, J, K, h, L, g, v, w, Y, Z, aa, ab, N int32
	var x, ac, ad, ae, af, O, i int32
	var ag, ah, ai, aj, ak, y, al, j, k, P, am, z, an, l, n, Q int64
	var ao, A, ap, o, p, R, aq, B, ar, q, r, S int64
	_, _, _, _, _, _, _, _ = Y, Z, aa, ab, ac, ad, ae, af
	T = m.G0
	b = T - 112
	m.G0 = b
	if l4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
g:
	if uint32(l0) < 2147483647 {
		goto h
	}
	c = l0
i:
	if -1 < c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2214(m, 61, 17058983, b)
	a = m.M
	i = 48
b:
	m.G0 = b + 112
	return i
j:
	C = 48
	f = Fn2249(m, c, 4194304, l1, l2, b+92)
	a = m.M
	if f == 0 {
		i = C
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	V = Fn2261(m, f, c, D, -1, l3, b+72, l4)
	a = m.M
	if V != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	ai = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	s = b + 48
	E = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if 2 < uint32(E+-3) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		e = t
		goto d
	}
	if 524287 < uint32(c) {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if X != 0 {
		goto m
	}
	F = 4096
n:
	d = F
c:
	if uint32(c) < uint32(d^-1) {
		goto o
	}
	e = c
d:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u != f {
		goto p
	}
	if l1 != 0 {
		goto q
	}
	H = 0
r:
	h = f
	L = H
	g = e
s:
	if E != 4 {
		goto t
	}
	if h == 0 {
		goto a
	}
	if uint32(g) < 1073741824 {
		goto a
	}
	v = h
	w = g
u:
	if v == 0 {
		goto e
	}
	Y = 0
	ak = *(*int64)(unsafe.Add(a, _consts[46]))
	y = ak + -1073741824
	*(*int64)(unsafe.Add(a, _consts[46])) = y
	al = *(*int64)(unsafe.Add(a, _consts[47]))
	j = al
v:
	if y <= j {
		goto w
	}
	Z = 0
	k = *(*int64)(unsafe.Add(a, _consts[47]))
	if k == j {
		goto x
	}
	P = k
y:
	*(*int64)(unsafe.Add(a, _consts[47])) = P
	if k != j {
		j = k
		goto v
	}
w:
	aa = 0
	am = *(*int64)(unsafe.Add(a, _consts[48]))
	z = am + -1073741824
	*(*int64)(unsafe.Add(a, _consts[48])) = z
	an = *(*int64)(unsafe.Add(a, _consts[49]))
	l = an
z:
	if z <= l {
		goto e
	}
	ab = 0
	n = *(*int64)(unsafe.Add(a, _consts[49]))
	if n == l {
		goto A
	}
	Q = n
B:
	*(*int64)(unsafe.Add(a, _consts[49])) = Q
	if n != l {
		l = n
		goto z
	}
e:
	N = 1073741824
	if w < N {
		v = v + N
		w = w + -1073741824
		goto u
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(c+1023) >> 10)
	Fn2251(m, 17054555, b+32)
	a = m.M
	i = C
	goto b
h:
	c = (l0 + 4194303) & -4194304
	goto i
k:
	if D != 0 {
		goto C
	}
	O = 17064835
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c+1023) >> 10)
	Fn2251(m, 17055385, b+16)
	a = m.M
	i = 0
	goto b
l:
	if 2097152 <= uint32(c) {
		goto E
	}
	d = 65536
	goto c
m:
	F = 65536
	goto n
E:
	if !(8388608 <= uint32(c)) {
		d = 262144
		goto c
	}
	if uint32(c) < 33554432 {
		goto F
	}
	G = 4194304
G:
	d = G
	goto c
F:
	G = 1048576
	goto G
o:
	e = (c + d + -1) & (0 - d)
	goto d
p:
	I = f - u
	if l1 != 0 {
		goto H
	}
	J = 0
I:
	if t != 0 {
		goto J
	}
	K = I
K:
	h = u
	L = J
	g = K + e
	goto s
q:
	H = e
	goto r
H:
	J = e - I
	goto I
J:
	K = 0
	goto K
t:
	if h == 0 {
		goto a
	}
	if l1 != 0 {
		goto L
	}
	x = 0
M:
	if x == 0 {
		goto f
	}
	ac = 0
	ao = *(*int64)(unsafe.Add(a, _consts[46]))
	A = ao - base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, _consts[46])) = A
	ap = *(*int64)(unsafe.Add(a, _consts[47]))
	o = ap
N:
	if A <= o {
		goto f
	}
	ad = 0
	p = *(*int64)(unsafe.Add(a, _consts[47]))
	if p == o {
		goto O
	}
	R = p
P:
	*(*int64)(unsafe.Add(a, _consts[47])) = R
	if p != o {
		o = p
		goto N
	}
f:
	if g == 0 {
		goto a
	}
	ae = 0
	aq = *(*int64)(unsafe.Add(a, _consts[48]))
	B = aq - base.I64_extend_i32_u(g)
	*(*int64)(unsafe.Add(a, _consts[48])) = B
	ar = *(*int64)(unsafe.Add(a, _consts[49]))
	q = ar
Q:
	if B <= q {
		goto a
	}
	af = 0
	r = *(*int64)(unsafe.Add(a, _consts[49]))
	if r == q {
		goto R
	}
	S = r
S:
	*(*int64)(unsafe.Add(a, _consts[49])) = S
	if r != q {
		q = r
		goto Q
	}
	goto a
x:
	P = y
	goto y
A:
	Q = z
	goto B
L:
	x = L
	goto M
O:
	R = A
	goto P
R:
	S = B
	goto S
C:
	O = 17027971
	goto D
}
func Fn2265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, w, x, y, c, k, g, z, h, l, n, o, i int32
	var A, p, d, B, q, r, C, f, s, t, j, D int32
	_, _, _ = z, B, C
	if l0 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	if 16383 < uint32(u) {
		goto a
	}
	b = 3
e:
	e = l0 + b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+-3))))
	if v == 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+-2))))
	if w == 0 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if x == 0 {
		goto h
	}
	if b == 2147483647 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if y == 0 {
		c = b
		goto b
	}
	b = b + 4
	goto e
a:
	return
b:
	if uint32(c+-16384) < 4294950913 {
		goto a
	}
	k = 10000
	g = 0
i:
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[51]))
	if h != 0 {
		goto j
	}
	l = 1
k:
	*(*int32)(unsafe.Add(a, _consts[51])) = l
	if h == 0 {
		goto l
	}
	n = g + -1
	if uint32(g) < 2 {
		goto m
	}
	o = Fn12372(m)
	a = m.M
	if o != 0 {
		goto n
	}
c:
	if uint32(n) < 100 {
		goto o
	}
	q = 100
p:
	r = k + -1
	if r != 0 {
		k = r
		g = q
		goto i
	}
	Fn2214(m, 21, 17059238, 0)
	a = m.M
l:
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	s = f + c
	*(*int32)(unsafe.Add(a, _consts[50])) = s
	if 16383 < uint32(f) {
		goto d
	}
	t = 16383
	if uint32(t) < uint32(s) {
		goto q
	}
	j = c
r:
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, f+20520480, l0, j)
d:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = D
	goto a
h:
	c = b + -1
	goto b
g:
	c = b + -2
	goto b
f:
	c = b + -3
	goto b
j:
	l = h
	goto k
m:
	i = 0
	A = m.G0
	p = 16
	d = A - p
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i)
	B = Fn12324(m, 20131428, i, d, i)
	a = m.M
	m.G0 = d + p
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[52])) = o
	goto c
o:
	q = n
	goto p
q:
	j = f ^ t
	goto r
}
func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, j, k, t, u, l, c, f, d, n, g, o, p, v, w int32
	var x, q, h, y, i, z, A, B, C, D, E, F, G, r, H, e int32
	_, _, _ = u, x, G
	s = m.G0
	b = s - 48
	m.G0 = b
	if l0 != 0 {
		goto e
	}
	e = 0
a:
	m.G0 = b + 48
	return e
e:
	j = 0
	if j < l1 {
		d = l1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if k != 0 {
		f = k
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if t != 0 {
		goto g
	}
	Fn2215(m, 20206816)
	a = m.M
g:
	u = 0
	l = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(l+-1) < 2147483646 {
		goto h
	}
	c = 1
i:
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn2251(m, 17055122, b+32)
	a = m.M
	f = c
f:
	if 1 <= f {
		d = f
		goto b
	}
	e = 0
	goto a
b:
	n = base.I32_div_u_s(l0, d)
	g = j
j:
	o = n + base.B2i32(uint32(g) < uint32(l0-n*d))
	if o != 0 {
		goto k
	}
	p = g + 1
	if d != p {
		g = p
		goto j
	}
	e = 0
	goto a
h:
	c = l
	goto i
k:
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	if v != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	if w != 0 {
		goto m
	}
	Fn2215(m, 20206816)
	a = m.M
m:
	x = 0
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(q+-1) < 2147483646 {
		goto n
	}
	h = 1
o:
	*(*int32)(unsafe.Add(a, _consts[53])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn2251(m, 17055122, b+16)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = m.G0
	i = y - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	if z != 0 {
		goto p
	}
	Fn2215(m, 20206536)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	if B != 0 {
		goto q
	}
	Fn2215(m, 20206496)
	a = m.M
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	if D == C {
		goto d
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F < E {
		goto c
	}
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = r + 1
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	if H < r {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	Fn2216(m, 17054087, 17055222, b)
	a = m.M
d:
	m.G0 = i + 16
	e = 48
	goto a
n:
	h = q
	goto o
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, u, v, al, g, k, e, f, b, w, x, am, H, I, an, ao int32
	var J, l, ap, n, y, K, aq, ar, as, o, L, at, c, h, N, O int32
	var P, Q, t, au, p, q, R, S, T, U, V, z, A, r, W, B int32
	var X, C, Y, D, Z, d, aa, ab, av, E, ac, aw, ad, ax, ay, az int32
	var aA, ae, aB, F, aC, s, af, aD, ag, ah, aE, i, j, ai, aF, aj int32
	var ak int32
	_ = aC
	G = l0 + 168
	u = *(*int32)(unsafe.Add(a, uint32(G)))
	v = l0 + 172
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(u) <= uint32(al) {
		goto d
	}
	aj = 74
	ak = 0
e:
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	return
d:
	g = u*12 + l0 + 712
	k = u
	e = 74
	f = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		i = e
		j = f
		goto a
	}
	w = b + 15
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(x) < 2 {
		i = e
		j = f
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if am != 0 {
		goto g
	}
	H = x + -2
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(H)
	if l1 != 0 {
		goto h
	}
	if 1 < uint32(H&255) {
		goto i
	}
h:
	I = b + 14
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ao = an & 253
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ao)
	J = b + 44
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(b+48)))
	y = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y+48))) = n
j:
	if n == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n+52))) = y
k:
	K = g + 4
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if b != aq {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
l:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != as {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 512 < uint32(o) {
		goto b
	}
	L = o + 3
	at = *(*int32)(unsafe.Add(a, uint32(l+L&-4+196)))
	if n != 0 {
		goto m
	}
	c = 17115008
n:
	if at == c {
		goto b
	}
	h = int32(uint32(L) >> 2)
	if uint32(o) < 5 {
		r = 0
		goto o
	}
	if 16 < uint32(o) {
		goto p
	}
	Q = (h + 1) & 14
q:
	t = g + -12
r:
	au = *(*int32)(unsafe.Add(a, uint32(t+8)))
	p = au + 3
	q = int32(uint32(p) >> 2)
	if 19 < uint32(p) {
		goto s
	}
	R = 1
	if 7 < uint32(p) {
		goto t
	}
	S = R
u:
	z = S
c:
	if uint32(t) <= uint32(l+712) {
		goto v
	}
	if Q == z {
		t = t + -12
		goto r
	}
v:
	if uint32(q) < uint32(h) {
		goto w
	}
	A = h
x:
	if uint32(h) < uint32(A) {
		goto b
	}
	r = A
o:
	W = h - r
	B = (W + 1) & 7
	if B == 0 {
		D = r
		goto y
	}
	X = B
	C = r<<2 + l + 196
z:
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	Y = X + -1
	if Y != 0 {
		X = Y
		C = C + 4
		goto z
	}
	D = r + B
y:
	if uint32(W) < 7 {
		goto b
	}
	Z = h - D + 1
	d = l + D<<2
A:
	*(*int32)(unsafe.Add(a, uint32(d+224))) = c
	*(*int32)(unsafe.Add(a, uint32(d+220))) = c
	*(*int32)(unsafe.Add(a, uint32(d+216))) = c
	*(*int32)(unsafe.Add(a, uint32(d+212))) = c
	*(*int32)(unsafe.Add(a, uint32(d+208))) = c
	*(*int32)(unsafe.Add(a, uint32(d+204))) = c
	*(*int32)(unsafe.Add(a, uint32(d+200))) = c
	*(*int32)(unsafe.Add(a, uint32(d+196))) = c
	aa = Z + -8
	if aa != 0 {
		Z = aa
		d = d + 32
		goto A
	}
b:
	ab = l + 164
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + -1
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
	E = b + 14
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac&1 == 0 {
		ae = ac
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ad = aw + 176
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	ay = *(*int32)(unsafe.Add(a, uint32(b+32)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax - ay*az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ae = aA
B:
	aB = ae & 254
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	F = ap + 20
	aC = Fn2273(m, b, F)
	a = m.M
	s = (b + -1) & -4194304
	af = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if af != 0 {
		goto C
	}
	Fn2274(m, s, F)
	a = m.M
	i = e
	j = f
a:
	ai = k + 1
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ai) <= uint32(aF) {
		g = g + 12
		k = ai
		e = i
		f = j
		goto f
	}
	aj = i
	ak = j
	goto e
g:
	aE = x & 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aE)
	i = e
	j = f
	goto a
i:
	if uint32(f) < uint32(k) {
		goto D
	}
	ag = f
E:
	if uint32(k) < uint32(e) {
		goto F
	}
	ah = e
G:
	i = ah
	j = ag
	goto a
m:
	c = n
	goto n
p:
	if uint32(o) < 65 {
		goto H
	}
	N = h
I:
	O = N + -1
	P = base.I32_clz(O)
	Q = int32(uint32(O)>>(uint(29-P)%32))&3 - P<<2 + 121
	goto q
H:
	N = (h + 3) & 60
	goto I
s:
	if uint32(p) <= 32771 {
		goto J
	}
	z = 73
	goto c
t:
	S = (q + R) & 14
	goto u
J:
	if uint32(p) < 68 {
		goto K
	}
	T = q
L:
	U = T + -1
	V = base.I32_clz(U)
	z = int32(uint32(U)>>(uint(29-V)%32))&3 - V<<2 + 121
	goto c
K:
	T = (q + 3) & 60
	goto L
w:
	A = q + 1
	goto x
C:
	aD = *(*int32)(unsafe.Add(a, uint32(s+80)))
	if af == aD {
		Fn2275(m, s, F)
		a = m.M
		i = e
		j = f
		goto a
	}
	Fn2276(m, s, 0)
	a = m.M
	i = e
	j = f
	goto a
D:
	ag = k
	goto E
F:
	ah = k
	goto G
}
func Fn2306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, A, B, g, C, h, i, n, D, E, o, F, p, G, H, q int32
	var I, J, j, r, s, t, K, c, u, k, v, d, e, L, N, w int32
	var x, O, y, P, z, l, Q, R, b int32
	f = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if A != 0 {
		b = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(g+472)))
	if B != C {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 6 {
		goto c
	}
	if i == h {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if base.B2i32(h == 0)&(D^1) != 0 {
		goto b
	}
	b = f
a:
	return b
b:
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	if o < 1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g+452)))
	if uint32(o) <= uint32(F) {
		b = E
		goto a
	}
d:
	if n != 6 {
		goto e
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(g+468)))
	H = *(*int32)(unsafe.Add(a, uint32(g+452)))
	if uint32(H) < uint32(G<<1) {
		b = p
		goto a
	}
	if i < 1 {
		goto f
	}
	q = i + -1
g:
	I = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[63])))
	J = *(*int32)(unsafe.Add(a, uint32(I+100)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = J + int32(uint32(j)>>3)&536870908
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s & base.I32_rotl(int32(-2), j)
	if int32(uint32(s)>>(uint(j)%32))&1 == 0 {
		b = p
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 20204800
h:
	l = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn2307(m, l1, l0, l, l, Q+20)
	a = m.M
	b = base.B2i32(R != l)
	goto a
c:
	if h != 0 {
		b = f
		goto a
	}
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	u = c + 8
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	if k != 0 {
		goto i
	}
	v = 1
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if k == 0 {
		goto k
	}
	z = 0
l:
	if z == 0 {
		b = 0
		goto a
	}
	goto h
f:
	q = 132
	goto g
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if d|e != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if L != l1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
p:
	if d == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d+100))) = e
r:
	*(*int64)(unsafe.Add(a, uint32(l1+96))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N + w
	x = c + 4
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + w
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 20204800
	y = 1
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 0
	z = y
	goto l
i:
	v = k
	goto j
n:
	y = 0
	goto s
m:
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+96))) = d
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	goto r
}
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, J, t, g, K, u, c, L, v, N, w, x, O, y, b int32
	var P, Q, k, R, e, h, z, f, l, A, B, i, n, o, C, d int32
	var j, p, S, D, T, U, V, E, F, W, G, X, Y, Z, aa, ab int32
	var ac, q, ad, H, ae, af, I int32
	if uint32(l1) < 2 {
		goto a
	}
	if 4 < uint32(l1) {
		goto h
	}
	r = l1
i:
	s = 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(l2+432)))
	if uint32(J) < uint32(r) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+1600)))
	if t == 0 {
		goto a
	}
	g = t
k:
	K = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if uint32(K) < 2097153 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if u != 0 {
		g = u
		goto k
	}
a:
	return
h:
	r = int32(uint32(l1*3) >> 2)
	goto i
l:
	c = (g + -1) & -4194304
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+77)) = uint8(L)
	v = c | 124
	N = *(*int32)(unsafe.Add(a, uint32(c)+124))
	w = 60
	x = v + N*w
	O = *(*int32)(unsafe.Add(a, uint32(c)+116))
	y = v + O*w
	if uint32(y) <= uint32(x) {
		goto d
	}
	b = x
m:
	P = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if P == 0 {
		q = b
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if uint32(Q) < 4 {
		goto b
	}
	k = b + 40
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	e = R
n:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == e {
		goto o
	}
	z = h
p:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if h != e {
		e = h
		goto n
	}
	f = e & -4
	if f == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	A = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto q
	}
	d = A
	j = f
c:
	if uint32(d) <= uint32(l) {
		goto r
	}
	Fn2214(m, 21, 17059599, 0)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if E == 0 {
		goto f
	}
	F = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if W == 0 {
		goto s
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c+88)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if Z != aa+1 {
		goto t
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c+77))) = uint8(ab)
	Fn2299(m, b)
	a = m.M
g:
	I = s + 1
	if I != 64 {
		s = I
		goto j
	}
	goto a
d:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c+77))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if af != 0 {
		goto u
	}
	Fn2274(m, c, l2)
	a = m.M
	goto g
e:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	H = q + ad*60
	if uint32(H) < uint32(y) {
		b = H
		goto m
	}
	goto d
o:
	z = e & 3
	goto p
q:
	if l == 0 {
		d = A
		j = f
		goto c
	}
	i = B
	n = 1
v:
	o = n + 1
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C == 0 {
		d = o
		j = i
		goto c
	}
	if uint32(n) < uint32(l) {
		i = C
		n = o
		goto v
	}
	d = o
	j = i
	goto c
r:
	p = b + 24
	S = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if !(uint32(d) <= uint32(S)) {
		Fn2214(m, 21, 17054916, 0)
		a = m.M
		goto b
	}
	D = b + 20
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	U = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	V = U - d
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(V)
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	G = b + 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Y = X & 254
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(Y)
	goto f
t:
	Fn2299(m, b)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	q = b - ac
	goto e
u:
	Fn2276(m, c, 0)
	a = m.M
	goto g
}
func Fn2369(m *base.Module, l0 int32) {
	a := m.M
	var e, c, A, B, k, l, n, o, p, C, D, b, h, i, q, E int32
	var r, s, j, F, t, u, v, w, G, H, g, I, x, y, f, d int32
	var J, z int32
	_, _, _ = E, I, J
	e = l0 + 828
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == e {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if A != B {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 4
	n = c + l
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(k+l))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	p = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	D = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[D].(func(*base.Module, int32, int32))(m, C, c)
	a = m.M
	return
a:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = b + 41376
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if i != 0 {
		goto d
	}
	q = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uint8(q)
	if i != 0 {
		E = Fn4594(m, h, -1, 1)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == e {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	j = l0 + 828
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = s
	t = l0 + 832
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = b + 41380
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = j
f:
	v = b + 41380
	w = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2368(m, v, G, w)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.B2i32(H != v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	I = base.B2i32(g == 1)
	if g == 1 {
		goto g
	}
	x = g
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uint8(x)
	if g == 1 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	if y&1 == 0 {
		goto b
	}
	f = y
i:
	if f&2 == 0 {
		goto j
	}
	Fn4673(m, h, 1904, h)
	a = m.M
k:
	goto a
d:
	q = i
	goto e
g:
	x = w
	goto h
b:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))))
	J = base.B2i32(d == f&255)
	if d == f&255 {
		goto m
	}
	z = d
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uint8(z)
	if d == f&255 {
		goto k
	}
	if d&1 != 0 {
		f = d
		goto i
	}
	goto l
m:
	z = 0
	goto n
}
func Fn2421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, q, I, h, n, r, J, K, L, d, N, o, s, t, O int32
	var P, j, u, v, e, w, Q, R, x, S, y, T, z, U, V, W int32
	var X, A, p, Y, b, k, Z, aa, ab, l, f, B, C, D, E, i int32
	var F, G, g int32
	H = m.G0
	c = H - 16
	m.G0 = c
	q = l0 + 8
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	h = Fn1647(m, I)
	a = m.M
	if h != 0 {
		goto g
	}
	g = 0
a:
	m.G0 = c + 16
	return g
g:
	n = 0
	r = l0 + 12
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	d = Fn1647(m, J*K+L)
	a = m.M
	if d == n {
		f = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	o = Fn1647(m, N)
	a = m.M
	if o == 0 {
		f = n
		goto b
	}
	s = Fn2415(m, 20212576, h, d, o)
	a = m.M
	if s == 0 {
		f = o
		goto b
	}
	t = 20293796
	O = 0
	P = m.G0
	j = P - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if v == O {
		goto h
	}
	e = v
i:
	w = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < w {
		goto j
	}
	if w == 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+28)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	x = R & -2
	S = *(*int32)(unsafe.Add(a, uint32(x+120)))
	if uint32(x+S<<1+128) <= uint32(Q) {
		goto e
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if y != 0 {
		e = y
		goto i
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(u+8)))
	z = T + 3844
k:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = Fn507(m, U, t, j+12)
	a = m.M
	if V != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4110(m, W, t)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 20199788
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	A = 16986238
	p = 0
	Y = m.G0
	b = Y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = Fn4647(m, A, p)
	a = m.M
	if k < p {
		l = p
		goto c
	}
	if k != 0 {
		goto m
	}
	l = 20199788
c:
	m.G0 = b + 16
	g = l
	goto a
b:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	if d == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
d:
	i = 0
	if f == i {
		g = i
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = i
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		g = i
		goto a
	}
	Fn2143(m, f)
	a = m.M
	g = i
	goto a
e:
	z = e + 16
	goto k
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if k == 1 {
		aa = Fn4648(m, b+8, b+4)
		a = m.M
		l = aa
		goto c
	}
	ab = Fn4649(m, b+8, b+4, 0, k)
	a = m.M
	l = ab
	goto c
}
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, G, p, q, H, I, J, r, K, ax, L, s, t, N, O, u int32
	var v, P, Q, R, w, S, ay, T, x, y, az, z, A, aA, aB, aC int32
	var j, U, aD, aE, V, W, aF, X, aG, aH, l, Y, Z, aI, n, B int32
	var d, aa, ab, aJ, C, ac, ad, ae, D, e, o, b, c, aK, f, aL int32
	var af, ag, g, aM, ah, aN, ai, E, aj, ak, aO, h, al, am, an, ao int32
	var ap, aq, ar, as, at, F, aP, au, aQ, av, aw, i int32
	_ = aN
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20214736 {
		goto e
	}
	if k == 20215312 {
		goto e
	}
	G = 20214736
	p = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if p != 0 {
		goto o
	}
	q = k
p:
	if q != G {
		goto q
	}
	t = 1
h:
	if t != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = 20215312
	u = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if u != 0 {
		goto r
	}
	v = N
s:
	if v != O {
		goto t
	}
	y = 1
i:
	if y == 0 {
		goto u
	}
e:
	az = m.G0
	z = az - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 20214736 {
		goto c
	}
	if A == 20215312 {
		goto c
	}
	aA = Fn2626(m, A, 20214736)
	a = m.M
	if aA != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = Fn2626(m, aB, 20215312)
	a = m.M
	if aC != 0 {
		goto c
	}
	j = Fn2483(m, l1, l0)
	a = m.M
	if j != 0 {
		goto v
	}
	e = 0
b:
	m.G0 = z + 16
	return e
u:
	o = 0
	b = Fn570(m, l1)
	a = m.M
	if b == o {
		i = o
		goto a
	}
w:
	c = Fn571(m, b)
	a = m.M
	if c == 0 {
		goto x
	}
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aL != 20226624 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if af != -1 {
		ak = af
		goto j
	}
y:
	ag = Fn2164(m, c)
	a = m.M
	if ag != -1 {
		ak = ag
		goto j
	}
	g = Fn4124(m)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if aM == ah {
		goto z
	}
	Fn4104(m, g)
	a = m.M
	h = -1
d:
	m.G0 = f + 16
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
k:
	if -1 < h {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		i = o
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		i = o
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
f:
	t = s
	goto h
o:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if J < 1 {
		s = I
		goto f
	}
	r = p + 16
	K = J
B:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if ax == G {
		goto C
	}
	L = K + -1
	if L == 0 {
		s = I
		goto f
	}
	r = r + 4
	K = L
	goto B
D:
	s = 0
	goto f
q:
	H = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if H != 0 {
		q = H
		goto p
	}
	goto D
C:
	t = 1
	goto h
g:
	y = x
	goto i
r:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if R < 1 {
		x = Q
		goto g
	}
	w = u + 16
	S = R
E:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if ay == O {
		goto F
	}
	T = S + -1
	if T == 0 {
		x = Q
		goto g
	}
	w = w + 4
	S = T
	goto E
G:
	x = 0
	goto g
t:
	P = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if P != 0 {
		v = P
		goto s
	}
	goto G
F:
	y = 1
	goto i
c:
	X = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if aG <= aH {
		goto H
	}
	e = 20151784
	goto b
v:
	U = 12
	aD = *(*int32)(unsafe.Add(a, uint32(j+U)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto l
	}
	Fn2143(m, j)
	a = m.M
l:
	aF = Fn599(m, base.B2i32(aD == aE))
	a = m.M
	e = aF
	goto b
H:
	l = 0
	Y = 0
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l <= Z {
		goto J
	}
	e = 20151768
	goto b
K:
	e = D
	goto b
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	n = aI + l<<3
	B = l
L:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto M
	}
	if d != 20215524 {
		goto N
	}
M:
	aa = B + 1
	if aa <= Z {
		n = n + 8
		B = aa
		goto L
	}
	e = 20151768
	goto b
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	C = Fn2441(m, l0, d, aJ, z+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto m
	}
	Fn2143(m, d)
	a = m.M
m:
	if C != 0 {
		goto P
	}
	ae = 20151784
Q:
	if -1 < C {
		goto R
	}
	D = 0
S:
	if 0 < C {
		l = B + 1
		Y = D
		goto I
	}
	goto K
P:
	ae = Y
	goto Q
R:
	D = ae
	goto S
a:
	return i
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto n
	}
	Fn2143(m, b)
	a = m.M
n:
	F = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if au == F {
		av = F
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = aQ
T:
	if av != 0 {
		goto U
	}
	aw = 20151768
V:
	i = aw
	goto a
W:
	ap = 20151784
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		i = ap
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		i = ap
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 20151784
j:
	aO = Fn2441(m, l0, c, ak, f+12)
	a = m.M
	h = aO
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	aN = Fn4102(m, ah, 17038208, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		h = -1
		goto d
	}
	E = -1
	aj = ai + E
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		h = E
		goto d
	}
	Fn2143(m, g)
	a = m.M
	h = E
	goto d
A:
	if h != 0 {
		goto w
	}
	goto W
U:
	aw = F
	goto V
}
func Fn2467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, j, k, C, D, l, d, E, n, F, G, o, e, p int32
	var q, H, r, f, s, t, u, v, g, w, h, x, I, i, y, z int32
	var b int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20226624 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j != -1 {
		t = j
		goto c
	}
d:
	k = Fn2164(m, l1)
	a = m.M
	if k != -1 {
		t = k
		goto c
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	l = D + 88
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	if E == n {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	o = G + 88
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if e == F {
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
	Fn2143(m, e)
	a = m.M
b:
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	u = 0
	v = Fn2441(m, l0, l1, t, c+12)
	a = m.M
	if u <= v {
		goto f
	}
	b = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	H = Fn4102(m, n, 17038208, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		b = -1
		goto a
	}
	f = -1
	s = r + f
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		b = f
		goto a
	}
	Fn2143(m, d)
	a = m.M
	b = f
	goto a
f:
	if v == 0 {
		b = u
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = -1
	*(*int32)(unsafe.Add(a, uint32(g+4))) = w
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 20215524
	x = l0 + 12
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = I + w
	i = 1
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = i
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = i
		goto a
	}
	Fn2143(m, h)
	a = m.M
	b = i
	goto a
}
func Fn2538(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, d, aO, aP, aQ, I, w, J, K, aR, L, aS, aT, n, x, aU int32
	var g, y, aV, aW, aX, N, O, o, i, aY, P, Q, aZ, R, a0, S int32
	var T, a1, U, V, W, a2, a3, b, z, a4, X, a5, Y, a6, a7, a8 int32
	var a9, Z, ba, bb, bc, p, bd, aa, ab, ac, ad, be, A, B, ae, bf int32
	var q, af, ag, bg, ah, e, bh, bi, bj, ai, C, aj, ak, bk, al, bl int32
	var bm, r, D, bn, h, E, bo, bp, bq, am, an, s, j, br, ao, ap int32
	var bs, aq, bt, ar, as, bu, at, au, av, bv, bw, c, aw, bx, ax, by int32
	var ay, bz, bA, bB, bC, az, bD, bE, bF, t, bG, aA, aB, aC, aD, bH int32
	var F, G, aE, bI, u, aF, aG, bJ, aH, v, H, bK, bL, aI, aJ, l int32
	var aK, aL, k, aM, f int32
	_, _, _, _, _, _ = a1, a2, a9, bu, bv, bC
	aN = m.G0
	d = aN - 32
	m.G0 = d
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aO&2 == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	I = aQ + -1
	w = aP + I*28
	J = w + 91548
	if 10 < uint32(I) {
		goto p
	}
	K = w + 97240
q:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	if aR == l0 {
		goto r
	}
	L = K
s:
	aS = *(*int32)(unsafe.Add(a, uint32(L+16)))
	n = aS
t:
	x = 20295972
	aU = m.G0
	g = aU - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if y == 20194384 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aV&536870912 != 0 {
		goto d
	}
	aW = Fn2626(m, y, 20194384)
	a = m.M
	if aW != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	b = 0
b:
	m.G0 = g + 16
	if b != 0 {
		goto u
	}
	z = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if X == z {
		Y = z
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a5
v:
	if Y != 0 {
		f = z
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 20295972
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	a9 = Fn4102(m, a8, 16860175, d)
	a = m.M
	f = a7
a:
	m.G0 = d + 32
	return f
u:
	Z = 0
	if b != 0 {
		goto w
	}
	Fn4146(m, 16961948, 714)
	a = m.M
h:
	ah = -1
x:
	e = ah
i:
	if e < 0 {
		f = Z
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bh&2 == 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ai = bj + -1
	C = bi + ai*28
	aj = C + 91548
	if 10 < uint32(ai) {
		goto z
	}
	ak = C + 97240
A:
	bk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	if bk == l0 {
		goto B
	}
	al = ak
C:
	bl = *(*int32)(unsafe.Add(a, uint32(al+16)))
	r = bl
D:
	D = 20296004
	bn = m.G0
	h = bn - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if E == 20194384 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if bo&536870912 != 0 {
		goto e
	}
	bp = Fn2626(m, E, 20194384)
	a = m.M
	if bp != 0 {
		goto e
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	c = 0
c:
	m.G0 = h + 16
	if c != 0 {
		goto E
	}
	aw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if ax == aw {
		ay = aw
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = by
F:
	if ay != 0 {
		f = Z
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20296004
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[18]))
	bC = Fn4102(m, bB, 16860175, d+16)
	a = m.M
	f = bA
	goto a
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	n = aT
	goto t
p:
	K = J
	goto q
r:
	L = J
	goto s
d:
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	if aX != 20226624 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, _consts[72]))
	if N != -1 {
		W = N
		goto j
	}
G:
	O = Fn2164(m, x)
	a = m.M
	if O != -1 {
		W = O
		goto j
	}
	o = 0
	i = Fn4124(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if aY == P {
		goto H
	}
	Fn4104(m, i)
	a = m.M
	b = o
	goto b
j:
	a2 = Fn1780(m, n, x, W, g+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = a3
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if Q != 20194384 {
		goto I
	}
	S = 17038132
	T = P
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	a1 = Fn4102(m, T, S, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		b = o
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		b = o
		goto b
	}
	Fn2143(m, i)
	a = m.M
	b = o
	goto b
I:
	aZ = Fn2626(m, Q, 20194384)
	a = m.M
	if aZ != 0 {
		goto K
	}
	R = 17038173
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	S = R
	T = a0
	goto J
K:
	R = 17038132
	goto L
w:
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&1 == 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4115(m, bc, 16952475)
		a = m.M
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(p)) {
		bd = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = bd * (1 - p&3)
		goto i
	}
	aa = 3
	ab = int32(uint32(p) >> (uint(aa) % 32))
	ac = p & aa
	ad = ab<<2 + b
	be = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	A = be
	B = ad + 4
	ae = ab + -1
M:
	if 3 < uint32(A) {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	q = bf | A<<30
	af = ae + -1
	if 0 < af {
		A = q
		B = B + -4
		ae = af
		goto M
	}
	if q < 0 {
		goto N
	}
	e = q * (1 - ac)
	goto i
f:
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, bg, 16803312)
	a = m.M
	goto h
N:
	if uint32(ac) < 2 {
		goto f
	}
	ag = -2147483648
	if q == ag {
		ah = ag
		goto x
	}
	goto f
E:
	az = 0
	if c != 0 {
		goto O
	}
	Fn4146(m, 16961948, 714)
	a = m.M
k:
	aH = -1
P:
	v = aH
l:
	if v < 0 {
		f = az
		goto a
	}
	if -1 < e {
		goto Q
	}
	Fn4146(m, 16962569, 2056)
	a = m.M
	k = 0
R:
	if k == 0 {
		f = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = v
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	if e == 0 {
		goto m
	}
	aM = e << 2
	if aM == 0 {
		goto m
	}
	base.MemoryFill(m, k+16, int32(0), aM)
m:
	f = k
	goto a
y:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	r = bm
	goto D
z:
	ak = aj
	goto A
B:
	al = aj
	goto C
e:
	bq = *(*int32)(unsafe.Add(a, _consts[73]))
	if bq != 20226624 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, _consts[74]))
	if am != -1 {
		av = am
		goto n
	}
S:
	an = Fn2164(m, D)
	a = m.M
	if an != -1 {
		av = an
		goto n
	}
	s = 0
	j = Fn4124(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[18]))
	if br == ao {
		goto T
	}
	Fn4104(m, j)
	a = m.M
	c = s
	goto c
n:
	bv = Fn1780(m, r, D, av, h+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = bw
	goto c
T:
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ap != 20194384 {
		goto U
	}
	ar = 17038132
	as = ao
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	bu = Fn4102(m, as, ar, h)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		c = s
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		c = s
		goto c
	}
	Fn2143(m, j)
	a = m.M
	c = s
	goto c
U:
	bs = Fn2626(m, ap, 20194384)
	a = m.M
	if bs != 0 {
		goto W
	}
	aq = 17038173
X:
	bt = *(*int32)(unsafe.Add(a, _consts[18]))
	ar = aq
	as = bt
	goto V
W:
	aq = 17038132
	goto X
O:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4115(m, bF, 16952475)
		a = m.M
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(t)) {
		bG = *(*int32)(unsafe.Add(a, uint32(c+12)))
		v = bG * (1 - t&3)
		goto l
	}
	aA = 3
	aB = int32(uint32(t) >> (uint(aA) % 32))
	aC = t & aA
	aD = aB<<2 + c
	bH = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	F = bH
	G = aD + 4
	aE = aB + -1
Y:
	if 3 < uint32(F) {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	u = bI | F<<30
	aF = aE + -1
	if 0 < aF {
		F = u
		G = G + -4
		aE = aF
		goto Y
	}
	if u < 0 {
		goto Z
	}
	v = u * (1 - aC)
	goto l
g:
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, bJ, 16803312)
	a = m.M
	goto k
Z:
	if uint32(aC) < 2 {
		goto g
	}
	aG = -2147483648
	if u == aG {
		aH = aG
		goto P
	}
	goto g
Q:
	H = 0
	bK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aI = 3
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	l = Fn4220(m, (bK+bL*e+aI)&-4, (int32(uint32(aJ)>>14)&1+base.B2i32(aJ&24 != H))<<(uint(aI)%32))
	a = m.M
	if l == H {
		aL = H
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + 1
ab:
	Fn2196(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = e
	aL = l
aa:
	k = aL
	goto R
}
func Fn2573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, e, A, B, C, k, g, D, E, l, n, c, o, h, p int32
	var q, i, r, s, b, F, G, H, I, t, u, v, w, j, x, J int32
	var y, K, f int32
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
	Fn2196(m, e)
	a = m.M
	b = e
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+85))))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+85))))
	if I&64 == 0 {
		f = b
		goto a
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	x = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | J&3
	y = t + 3824
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	return b
a:
	return f
c:
	C = 20217248
	k = 2
	g = 0
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	c = Fn4220(m, (D+E*k+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != g))<<(uint(l)%32))
	a = m.M
	if c == g {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = o + 1
g:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	h = c
f:
	if h != 0 {
		b = h
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, l0)
	a = m.M
b:
	i = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		f = i
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		f = i
		goto a
	}
	Fn2143(m, l1)
	a = m.M
	f = i
	goto a
}
func Fn2623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, o, p, q, r, H, I, s, t, J, K, u, g, h, L int32
	var N, b, O, i, c, v, P, w, x, Q, R, y, S, j, T, U int32
	var z, d, V, W, A, B, k, C, D, X, E, Y, e, Z, l, F int32
	var aa, G int32
	n = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	o = 1
	p = int32(uint32(f)>>14)&o + base.B2i32(f&24 != n)
	q = 3
	r = p << (uint(q) % 32)
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = (H + I*(l1+o) + q) & -4
	if f&4 == n {
		g = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	J = *(*int32)(unsafe.Add(a, uint32(t+16)))
	K = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = J + K
	g = s + u<<2 + (u+3)&-4 + 4
c:
	h = Fn2371(m, g+r)
	a = m.M
	if h == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		N = Fn1131(m, L)
		a = m.M
		return N
	}
	if p == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
d:
	b = h + r
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if O&64 == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+-8))) = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(i+8)))
	v = c + 3752
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	x = *(*int32)(unsafe.Add(a, uint32(c+3748)))
	if w <= x {
		goto a
	}
	if x == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+3732)))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+3808)))
	if R != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if y == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if S != 0 {
		goto a
	}
e:
	j = i + 12
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if T&16 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = U | 16
a:
	z = g + -8
	if z == 0 {
		goto f
	}
	base.MemoryFill(m, b+8, int32(0), z)
f:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V != 0 {
		goto g
	}
	if 1073741823 < d {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
h:
	Fn2196(m, b)
	a = m.M
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if W&4 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	B = A + 12
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k < 2 {
		D = k
		goto k
	}
	C = k + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	D = C
k:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = 16
	Y = *(*int32)(unsafe.Add(a, uint32(X+E)))
	e = b + Y
	Z = *(*int32)(unsafe.Add(a, uint32(A+E)))
	l = Z + D
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(F)
	aa = 256
	*(*uint16)(unsafe.Add(a, uint32(e+F))) = uint16(aa)
	if l == 0 {
		goto b
	}
	G = l << 2
	if G == 0 {
		goto b
	}
	base.MemoryFill(m, e+4, int32(0), G)
b:
	*(*int32)(unsafe.Add(a, uint32(b+-12))) = 0
j:
	return b
g:
	if 1073741823 < d {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
l:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	goto i
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, d, z, i, j, k, l, n, o, p, q, r, s, t, u, e int32
	var A, g, B, h, C, v, D, c, b, E, F, G, H, I, J, K int32
	var L, f, N, w, O, P, Q, x int32
	_, _, _, _, _, _, _, _, _, _, _, _ = C, E, F, G, H, I, J, K, L, N, P, Q
	y = m.G0
	d = y - 224
	m.G0 = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if i == 0 {
		goto d
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		e = j
		goto b
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	if k == 0 {
		goto e
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		e = l
		goto b
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if n == 0 {
		goto f
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		e = o
		goto b
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if p == 0 {
		goto g
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		e = q
		goto b
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if r == 0 {
		goto h
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		e = s
		goto b
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if t == 0 {
		goto i
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		e = u
		goto b
	}
i:
	e = 0
b:
	m.G0 = d + 224
	return e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	g = 16
	B = m.G0
	h = B - g
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	C = Fn12662(m, d+g, 17046693, d)
	a = m.M
	m.G0 = h + g
	v = d + 16
	D = m.G0
	c = D - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 7264
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16962005
	b = *(*int32)(unsafe.Add(a, _consts[79]))
	E = Fn12633(m, b, 17054130, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16916401
	F = Fn12633(m, b, 17053966, c+48)
	a = m.M
	G = Fn12619(m, b)
	a = m.M
	H = Fn12645(m, 16953913, 16, 1, b)
	a = m.M
	I = Fn12619(m, b)
	a = m.M
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	J = Fn12633(m, b, 16860552, c+16)
	a = m.M
j:
	K = Fn12636(m, 10, b)
	a = m.M
	L = Fn12619(m, b)
	a = m.M
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(f) < 256 {
		goto a
	}
	if f == -842150451 {
		goto a
	}
	if f == -572662307 {
		goto a
	}
	if f == -33686019 {
		goto a
	}
	if uint32(f) < 4294967040 {
		goto k
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	N = Fn12633(m, b, 17057563, c)
	a = m.M
l:
	Q = Fn12619(m, b)
	a = m.M
	x = 16954709
	Fn4733(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(f+84)))
	O = Fn12624(m, b)
	a = m.M
	Fn5173(m, O, l0+(w<<17>>31-base.B2i32(w&24 != 0))<<3)
	a = m.M
	Fn2142(m, l0)
	a = m.M
	P = Fn12636(m, 10, b)
	a = m.M
	goto l
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, D, b, l, n, o, E, p, F, f, q, h, r, G, d, s int32
	var t, i, H, c, g, I, u, v, J, K, L, N, w, j, x, O int32
	var y, z, A, B, C, e int32
	_, _ = G, N
	k = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = Fn2634(m, l0, 20280196, b+12, n)
	a = m.M
	if o < k {
		c = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = E & -2
	if o == 0 {
		goto g
	}
	F = m.G0
	f = F - 32
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = q + 1
	if h < 6 {
		d = f
		goto c
	}
	r = Fn2361(m, h<<2)
	a = m.M
	if r != 0 {
		d = r
		goto c
	}
	G = Fn4136(m)
	a = m.M
	i = 0
d:
	m.G0 = f + 32
	c = i
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g&1 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	u = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	v = -1
	if c == 0 {
		e = v
		goto a
	}
	if c == 20199788 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = Fn4102(m, L, 17045394, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		e = v
		goto a
	}
	j = -1
	x = w + j
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		B = j
		C = c
		goto f
	}
	e = j
a:
	m.G0 = b + 16
	return e
g:
	H = Fn859(m, l, p, l1, l2)
	a = m.M
	c = H
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	s = q << 2
	if s == 0 {
		goto i
	}
	base.MemoryCopy(m, d+4, l1+16, s)
i:
	t = Fn850(m, l, p, d, h, l2)
	a = m.M
	if d == f {
		i = t
		goto d
	}
	Fn2364(m, d)
	a = m.M
	i = t
	goto d
f:
	Fn2143(m, C)
	a = m.M
	e = B
	goto a
h:
	O = 0
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < y {
		e = O
		goto a
	}
	z = 0
	A = y + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = A
	if A != 0 {
		e = z
		goto a
	}
	B = z
	C = 20199788
	goto f
}
func Fn2817(m *base.Module, l0 int32) {
	a := m.M
	var I, J, d, r, s, K, t, u, L, b, N, O, f, v, P, Q int32
	var w, n, R, i, g, S, c, j, T, o, x, U, V, W, y, z int32
	var p, A, X, Y, e, h, Z, B, q, C, D, k, aa, E, F, l int32
	var G, H int32
	_, _, _, _ = U, V, X, Y
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + 88
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	t = 0
	u = Fn2634(m, l0, 20278932, d+12, t)
	a = m.M
	if u < t {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = L & -2
	if u == 0 {
		goto g
	}
	N = Fn861(m, b, l0)
	a = m.M
	h = N
d:
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Z = m.G0
	B = 16
	q = Z - B
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	Fn4119(m, 16982967, d, 0)
	a = m.M
	m.G0 = q + B
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k&1 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto e
	}
	Fn2143(m, k)
	a = m.M
e:
	F = r + 88
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = K
	if l == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto c
	}
	Fn2143(m, l)
	a = m.M
c:
	m.G0 = d + 16
	return
g:
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v+85))))
	if P&8 == O {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+28)))
	w = *(*int32)(unsafe.Add(a, uint32(b+Q)))
	if w != 0 {
		goto j
	}
i:
	n = 0
	R = Fn849(m, f, b, n, n, n)
	a = m.M
	h = R
	goto d
j:
	i = 0
	g = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, i, i, i)
	a = m.M
	S = m.G0
	c = S - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto k
	}
	if j == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if T != 0 {
		e = 0
		goto a
	}
l:
	o = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	U = Fn4107(m, f, x, 16879879, c+16)
	a = m.M
	e = o
a:
	m.G0 = c + 64
	h = e
	goto d
k:
	if j == 0 {
		e = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if W == 0 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	p = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	X = Fn4132(m, f, A, 16797469, c+48)
	a = m.M
	e = p
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	V = Fn4107(m, f, x, 16879833, c)
	a = m.M
	e = o
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	Y = Fn4132(m, f, A, 16797426, c+32)
	a = m.M
	e = p
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	Fn2143(m, h)
	a = m.M
	goto b
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, G, n, d, H, I, J, K, o, p, q, L, i, N int32
	var O, P, Q, R, S, T, e, r, s, U, V, W, X, Y, f, t int32
	var u, j, v, Z, aa, ab, w, ac, ad, ae, af, ag, x, y, ah, k int32
	var ai, aj, ak, al, am, an, ao, g, z, A, ap, aq, ar, as, at, h int32
	var B, C, l, D, au, av, c int32
	_, _, _ = F, J, ag
	E = m.G0
	b = E - 48
	m.G0 = b
	if l0 != 0 {
		goto h
	}
	F = 0
	G = m.G0
	n = 16
	d = G - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16962116
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3475
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = Fn4107(m, H, I, 16881121, d)
	a = m.M
	m.G0 = d + n
	c = 0
e:
	m.G0 = b + 48
	return c
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(K+84)))
	if o&134217728 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 0 {
		goto j
	}
	q = 0
	if l1|l2 == q {
		goto a
	}
	L = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	N = Fn4788(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if O == L {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	if P == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+3724)))
	if Q != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	R = Fn12678(m, l1, 17000752)
	a = m.M
	if R == 0 {
		goto c
	}
	S = Fn12678(m, l1, 17000632)
	a = m.M
	if S == 0 {
		goto c
	}
	T = Fn12678(m, l1, 16899167)
	a = m.M
	if T == 0 {
		goto c
	}
	e = Fn3791(m, l1)
	a = m.M
	if e != 0 {
		goto k
	}
	j = -1
f:
	if j < 0 {
		goto l
	}
	v = 20276568
m:
	c = v
	goto e
i:
	if o&268435456 == 0 {
		goto n
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, ab, 16949271)
	a = m.M
	c = aa
	goto e
j:
	Z = Fn3078(m, l0+16, p, l1, l2)
	a = m.M
	c = Z
	goto e
a:
	j = 0
	goto f
c:
	if l2 == 0 {
		goto a
	}
	U = Fn12678(m, l2, 16798100)
	a = m.M
	if U == 0 {
		goto a
	}
	V = Fn12678(m, l2, 16917317)
	a = m.M
	if V == 0 {
		goto a
	}
	W = Fn12678(m, l2, 16938035)
	a = m.M
	if W == 0 {
		goto a
	}
	X = Fn12678(m, l2, 16919915)
	a = m.M
	if X == 0 {
		goto a
	}
	Y = Fn12678(m, l2, 16809078)
	a = m.M
	if Y == 0 {
		goto a
	}
	f = Fn3804(m, l2)
	a = m.M
	if f != 0 {
		goto o
	}
	j = -1
	goto f
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
	goto c
o:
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
l:
	v = q
	goto m
n:
	w = 0
	ac = Fn515(m, l0, b+4, w)
	a = m.M
	if !(-1 < ac) {
		ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae
		af = *(*int32)(unsafe.Add(a, _consts[18]))
		ag = Fn4102(m, af, 16945255, b)
		a = m.M
		c = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto p
	}
	Fn514(m, b+4)
	a = m.M
	y = 0
	if l1|l2 == y {
		goto b
	}
	ah = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	ai = Fn4788(m, k)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if aj == ah {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k+3724)))
	if al != 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	am = Fn12678(m, l1, 17000752)
	a = m.M
	if am == 0 {
		goto d
	}
	an = Fn12678(m, l1, 17000632)
	a = m.M
	if an == 0 {
		goto d
	}
	ao = Fn12678(m, l1, 16899167)
	a = m.M
	if ao == 0 {
		goto d
	}
	g = Fn3791(m, l1)
	a = m.M
	if g != 0 {
		goto q
	}
	l = -1
g:
	if l < 0 {
		goto r
	}
	D = 20276568
s:
	c = D
	goto e
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = Fn3078(m, au, x, l1, l2)
	a = m.M
	Fn514(m, b+4)
	a = m.M
	c = av
	goto e
b:
	l = 0
	goto g
d:
	if l2 == 0 {
		goto b
	}
	ap = Fn12678(m, l2, 16798100)
	a = m.M
	if ap == 0 {
		goto b
	}
	aq = Fn12678(m, l2, 16917317)
	a = m.M
	if aq == 0 {
		goto b
	}
	ar = Fn12678(m, l2, 16938035)
	a = m.M
	if ar == 0 {
		goto b
	}
	as = Fn12678(m, l2, 16919915)
	a = m.M
	if as == 0 {
		goto b
	}
	at = Fn12678(m, l2, 16809078)
	a = m.M
	if at == 0 {
		goto b
	}
	h = Fn3804(m, l2)
	a = m.M
	if h != 0 {
		goto t
	}
	l = -1
	goto g
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, h)
	a = m.M
	goto b
r:
	D = y
	goto s
}
func Fn3104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, ah, ai, j, aj, k, ak, E, l, al, s, e, F, G, H int32
	var I, t, J, K, L, u, N, O, am, h, P, an, ao, v, f, n int32
	var ap, aq, ar, Q, R, S, as, T, U, d, w, x, y, z, V, W int32
	var X, Y, o, A, B, Z, aa, at, p, q, ab, i, C, ac, au, r int32
	var av, aw, D, ax, g, ad, ay, az, ae, af, aA, aB, aC, aD, aE, aF int32
	var aG, aH, c int32
	_ = aD
	ag = m.G0
	b = ag - 48
	m.G0 = b
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if ah != 0 {
		goto h
	}
	if l0&3 == 0 {
		e = l0
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai != 0 {
		goto i
	}
	P = l0 - l0
j:
	if l1 == P {
		goto k
	}
h:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ao, 16913726)
	a = m.M
	c = an
a:
	m.G0 = b + 48
	return c
k:
	v = b + 44
	f = b + 40
	n = b + 36
	if l3 != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	if ap < 1 {
		goto l
	}
	aq = Fn12684(m, l0)
	a = m.M
	ar = Fn3125(m, l0, aq, v, f, n, l2)
	a = m.M
	i = ar
d:
	switch i + 3 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn1131(m, aC)
	a = m.M
	c = 0
	goto a
c:
	P = h - l0
	goto j
b:
	F = e + -5
	G = e + -4
p:
	H = 4
	I = F + H
	t = G + H
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = t
		goto p
	}
	L = I
	u = t
q:
	N = 1
	O = L + N
	am = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if am != 0 {
		L = O
		u = u + N
		goto q
	}
	h = O
	goto c
i:
	j = l0 + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		h = j
		goto c
	}
	k = l0 + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ak == 0 {
		h = k
		goto c
	}
	E = 3
	l = l0 + E
	if l&E == 0 {
		e = l
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if al == 0 {
		h = l
		goto c
	}
	s = l0 + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	e = s
	goto b
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG = Fn3046(m, aE, aF)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2360(m, aH)
	a = m.M
	c = aG
	goto a
m:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aB, 16869622)
	a = m.M
	c = aA
	goto a
n:
	C = 16
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+C))) = ac + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = 16929783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	r = 0
	av = *(*int32)(unsafe.Add(a, _consts[83]))
	aw = m.G0
	D = aw - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn867(m, ax, av, 16836846, b)
	a = m.M
	m.G0 = D + C
	if g == 0 {
		c = r
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ay&64 == 0 {
		goto r
	}
	Fn4110(m, ad, g)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		c = r
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		c = r
		goto a
	}
	Fn2143(m, g)
	a = m.M
	c = r
	goto a
f:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if f == ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = (q - d) >> 2
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	i = 0
	goto d
e:
	i = p
	goto d
g:
	at = Fn5219(m, l0, v, f, n, l2)
	a = m.M
	p = at
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	if Q != -1 {
		S = Q
		goto u
	}
	R = Fn5221(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[84])) = R
	S = R
u:
	if S == 0 {
		goto g
	}
	as = Fn12684(m, l0)
	a = m.M
	switch l2 + -1 {
	case 0:
		goto v
	case 1:
		T = 0
	default:
		p = -3
		goto e
	}
w:
	U = as + 1
	if uint32(U) <= 536870911 {
		goto x
	}
	i = -1
	goto d
v:
	T = 1
	goto w
x:
	d = Fn2357(m, U<<2)
	a = m.M
	if d == 0 {
		p = -1
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 0 {
		q = d
		goto f
	}
	if T != 0 {
		goto y
	}
	x = l0 + 1
	y = d
	z = w
z:
	V = z & 255
	if base.I32_extend8_s(z) < 0 {
		goto A
	}
	W = V
B:
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	X = y + 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y != 0 {
		x = x + 1
		y = X
		z = Y
		goto z
	}
	q = X
	goto f
y:
	o = 0
	A = d
	B = w
C:
	if base.I32_extend8_s(B) < 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B & 255
	Z = A + 4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1+o))))
	if aa == 0 {
		q = Z
		goto f
	}
	o = o + 1
	A = Z
	B = aa
	goto C
A:
	W = V | 56320
	goto B
D:
	Fn2360(m, d)
	a = m.M
	if f == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
E:
	if n == 0 {
		p = -2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 16863837
	i = -2
	goto d
r:
	az = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, az, 16937092)
	a = m.M
	goto s
}
func Fn3311(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, y, g, h, i, j, b, c, k, n, z, o, A, p, B int32
	var q, C, r, D, s, E, d, t, F, u, G, e, H, I, J, K int32
	var v, w, L, x int32
	_ = K
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y <= f {
		x = -1
		goto a
	}
	g = 0
	h = f
	i = f << 2
	j = f << 1
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k = c & 32
	switch int32(uint32(c)>>2)&7 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if k == 0 {
		goto h
	}
	if c&64 != 0 {
		goto i
	}
	r = 28
j:
	s = b + r
k:
	E = *(*int32)(unsafe.Add(a, uint32(s+i)))
	d = E
b:
	t = -1
	if 1114111 < uint32(d) {
		e = t
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[85]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(F<<8|d&127<<1)+uint32(_consts[86]))))
	if uint32((u+-16)&65535) < 65526 {
		e = t
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[87]))))
	e = G
c:
	if 0 <= e {
		goto l
	}
	return -1
a:
	return x
d:
	x = v
	goto a
g:
	if k == 0 {
		goto m
	}
	if c&64 != 0 {
		goto n
	}
	p = 28
o:
	q = b + p
p:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+j))))
	d = C
	goto b
f:
	if k == 0 {
		goto q
	}
	if c&64 != 0 {
		goto r
	}
	n = 28
s:
	o = b + n
t:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	d = A
	goto b
q:
	z = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = z
	goto t
r:
	n = 20
	goto s
m:
	B = *(*int32)(unsafe.Add(a, uint32(b+28)))
	q = B
	goto p
n:
	p = 20
	goto o
h:
	D = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = D
	goto k
i:
	r = 20
	goto j
l:
	H = base.I32_div_u_s(e^2147483647, int32(10))
	if !(g <= H) {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[6]))
		K = Fn4102(m, J, 16902894, I)
		a = m.M
		return -1
	}
	v = e + g*10
	w = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if w < L {
		g = v
		h = w
		i = i + 4
		j = j + 2
		goto e
	}
	goto d
	goto d
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, c, N, aK, aL, aM, aN, aO, b, O, P, k, aP, aQ, d, aR int32
	var s, t, aS, aT, p, aU, Q, u, R, S, l, aV, T, U, F, G int32
	var V, q, g, W, aW, v, w, aX, aY, X, Y, Z, H, aa, ab, e int32
	var aZ, a0, a1, a2, ac, ad, ae, af, I, ag, a3, ah, a4, x, ai, h int32
	var y, z, a5, J, a6, a7, aj, r, A, a8, ak, al, am, an, ao, n int32
	var ap, aq, a9, ar, as, at, ba, au, bb, B, o, i, bc, C, D, bd int32
	var be, av, aw, ax, K, ay, az, f, bf, bg, bh, bi, aA, aB, aC, aD int32
	var L, aE, bj, aF, bk, E, aG, aH, aI, j int32
	_, _, _ = aO, aU, aV
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if aK&16 != 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	aO = Fn4102(m, aN, 16859412, c)
	a = m.M
	j = aM
a:
	m.G0 = c + 32
	return j
k:
	b = Fn2146(m, 20228160)
	a = m.M
	if b == 0 {
		j = 0
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
l:
	P = 8
	*(*int32)(unsafe.Add(a, uint32(b+P))) = l1
	k = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	aQ = Fn3309(m, l1, k, aP, c+20, c+16, b+12, k)
	a = m.M
	if aQ == k {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == -1 {
		goto m
	}
	if 1029 < uint32(d+5) {
		goto n
	}
	q = d<<4 + 20253584
c:
	i = q
o:
	if i == 0 {
		goto g
	}
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	if D == bc {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38]))) = be + -1
	Fn2196(m, D)
	a = m.M
	f = D
q:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = b
	*(*int32)(unsafe.Add(a, uint32(f+16))) = i
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	bf = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+85))))
	if bg&64 != 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+85))))
	if bi&64 == 0 {
		E = f
		goto d
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	L = f + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	aE = f + -4
	bj = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | bj&3
	aF = aA + 3824
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	aG = f
s:
	j = aG
	goto a
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		j = k
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		j = k
		goto a
	}
	Fn2143(m, b)
	a = m.M
	j = k
	goto a
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto t
	}
	W = 20199788
	aW = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	if w == aW {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = aY + -1
	Fn2196(m, w)
	a = m.M
	e = w
v:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b
	*(*int32)(unsafe.Add(a, uint32(e+16))) = W
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85))))
	if a0&64 != 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+85))))
	if a2&64 == 0 {
		x = e
		goto e
	}
w:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	I = e + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	ag = e + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a3&3
	ah = ac + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	ai = e
x:
	j = ai
	goto a
n:
	if 2147483646 < uint32(d+1073741823) {
		goto y
	}
	aR = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	if t == aR {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = aT + -1
	Fn2196(m, t)
	a = m.M
	u = t
A:
	R = d >> 31
	*(*int32)(unsafe.Add(a, uint32(u+12))) = d ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(u+S))) = int32(uint32(d)>>30)&2 | S
	q = u
	goto c
y:
	l = Fn2371(m, 20)
	a = m.M
	if l != 0 {
		goto B
	}
	aV = Fn4136(m)
	a = m.M
	q = 0
	goto c
z:
	p = Fn2371(m, 16)
	a = m.M
	if p == 0 {
		aU = Fn4136(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20190420
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Q + 1
C:
	Fn2196(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	u = p
	goto A
B:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20190420
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = U + 1
D:
	Fn2196(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = int32(uint32(d)>>30)&2 | 16
	F = l + 12
	G = d ^ T - T
E:
	*(*int32)(unsafe.Add(a, uint32(F))) = G & 1073741823
	V = int32(uint32(G) >> 30)
	if V != 0 {
		F = F + 4
		G = V
		goto E
	}
	q = l
	goto c
t:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h != 0 {
		goto h
	}
	if y < z {
		goto h
	}
	a5 = Fn3181(m, g)
	a = m.M
	o = a5
b:
	i = o
	goto o
e:
	ai = x
	goto x
u:
	X = Fn4221(m, 20217248, 2)
	a = m.M
	if X != 0 {
		e = X
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[80])) = Z
	if Z != 0 {
		goto i
	}
	Fn2143(m, W)
	a = m.M
i:
	H = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		x = H
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		x = H
		goto e
	}
	Fn2143(m, b)
	a = m.M
	x = H
	goto e
h:
	if h < 0 {
		goto F
	}
	if y < z {
		goto G
	}
	J = z
H:
	if -1 < J {
		goto I
	}
F:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn4115(m, a7, 16930626)
	a = m.M
	o = a6
	goto b
I:
	aj = 20276568
	if y < h {
		B = aj
		goto f
	}
	if z <= h {
		B = aj
		goto f
	}
	r = J - h
	A = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if A&64 == 0 {
		goto J
	}
	if A&32 == 0 {
		goto K
	}
	ak = g + 20
L:
	al = ak + h
	if r != 1 {
		goto M
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	an = am & 255
	if am < 0 {
		goto N
	}
	ao = an*24 + 20303428
O:
	o = ao
	goto b
G:
	J = y
	goto H
f:
	o = B
	goto b
J:
	as = g + 28
	at = int32(uint32(A)>>2) & 7
	if A&32 != 0 {
		au = as
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	au = ba
P:
	bb = Fn3055(m, at, au+at*h, r)
	a = m.M
	B = bb
	goto f
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ak = a8
	goto L
M:
	n = Fn3041(m, r, 127)
	a = m.M
	if n != 0 {
		goto Q
	}
	o = 0
	goto b
N:
	ao = an<<5 + 20302404
	goto O
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ap&32 == 0 {
		goto R
	}
	if ap&64 != 0 {
		goto S
	}
	aq = 28
T:
	ar = n + aq
U:
	if r == 0 {
		B = n
		goto f
	}
	base.MemoryCopy(m, ar, al, r)
	o = n
	goto b
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ar = a9
	goto U
S:
	aq = 20
	goto T
d:
	aG = E
	goto s
p:
	av = Fn4221(m, 20217248, 2)
	a = m.M
	if av != 0 {
		f = av
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto j
	}
	Fn2143(m, i)
	a = m.M
j:
	K = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		E = K
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		E = K
		goto d
	}
	Fn2143(m, b)
	a = m.M
	E = K
	goto d
}
func Fn3422(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, e, u, i, j, b, f, v, k, w, l, x, n, y int32
	var z, g, A, B, o, p, h, q, r, d int32
	_, _ = u, B
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+3848)))
	if t == 0 {
		goto b
	}
	e = Fn4352(m, 20302956)
	a = m.M
	if e == 0 {
		goto b
	}
	u = Fn2157(m, e, 20296860, c+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto e
	}
b:
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if k == f {
		l = f
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = w
f:
	if l != 0 {
		d = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	d = x
a:
	m.G0 = c + 16
	return d
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if y&32 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	g = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = Fn4102(m, A, 17044318, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		d = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		d = g
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = g
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = b
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	d = b
	goto a
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, S, s, h, t, u, v, T, U, V, w, W, X, Y int32
	var Z, k, x, aa, y, ab, z, ac, l, f, i, A, B, n, j, o int32
	var C, D, g, E, F, G, H, I, c, J, ad, K, p, ae, q, L int32
	var N, e, r, O, P, d int32
	_ = Z
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if l0 != 20199788 {
		goto i
	}
	d = 1
a:
	m.G0 = b + 32
	return d
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 20226624 {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	d = 0
	goto a
j:
	if l1 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	ac = Fn872(m, 20294984, b+24, -2147483646, 0)
	a = m.M
	e = ac
c:
	if e != 0 {
		goto m
	}
	d = -1
	goto a
k:
	S = m.G0
	s = 16
	h = S - s
	m.G0 = h
	t = 4
	u = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if T&s == 0 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if U&16 == 0 {
		goto e
	}
	if l0 != l1 {
		goto n
	}
	k = 0
f:
	m.G0 = h + 16
	if k != -1 {
		goto o
	}
	x = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if y == x {
		z = x
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = ab
p:
	if z != 0 {
		d = -1
		goto a
	}
o:
	d = base.B2i32(k == 0)
	goto a
e:
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(u+w)))
	X = *(*int32)(unsafe.Add(a, uint32(v+w)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	Y = *(*int32)(unsafe.Add(a, _consts[18]))
	Z = Fn4102(m, Y, 16857313, h)
	a = m.M
	k = -1
	goto f
n:
	V = Fn3167(m, l0, l1)
	a = m.M
	k = V
	goto f
l:
	l = 0
	f = Fn3051(m, 16840568)
	a = m.M
	if f == l {
		c = l
		goto b
	}
	i = Fn3051(m, 16922884)
	a = m.M
	if i != 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = l
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	n = 0
	if B == n {
		I = n
		goto g
	}
	c = n
b:
	if c == 0 {
		d = -1
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ad = m.G0
	K = 16
	p = ad - K
	m.G0 = p
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	q = Fn874(m, ae, J, c, b)
	a = m.M
	m.G0 = p + K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = q
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = q
		goto c
	}
	Fn2143(m, c)
	a = m.M
	e = q
	goto c
g:
	Fn2143(m, f)
	a = m.M
	c = I
	goto b
q:
	j = Fn4395(m, f)
	a = m.M
	if j != 0 {
		goto r
	}
	g = 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	Fn2143(m, i)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		c = g
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		c = g
		goto b
	}
	I = g
	goto g
r:
	o = Fn2166(m, j, i)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		g = o
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		g = o
		goto d
	}
	Fn2143(m, j)
	a = m.M
	g = o
	goto d
m:
	r = Fn2162(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		d = r
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		d = r
		goto a
	}
	Fn2143(m, e)
	a = m.M
	d = r
	goto a
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, V, f, v, l, g, n, b, o, W, d, p, X, Y, Z, w int32
	var x, e, aa, y, z, ab, A, ac, B, C, ad, D, E, F, ae, h int32
	var G, H, I, i, j, q, J, K, k, L, N, r, af, ag, ah, O int32
	var P, ai, s, Q, R, t, S, T, U, c int32
	_ = ad
	u = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	if l1 == u {
		c = u
		goto a
	}
	v = -1
	l = Fn564(m, l1)
	a = m.M
	if l == v {
		c = v
		goto a
	}
	if l < 1 {
		c = 0
		goto a
	}
	g = -1
	n = 0
k:
	b = Fn505(m, l1, n)
	a = m.M
	if b == 0 {
		c = g
		goto a
	}
	o = f + 12
	W = m.G0
	d = W - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if p == 20194384 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if X&536870912 != 0 {
		goto b
	}
	Y = Fn2626(m, p, 20194384)
	a = m.M
	if Y != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
f:
	m.G0 = d + 16
	if -1 < q {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = g
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = g
a:
	m.G0 = f + 16
	return c
m:
	c = 0
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	U = n + 1
	if l != U {
		n = U
		goto k
	}
	goto m
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z != 20226624 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w != -1 {
		F = w
		goto g
	}
o:
	x = Fn2164(m, b)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	e = Fn4124(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	if aa == y {
		goto p
	}
	Fn4104(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto f
g:
	ae = Fn1780(m, l2, b, F, d+12)
	a = m.M
	if ae != -3 {
		goto q
	}
	i = 0
	j = -1
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	q = j
	goto f
p:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z != 20194384 {
		goto r
	}
	B = 17038132
	C = y
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ad = Fn4102(m, C, B, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
	goto d
r:
	ab = Fn2626(m, z, 20194384)
	a = m.M
	if ab != 0 {
		goto t
	}
	A = 17038173
u:
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	B = A
	C = ac
	goto s
t:
	A = 17038132
	goto u
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		G = 0
		i = G
		j = G
		goto e
	}
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		i = h
		j = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	i = h
	j = H
	goto e
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if af&32 != 0 {
		goto v
	}
	if r == 20194384 {
		goto w
	}
	ag = Fn2626(m, r, 20194384)
	a = m.M
	if ag == 0 {
		goto x
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, ah, 16792923)
	a = m.M
	s = -1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto j
	}
	Fn2143(m, t)
	a = m.M
j:
	if s <= -1 {
		c = g
		goto a
	}
	goto c
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
y:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
z:
	ai = Fn1791(m, l0, b, k)
	a = m.M
	s = ai
	goto h
x:
	Fn4146(m, 16961811, 2799)
	a = m.M
	s = -1
	goto h
}
func Fn3747(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, f, q, r, s, i, j, b, t, u, v, w, e, x, y int32
	var z, A, g, k, B, h, C, l, n, o, D, E, F, G, d int32
	_, _, _ = w, z, E
	p = m.G0
	c = p - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20182144 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d = s
a:
	m.G0 = c + 32
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j == 0 {
		goto b
	}
	b = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b == 0 {
		d = 0
		goto a
	}
	e = Fn1258(m, b)
	a = m.M
	if e == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b+4)))
		y = *(*int32)(unsafe.Add(a, uint32(x+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[18]))
		g = 16
		k = c + g
		B = m.G0
		h = B - g
		m.G0 = h
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
		Fn4133(m, C, A, 16857433, k)
		a = m.M
		m.G0 = h + g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	E = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, D)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+24)))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	d = e
	goto a
b:
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = Fn4102(m, v, 16857078, c)
	a = m.M
	d = u
	goto a
}
func Fn3748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, b, h, k, l, B, n, C, i, D, E, j, o, g, p int32
	var q, e, r, s, F, G, t, u, v, H, I, J, w, K, L, x int32
	var N, O, f, y, z, c int32
	_ = I
	A = m.G0
	d = A - 16
	m.G0 = d
	b = Fn1258(m, l0)
	a = m.M
	if b != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto h
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return c
g:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F != 20181316 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+35))))
	if G&254 != 2 {
		c = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	if v != 0 {
		goto i
	}
	w = 20181316
j:
	K = *(*int32)(unsafe.Add(a, uint32(w+24)))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
e:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto f
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+40)))
	if l == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B != 0 {
		c = 0
		goto a
	}
k:
	switch l1 + -1 {
	case 0:
		n = 16857584
	case 1:
		goto l
	default:
		c = 0
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	E = m.G0
	j = E - 16
	m.G0 = j
	o = h + 88
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	if g == i {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	e = Fn3063(m, n, d)
	a = m.M
	if e == 0 {
		goto c
	}
	Fn4106(m, h, D, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	m.G0 = j + 16
	c = i
	goto a
l:
	n = 16857495
	goto m
i:
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	I = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, H)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = J
	goto j
f:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	f = Fn3051(m, 16784178)
	a = m.M
	if f == N {
		goto d
	}
	Fn4106(m, x, O, f)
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
	Fn2143(m, f)
	a = m.M
d:
	c = L
	goto a
	goto f
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var I, J, z, b, K, g, e, h, A, L, d, B, i, N, O, C int32
	var P, D, E, f, j, F, G int32
	var Q, R, S, T, U int64
	_ = J
	H = m.G0
	c = H - 32
	m.G0 = c
	k = -1
	switch l2 + k {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	if l3 != 0 {
		goto p
	}
	y = 16783010
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = Fn4102(m, I, 16927757, c)
	a = m.M
	G = k
r:
	m.G0 = c + 32
	return G
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	g = *(*int32)(unsafe.Add(a, uint32(K+28)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	e = -1
	h = 16
	A = c + h
	L = m.G0
	d = L - h
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	B = g + 8
	S = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	i = g + h
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = Fn3827(m, d, N+1)
	a = m.M
	if O == e {
		j = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = P
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E == 0 {
		j = e
		goto b
	}
	f = C + D*44
	*(*int32)(unsafe.Add(a, uint32(f))) = 42
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b
	T = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = T
	U = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = U
	j = 0
b:
	m.G0 = d + 16
	if j == -1 {
		goto s
	}
	F = 0
t:
	G = F
	goto r
c:
	if l3 != 0 {
		goto u
	}
	z = 0
v:
	b = z
	goto a
o:
	if l3 != 0 {
		goto w
	}
	x = 2
x:
	b = x
	goto a
n:
	if l3 != 0 {
		goto y
	}
	w = 1
z:
	b = w
	goto a
m:
	if l3 != 0 {
		goto A
	}
	v = 12
B:
	b = v
	goto a
l:
	if l3 != 0 {
		goto C
	}
	u = 7
D:
	b = u
	goto a
k:
	if l3 != 0 {
		goto E
	}
	t = 9
F:
	b = t
	goto a
j:
	if l3 != 0 {
		goto G
	}
	s = 3
H:
	b = s
	goto a
i:
	if l3 != 0 {
		goto I
	}
	r = 8
J:
	b = r
	goto a
h:
	if l3 != 0 {
		goto K
	}
	q = 6
L:
	b = q
	goto a
g:
	if l3 != 0 {
		goto M
	}
	p = 11
N:
	b = p
	goto a
f:
	if l3 != 0 {
		goto O
	}
	o = 4
P:
	b = o
	goto a
e:
	if l3 != 0 {
		goto Q
	}
	n = 5
R:
	b = n
	goto a
d:
	if l3 != 0 {
		goto S
	}
	l = 10
T:
	b = l
	goto a
S:
	l = 23
	goto T
Q:
	n = 18
	goto R
O:
	o = 17
	goto P
M:
	p = 24
	goto N
K:
	q = 19
	goto L
I:
	r = 21
	goto J
G:
	s = 16
	goto H
E:
	t = 22
	goto F
C:
	u = 20
	goto D
A:
	v = 25
	goto B
y:
	w = 14
	goto z
w:
	x = 15
	goto x
p:
	y = 16937976
	goto q
u:
	z = 13
	goto v
s:
	F = e
	goto t
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, ag, w, ah, j, x, l, y, ai, z, aj, A, ak, n, k int32
	var B, o, C, al, D, am, E, an, p, F, ao, G, ap, H, I, aq int32
	var J, ar, as, K, at, f, L, au, av, N, O, q, P, Q, aw, ax int32
	var R, r, ay, az, S, aA, g, T, aB, aC, U, V, s, W, X, aD int32
	var aE, Y, t, u, Z, aa, aF, aG, aH, aI, aJ, aK, aL, aM, h, aN int32
	var c, ab, aO, v, aP, aQ, aR, aS, ac, ad, ae, af, aT, aU, aV, i int32
	var b int32
	var aW, aX int64
	_ = aV
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag != 17 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah != 26 {
		b = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = 16868781
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if y&64 == l {
		n = l
		goto c
	}
	ai = Fn12684(m, x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ai != z {
		n = l
		goto c
	}
	if y&32 == 0 {
		goto k
	}
	A = j + 20
l:
	ak = Fn12674(m, A, x, z)
	a = m.M
	n = base.B2i32(ak == 0)
c:
	if n == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = 16965866
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if C&64 == o {
		p = o
		goto d
	}
	al = Fn12684(m, B)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if al != D {
		p = o
		goto d
	}
	if C&32 == 0 {
		goto m
	}
	E = k + 20
n:
	an = Fn12674(m, E, B, D)
	a = m.M
	p = base.B2i32(an == 0)
d:
	if p != 0 {
		b = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if ao != 0 {
		b = e
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if G != 0 {
		goto p
	}
	H = 0
q:
	I = 4
	aq = *(*int32)(unsafe.Add(a, uint32(d+I)))
	J = *(*int32)(unsafe.Add(a, uint32(aq+I)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	K = 0
	at = m.G0
	f = at - 16
	m.G0 = f
	L = 12
	au = *(*int32)(unsafe.Add(a, uint32(as+L)))
	av = Fn1798(m, au, J, f+L)
	a = m.M
	if av < K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		R = K
		goto f
	}
	O = Fn1653(m, N)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto g
	}
	Fn2143(m, q)
	a = m.M
g:
	if -1 < O {
		R = O
		goto f
	}
	aw = Fn4116(m)
	a = m.M
	if aw != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, ax, 16893983)
	a = m.M
e:
	r = -1
r:
	m.G0 = f + 16
	switch r + 1 {
	case 0:
		b = r
		goto a
	default:
	case 4:
		goto s
	}
t:
	return 0
a:
	return b
k:
	aj = *(*int32)(unsafe.Add(a, uint32(j+28)))
	A = aj
	goto l
m:
	am = *(*int32)(unsafe.Add(a, uint32(k+28)))
	E = am
	goto n
p:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ap
	goto q
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	S = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	T = 12
	aB = *(*int32)(unsafe.Add(a, uint32(az+T)))
	aC = Fn1798(m, aB, J, g+T)
	a = m.M
	if aC < S {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U == 0 {
		Y = S
		goto i
	}
	V = Fn1653(m, U)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto j
	}
	Fn2143(m, s)
	a = m.M
j:
	if -1 < V {
		Y = V
		goto i
	}
	aD = Fn4116(m)
	a = m.M
	if aD != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, aE, 16893983)
	a = m.M
h:
	t = -1
u:
	m.G0 = g + 16
	switch t + 1 {
	case 0:
		b = t
		goto a
	case 1:
		goto v
	default:
		goto t
	}
f:
	r = int32(uint32(R)>>12) & 15
	goto r
v:
	u = 0
	switch H {
	case 0:
		goto w
	default:
		b = u
		goto a
	case 2:
		goto x
	}
i:
	t = int32(uint32(Y)>>12) & 15
	goto u
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+752)))
	if aK != 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+756)))
	if aM == 0 {
		b = u
		goto a
	}
y:
	h = 20278584
	aN = m.G0
	c = aN - 32
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aO != 1 {
		ac = ab
		goto z
	}
	v = 5
	aP = Fn3171(m, h, 16965866)
	a = m.M
	if aP != 0 {
		i = v
		goto b
	}
	aQ = Fn3171(m, h, 16965518)
	a = m.M
	if aQ != 0 {
		i = v
		goto b
	}
	aR = Fn3171(m, h, 16965950)
	a = m.M
	if aR != 0 {
		i = v
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = aS
z:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = Fn4993(m, ad, h)
	a = m.M
	if ae != 0 {
		i = ae
		goto b
	}
	aW = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aT = *(*int32)(unsafe.Add(a, uint32(af+720)))
	aX = *(*int64)(unsafe.Add(a, uint32(af+732)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = base.I64_rotl(aX, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = Fn4102(m, aU, 16984492, c)
	a = m.M
	i = -1
b:
	m.G0 = c + 32
	b = base.B2i32(i == 4)
	goto a
x:
	Z = 8
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	aF = *(*int32)(unsafe.Add(a, uint32(aa+Z)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 25 {
		b = u
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	return base.B2i32(aI != 25)
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var X, c, w, x, Y, Z, g, aa, h, ab, ac, ad, y, z, o, ae int32
	var p, j, q, A, af, e, B, r, ag, ah, C, ai, D, E, k, s int32
	var F, G, aj, ak, H, b, al, am, an, ao, i, I, ap, aq, J, K int32
	var L, N, O, ar, P, as, at, au, t, l, Q, av, R, f, S, u int32
	var aw, ax, T, ay, U, V, n, v, W, az, aA, d int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	X = m.G0
	c = X - 32
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	w = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Y = *(*int32)(unsafe.Add(a, uint32(x+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	g = Fn4996(m, Y, Z, l1)
	a = m.M
	if g == 0 {
		d = w
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	h = Fn3915(m, aa, g, 1)
	a = m.M
	if h != 0 {
		goto i
	}
	o = -1
j:
	if o < 0 {
		d = w
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	aB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	j = -1
	q = 16
	A = c + q
	af = m.G0
	e = af - q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	B = p + 8
	aD = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aD
	r = p + q
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = Fn3827(m, e, ag+1)
	a = m.M
	if ah == j {
		s = j
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ai
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if E == 0 {
		s = j
		goto d
	}
	k = C + D*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 81
	*(*int32)(unsafe.Add(a, uint32(k+4))) = o
	aE = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = aF
	s = 0
d:
	m.G0 = e + 16
	if s == -1 {
		d = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aj&16777216 == 0 {
		goto k
	}
	ak = m.G0
	H = 32
	b = ak - H
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	an = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l2+H)))
	i = Fn3640(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	if i == 0 {
		goto l
	}
	I = Fn3914(m, l0, i)
	a = m.M
	if 0 <= I {
		goto m
	}
	J = 1
n:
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
	N = 0
	if J == N {
		O = N
		goto o
	}
l:
	O = -1
o:
	m.G0 = b + 32
	if O != -1 {
		goto b
	}
	d = -1
a:
	m.G0 = c + 32
	return d
c:
	d = 0
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+728)))
	ad = Fn3913(m, ac, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto g
	}
	Fn2143(m, h)
	a = m.M
g:
	o = ad
	goto j
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aA + 1
	goto c
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar != 25 {
		goto p
	}
	P = -1
	as = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	at = Fn3829(m, l0, as)
	a = m.M
	if at == P {
		d = P
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(au+28)))
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	l = -1
	Q = 1
	av = m.G0
	R = 16
	f = av - R
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	S = t + 8
	aK = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aK
	u = t + R
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = Fn3827(m, f, aw+Q)
	a = m.M
	if ax == l {
		v = l
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ay
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	if V == 0 {
		v = l
		goto h
	}
	n = T + U*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 118
	*(*int32)(unsafe.Add(a, uint32(n+4))) = Q
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = aM
	v = 0
h:
	m.G0 = f + 16
	if v != -1 {
		goto b
	}
	d = l
	goto a
m:
	ap = Fn3940(m, l0)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aq = Fn4541(m, ap, 81, I, b)
	a = m.M
	J = base.B2i32(aq == -1)
	goto n
p:
	W = -1
	az = Fn3829(m, l0, l2)
	a = m.M
	if az == W {
		d = W
		goto a
	}
	goto b
	goto b
}
func Fn3963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, k, F, l, G, n, o, H, f, p, d, q, r int32
	var c, s, t, u, I, v, w, g, x, y, h, i, z, J, K, A int32
	var j, B, e int32
	var L int64
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D == 20234224 {
		k = l1 + 20
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = 1
		if F == 0 {
			u = l0 + 136
			I = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
			v = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < v {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
			}
			*(*int32)(unsafe.Add(a, uint32(u))) = l1
			w = l0 + 144
			L = *(*int64)(unsafe.Add(a, uint32(w)))
			*(*int64)(unsafe.Add(a, uint32(w))) = L + 1
			g = 0
			x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[94]))))
			if y == g {
				e = g
			} else {
				h = y
				i = x + 5756
				for {
					if h&1 == 0 {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(i)))
						if z == 0 {
						} else {
							J = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 1, l1)
							a = m.M
							if -1 < J {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
								*(*int32)(unsafe.Add(a, uint32(b))) = 16993762
								K = m.G0
								A = 16
								j = K - A
								m.G0 = j
								*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
								Fn4119(m, 16983014, b, 0)
								a = m.M
								m.G0 = j + A
							}
						}
					}
					B = int32(uint32(h)>>1) & 127
					if B != 0 {
						h = B
						i = i + 4
						continue
					}
					break
					break
				}
				e = g
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			l = 0
			G = *(*int32)(unsafe.Add(a, _consts[25]))
			n = 16
			o = b + n
			H = m.G0
			f = H - n
			m.G0 = f
			p = l0 + 88
			d = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = l
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
			if d == l {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = r
					if r != 0 {
					} else {
						Fn2143(m, d)
						a = m.M
					}
				}
			}
			c = Fn3063(m, 16952764, o)
			a = m.M
			if c == 0 {
			} else {
				Fn4106(m, l0, G, c)
				a = m.M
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
			m.G0 = f + 16
			e = -1
		}
	} else {
		E = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4115(m, E, 16951114)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4213(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, n, A, o, d, p, B, e, C int32
	var f, q, r, s, D, E, t, u, v, F, G, w, H, x, y, z int32
	var I int32
	g = l0 + 3816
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	j = l0 + 3820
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	n = l0 + 3804
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2360(m, A)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0+3740)))
	d = 4
	p = o + d
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	e = 3
	C = *(*int32)(unsafe.Add(a, uint32(l0+3744)))
	f = -4
	q = C & f
	*(*int32)(unsafe.Add(a, uint32(p))) = B&e | q
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0+3756)))
	s = r + d
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+3760)))
	t = E & f
	*(*int32)(unsafe.Add(a, uint32(s))) = D&e | t
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	u = *(*int32)(unsafe.Add(a, uint32(l0+3772)))
	v = u + d
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+3776)))
	w = G & f
	*(*int32)(unsafe.Add(a, uint32(v))) = F&e | w
	*(*int32)(unsafe.Add(a, uint32(w))) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+3792)))
	x = H & f
	y = *(*int32)(unsafe.Add(a, uint32(l0+3788)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	z = y + d
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = I&e | x
	return
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, G, j, b, k, t, u, l, v, H, w, f, n, g, x, y int32
	var z, A, I, J, B, d, o, h, p, i, K, C, D, e, c, L int32
	var E, q, N, F, r int32
	_, _, _ = H, K, L
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if s != 0 {
		j = s
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = G
g:
	if !(1 <= j) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		return 0
	}
	b = l0 + 4
	k = l0 + 8
	t = l0 + 3620
	u = j
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l != 0 {
		goto i
	}
	v = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	if l != 0 {
		H = Fn4594(m, b, -1, 1)
		a = m.M
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		goto k
	}
	f = 0
	d = f
	o = f
	h = f
	p = f
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = base.B2i32(i == 1)
	if i == 1 {
		goto l
	}
	C = i
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	if i == 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D&1 == 0 {
		goto d
	}
	e = D
n:
	if e&2 == 0 {
		goto o
	}
	Fn4673(m, b, 1904, b)
	a = m.M
c:
	q = 0
	if h == q {
		r = q
		goto a
	}
	N = m.T0[h].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if p&2 == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	Fn2360(m, d)
	a = m.M
e:
	if N != 0 {
		goto f
	}
	F = u + -1
	if F == 0 {
		r = q
		goto a
	}
	u = F
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return r
f:
	r = -1
	goto a
i:
	v = l
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	g = l0 + 20 + n*12
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = g + 8
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if n < 0 {
		d = A
		o = w
		h = x
		p = z
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	I = base.I32_rem_s(n+1, int32(300))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	B = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	d = A
	o = B
	h = x
	p = z
	goto b
l:
	C = 0
	goto m
d:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto d
o:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	L = base.B2i32(c == e&255)
	if c == e&255 {
		goto q
	}
	E = c
r:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	if c == e&255 {
		goto c
	}
	if c&1 != 0 {
		e = c
		goto n
	}
	goto p
q:
	E = 0
	goto r
	goto f
}
func Fn4280(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, as, at, s, A, au, av, B, aw, C, h, ax, i, ay, D int32
	var E, F, az, j, aA, G, aB, t, aC, aD, u, H, aE, I, aF, J int32
	var aG, k, aH, K, aI, aJ, aK, L, aL, N, O, aM, P, Q, aN, aO int32
	var R, aP, S, aQ, aR, aS, aT, aU, aV, T, aW, aX, d, v, b, w int32
	var U, e, V, W, X, aY, Y, aZ, x, l, a0, Z, n, a1, aa, ab int32
	var o, a2, a3, a4, a5, ac, a6, a7, a8, a9, ad, ba, bb, ae, bc, af int32
	var f, ag, bd, be, bf, bg, bh, bi, ah, bj, p, bk, bl, bm, bn, ai int32
	var bo, aj, ak, bp, al, am, bq, br, an, bs, ao, g, y, ap, bt, z int32
	var aq, ar, q int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = at, au, ax, ay, aD, aE, aG, aH, aK, a0, a1, bh, bn
	r = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c&32 == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as & -33
	at = 920
	s = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if s != 0 {
		goto h
	}
	A = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(A)
	if s == 0 {
		goto j
	}
	au = Fn4594(m, 20245112, -1, 0)
	a = m.M
j:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if av == 0 {
		goto k
	}
	h = 20249992
l:
	ax = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	ay = base.B2i32(i == 1)
	if i == 1 {
		goto m
	}
	D = i
n:
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(D)
	if i == 1 {
		goto o
	}
	Fn4610(m, 20245112)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if h != 0 {
		goto p
	}
	if E == 0 {
		goto q
	}
	Fn4008(m, l0)
	a = m.M
q:
	F = l0 + 16
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az & -17
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = j
	*(*int32)(unsafe.Add(a, _consts[7])) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4268(m, aA, l0, j)
	a = m.M
r:
	if l0 == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	if aI != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if aJ != 0 {
		goto u
	}
	Fn3721(m, l0)
	a = m.M
u:
	Fn4267(m, l0)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	L = 8
	aL = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	*(*int32)(unsafe.Add(a, _consts[7])) = aL
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	N = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&L != 0 {
		R = O
		goto v
	}
	aM = 0
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	if P == aM {
		goto w
	}
	Q = P + 16
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN & -9
w:
	*(*int32)(unsafe.Add(a, _consts[95])) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = aO | 8
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = R | 16
	aP = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if aP == 0 {
		goto e
	}
	Fn4009(m, l0)
	a = m.M
e:
	if c&2 == 0 {
		goto a
	}
	S = l0 + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ & -3
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = Fn5114(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[98]))
	if base.B2i32(aS == aT) == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	if aR != aU {
		goto a
	}
	aV = Fn6923(m, l0)
	a = m.M
	if -1 < aV {
		goto a
	}
	T = l0 + 12
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aW | 2
	return -1
h:
	A = s
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[100]))))
	if aw != 0 {
		goto x
	}
	C = 0
y:
	h = C
	goto l
x:
	C = B + 5616
	goto y
m:
	D = 0
	goto n
p:
	if E == 0 {
		goto z
	}
	Fn4008(m, l0)
	a = m.M
z:
	G = l0 + 16
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB & -17
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 2
	t = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = t
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4268(m, aC, l0, t)
	a = m.M
	aD = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if u != 0 {
		goto A
	}
	H = 1
B:
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(H)
	if u == 0 {
		goto C
	}
	aE = Fn4594(m, 20245112, -1, 0)
	a = m.M
C:
	I = h + 8
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto D
	}
	Fn4600(m, h+4)
	a = m.M
D:
	aG = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	aH = base.B2i32(k == 1)
	if k == 1 {
		goto E
	}
	K = k
F:
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(K)
	if k == 1 {
		goto G
	}
	Fn4610(m, 20245112)
	a = m.M
G:
	goto r
A:
	H = u
	goto B
E:
	K = 0
	goto F
t:
	Fn4733(m, 16900908, 16915637)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn4733(m, 16900908, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if c&4 == 0 {
		goto H
	}
	aX = m.G0
	d = aX - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = v + 20
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w != 0 {
		goto I
	}
	U = 1
J:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	e = v + 16
	if w == 0 {
		goto K
	}
	Fn4609(m, b)
	a = m.M
K:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V == 0 {
		goto L
	}
	W = 12
	X = V + W
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aY | 4
	Y = l0 + W
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ & -5
	x = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a0 = base.B2i32(l == 1)
	if l == 1 {
		goto M
	}
	Z = l
N:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	if l == 1 {
		f = x
		goto b
	}
	Fn4610(m, b)
	a = m.M
	f = x
b:
	m.G0 = d + 16
	if f != 0 {
		return -1
	}
H:
	if c&16 == 0 {
		goto f
	}
	ag = l0 + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd & -17
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+3732)))
	if bg == be {
		goto f
	}
	bh = Fn4206(m, l0, -1, 0)
	a = m.M
f:
	if c&1 == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if bi == 0 {
		goto O
	}
	Fn4008(m, l0)
	a = m.M
O:
	ah = l0 + 16
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bj & -17
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = p
	*(*int32)(unsafe.Add(a, _consts[7])) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4268(m, bk, l0, p)
	a = m.M
	if l0 == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	if bl != 0 {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if bm != 0 {
		goto R
	}
	Fn3721(m, l0)
	a = m.M
R:
	Fn4267(m, l0)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	ai = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	*(*int32)(unsafe.Add(a, _consts[7])) = bo
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	aj = l0 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&ai != 0 {
		an = ak
		goto S
	}
	bp = 0
	al = *(*int32)(unsafe.Add(a, _consts[95]))
	if al == bp {
		goto T
	}
	am = al + 16
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bq & -9
T:
	*(*int32)(unsafe.Add(a, _consts[95])) = l0
	br = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	an = br | 8
S:
	*(*int32)(unsafe.Add(a, uint32(aj))) = an | 16
	bs = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if bs == 0 {
		goto g
	}
	Fn4009(m, l0)
	a = m.M
g:
	if c&8 != 0 {
		goto U
	}
	return 0
I:
	U = w
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a1 = base.B2i32(n == 1)
	if n == 1 {
		goto V
	}
	aa = n
W:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aa)
	if n == 1 {
		goto X
	}
	Fn4610(m, b)
	a = m.M
X:
	ab = 12
	o = l0 + ab
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 & -5
	a3 = Fn4277(m, e, d+ab)
	a = m.M
	if a3 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 | 4
	f = -1
	goto b
M:
	Z = x
	goto N
V:
	aa = 0
	goto W
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 < 1 {
		goto Z
	}
	ac = l0 + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 | 4
Z:
	a7 = Fn4828(m)
	a = m.M
	if a7 == 0 {
		goto c
	}
	a8 = Fn4808(m)
	a = m.M
	if v != a8 {
		goto c
	}
	a9 = Fn4277(m, 20246132, d+12)
	a = m.M
	if a9 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ad = l0 + 12
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ba | 4
	f = -1
	goto b
c:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	f = af
	goto b
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb < 1 {
		goto c
	}
	ae = l0 + 12
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bc | 4
	goto c
Q:
	Fn4733(m, 16900908, 16915637)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn4733(m, 16900908, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ao = l0 + 104
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = y
	ap = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt & -9
	if g == y {
		q = y
		goto d
	}
	Fn4106(m, l0, g, 0)
	a = m.M
	z = -1
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		q = z
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		q = z
		goto d
	}
	Fn2143(m, g)
	a = m.M
	q = z
d:
	return q
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, f, A, b, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, B, e, u, C, v, w, D, E, x, c, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == 0 {
		return 1
	}
	f = Fn2164(m, l1)
	a = m.M
	if f == -1 {
		return 0
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = A
	d = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g != 20237080 {
		goto f
	}
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = h << (uint(int32(uint32(f)>>(uint(d)%32))) % 32)
	if i&j == 0 {
		c = h
		goto a
	}
	k = b + base.I32_popcnt(i&int32(int64(j)+int64(int32(-1))))<<3
	l = *(*int32)(unsafe.Add(a, uint32(k+20)))
	n = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if n == 0 {
		y = l
		goto b
	}
	o = 0
	p = Fn2161(m, l1, n, 2)
	a = m.M
	if p < o {
		c = o
		goto a
	}
	q = 1
	if p == q {
		x = l
		goto c
	}
	c = q
a:
	return c
b:
	b = y
	d = d + 5
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	c = 2
	goto a
f:
	if g != 20236868 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(f)>>(uint(d)%32))&31<<2+8)))
	if r != 0 {
		y = r
		goto b
	}
	return 1
g:
	s = 1
	t = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B < s {
		c = s
		goto a
	}
	e = b + 20
	u = 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	v = Fn2161(m, l1, C, 2)
	a = m.M
	if 0 <= v {
		goto i
	}
	return 0
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	x = E
	goto c
i:
	if v == 1 {
		goto d
	}
	w = u + 2
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if w < D {
		e = e + 8
		u = w
		goto h
	}
	c = 1
	goto a
	goto d
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, l, d, g, h, y, z, n, i, o, p, q, j, e int32
	var A, r, B, s, t, c, C, D, u, E, f, F, G, k int32
	var v int64
	_ = C
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	if x != 0 {
		F = *(*int32)(unsafe.Add(a, _consts[79]))
		G = Fn12624(m, F)
		a = m.M
		Fn4722(m, G, 1, 16963040, 17040770, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = v
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		l = 2
		d = 0
		for {
			g = l + -1
			h = d + 8
			y = *(*int32)(unsafe.Add(a, uint32(b+d)))
			if y != 0 {
				l = g
				d = h
				continue
			}
			break
			break
		}
		if g == 1 {
			f = 0
		} else {
			k = 0
			z = *(*int32)(unsafe.Add(a, _consts[102]))
			n = k - g
			i = k
			o = d + k
			for {
				p = n + 1
				q = 8
				j = o + q
				e = i + q
				A = *(*int32)(unsafe.Add(a, uint32(z+i)))
				if A != 0 {
					n = p
					i = e
					o = j
					continue
				}
				break
				break
			}
			r = -1
			if 536870910 < uint32(p) {
				f = r
			} else {
				B = *(*int32)(unsafe.Add(a, _consts[103]))
				s = 1
				if uint32(s) < uint32(j) {
					t = j
				} else {
					t = s
				}
				c = Fn12727(m, B, t)
				a = m.M
				if c == 0 {
					f = r
				} else {
					C = 0
					D = *(*int32)(unsafe.Add(a, _consts[103]))
					u = *(*int32)(unsafe.Add(a, _consts[102]))
					if D == u {
					} else {
						if e == 0 {
						} else {
							base.MemoryCopy(m, c, u, e)
						}
					}
					if h == 0 {
					} else {
						base.MemoryCopy(m, c+e+-8, b, h)
					}
					E = 0
					*(*int32)(unsafe.Add(a, _consts[102])) = c
					*(*int32)(unsafe.Add(a, _consts[103])) = c
					f = E
				}
			}
		}
		m.G0 = b + 16
		return f
	}
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, Y, d, e, Z, aa, o, p, i, c, q, r, s, t, u, j int32
	var v, ab, w, ac, b, x, k, ad, ae, y, af, z, ag, ah, A, f int32
	var B, C, D, E, ai, aj, F, ak, g, al, am, G, h, H, I, J int32
	var K, L, N, O, l, P, Q, R, S, T, U, an, n, V, W int32
	if l3 != 0 {
		goto l
	}
	b = 20310604
a:
	if l3 < 1 {
		goto f
	}
	if b == 0 {
		goto m
	}
	x = l3
	k = b + 16
n:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ae + 88
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	z = Fn4648(m, l0, l1)
	a = m.M
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	A = ah + 88
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	if f == ag {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
o:
	D = x + -1
	if D != 0 {
		x = D
		k = k + 4
		goto n
	}
f:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = l2 & 255
	if P == Q {
		W = l
		goto g
	}
	R = l
	S = P
p:
	T = S & 255
	U = T + -32
	if 26 < uint32(U) {
		goto q
	}
	if int32(1)<<(uint(U)%32)&67112961 != 0 {
		goto h
	}
q:
	if T == 9 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, an, 16802958)
	a = m.M
	return
l:
	if !(-1 < l3) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l3) {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	d = Y + l3<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if e == X {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = aa + -1
	Fn2196(m, e)
	a = m.M
	i = e
s:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	c = i
t:
	q = l3 << 2
	if q == 0 {
		goto u
	}
	base.MemoryFill(m, c+16, int32(0), q)
u:
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = c + -4
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | ab&3
	w = r + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	b = c
	goto a
j:
	b = 0
	goto a
v:
	p = Fn4136(m)
	a = m.M
	if p != 0 {
		c = p
		goto t
	}
	goto j
i:
	o = Fn4221(m, 20217248, l3)
	a = m.M
	if o != 0 {
		i = o
		goto s
	}
	goto j
r:
	if 536870907 < uint32(l3) {
		goto v
	}
	goto i
m:
	E = l3
w:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aj + 88
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	g = Fn4648(m, l0, l1)
	a = m.M
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	G = am + 88
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	if h == al {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	L = E + -1
	if L != 0 {
		E = L
		goto w
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + base.B2i32(l2 != 0)
	return
k:
	W = n
	goto g
h:
	n = R + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V != Q {
		R = n
		S = V
		goto p
	}
	goto k
	goto k
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, F, G, t, H, u, l, I, J, n, v, f, w, K, k int32
	var L, x, g, y, N, O, P, h, Q, R, z, S, A, o, T, U int32
	var p, q, c, d, r, B, V, W, X, i, C, D, E, Y, j, Z int32
	var aa, ab, b int32
	s = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l1 == s {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if G&33554432 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
i:
	H = *(*int32)(unsafe.Add(a, uint32(e+16)))
	u = e + 8
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if H <= l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l + 1
	I = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(I+l<<2))) = l1
	n = 0
e:
	if n < 0 {
		b = s
		goto a
	}
	v = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		goto c
	}
	w = 64
	K = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(l1+w))) = K
	k = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if k == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if L == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = k
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	g = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	if O&g == 0 {
		goto l
	}
	if y == 3 {
		b = g
		goto a
	}
l:
	if y != 2 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = P
m:
	if l2 == 0 {
		b = g
		goto a
	}
	if f == 0 {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if l1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if R&33554432 == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
n:
	S = *(*int32)(unsafe.Add(a, uint32(h+16)))
	A = h + 8
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	if S <= o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = o + 1
	T = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(T+o<<2))) = l1
	p = 0
g:
	if -1 < p {
		b = g
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = q
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d == q {
		b = q
		goto a
	}
	r = 0
	B = d + -1
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&2 != 0 {
		goto p
	}
	Fn4146(m, 16961758, 1095)
	a = m.M
	j = -1
b:
	if d == 1 {
		b = r
		goto a
	}
	if j < 0 {
		b = r
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+d<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ab
	b = 0
a:
	return b
d:
	Fn4146(m, 16961758, 569)
	a = m.M
	n = -1
	goto e
j:
	J = Fn1565(m, e, l1)
	a = m.M
	n = J
	goto e
f:
	Fn4146(m, 16961758, 569)
	a = m.M
	p = -1
	goto g
o:
	U = Fn1565(m, h, l1)
	a = m.M
	p = U
	goto g
p:
	if c != r {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = Fn1568(m, c, 0, X)
	a = m.M
	if i != 0 {
		goto r
	}
	j = -1
	goto b
h:
	j = C
	goto b
q:
	Y = Fn1573(m, c, B, d, 0)
	a = m.M
	j = Y
	goto b
r:
	C = Fn1573(m, c, B, d, i)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto h
	}
	Fn2143(m, i)
	a = m.M
	j = C
	goto b
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, y, d, z, A, ab, p, B, k, l, ac, ad, C, e, D, E int32
	var F, G, q, H, ae, I, af, r, J, K, ag, n, ah, g, s, ai int32
	var aj, ak, al, L, N, h, am, O, an, P, t, Q, R, ao, f, S int32
	var T, u, ap, aq, ar, U, as, V, v, at, c, o, au, av, aw, b int32
	var ax, i, ay, az, W, aA, X, w, aB, aC, x, Y, Z, j int32
	_ = an
	aa = m.G0
	y = 32
	d = aa - y
	m.G0 = d
	z = l0 + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ab = *(*int32)(unsafe.Add(a, uint32(A+y)))
	if ab != 0 {
		K = A
		goto k
	}
	p = 0
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	if l == B {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = ad + -1
	Fn2196(m, l)
	a = m.M
	e = l
m:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	q = e + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	H = e + -4
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ae&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e+8))) = p
	I = D + 3824
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	r = e
n:
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(J+32))) = r
	if r == 0 {
		j = p
		goto b
	}
	K = J
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	n = *(*int32)(unsafe.Add(a, uint32(K+36)))
	if n == 0 {
		goto e
	}
	ah = m.G0
	g = ah - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if s == 20214736 {
		goto c
	}
	if s == 20215312 {
		goto c
	}
	ai = Fn2626(m, s, 20214736)
	a = m.M
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ak = Fn2626(m, aj, 20215312)
	a = m.M
	if ak != 0 {
		goto c
	}
	Fn4146(m, 16961785, 3069)
	a = m.M
	f = -1
a:
	m.G0 = g + 16
	if f < 0 {
		j = 0
		goto b
	}
	if f != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < S {
		u = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	u = l1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = 16
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(d+U))) = as
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	V = 17031362
	v = 0
	at = m.G0
	c = at - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	o = Fn4647(m, V, v)
	a = m.M
	if o < v {
		b = v
		goto d
	}
	if o != 0 {
		goto o
	}
	b = 20199788
d:
	m.G0 = c + 16
	if b != 0 {
		goto p
	}
	j = 0
b:
	m.G0 = d + 32
	return j
q:
	r = B
	goto n
l:
	C = Fn4219(m, 20188816)
	a = m.M
	if C == 0 {
		goto q
	}
	e = C
	goto m
e:
	T = Fn4997(m, ag, l1)
	a = m.M
	if T != 0 {
		u = T
		goto f
	}
	j = 0
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al != 20226624 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != -1 {
		R = L
		goto g
	}
r:
	N = Fn2164(m, l1)
	a = m.M
	if N != -1 {
		R = N
		goto g
	}
	h = Fn4124(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	if am == O {
		goto s
	}
	Fn4104(m, h)
	a = m.M
	f = -1
	goto a
g:
	ao = Fn2441(m, n, l1, R, g+12)
	a = m.M
	f = ao
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	an = Fn4102(m, O, 17038208, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		f = -1
		goto a
	}
	t = -1
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		f = t
		goto a
	}
	Fn2143(m, h)
	a = m.M
	f = t
	goto a
p:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	if b == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&33554432 == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
t:
	aA = *(*int32)(unsafe.Add(a, uint32(i+16)))
	X = i + 8
	w = *(*int32)(unsafe.Add(a, uint32(X)))
	if aA <= w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
	aB = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(aB+w<<2))) = b
	x = 0
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto j
	}
	Fn2143(m, b)
	a = m.M
j:
	j = base.B2i32(x == 0)
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	if o == 1 {
		av = Fn4648(m, c+8, c+4)
		a = m.M
		b = av
		goto d
	}
	aw = Fn4649(m, c+8, c+4, 0, o)
	a = m.M
	b = aw
	goto d
h:
	Fn4146(m, 16961758, 569)
	a = m.M
	x = -1
	goto i
u:
	aC = Fn1565(m, i, b)
	a = m.M
	x = aC
	goto i
}
func Fn5089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, i, j, p, q, c, I, J, K, e, L, N, O, P, r int32
	var Q, R, S, T, U, V, g, s, t, d, W, X, u, Y, v, w int32
	var k, f, Z, aa, x, l, ab, ac, ad, y, ae, n, z, A, af, ag int32
	var ah, B, C, ai, D, aj, ak, al, am, o, E, F, G, h int32
	_ = ak
	H = m.G0
	b = H - 16
	m.G0 = b
	i = b + 12
	if l1 != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if q != 0 {
		goto e
	}
	Fn2143(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	f = 1
b:
	if f != 0 {
		goto i
	}
	h = 0
c:
	m.G0 = b + 16
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Z = 0
	aa = m.G0
	x = 16
	l = aa - x
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ac = Fn5017(m, ab, 16961033, 16985792, b)
	a = m.M
	m.G0 = l + x
	if ac < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 16
	ae = m.G0
	n = ae - y
	m.G0 = n
	z = Fn12404(m, ad+y, n+12, 20541020, 20541024, 1)
	a = m.M
	A = -1
	if z != A {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 44
	B = A
k:
	m.G0 = n + 16
	if B == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	if C == 2 {
		goto m
	}
	if C != 44 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn4115(m, ai, 16787974)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		h = Z
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = 0
	if F != 0 {
		h = G
		goto c
	}
	Fn2143(m, o)
	a = m.M
	h = G
	goto c
h:
	c = Fn6805(m, l1)
	a = m.M
	if c == 0 {
		f = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&8 == 0 {
		goto o
	}
	d = c
p:
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = Fn12684(m, d+16)
	a = m.M
	if W == X {
		goto q
	}
	u = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, Y, 16913726)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		k = u
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		k = u
		goto d
	}
	Fn2143(m, d)
	a = m.M
	f = 0
	goto b
o:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	if L == K {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	P = Fn3091(m, c, N, O)
	a = m.M
	g = P
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto g
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	if g != 0 {
		d = g
		goto p
	}
	f = 0
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	if r != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
		R = Fn3092(m, c, r, Q)
		a = m.M
		g = R
		goto f
	}
	S = Fn4788(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S+76)))
	U = Fn3093(m, T)
	a = m.M
	V = Fn3089(m, c, U, 0)
	a = m.M
	g = V
	goto f
d:
	f = k
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	k = 131072
	goto d
m:
	am = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn4115(m, am, 16957318)
	a = m.M
	goto a
l:
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, al, 16892393)
	a = m.M
	goto a
j:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	ah = Fn12386(m, z, ag, 4, af)
	a = m.M
	B = ah
	goto k
n:
	D = 0
	aj = *(*int32)(unsafe.Add(a, _consts[110]))
	ak = Fn4138(m, aj, D, D)
	a = m.M
	goto a
	goto a
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, e, h, i, j, t, u, g, v, w, x, c, y, z, A int32
	var f, B, k, l, n, o, p, C, q, D, r, E, F, G, d int32
	_, _ = A, G
	s = m.G0
	b = s - 32
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		j = l1
		goto e
	}
b:
	e = 0
	h = 1
	i = Fn4243(m, l1, l2, e, l3, 20429376, h, h, e, e, b+28)
	a = m.M
	if i == e {
		d = e
		goto a
	}
	j = i
e:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = m.G0
	g = u - 16
	m.G0 = g
	v = Fn1652(m, t, g+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == 0 {
		c = v
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, x, 16791302)
	a = m.M
	c = -1
f:
	m.G0 = g + 16
	if c == -1 {
		goto g
	}
	if c == 0 {
		goto c
	}
	if 639 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 640
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4102(m, z, 16950200, b+16)
	a = m.M
	d = y
a:
	m.G0 = b + 32
	return d
g:
	p = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if q == p {
		r = p
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = D
h:
	if r == 0 {
		goto i
	}
	d = 0
	goto a
c:
	f = Fn1647(m, c)
	a = m.M
	if f == 0 {
		d = 0
		goto a
	}
	B = Fn5023(m, 17, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	n = 0
	if B < n {
		d = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111]))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))) = c
	d = 20199788
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 640
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4102(m, F, 16950200, b)
	a = m.M
	d = E
	goto a
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, d, n, o, s, p, t, b, u, v, e, h, f, c, i, q int32
	var j, w, x, y, z, A, k, l, g int32
	_ = A
	r = m.G0
	d = r - 16
	m.G0 = d
	n = 95
	o = Fn12677(m, l0, n)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if s == n {
		goto d
	}
	p = 0
e:
	if p != 0 {
		goto f
	}
	t = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l4)
	a = m.M
	g = t
b:
	m.G0 = d + 16
	return g
f:
	b = Fn2361(m, l1+1)
	a = m.M
	if b != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1131(m, u)
	a = m.M
	g = v
	goto b
d:
	p = o
	goto e
g:
	e = l0
	h = l1
	f = 0
	c = b
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == 95 {
		goto i
	}
	if i == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	q = c + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f&255 == 95 {
		goto k
	}
	k = j
	l = q
c:
	e = e + 1
	h = h + -1
	f = k
	c = l
	goto h
a:
	Fn2364(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4102(m, z, 16984592, d)
	a = m.M
	g = y
	goto b
i:
	if uint32((f+-48)&255) < 10 {
		k = 95
		l = c
		goto c
	}
	goto a
j:
	if h != 0 {
		goto a
	}
	if f&255 == 95 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	x = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, b, c-b, l4)
	a = m.M
	Fn2364(m, b)
	a = m.M
	g = x
	goto b
k:
	if 9 < uint32((j+-48)&255) {
		goto a
	}
	k = j
	l = q
	goto c
}
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, d, k, B, C, D, c, E, l, n, F, G, b, o, p int32
	var H, f, g, e, I, J, q, r, h, K, s, L, t, N, u, O int32
	var v, P, Q, R, w, i, x, j, S, T, y, U, V, W int32
	_, _ = I, S
	if !(l1 < 1073741823) {
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		A = Fn1131(m, z)
		a = m.M
		return A
	}
	d = l1 << 1
	if d != 0 {
		goto c
	}
	b = 20276568
a:
	if b == 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if o&32 == 0 {
		goto d
	}
	if o&64 != 0 {
		goto e
	}
	p = 28
f:
	f = b + p
g:
	if l1 < 1 {
		goto b
	}
	if l1 != 1 {
		goto h
	}
	x = 0
	j = f
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(y)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(W)
b:
	return b
c:
	k = 1
	if !(-1 < d) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4115(m, C, 16786371)
		a = m.M
		b = B
		goto a
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(k))%32)))) {
		D = Fn4136(m)
		a = m.M
		b = D
		goto a
	}
	c = Fn2371(m, 20+k*(d+1))
	a = m.M
	if c == 0 {
		E = Fn4136(m)
		a = m.M
		b = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20226624
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = l + 1
j:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	n = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F&-256 | 4 | 64 | 32
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+20+d))) = uint8(G)
	b = c
	goto a
d:
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f = H
	goto g
e:
	p = 20
	goto f
h:
	g = 0
	e = f
k:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	q = l0 + g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(r)>>(uint(h)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	s = 1
	L = *(*int32)(unsafe.Add(a, _consts[114]))
	t = 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+r&t))))
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(N)
	u = 2
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(v)>>(uint(h)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, _consts[114]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+v&t))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(R)
	w = e + h
	i = g + u
	if l1&2147483646 != i {
		g = i
		e = w
		goto k
	}
	if l1&1 == 0 {
		goto b
	}
	x = i
	j = w
	goto i
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, ab, g, l, e, z, A, B, C, n, ac, h, D, E, ad int32
	var ae, af, F, ag, ah, ai, aj, ak, i, j, al, G, am, H, o, an int32
	var ao, ap, aq, ar, as, I, at, au, J, p, av, aw, q, K, r, b int32
	var k, L, s, N, ax, O, t, P, u, Q, ay, R, v, S, w, T int32
	var az, U, x, V, y, W, aA, X, Y, Z, f, d int32
	_ = ak
	aa = m.G0
	c = aa - 48
	m.G0 = c
	if l3 == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	l = ab
f:
	e = 0
	z = Fn4243(m, l1, l2, e, l3, 20431788, e, 1, e, e, c+44)
	a = m.M
	if z == e {
		d = e
		goto a
	}
	A = z
	B = l
j:
	C = 0
	if l2 == C-B {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = m.G0
	h = ac - 16
	m.G0 = h
	if n == 20199788 {
		i = 1
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+48)))
	if E == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if ad == 0 {
		goto g
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	F = Fn504(m, n, af)
	a = m.M
	if F != -1 {
		goto l
	}
	ag = Fn4116(m)
	a = m.M
	if ag != 0 {
		i = ae
		goto e
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = F
	i = 1
e:
	m.G0 = h + 16
	if i == 0 {
		d = C
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	al = 0
	G = c + 32
	am = m.G0
	H = 16
	o = am - H
	m.G0 = o
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	ao = Fn5017(m, an, 16808473, 16891897, G)
	a = m.M
	m.G0 = o + H
	if ao < 0 {
		d = al
		goto a
	}
	if j < 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 3
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn4102(m, ap, 17031421, c+16)
	a = m.M
	d = aq
a:
	m.G0 = c + 48
	return d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	g = 0
	if l1 == g {
		l = g
		goto f
	}
	if uint32(l2) < 2 {
		A = l1
		B = g
		goto j
	}
	l = g
	goto f
h:
	K = 0
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn1557(m, K)
	a = m.M
	if b == K {
		goto b
	}
	k = r + 3740
	if q != -1 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if k == L {
		goto o
	}
	s = L
p:
	N = s + 8
	if N == b {
		goto q
	}
	ax = Fn1566(m, b, N)
	a = m.M
	if ax != 0 {
		goto c
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if k != O {
		s = O
		goto p
	}
o:
	t = r + 3756
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == P {
		goto r
	}
	u = P
s:
	Q = u + 8
	if Q == b {
		goto t
	}
	ay = Fn1566(m, b, Q)
	a = m.M
	if ay != 0 {
		goto c
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if t != R {
		u = R
		goto s
	}
r:
	v = r + 3772
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if v != S {
		goto u
	}
	f = b
d:
	d = f
	goto a
k:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	at = 0
	au = m.G0
	J = 16
	p = au - J
	m.G0 = p
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	aw = Fn5017(m, av, 16808473, 16891897, c)
	a = m.M
	m.G0 = p + J
	if aw < 0 {
		d = at
		goto a
	}
	q = I
	goto h
g:
	ah = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	ak = Fn4102(m, aj, 17045345, h)
	a = m.M
	i = ai
	goto e
m:
	if -2 < j {
		q = j
		goto h
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, as, 16909793)
	a = m.M
	d = ar
	goto a
b:
	f = 0
	goto d
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
	goto b
n:
	x = k + q<<4
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if x != V {
		goto v
	}
	f = b
	goto d
u:
	w = S
w:
	T = w + 8
	if T == b {
		goto x
	}
	az = Fn1566(m, b, T)
	a = m.M
	if az != 0 {
		goto c
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if v != U {
		w = U
		goto w
	}
	f = b
	goto d
v:
	y = V
y:
	W = y + 8
	if W == b {
		goto z
	}
	aA = Fn1566(m, b, W)
	a = m.M
	if aA != 0 {
		goto c
	}
z:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != X {
		y = X
		goto y
	}
	f = b
	goto d
}
func Fn5356(m *base.Module) {
	a := m.M
	var K, o, s, L, N, O, t, d, P, Q, u, f, b, v, g, R int32
	var S, w, p, h, T, x, U, V, W, q, i, X, y, Y, z, j int32
	var A, B, C, D, E, Z, aa, ab, ac, k, ad, F, ae, l, af, G int32
	var H, I, e, c, ag, J int32
	var ah, n, r int64
	_, _, _, _, _, _, _, _, _, _, _ = K, L, N, P, S, T, W, X, ad, af, ag
	K = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if o != 0 {
		goto d
	}
	s = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(s)
	if o != 0 {
		L = Fn4594(m, 20539832, -1, 1)
		a = m.M
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[116]))
	t = O + -1
	*(*int32)(unsafe.Add(a, _consts[116])) = t
	if t != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[117]))
	P = Fn4594(m, d, -1, 0)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, _consts[118]))
	if ah < 1 {
		goto a
	}
	Q = 0
	u = *(*int32)(unsafe.Add(a, _consts[119]))
	if u == Q {
		goto a
	}
	f = u
g:
	b = *(*int32)(unsafe.Add(a, uint32(f+20)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2360(m, f)
	a = m.M
	g = b + 4
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = Fn4594(m, R, -1, 0)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	T = base.B2i32(h == 1)
	if h == 1 {
		goto h
	}
	x = h
i:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	if h == 1 {
		goto j
	}
	Fn4610(m, p)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U < 1 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = Fn4594(m, V, -1, 0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	X = base.B2i32(i == 1)
	if i == 1 {
		goto m
	}
	y = i
n:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	if i == 1 {
		goto o
	}
	Fn4610(m, q)
	a = m.M
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < Y {
		goto l
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if z == 0 {
		goto p
	}
	j = z
q:
	A = j + 16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	D = j + 8
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == C {
		goto r
	}
	Z = Fn4124(m)
	a = m.M
	aa = Fn4046(m, E)
	a = m.M
	if -1 < aa {
		goto s
	}
	Fn4126(m)
	a = m.M
s:
	Fn4104(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
r:
	Fn2360(m, j)
	a = m.M
	if B != 0 {
		j = B
		goto q
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5121(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2360(m, b)
	a = m.M
	if v != 0 {
		f = v
		goto g
	}
a:
	ac = 0
	r = 0
	*(*int64)(unsafe.Add(a, _consts[120])) = r
	*(*int64)(unsafe.Add(a, _consts[118])) = r
	*(*int64)(unsafe.Add(a, _consts[117])) = r
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = base.B2i32(k == 1)
	if k == 1 {
		goto t
	}
	F = k
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	if k == 1 {
		goto v
	}
	Fn4610(m, d)
	a = m.M
v:
	Fn2360(m, d)
	a = m.M
f:
	ae = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	af = base.B2i32(l == 1)
	if l == 1 {
		goto w
	}
	G = l
x:
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(G)
	if l == 1 {
		goto b
	}
	H = 20539832
	I = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if I&1 == 0 {
		goto c
	}
	e = I
y:
	if e&2 == 0 {
		goto z
	}
	Fn4673(m, H, 1904, H)
	a = m.M
b:
	return
d:
	s = o
	goto e
h:
	x = w
	goto i
m:
	y = 0
	goto n
t:
	F = ac
	goto u
w:
	G = ae
	goto x
c:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto c
z:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	ag = base.B2i32(c == e&255)
	if c == e&255 {
		goto B
	}
	J = c
C:
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(J)
	if c == e&255 {
		goto b
	}
	if c&1 != 0 {
		e = c
		goto y
	}
	goto A
B:
	J = 0
	goto C
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, d, c, W, X, b, z, i, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, j, A, B, s, al, am, an, C, k, D, ao int32
	var t, l, ap, E, F, aq, n, ar, u, o, as, G, v, H, at, au int32
	var f, w, p, I, e, J, K, L, N, x, O, g, av, q, aw, P int32
	var ax, ay, az, aA, aB, aC, aD, aE, Q, R, h int32
	var aF, aG, y, r, aH, aI, aJ, aK, S, T, aL, U int64
	_, _, _, _, _, _, _, _, _, _ = W, ad, af, ak, am, ap, as, au, ax, aB
	V = m.G0
	d = V - 16
	m.G0 = d
	c = Fn2165(m, l1, 16947687)
	a = m.M
	if c != 0 {
		goto g
	}
	h = -1
a:
	m.G0 = d + 16
	return h
g:
	W = 0
	aF = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	X = m.G0
	b = X - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		goto h
	}
	i = 16993316
i:
	Y = Fn558(m, c)
	a = m.M
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = Fn1672(m, c, b+60)
	a = m.M
	if y != -1 {
		goto k
	}
	Z = Fn4116(m)
	a = m.M
	if Z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn4102(m, ac, 16982333, b+16)
	a = m.M
	j = ab
b:
	m.G0 = b + 64
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	s = -1
	if j == 0 {
		h = s
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, _consts[117]))
	am = Fn4594(m, al, -1, 0)
	a = m.M
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[119]))
	if C == an {
		goto l
	}
	k = C
m:
	aH = *(*int64)(unsafe.Add(a, uint32(k+8)))
	if aH == r {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D != 0 {
		k = D
		goto m
	}
l:
	ao = 0
	t = *(*int32)(unsafe.Add(a, _consts[117]))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = base.B2i32(l == 1)
	if l == 1 {
		goto o
	}
	E = l
p:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(E)
	if l == 1 {
		goto q
	}
	Fn4610(m, t)
	a = m.M
q:
	h = s
	goto a
h:
	i = z
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[18]))
	ak = Fn4102(m, aj, 16857006, b)
	a = m.M
	j = ai
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(d+8))) = y
	j = 1
	goto b
d:
	j = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4102(m, ae, 16982049, b+48)
	a = m.M
	goto d
k:
	if -1 < y {
		goto r
	}
	goto e
n:
	F = k + 16
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + n
	ar = 0
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	as = base.B2i32(o == n)
	if o == n {
		goto s
	}
	G = o
t:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
	if o == n {
		goto u
	}
	Fn4610(m, u)
	a = m.M
u:
	v = Fn2357(m, 8)
	a = m.M
	if v != 0 {
		goto v
	}
	H = 0
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	au = Fn5124(m, at, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	if f == H {
		goto c
	}
	aI = *(*int64)(unsafe.Add(a, uint32(f+8)))
	if aI == r {
		I = H
		e = f
		goto w
	}
	w = f
x:
	p = *(*int32)(unsafe.Add(a, uint32(w)))
	if p == 0 {
		goto c
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(p+8)))
	if aJ != r {
		w = p
		goto x
	}
	I = w
	e = p
w:
	J = e + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		goto y
	}
c:
	aE = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5123(m, aE)
	a = m.M
z:
	h = s
	goto a
o:
	E = ao
	goto p
s:
	G = ar
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(v))) = r
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = S
	T = -1
	*(*int64)(unsafe.Add(a, uint32(l2+Q))) = T
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if R == 0 {
		U = T
		goto A
	}
	aL = Fn4775(m, R)
	a = m.M
	U = aL
A:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 2184
	*(*int64)(unsafe.Add(a, uint32(l2+8))) = U
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = 2185
	h = 0
	goto a
y:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = L
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if e != f {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = N
C:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	aK = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[118])) = aK + -1
	O = e + 20
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	Fn2360(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn5123(m, av)
	a = m.M
	q = g + 4
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	P = 1
	ax = Fn5124(m, aw, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = x
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn5123(m, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az < P {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = Fn5124(m, aA, 1)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn5123(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < aD {
		goto E
	}
D:
	Fn5375(m, g)
	a = m.M
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = N
	goto C
}
func Fn5399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, h, s, t, f, c, g, i, u, v, w int32
	var j, x, y, z, k, A, l, B, d, C, e int32
	_, _ = r, t
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
		if h == 1 {
			f = 0
			if l1 < f {
				e = f
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
				g = c & 32
				switch int32(uint32(c)>>2)&7 + -1 {
				case 0:
					if g == 0 {
						v = *(*int32)(unsafe.Add(a, uint32(l2+28)))
						w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
						d = w
					} else {
						if c&64 != 0 {
							i = 20
						} else {
							i = 28
						}
						u = int32(*(*uint8)(unsafe.Add(a, uint32(l2+i))))
						d = u
					}
				case 1:
					if g == 0 {
						y = *(*int32)(unsafe.Add(a, uint32(l2+28)))
						z = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
						d = z
					} else {
						if c&64 != 0 {
							j = 20
						} else {
							j = 28
						}
						x = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
						d = x
					}
				default:
					if g == 0 {
						A = *(*int32)(unsafe.Add(a, uint32(l2+28)))
						l = A
					} else {
						if c&64 != 0 {
							k = 20
						} else {
							k = 28
						}
						l = l2 + k
					}
					B = *(*int32)(unsafe.Add(a, uint32(l)))
					d = B
				}
				C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				*(*int32)(unsafe.Add(a, uint32(C+l1<<2))) = d
				e = f
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
			s = *(*int32)(unsafe.Add(a, _consts[18]))
			t = Fn4102(m, s, 16942805, b+16)
			a = m.M
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		q = *(*int32)(unsafe.Add(a, _consts[18]))
		r = Fn4102(m, q, 16975960, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, au, s, av, d, f, aw, g, ax, ay, az, aA, aB, C, aC, aD int32
	var aE, aF, aG, D, aH, aI, E, l, t, aJ, aK, F, G, H, I, J int32
	var n, K, L, N, O, u, P, Q, o, j, aL, aM, b, e, aN, h int32
	var aO, aP, aQ, aR, aS, R, aT, aU, aV, aW, aX, S, aY, aZ, T, p int32
	var v, a0, a1, U, V, W, X, Y, q, Z, aa, ab, ac, w, ad, ae int32
	var r, k, a2, a3, c, af, ag, a4, a5, ah, a6, ai, x, a7, a8, y int32
	var a9, ba, aj, bb, ak, z, bc, bd, A, al, am, an, ao, ap, aq, ar int32
	var as, at, be, bf, i int32
	_, _, _, _, _, _, _, _ = aB, aG, aL, aM, aS, aX, a2, a3
	B = l1 << 1
	au = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if B <= au {
		goto d
	}
	s = 0
	av = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d = *(*int32)(unsafe.Add(a, uint32(av+l1<<3+-8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aw = m.G0
	g = aw - 32
	m.G0 = g
	ax = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&16 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	aB = Fn4102(m, aA, 16975259, g)
	a = m.M
	b = az
a:
	m.G0 = g + 32
	if b == 0 {
		i = s
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aN = m.G0
	h = aN - 32
	m.G0 = h
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	aS = Fn4102(m, aR, 16975259, h)
	a = m.M
	c = aQ
b:
	m.G0 = h + 32
	if c != 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		i = s
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag == 0 {
		goto e
	}
	i = s
c:
	return i
d:
	be = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+B<<2+-4)))
	i = bf
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if aC&16 == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(C+12)))
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = aD
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[18]))
		aG = Fn4102(m, aF, 16860788, g+16)
		a = m.M
		b = aE
		goto a
	}
	D = 20276568
	if d == D {
		aH = Fn3075(m, f)
		a = m.M
		b = aH
		goto a
	}
	if f == D {
		aI = Fn3075(m, d)
		a = m.M
		b = aI
		goto a
	}
	E = 8
	l = *(*int32)(unsafe.Add(a, uint32(d+E)))
	t = *(*int32)(unsafe.Add(a, uint32(f+E)))
	if !(l <= t^2147483647) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, aK, 16803190)
		a = m.M
		b = aJ
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if F&64 != 0 {
		n = 127
		goto o
	}
	G = 2
	H = int32(uint32(F)>>(uint(G)%32)) & 7
	if H == G {
		goto p
	}
	I = 1114111
q:
	if H == 1 {
		goto r
	}
	J = I
s:
	n = J
o:
	K = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if K&64 != 0 {
		Q = n
		goto t
	}
	L = 2
	N = int32(uint32(K)>>(uint(L)%32)) & 7
	if N == L {
		goto u
	}
	O = 1114111
v:
	if N == 1 {
		goto w
	}
	u = O
x:
	if uint32(u) < uint32(n) {
		goto y
	}
	P = u
z:
	Q = P
t:
	o = Fn3041(m, t+l, Q)
	a = m.M
	if o != 0 {
		goto A
	}
	b = 0
	goto a
p:
	I = 65535
	goto q
r:
	J = 255
	goto s
u:
	O = 65535
	goto v
w:
	u = 255
	goto x
y:
	P = n
	goto z
A:
	j = 0
	aL = Fn3042(m, o, j, d, j, l, j)
	a = m.M
	aM = Fn3042(m, o, l, f, j, t, j)
	a = m.M
	b = o
	goto a
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
	goto d
e:
	Fn2143(m, b)
	a = m.M
	return 0
n:
	if c == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+84)))
	if a5&33554432 == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ai = l2 + 8
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a6 <= x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = x + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(a7+x<<2))) = c
	y = 0
h:
	if y < 0 {
		goto E
	}
	if b == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+84)))
	if ba&33554432 == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 1
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ak = l2 + 8
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bb <= z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = z + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(bc+z<<2))) = b
	A = 0
j:
	if -1 < A {
		goto B
	}
E:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto k
	}
	Fn2143(m, c)
	a = m.M
k:
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		i = an
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		i = an
		goto c
	}
	goto e
m:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if aT&16 == 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(R+12)))
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = aU
		aV = 0
		aW = *(*int32)(unsafe.Add(a, _consts[18]))
		aX = Fn4102(m, aW, 16860788, h+16)
		a = m.M
		c = aV
		goto b
	}
	S = 20276568
	if e == S {
		aY = Fn3075(m, b)
		a = m.M
		c = aY
		goto b
	}
	if b == S {
		aZ = Fn3075(m, e)
		a = m.M
		c = aZ
		goto b
	}
	T = 8
	p = *(*int32)(unsafe.Add(a, uint32(e+T)))
	v = *(*int32)(unsafe.Add(a, uint32(b+T)))
	if !(p <= v^2147483647) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, a1, 16803190)
		a = m.M
		c = a0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if U&64 != 0 {
		q = 127
		goto H
	}
	V = 2
	W = int32(uint32(U)>>(uint(V)%32)) & 7
	if W == V {
		goto I
	}
	X = 1114111
J:
	if W == 1 {
		goto K
	}
	Y = X
L:
	q = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Z&64 != 0 {
		ae = q
		goto M
	}
	aa = 2
	ab = int32(uint32(Z)>>(uint(aa)%32)) & 7
	if ab == aa {
		goto N
	}
	ac = 1114111
O:
	if ab == 1 {
		goto P
	}
	w = ac
Q:
	if uint32(w) < uint32(q) {
		goto R
	}
	ad = w
S:
	ae = ad
M:
	r = Fn3041(m, v+p, ae)
	a = m.M
	if r != 0 {
		goto T
	}
	c = 0
	goto b
I:
	X = 65535
	goto J
K:
	Y = 255
	goto L
N:
	ac = 65535
	goto O
P:
	w = 255
	goto Q
R:
	ad = q
	goto S
T:
	k = 0
	a2 = Fn3042(m, r, k, e, k, p, k)
	a = m.M
	a3 = Fn3042(m, r, p, b, k, v, k)
	a = m.M
	c = r
	goto b
g:
	Fn4146(m, 16961758, 569)
	a = m.M
	y = -1
	goto h
D:
	a8 = Fn1565(m, l2, c)
	a = m.M
	y = a8
	goto h
i:
	Fn4146(m, 16961758, 569)
	a = m.M
	A = -1
	goto j
G:
	bd = Fn1565(m, l2, b)
	a = m.M
	A = bd
	goto j
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, k, l, G, H, I, e, n, f, g int32
	var J, K, o, c, p, q, r, s, i, t, L, u, N, j, v, O int32
	var P, h, w, x, d int32
	var y, z float64
	A = m.G0
	b = A - 32
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if B == 0 {
		goto b
	}
c:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, D, 16805737)
	a = m.M
	d = C
a:
	m.G0 = b + 32
	return d
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	k = l0 + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&256 != 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = l + -256
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, H, 16905224)
		a = m.M
		d = G
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if I == 0 {
		goto d
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0+32)))
	if base.F64_ne(y, float64(0)) != 0 {
		z = y
		goto e
	}
d:
	z = base.F64_div(float64(1), base.F64_convert_i64_s(base.I64_extend_i32_s(int32(1))*1000000000))
e:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = z
	e = 0
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	if g == n {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = K + -1
	Fn2196(m, g)
	a = m.M
	c = g
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | L&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	u = p + 3824
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	j = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == 0 {
		d = e
		goto a
	}
	v = 8
	O = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	P = Fn5617(m, O, 2369, b+v)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 0 {
		goto i
	}
	d = h
	goto a
j:
	j = n
	goto h
f:
	o = Fn4219(m, 20188816)
	a = m.M
	if o == 0 {
		goto j
	}
	c = o
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		d = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		d = e
		goto a
	}
	Fn2143(m, h)
	a = m.M
	d = e
	goto a
}
func Fn5637(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, l, n, z, g, e, o, A, f, B, p, C, h, i, D int32
	var q, j, r, s, c, E, d, t, u, v, w, x, k int32
	y = m.G0
	b = y - 16
	m.G0 = b
	l = l0 + 32
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if z == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		if g == -1 {
		} else {
			e = n + g
			o = e + 16
			A = *(*int32)(unsafe.Add(a, uint32(l0+36)))
			f = A - g + -9
			if uint32(f) < 4 {
				if f == 0 {
				} else {
					base.MemoryCopy(m, o, e+25, f)
				}
				p = l0 + 36
				C = *(*int32)(unsafe.Add(a, uint32(p)))
				*(*int32)(unsafe.Add(a, uint32(p))) = C + -9
			} else {
				B = 149
				*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(B)
				*(*int32)(unsafe.Add(a, uint32(e+21))) = 0
				*(*int32)(unsafe.Add(a, uint32(e+17))) = f
			}
			*(*int32)(unsafe.Add(a, uint32(l0+56))) = -1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	h = -1
	i = b + 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = Fn778(m, i, D)
	a = m.M
	if h < q {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = s
			if s != 0 {
			} else {
				Fn2143(m, j)
				a = m.M
			}
		}
	}
	if q < 0 {
		k = h
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if c == 0 {
			k = h
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			d = Fn861(m, E, c)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < t {
			} else {
				u = t + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = u
				if u != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
			if d == 0 {
			} else {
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
			if d != 0 {
				x = 0
			} else {
				x = -1
			}
			k = x
		}
	}
	m.G0 = b + 16
	return k
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, g, H, I, p, h, q, J, r, K, s, L, i, N, O int32
	var t, j, u, P, v, Q, w, R, k, l, x, y, z, A, c, n int32
	var S, T, U, B, C, e, D, V, f, o, E, F, d int32
	_ = U
	G = m.G0
	b = G - 16
	m.G0 = b
	g = -1
	if l1 == 20199788 {
		d = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 == 0 {
		goto b
	}
	p = 16966911
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q&64 == h {
		i = h
		goto c
	}
	J = Fn12684(m, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if J != r {
		i = h
		goto c
	}
	if q&32 == 0 {
		goto g
	}
	s = l0 + 20
h:
	L = Fn12674(m, s, p, r)
	a = m.M
	i = base.B2i32(L == 0)
c:
	if i != 0 {
		d = g
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 == 0 {
		goto b
	}
	t = 16966801
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == j {
		k = j
		goto d
	}
	P = Fn12684(m, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P != v {
		k = j
		goto d
	}
	if u&32 == 0 {
		goto i
	}
	w = l0 + 20
j:
	R = Fn12674(m, w, t, v)
	a = m.M
	k = base.B2i32(R == 0)
d:
	if k != 0 {
		d = g
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		y = l
		goto k
	}
	x = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	y = x
k:
	z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if z < 1 {
		f = l1
		o = y
		goto l
	}
	A = z
	c = l1
	n = 0
m:
	S = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	T = *(*int32)(unsafe.Add(a, uint32(S+n)))
	U = Fn2157(m, c, T, b+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto n
	}
	D = A + -1
	if D != 0 {
		A = D
		c = e
		n = n + 4
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = e
	o = V
l:
	if 1073741823 < o {
		goto f
	}
	E = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	Fn2143(m, f)
	a = m.M
f:
	if f != l2 {
		goto o
	}
	F = 0
p:
	d = F
a:
	m.G0 = b + 16
	return d
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = K
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	w = Q
	goto j
n:
	d = -1
	goto a
o:
	F = -1
	goto p
}
func Fn5798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, P, b, Q, y, f, z, q, A, R, S, T, d, U, V, W int32
	var j, X, B, C, D, E, Y, r, s, F, Z, k, G, H, aa, I int32
	var l, J, K, t, ab, L, ac, N, e, ad, c, ae, af, ag, ah, ai int32
	var n, aj, ak, u, al, am, v, O, g, o, w, an, ao, ap, aq, ar int32
	var as, h, p, at int32
	var i int64
	_, _, _ = am, ao, as
	x = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	if l3 == x {
		y = x
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	y = Q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	if l3 != 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if uint32(l2+-1) < 2 {
		q = l1
		goto j
	}
d:
	f = 0
	z = Fn4243(m, l1, l2, f, l3, 20444352, 1, 2, f, f, b+56)
	a = m.M
	if z == f {
		p = f
		goto b
	}
	q = z
j:
	A = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = Fn515(m, R, b+8, A)
	a = m.M
	if S != 0 {
		p = A
		goto b
	}
	if y+l2 != 1 {
		goto k
	}
	e = 0
e:
	ad = m.G0
	c = ad - 48
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = Fn2662(m, ae, 20443664)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ag != 0 {
		goto l
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4115(m, ai, 16948360)
	a = m.M
	h = ah
a:
	m.G0 = c + 48
	p = h
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at == 0 {
		goto m
	}
	Fn514(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return p
k:
	T = *(*int32)(unsafe.Add(a, uint32(q+4)))
	d = Fn506(m, T)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4146(m, 16961948, 714)
	a = m.M
f:
	I = -1
p:
	l = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	Fn2143(m, d)
	a = m.M
h:
	if l != -1 {
		e = l
		goto e
	}
n:
	t = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if L == t {
		N = t
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ac
q:
	if N != 0 {
		p = t
		goto b
	}
	e = -1
	goto e
o:
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&1 == 0 {
		W = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4115(m, W, 16952475)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(j)) {
		X = *(*int32)(unsafe.Add(a, uint32(d+12)))
		l = X * (1 - j&3)
		goto g
	}
	B = 3
	C = int32(uint32(j) >> (uint(B) % 32))
	D = j & B
	E = C<<2 + d
	Y = *(*int32)(unsafe.Add(a, uint32(E+8)))
	r = Y
	s = E + 4
	F = C + -1
r:
	if 3 < uint32(r) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	k = Z | r<<30
	G = F + -1
	if 0 < G {
		r = k
		s = s + -4
		F = G
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - D)
	goto g
c:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aa, 16803312)
	a = m.M
	goto f
s:
	if uint32(D) < 2 {
		goto c
	}
	H = -2147483648
	if k == H {
		I = H
		goto p
	}
	goto c
l:
	n = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if e < 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+16)))
	g = e
	o = aj
	w = ak
u:
	if o <= w-g {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + g
	ao = Fn4102(m, an, 17035087, c+32)
	a = m.M
	h = 0
	goto a
w:
	ar = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	as = Fn4102(m, ar, 16872610, c+16)
	a = m.M
	h = 0
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(u+e < 1) {
		al = *(*int32)(unsafe.Add(a, uint32(n+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		am = Fn4102(m, al, 16939151, c)
		a = m.M
		h = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16)))
	O = v + e
	if O <= -1 {
		goto w
	}
	g = O
	o = u
	w = v
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = Fn5781(m, l0, ap+g, n)
	a = m.M
	h = aq
	goto a
}
func Fn5916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, i, B, j, c, C, d, o, p, k, l, q, n, r, e, f int32
	var D, s, E, t, g, h, u, v, w, x, F, G int32
	var y, z, A, H, I, J, K int64
	_, _ = B, G
	if l5 == 0 {
		goto a
	}
	b = l5 << 3
	i = Fn2361(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	if i == 0 {
		goto b
	}
	B = base.B2i32(b == 0)
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, i, l1, b)
c:
	j = Fn2361(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = j
	if j == 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, j, l1, b)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l4) <= 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+C<<2)))
	if d < c {
		goto f
	}
	o = c
g:
	if c < d {
		goto h
	}
	p = c
i:
	z = base.I64_extend_i32_s(o)
	A = base.I64_extend_i32_s(p)
j:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = H + A
	l = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	I = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = I + z
	if l5 == 1 {
		goto a
	}
	q = 8
	n = l0
	r = l5 + -1
	e = k + q
	f = l + q
k:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	s = n + 4
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 2
	g = *(*int32)(unsafe.Add(a, uint32(l2+E<<(uint(t)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l2+D<<(uint(t)%32))))
	if h < g {
		goto l
	}
	u = h
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = J + base.I64_extend_i32_s(u)
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	if g < h {
		goto n
	}
	v = h
o:
	*(*int64)(unsafe.Add(a, uint32(f))) = K + base.I64_extend_i32_s(v)
	w = 8
	x = r + -1
	if x != 0 {
		n = s
		r = x
		e = e + w
		f = f + w
		goto k
	}
a:
	return 0
b:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn1131(m, F)
	a = m.M
	return -1
e:
	y = base.I64_extend_i32_s(c)
	z = y
	A = y
	goto j
f:
	o = d
	goto g
h:
	p = d
	goto i
l:
	u = g
	goto m
n:
	v = g
	goto o
}
func Fn6348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, k, L, l, f, q, n, r, N, h, s, c, g, t, O, d int32
	var o, P, Q, R, u, v, i, e, S, w, x, T, y, U, z, A int32
	var V, B, C, D, W, X, b, E, F, G, p, Y, H, Z, I, J int32
	var j int32
	_, _ = V, W
	K = m.G0
	k = K - 16
	m.G0 = k
	if l3 == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = L + l2
d:
	f = 0
	q = Fn4243(m, l1, l2, f, l3, 20459380, 1, 2, f, f, k+8)
	a = m.M
	if q == f {
		j = f
		goto b
	}
	n = q
	r = l
j:
	if r == 1 {
		h = 20199788
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+4)))
	h = N
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if s == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
l:
	O = m.G0
	d = O - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o == 20194384 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if P&536870912 != 0 {
		goto c
	}
	Q = Fn2626(m, o, 20194384)
	a = m.M
	if Q != 0 {
		goto c
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	b = 0
a:
	m.G0 = d + 16
	if b == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	if b != 0 {
		j = b
		goto b
	}
	p = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if H == p {
		I = p
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = Z
m:
	if I != 0 {
		j = p
		goto b
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
n:
	j = h
b:
	m.G0 = k + 16
	return j
i:
	if l1 == 0 {
		l = l2
		goto d
	}
	if 2 <= uint32(l2+-1) {
		l = l2
		goto d
	}
	n = l1
	r = l2
	goto j
c:
	R = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if R != 20226624 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if u != -1 {
		D = u
		goto h
	}
o:
	v = Fn2164(m, g)
	a = m.M
	if v != -1 {
		D = v
		goto h
	}
	i = 0
	e = Fn4124(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	if S == w {
		goto p
	}
	Fn4104(m, e)
	a = m.M
	b = i
	goto a
h:
	W = Fn1780(m, c, g, D, d+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = X
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x != 20194384 {
		goto q
	}
	z = 17038132
	A = w
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	V = Fn4102(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		b = i
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		b = i
		goto a
	}
	Fn2143(m, e)
	a = m.M
	b = i
	goto a
q:
	T = Fn2626(m, x, 20194384)
	a = m.M
	if T != 0 {
		goto s
	}
	y = 17038173
t:
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	z = y
	A = U
	goto r
s:
	y = 17038132
	goto t
}
func Fn6495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, j, i, w, b, P, Q, x, R, S, c, k, T, U, l, y int32
	var n, z, V, o, A, W, d, X, Y, B, Z, aa, e, p, ab, ac int32
	var q, C, r, D, s, t, E, ad, F, f, ae, af, G, ag, ah, g int32
	var u, ai, aj, v, H, I, J, ak, K, L, N, h int32
	if !(1 <= l3) {
		return 0
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l3
	i = O
k:
	w = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	b = w & 255
	if w < 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(P) < uint32(b) {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	x = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < Q-x {
		c = x
		goto d
	}
m:
	R = Fn2995(m, l4, 1, b)
	a = m.M
	if 0 <= R {
		goto n
	}
	y = -1
o:
	if y < 0 {
		goto c
	}
	I = 1
	J = -1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = ak + I
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	L = 0
	N = j + J
	if L < N {
		j = N
		i = K
		goto k
	}
	h = L
a:
	return h
e:
	I = 2
	J = -2
	goto p
c:
	h = -4
	goto a
l:
	if j != 1 {
		goto q
	}
	return -2
d:
	k = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch T + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k+c<<2))) = b
	l = c
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = l + 1
	y = 0
	goto o
n:
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	c = S
	goto d
s:
	*(*uint16)(unsafe.Add(a, uint32(k+c<<1))) = uint16(b)
	l = c
	goto f
r:
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(b)
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = U
	goto f
q:
	n = b & 127 << 3
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	if z == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	o = V ^ 128
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))))
	if uint32(o) < uint32(A) {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[125]))))
	if uint32(W) < uint32(o) {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(z+(o-A)<<1))))
	if d == 65534 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(X) < uint32(d) {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	B = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < Y-B {
		e = B
		goto g
	}
t:
	Z = Fn2995(m, l4, 1, d)
	a = m.M
	if 0 <= Z {
		goto u
	}
	C = -1
v:
	if C < 0 {
		goto c
	}
	goto e
b:
	r = b << 3
	D = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	if D != 0 {
		goto w
	}
	return 1
g:
	p = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ab + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+e<<2))) = d
	q = e
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = q + 1
	C = 0
	goto v
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = aa
	goto g
y:
	*(*uint16)(unsafe.Add(a, uint32(p+e<<1))) = uint16(d)
	q = e
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(p+e))) = uint8(d)
	ac = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = ac
	goto h
w:
	s = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i+s))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[127]))))
	if uint32(t) < uint32(E) {
		h = s
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[128]))))
	if uint32(ad) < uint32(t) {
		h = s
		goto a
	}
	F = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D+(t-E)<<(uint(F)%32)))))
	if f == 65534 {
		h = F
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ae) < uint32(f) {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < af-G {
		g = G
		goto i
	}
z:
	ag = Fn2995(m, l4, 1, f)
	a = m.M
	if 0 <= ag {
		goto A
	}
	H = -1
B:
	if 0 <= H {
		goto e
	}
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ai + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+g<<2))) = f
	v = g
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = v + 1
	H = 0
	goto B
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = ah
	goto i
D:
	*(*uint16)(unsafe.Add(a, uint32(u+g<<1))) = uint16(f)
	v = g
	goto j
C:
	*(*uint8)(unsafe.Add(a, uint32(u+g))) = uint8(f)
	aj = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	v = aj
	goto j
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, k, j, v, b, O, P, w, Q, R, c, l, S, T, n, x int32
	var d, y, o, z, U, e, V, W, A, X, Y, f, p, Z, aa, q int32
	var B, C, r, s, D, ab, E, g, ac, ad, F, ae, af, h, t, ag int32
	var ah, u, G, H, I, ai, J, K, L, i int32
	if !(1 <= l3) {
		return 0
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = l3
	j = N
k:
	v = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	b = v & 255
	if v < 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(O) < uint32(b) {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < P-w {
		c = w
		goto d
	}
m:
	Q = Fn2995(m, l4, 1, b)
	a = m.M
	if 0 <= Q {
		goto n
	}
	x = -1
o:
	if x < 0 {
		goto c
	}
	H = 1
	I = -1
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ai + H
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = 0
	L = k + I
	if K < L {
		k = L
		j = J
		goto k
	}
	i = K
a:
	return i
e:
	H = 2
	I = -2
	goto p
c:
	i = -4
	goto a
l:
	if k != 1 {
		goto q
	}
	return -2
d:
	l = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch S + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l+c<<2))) = b
	n = c
f:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = n + 1
	x = 0
	goto o
n:
	R = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	c = R
	goto d
s:
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1))) = uint16(b)
	n = c
	goto f
r:
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(b)
	T = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = T
	goto f
q:
	d = b << 3
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	if y == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
	if uint32(o) < uint32(z) {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))))
	if uint32(U) < uint32(o) {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(y+(o-z)<<1))))
	if e == 65534 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(V) < uint32(e) {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	A = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < W-A {
		f = A
		goto g
	}
t:
	X = Fn2995(m, l4, 1, e)
	a = m.M
	if 0 <= X {
		goto u
	}
	B = -1
v:
	if B < 0 {
		goto c
	}
	goto e
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	if C != 0 {
		goto w
	}
	return 1
g:
	p = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch Z + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = e
	q = f
h:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = q + 1
	B = 0
	goto v
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = Y
	goto g
y:
	*(*uint16)(unsafe.Add(a, uint32(p+f<<1))) = uint16(e)
	q = f
	goto h
x:
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(e)
	aa = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = aa
	goto h
w:
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
	if uint32(s) < uint32(D) {
		i = r
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	if uint32(ab) < uint32(s) {
		i = r
		goto a
	}
	E = 1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(C+(s-D)<<(uint(E)%32)))))
	if g == 65534 {
		i = E
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ac) < uint32(g) {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	F = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ad-F {
		h = F
		goto i
	}
z:
	ae = Fn2995(m, l4, 1, g)
	a = m.M
	if 0 <= ae {
		goto A
	}
	G = -1
B:
	if 0 <= G {
		goto e
	}
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ag + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+h<<2))) = g
	u = h
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = u + 1
	G = 0
	goto B
A:
	af = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = af
	goto i
D:
	*(*uint16)(unsafe.Add(a, uint32(t+h<<1))) = uint16(g)
	u = h
	goto j
C:
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(g)
	ah = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = ah
	goto j
}
func Fn6529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, j, k, d, l, n, t, u, v, f, o, w, x, g, y int32
	var e, h, z, A, p, q, B, i, r, C, c int32
	var D int64
	s = m.G0
	b = s - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j == 0 {
		goto c
	}
	k = Fn3113(m, j, b+28)
	a = m.M
	if k != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = b + 64
	return c
b:
	r = b + 32
	D = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(r+i))) = D
	C = Fn1660(m, r, i+8, 1, 0)
	a = m.M
	c = C
	goto a
c:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(B)
	i = 1
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < 9 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	n = 8
	t = *(*int32)(unsafe.Add(a, uint32(l+n)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = 16930250
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	x = m.G0
	g = x - f
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn867(m, y, w, 16836840, b)
	a = m.M
	m.G0 = g + f
	if e == 0 {
		c = o
		goto a
	}
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, A, z, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		c = h
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		c = h
		goto a
	}
	Fn2143(m, e)
	a = m.M
	c = h
	goto a
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d)
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, b+32|1, k, d)
f:
	i = d + 1
	goto b
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f, z, A, d, B, j, C, k, l, D, E, g, F, n, b int32
	var e, o, p, q, h, G, H, I, r, s, J, i, t, u, v, w int32
	var x, c int32
	y = m.G0
	f = y - 16
	m.G0 = f
	z = 515
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(z)
	if uint32(l2+-1) < 2 {
		goto b
	}
	A = Fn4244(m, 16866427, l2, 1, 2)
	a = m.M
	if A != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = f + 16
	return c
b:
	d = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn1321(m, B)
	a = m.M
	if j < d {
		c = d
		goto a
	}
	if l2 < 2 {
		n = 515
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = 0
	l = Fn1664(m, C, f+14, 2, 31)
	a = m.M
	if l < k {
		g = k
		goto c
	}
	if uint32(l) < 3 {
		g = 1
		goto c
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, E, 16789440)
	a = m.M
	g = D
c:
	if g == 0 {
		c = d
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	n = F
g:
	b = Fn1647(m, j)
	a = m.M
	if b == 0 {
		c = d
		goto a
	}
	e = Fn1647(m, n)
	a = m.M
	if e != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = d
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = d
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(q+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if G&32 != 0 {
		goto i
	}
	if h == 20194384 {
		goto j
	}
	H = Fn2626(m, h, 20194384)
	a = m.M
	if H == 0 {
		goto k
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, I, 16792923)
	a = m.M
	i = -1
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto f
	}
	Fn2143(m, e)
	a = m.M
f:
	x = 0
	if i < x {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	c = 20199788
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
m:
	J = Fn1791(m, q, b, e)
	a = m.M
	i = J
	goto d
k:
	Fn4146(m, 16961811, 2799)
	a = m.M
	i = -1
	goto d
}
func Fn6781(m *base.Module) {
	a := m.M
	var k, h, l, n, c, o, p, q, r, d, s, t, u, v, e, w int32
	var x, y, z, f, A, B, C, D, g, E, b, i, j int32
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	if k == 0 {
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[136])) = h
		l = *(*int32)(unsafe.Add(a, _consts[137]))
		if l == h {
		} else {
			n = 0
			*(*int32)(unsafe.Add(a, _consts[137])) = n
			c = *(*int32)(unsafe.Add(a, _consts[138]))
			o = *(*int32)(unsafe.Add(a, _consts[139]))
			if uint32(c) < 65 {
				switch c + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[52])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[140]))) = o
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = 28
			}
		}
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[141]))
		if q == p {
		} else {
			r = 0
			*(*int32)(unsafe.Add(a, _consts[141])) = r
			d = *(*int32)(unsafe.Add(a, _consts[142]))
			s = *(*int32)(unsafe.Add(a, _consts[143]))
			if uint32(d) < 65 {
				switch d + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[52])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[140]))) = s
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = 28
			}
		}
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[144]))
		if u == t {
		} else {
			v = 0
			*(*int32)(unsafe.Add(a, _consts[144])) = v
			e = *(*int32)(unsafe.Add(a, _consts[145]))
			w = *(*int32)(unsafe.Add(a, _consts[146]))
			if uint32(e) < 65 {
				switch e + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[52])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[140]))) = w
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = 28
			}
		}
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[147]))
		if y == x {
		} else {
			z = 0
			*(*int32)(unsafe.Add(a, _consts[147])) = z
			f = *(*int32)(unsafe.Add(a, _consts[148]))
			A = *(*int32)(unsafe.Add(a, _consts[149]))
			if uint32(f) < 65 {
				switch f + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[52])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[140]))) = A
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = 28
			}
		}
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[150]))
		if C == B {
		} else {
			D = 0
			*(*int32)(unsafe.Add(a, _consts[150])) = D
			g = *(*int32)(unsafe.Add(a, _consts[151]))
			E = *(*int32)(unsafe.Add(a, _consts[152]))
			if uint32(g) < 65 {
				switch g + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[52])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[140]))) = E
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = 28
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[153]))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[153])) = 0
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6796(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, o, p, q, r, s, t, u, f, b, v, w, g, d int32
	var h, i, j, k, x, y, e int32
	_ = y
	l = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	if o == l0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[142]))
	if p == l0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q == l0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	if r == l0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	if s == l0 {
		goto a
	}
	if 4294967232 <= uint32(l0+-65) {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, u, 16930881)
	a = m.M
	e = t
b:
	m.G0 = c + 16
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	y = Fn4102(m, x, 16956541, c)
	a = m.M
	e = l
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[154]))
	if f == 0 {
		e = 20151784
		goto b
	}
	b = f + l0<<5
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto f
	}
	j = 0
g:
	if j != 0 {
		goto h
	}
	k = 20151784
i:
	e = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if uint32(l0) < 65 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
d:
	g = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	j = 1
	goto g
j:
	switch l0 + -9 {
	case 0, 10:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[140]))) = w
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	goto d
h:
	k = 20151768
	goto i
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, b int32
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
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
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
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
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
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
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
	s = *(*int32)(unsafe.Add(a, uint32(c+32)))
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
	u = *(*int32)(unsafe.Add(a, uint32(c+36)))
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
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, e, k, f, g, l, n, o, h, p, w, q, i, j, x int32
	var y, z, A, B, C, r, D, b, E, s, F, t, G, H, u, I int32
	var J, K, d int32
	_ = B
	v = m.G0
	c = v - 16
	m.G0 = c
	if l2 == 20199788 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 20475616 {
		goto a
	}
	k = 20475616
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto e
	}
	g = e
f:
	if g != k {
		goto g
	}
	j = 1
d:
	if j != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = Fn4102(m, A, 17048004, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, C, 16901318)
	a = m.M
	d = z
b:
	m.G0 = c + 16
	return d
a:
	r = base.B2i32(l2 != 20199788)
	D = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto b
c:
	j = i
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if o < 1 {
		i = n
		goto c
	}
	h = f + 16
	p = o
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w == k {
		goto j
	}
	q = p + -1
	if q == 0 {
		i = n
		goto c
	}
	h = h + 4
	p = q
	goto i
k:
	i = 0
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if l != 0 {
		g = l
		goto f
	}
	goto k
j:
	j = 1
	goto d
h:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	*(*uint16)(unsafe.Add(a, uint32(b+17))) = uint16(E)
	s = l1 + 16
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b+13))) = F
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if l2 == 20199788 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if !(-1 < G) {
		H = 1
		*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(H)
		u = b + 13
		I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		J = I ^ 128
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(J)
		d = b
		goto b
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b+19))) = uint8(K)
	d = b
	goto b
}
func Fn7057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, e, l, n, g, h, o, p, q, r, s, t, f, u, d int32
	var i, j, b int32
	_ = s
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 != 0 {
		goto c
	}
	if e != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if n != 0 {
		goto a
	}
	g = 20475452
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	if 1073741823 < h {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = h + 1
	b = g
b:
	m.G0 = c + 16
	return b
a:
	if l1 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	if l0 == t {
		b = 20475452
		goto b
	}
f:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 20479968, f)
	a = m.M
	if d == f {
		b = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
d:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l1
	b = d
	goto b
c:
	if e != -1 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if !(p < 1) {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn4102(m, r, 16981442, c)
	a = m.M
	b = q
	goto b
h:
	if 4294967293 < uint32(e+-1) {
		goto a
	}
	goto e
	goto e
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, e, k, f, g, l, n, o, h, p, v, q, i, j, w int32
	var x, y, z, A, B, r, C, b, D, s, E, F, t, G, H, I int32
	var d int32
	var J int64
	_ = A
	u = m.G0
	c = u - 16
	m.G0 = c
	if l2 == 20199788 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 20475616 {
		goto a
	}
	k = 20475616
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto e
	}
	g = e
f:
	if g != k {
		goto g
	}
	j = 1
d:
	if j != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = Fn4102(m, z, 17048004, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, B, 16901318)
	a = m.M
	d = y
b:
	m.G0 = c + 16
	return d
a:
	r = base.B2i32(l2 != 20199788)
	C = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto b
c:
	j = i
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if o < 1 {
		i = n
		goto c
	}
	h = f + 16
	p = o
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == k {
		goto j
	}
	q = p + -1
	if q == 0 {
		i = n
		goto c
	}
	h = h + 4
	p = q
	goto i
k:
	i = 0
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if l != 0 {
		g = l
		goto f
	}
	goto k
j:
	j = 1
	goto d
h:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1+24))))
	*(*uint16)(unsafe.Add(a, uint32(b+21))) = uint16(D)
	J = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b+13))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	if l2 == 20199788 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
l:
	E = int32(*(*int8)(unsafe.Add(a, uint32(l1+18))))
	if !(-1 < E) {
		F = 1
		*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(F)
		t = b + 15
		G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		H = G ^ 128
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(H)
		d = b
		goto b
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b+23))) = uint8(I)
	d = b
	goto b
}
func Fn7078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, b, t, c, l, Z, u, v, g, w, x, h, y, z, A int32
	var B, n, aa, d, ab, ac, ad, o, ae, C, af, D, i, E, F, ag int32
	var j, ah, ai, aj, ak, G, H, I, p, al, J, am, K, L, N, O int32
	var an, P, ao, q, e, ap, Q, R, S, f int32
	var T, r, U, k, s, V, W, aq, ar, as int64
	_, _ = ad, ak
	X = 0
	Y = m.G0
	b = Y - 112
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	c = Fn3051(m, 17022406)
	a = m.M
	if c != 0 {
		goto h
	}
	A = -1
i:
	if A != 0 {
		f = X
		goto a
	}
	B = 0
	n = b + 56
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = Fn12323(m, 20131428, d)
	a = m.M
	if ab == B {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[110]))
	ad = Fn4140(m, ac)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	C = -1
l:
	m.G0 = d + 16
	if C < 0 {
		f = B
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	af = m.G0
	D = 16
	i = af - D
	m.G0 = i
	Fn4878(m, aq, i+8, b+44, 2)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ar
	m.G0 = i + D
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	F = 0
	as = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ag = m.G0
	j = ag - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = as
	ah = Fn12519(m, j+8, b+64)
	a = m.M
	if ah != 0 {
		G = F
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
n:
	aj = *(*int32)(unsafe.Add(a, _consts[110]))
	ak = Fn4140(m, aj)
	a = m.M
	G = -1
m:
	m.G0 = j + 16
	if G != 0 {
		f = F
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = 59
	if H < I {
		goto o
	}
	p = I
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	J = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = am + 1900
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l0 != 20479068 {
		goto q
	}
	an = Fn6953(m, K, J, O, N, L, p, E, 20199788, 0, 20479068)
	a = m.M
	f = an
a:
	m.G0 = b + 112
	return f
h:
	l = 0
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	if t != 0 {
		goto r
	}
	u = Z
s:
	v = 0
	g = Fn3415(m, c, u, 1, v, v)
	a = m.M
	if g != 0 {
		goto t
	}
	h = -1
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	A = h
	goto i
t:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		h = l
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		h = l
		goto b
	}
	Fn2143(m, g)
	a = m.M
	h = l
	goto b
r:
	u = t
	goto s
j:
	T = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	U = r + 9223372036
	if uint64(U) < 18446744073 {
		goto u
	}
	k = r>>63 ^ T
v:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = base.I64_extend_i32_s(o)
	if o < 1 {
		goto w
	}
	if s^9223372036854775807 < k {
		W = T
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(n))) = k + s
	if 18446744073 <= uint64(U) {
		goto f
	}
	C = 0
	goto l
u:
	k = r * 1000000000
	goto v
f:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ae, 16803517)
	a = m.M
	goto k
d:
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	goto f
w:
	if o == 0 {
		goto e
	}
	V = int64(-9223372036854775807 - 1)
	if V-s <= k {
		goto e
	}
	W = V
	goto d
o:
	p = H
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 20199788
	*(*int32)(unsafe.Add(a, uint32(b+24))) = E
	*(*int32)(unsafe.Add(a, uint32(b+20))) = p
	P = 16
	*(*int32)(unsafe.Add(a, uint32(b+P))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ao = m.G0
	q = ao - P
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	e = Fn4650(m, 16985782, b)
	a = m.M
	if e != 0 {
		goto x
	}
	S = 0
y:
	m.G0 = q + 16
	f = S
	goto a
x:
	ap = Fn860(m, l0, e, 0)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto g
	}
	Fn2143(m, e)
	a = m.M
g:
	S = ap
	goto y
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4244(m, 16935195, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 20199788 {
		goto h
	}
	w = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935195
	V = Fn4102(m, S, 16849158, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20199788 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3113(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, 16868217)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3096(m, i, u, -1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16891808
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4647(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20199788
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 20199788 {
		goto o
	}
	J = 16921210
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935195
	aj = Fn4102(m, ag, 16849158, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn4648(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4244(m, 16935229, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 20199788 {
		goto h
	}
	w = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935229
	V = Fn4102(m, S, 16849158, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20199788 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3113(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, 16868217)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3096(m, i, u, 1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16891808
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4647(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20199788
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 20199788 {
		goto o
	}
	J = 16921210
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935229
	aj = Fn4102(m, ag, 16849158, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn4648(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4244(m, 16935212, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 20199788 {
		goto h
	}
	w = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935212
	V = Fn4102(m, S, 16849158, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20199788 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3113(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, 16868217)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3097(m, i, u, -1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16891808
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4647(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20199788
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 20199788 {
		goto o
	}
	J = 16921210
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935212
	aj = Fn4102(m, ag, 16849158, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn4648(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, d, O, i, P, Q, R, e, S, T, U, w, V, x, j, W int32
	var X, b, Y, l, Z, n, aa, y, o, ab, r, g, z, A, B, C int32
	var s, D, E, F, t, G, H, ac, k, I, ad, ae, af, f, ag, ah int32
	var ai, J, aj, u, K, ak, L, v, al, c, p, am, an, ao, q, h int32
	_, _ = V, aj
	N = m.G0
	d = N - 16
	m.G0 = d
	if uint32(l2+-1) < 2 {
		goto f
	}
	O = Fn4244(m, 16935246, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto f
	}
	h = 0
a:
	m.G0 = d + 16
	return h
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto g
	}
	R = m.G0
	e = R - 16
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	if i != 20199788 {
		goto h
	}
	w = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935246
	V = Fn4102(m, S, 16849158, e)
	a = m.M
	m.G0 = e + 16
	h = 0
	goto a
g:
	x = 0
	if l2 < 2 {
		u = x
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20199788 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3113(m, j, d+12)
	a = m.M
	if b == 0 {
		goto k
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto l
	}
	I = b - b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I == ad {
		u = b
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, 16868217)
	a = m.M
k:
	h = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	w = U
	goto i
d:
	K = Fn3097(m, i, u, 1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16891808
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn4647(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20199788
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if j != 20199788 {
		goto o
	}
	J = 16921210
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935246
	aj = Fn4102(m, ag, 16849158, f)
	a = m.M
	m.G0 = f + 16
	h = 0
	goto a
c:
	I = k - b
	goto m
b:
	z = g + -5
	A = g + -4
q:
	B = 4
	C = z + B
	s = A + B
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = s
		goto q
	}
	F = C
	t = s
r:
	G = 1
	H = F + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 0 {
		F = H
		t = t + G
		goto r
	}
	k = H
	goto c
l:
	l = b + 1
	if l&3 == 0 {
		g = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		k = l
		goto c
	}
	n = b + 2
	if n&3 == 0 {
		g = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aa == 0 {
		k = n
		goto c
	}
	y = 3
	o = b + y
	if o&y == 0 {
		g = o
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		k = o
		goto c
	}
	r = b + 4
	if r&3 != 0 {
		k = r
		goto c
	}
	g = r
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	J = ai
	goto p
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if p == 1 {
		an = Fn4648(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, q, r, g, b, s, t, i, u, f, j, k, c, d, v int32
	var w, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if l1 == 0 {
		goto c
	}
	h = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&h == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g < 1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if b != 0 {
		goto g
	}
	i = 0
h:
	if b == 20199788 {
		goto d
	}
	if i != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, u, 16920662)
	a = m.M
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = d
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto e
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	if e == 0 {
		goto b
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
	return w
i:
	if b != 0 {
		goto j
	}
	c = f
	d = 0
	goto a
c:
	c = 20310604
	d = 0
	goto a
f:
	j = Fn568(m, l1, 1, g)
	a = m.M
	if j == 0 {
		goto k
	}
	c = j
	d = 0
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+64)))
	i = base.B2i32(t != 0)
	goto h
d:
	f = Fn568(m, l1, 1, g)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
k:
	return -1
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = f
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	c = f
	d = b
	goto a
}
func Fn7236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, d, b, z, Z, l, aa, o, p, ab, ac, A, e, B, s, C int32
	var D, E, q, ad, ae, t, F, G, H, I, J, K, u, L, af, N int32
	var ag, f, v, ah, ai, O, P, aj, h, Q, ak, al, R, w, am, n int32
	var i, an, c, r, ao, x, S, ap, aq, ar, T, U, y, V, as, at int32
	var g, j, au, W, X, av, k int32
	_, _, _, _, _ = ap, aq, as, at, au
	Y = m.G0
	d = Y - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b == 0 {
		goto f
	}
	if b != 20199788 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	z = 1
	Z = m.G0
	l = Z - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	aa = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if p == aa {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = ac + -1
	Fn2196(m, p)
	a = m.M
	e = p
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	B = z
	s = e + 16
	C = 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D + 4
	E = 1
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	if C&E != 0 {
		t = E
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+85))))
	t = int32(uint32(ae&64) >> 6)
k:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	G = B + -1
	if G != 0 {
		B = G
		s = s + 4
		C = t
		goto j
	}
	if t == 0 {
		f = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	u = e + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	L = e + -4
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | af&3
	N = H + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	f = e
c:
	m.G0 = l + 16
	if f != 0 {
		goto m
	}
	k = 0
b:
	m.G0 = d + 16
	return k
g:
	aj = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(Q+85))))
	if ak&8 == aj {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	R = *(*int32)(unsafe.Add(a, uint32(b+al)))
	if R != 0 {
		goto o
	}
n:
	w = 0
	am = Fn849(m, h, b, w, w, w)
	a = m.M
	j = am
p:
	if j != 0 {
		goto q
	}
	k = 0
	goto b
m:
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, ai, ah, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		k = v
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		k = v
		goto b
	}
	Fn2143(m, f)
	a = m.M
	k = v
	goto b
r:
	f = 0
	goto c
h:
	A = Fn4221(m, 20217248, z)
	a = m.M
	if A != 0 {
		e = A
		goto i
	}
	goto r
o:
	n = 0
	i = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, n, n, n)
	a = m.M
	an = m.G0
	c = an - 64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto s
	}
	if r == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ao != 0 {
		g = 0
		goto a
	}
t:
	x = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	ap = Fn4107(m, h, S, 16879879, c+16)
	a = m.M
	g = x
a:
	m.G0 = c + 64
	j = g
	goto p
s:
	if r == 0 {
		g = i
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ar == 0 {
		g = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	as = Fn4132(m, h, V, 16797469, c+48)
	a = m.M
	g = y
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aq = Fn4107(m, h, S, 16879833, c)
	a = m.M
	g = x
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	at = Fn4132(m, h, V, 16797426, c+32)
	a = m.M
	g = y
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	au = Fn1838(m, l0, l1, j, d+12, 1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto e
	}
	Fn2143(m, j)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = av
	goto b
}
func Fn7274(m *base.Module, l0 int32) {
	a := m.M
	var u, v, d, w, f, g, e, x, h, i, j, k, l, y, n, z int32
	var o, A, B, b, C, p, c, q, r, D, s, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto c
	}
	Fn2148(m, l0)
	a = m.M
d:
	g = -4
	e = l0 + g
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	h = x & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = 4
	l = j + k
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y&3 | h
	n = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	o = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C == n {
		goto e
	}
	Fn3366(m, l0)
	a = m.M
e:
	p = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
b:
	D = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		Fn2143(m, b)
		a = m.M
		return
	}
a:
	return
c:
	v = Fn2149(m, l0)
	a = m.M
	if -1 < v {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if w&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	goto a
}
func Fn7431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, s, g, b, t, u, v, w, h, i, j, k, l, n, x int32
	var y, o, c, z, A, B, C, e, p, q, d int32
	_, _ = t, z
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, s, 16801249)
		a = m.M
		return r
	}
	g = 20293584
	b = Fn2166(m, f, g)
	a = m.M
	if b == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[14]))
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, v, u, g)
		a = m.M
		return 0
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn864(m, w, b)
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
	Fn2143(m, b)
	a = m.M
b:
	if h != 20151784 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[159])) = l
	if l != 0 {
		goto c
	}
	Fn2143(m, 20151784)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, y, 16801249)
	a = m.M
	return x
a:
	return d
d:
	o = 20293584
	c = Fn2166(m, n, o)
	a = m.M
	if c == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[14]))
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, B, A, o)
		a = m.M
		return 0
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn864(m, C, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		d = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		d = e
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = e
	goto a
}
func Fn7452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, R, S, T, u, v, U, V, w, W, x, y, z, X int32
	var Y, A, Z, B, C, D, aa, ab, E, ac, F, G, q, ad, c, h int32
	var ae, af, ag, i, H, I, J, r, ah, d, j, ai, aj, ak, k, K int32
	var L, s, al, e, l, am, an, ao, n, N, O, t, ap, f, o, aq int32
	var ar, as, p, g int32
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != 0 {
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
		switch int32(uint32(T)>>2) & 7 {
		default:
			g = 20199788
		case 1:
			u = 17054553
			v = Fn12684(m, u)
			a = m.M
			if -1 < v {
				w = 0
				W = Fn3049(m, u, v, 1, w, w)
				a = m.M
				x = W
			} else {
				U = 0
				V = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4115(m, V, 16901505)
				a = m.M
				x = U
			}
			g = x
		case 2:
			y = 17064828
			z = Fn12684(m, y)
			a = m.M
			if -1 < z {
				A = 0
				Z = Fn3049(m, y, z, 1, A, A)
				a = m.M
				B = Z
			} else {
				X = 0
				Y = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4115(m, Y, 16901505)
				a = m.M
				B = X
			}
			g = B
		case 3:
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17064828
			*(*int32)(unsafe.Add(a, uint32(b))) = 17054553
			G = 16809665
			q = 0
			ad = m.G0
			c = ad - 16
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c))) = b
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
			h = Fn4647(m, G, q)
			a = m.M
			if h < q {
				i = q
			} else {
				if h != 0 {
					ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
					if h != 1 {
						ag = Fn4649(m, c+8, c+4, 0, h)
						a = m.M
						i = ag
					} else {
						af = Fn4648(m, c+8, c+4)
						a = m.M
						i = af
					}
				} else {
					i = 20199788
				}
			}
			m.G0 = c + 16
			g = i
		case 4:
			C = 17060449
			D = Fn12684(m, C)
			a = m.M
			if -1 < D {
				E = 0
				ac = Fn3049(m, C, D, 1, E, E)
				a = m.M
				F = ac
			} else {
				aa = 0
				ab = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4115(m, ab, 16901505)
				a = m.M
				F = aa
			}
			g = F
		case 5:
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17060449
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17054553
			H = 16809665
			I = 16
			J = b + I
			r = 0
			ah = m.G0
			d = ah - I
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d))) = J
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
			j = Fn4647(m, H, r)
			a = m.M
			if j < r {
				k = r
			} else {
				if j != 0 {
					ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
					if j != 1 {
						ak = Fn4649(m, d+8, d+4, 0, j)
						a = m.M
						k = ak
					} else {
						aj = Fn4648(m, d+8, d+4)
						a = m.M
						k = aj
					}
				} else {
					k = 20199788
				}
			}
			m.G0 = d + 16
			g = k
		case 6:
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 17060449
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 17064828
			K = 16809665
			L = b + 32
			s = 0
			al = m.G0
			e = al - 16
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
			l = Fn4647(m, K, s)
			a = m.M
			if l < s {
				n = s
			} else {
				if l != 0 {
					am = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
					if l != 1 {
						ao = Fn4649(m, e+8, e+4, 0, l)
						a = m.M
						n = ao
					} else {
						an = Fn4648(m, e+8, e+4)
						a = m.M
						n = an
					}
				} else {
					n = 20199788
				}
			}
			m.G0 = e + 16
			g = n
		case 7:
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 17060449
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = 17064828
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = 17054553
			N = 16808951
			O = b + 48
			t = 0
			ap = m.G0
			f = ap - 16
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f))) = O
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
			o = Fn4647(m, N, t)
			a = m.M
			if o < t {
				p = t
			} else {
				if o != 0 {
					aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
					if o != 1 {
						as = Fn4649(m, f+8, f+4, 0, o)
						a = m.M
						p = as
					} else {
						ar = Fn4648(m, f+8, f+4)
						a = m.M
						p = ar
					}
				} else {
					p = 20199788
				}
			}
			m.G0 = f + 16
			g = p
		}
	} else {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, S, 16953536)
		a = m.M
		g = R
	}
	m.G0 = b + 64
	return g
}
func Fn7517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, i, c, j, A, k, l, b, d, n, o, e, B, C, p, q int32
	var f, r, s, t, g, u, v, w, h, x, y, D, E int32
	_ = E
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(z)
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 3 < uint32(i) {
		c = 2
		goto e
	}
	if 1 < uint32(i) {
		goto g
	}
	if base.F64_ge(base.F64_mul(base.F64_convert_i32_u(i), float64(1.125)), float64(1)) != 0 {
		c = 4
		goto e
	}
	c = 2
e:
	j = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn2363(m, A, c<<2)
	a = m.M
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
g:
	l = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	if B != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = b
j:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	q = l0 + 40
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	t = l0 + 44
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
c:
	w = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	return 20199788
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn1131(m, D)
	a = m.M
	return 0
f:
	goto j
i:
	Fn2364(m, b)
	a = m.M
	goto f
}
func Fn7596(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, b, C, l, j, n, o, D, e, p, q, E, k, F, r int32
	var s, t, G, u, H, v, f, w, x, y, z, g, h, A, B, c int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == i {
		c = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = *(*int32)(unsafe.Add(a, uint32(C+112)))
	j = l0 + 24
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	o = l0 + 12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D <= n {
		r = n
		goto d
	}
e:
	e = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	k = E + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if k < F {
		goto e
	}
	r = k
d:
	if b == -1 {
		goto f
	}
	if b <= r {
		goto b
	}
f:
	s = m.T0[l].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if s == 0 {
		goto b
	}
	t = l0 + 24
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	u = l0 + 12
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = H + v
	if f <= b {
		goto g
	}
	w = b
h:
	if b == -1 {
		goto i
	}
	x = w
j:
	if v <= f {
		goto k
	}
	y = b
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	return s
a:
	return c
b:
	z = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
		c = i
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		c = h
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		c = h
		goto a
	}
	Fn2143(m, g)
	a = m.M
	c = h
	goto a
g:
	w = f
	goto h
i:
	x = f
	goto j
k:
	y = x
	goto l
}
func Fn7711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, L, N, h, aC, aD, p, q, aE, aF, O, P, B, l, Q, R int32
	var S, T, U, C, V, aG, W, aH, c, aI, r, D, X, e, f, aJ int32
	var s, t, aK, aL, n, aM, Y, u, Z, aa, i, aN, ab, ac, E, F int32
	var ad, b, aO, v, w, aP, aQ, o, aR, ae, x, af, ag, j, aS, ah int32
	var ai, G, H, aj, d, ak, al, aT, y, z, aU, aV, am, an, ao, I int32
	var ap, aq, g, aW, aX, aY, aZ, ar, as, at, au, J, av, a0, aw, a1 int32
	var A, K, ax, ay, az, a2, aA, aB int32
	_, _, _, _ = aM, aN, aR, aS
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		aB = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	return k
f:
	return aB
k:
	N = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	if h != 0 {
		goto l
	}
	c = 20310604
e:
	if c == 0 {
		return 0
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if aI < 1 {
		goto g
	}
	r = l0 + 44
	D = c + 16
	X = 0
m:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	if 1029 < uint32(f+5) {
		goto n
	}
	b = f<<4 + 20253584
a:
	if b == 0 {
		goto b
	}
	if 1029 < uint32(e+5) {
		goto o
	}
	d = e<<4 + 20253584
c:
	if d != 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto q
	}
	return 0
l:
	if !(-1 < h) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(h) {
		goto r
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	p = aD + h<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	if q == aC {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = aF + -1
	Fn2196(m, q)
	a = m.M
	B = q
s:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	l = B
t:
	Q = h << 2
	if Q == 0 {
		goto u
	}
	base.MemoryFill(m, l+16, int32(0), Q)
u:
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	C = l + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	V = l + -4
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aG&3
	W = R + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = C
	c = l
	goto e
i:
	c = 0
	goto e
v:
	P = Fn4136(m)
	a = m.M
	if P != 0 {
		l = P
		goto t
	}
	goto i
h:
	O = Fn4221(m, 20217248, h)
	a = m.M
	if O != 0 {
		B = O
		goto s
	}
	goto i
r:
	if 536870907 < uint32(h) {
		goto v
	}
	goto h
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
w:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	aB = c
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(D))) = K
	az = X + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if az < a2 {
		r = r + 8
		D = D + 4
		X = az
		goto m
	}
	goto g
n:
	if 2147483646 < uint32(f+1073741823) {
		goto y
	}
	aJ = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	if t == aJ {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))) = aL + -1
	Fn2196(m, t)
	a = m.M
	u = t
A:
	Z = f >> 31
	*(*int32)(unsafe.Add(a, uint32(u+12))) = f ^ Z - Z
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(u+aa))) = int32(uint32(f)>>30)&2 | aa
	b = u
	goto a
y:
	i = Fn2371(m, 20)
	a = m.M
	if i != 0 {
		goto B
	}
	aN = Fn4136(m)
	a = m.M
	b = 0
	goto a
z:
	n = Fn2371(m, 16)
	a = m.M
	if n == 0 {
		aM = Fn4136(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20190420
	Y = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Y + 1
C:
	Fn2196(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	u = n
	goto A
B:
	ab = f >> 31
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	ac = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ac + 1
D:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = int32(uint32(f)>>30)&2 | 16
	E = i + 12
	F = f ^ ab - ab
E:
	*(*int32)(unsafe.Add(a, uint32(E))) = F & 1073741823
	ad = int32(uint32(F) >> 30)
	if ad != 0 {
		E = E + 4
		F = ad
		goto E
	}
	b = i
	goto a
p:
	aT = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	if z == aT {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))) = aV + -1
	Fn2196(m, z)
	a = m.M
	g = z
G:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = d
	*(*int32)(unsafe.Add(a, uint32(g+16))) = b
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+85))))
	if aX&64 != 0 {
		goto H
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85))))
	if aZ&64 == 0 {
		A = g
		goto d
	}
H:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	J = g + -8
	*(*int32)(unsafe.Add(a, uint32(au))) = J
	av = g + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | a0&3
	aw = ar + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	K = g
I:
	if K != 0 {
		goto x
	}
	goto b
o:
	if 2147483646 < uint32(e+1073741823) {
		goto J
	}
	aO = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	if w == aO {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))) = aQ + -1
	Fn2196(m, w)
	a = m.M
	x = w
L:
	af = e >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = e ^ af - af
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(x+ag))) = int32(uint32(e)>>30)&2 | ag
	d = x
	goto c
J:
	j = Fn2371(m, 20)
	a = m.M
	if j != 0 {
		goto M
	}
	aS = Fn4136(m)
	a = m.M
	d = 0
	goto c
K:
	o = Fn2371(m, 16)
	a = m.M
	if o == 0 {
		aR = Fn4136(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20190420
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ae + 1
N:
	Fn2196(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	x = o
	goto L
M:
	ah = e >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20190420
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ai + 1
O:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(e)>>30)&2 | 16
	G = j + 12
	H = e ^ ah - ah
P:
	*(*int32)(unsafe.Add(a, uint32(G))) = H & 1073741823
	aj = int32(uint32(H) >> 30)
	if aj != 0 {
		G = G + 4
		H = aj
		goto P
	}
	d = j
	goto c
d:
	K = A
	goto I
F:
	am = Fn4221(m, 20217248, 2)
	a = m.M
	if am != 0 {
		g = am
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto j
	}
	Fn2143(m, b)
	a = m.M
j:
	I = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		A = I
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		A = I
		goto d
	}
	Fn2143(m, d)
	a = m.M
	A = I
	goto d
q:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		return 0
	}
	Fn2143(m, c)
	a = m.M
	return 0
}
func Fn7809(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, i, j, d, e, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, f, g, z, A, h int32
	b = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
b:
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(n) < 24 {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, p, 16930840)
	a = m.M
	return o
a:
	if uint32(c) < 12 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, j, 16931016)
	a = m.M
	return i
c:
	if uint32(e) < 32 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, l, 16931009)
	a = m.M
	return k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if !(uint32(q) < 60) {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, s, 16931152)
		a = m.M
		return r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(t) < 62) {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, v, 16930819)
		a = m.M
		return u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(-1 < w) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, y, 16930984)
		a = m.M
		return x
	}
	f = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == -1 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		return 1
	}
	if uint32(g) < 366 {
		h = 1
		goto f
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, A, 16930908)
	a = m.M
	h = z
f:
	return h
}
func Fn7997(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, d, X, Y, j, k, Z, aa, u, v, n, h, w, x, y, z int32
	var A, o, B, ab, C, ac, b, ad, D, l, i, E, ae, f, af, F int32
	var G, ag, ah, H, ai, p, g, c, aj, ak, al, I, am, an, J, K int32
	var q, L, N, O, P, r, e, Q, ao, R, S, T, U, V, W, s int32
	t = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d != 0 {
		goto i
	}
	b = 20310604
a:
	if b == 0 {
		return 0
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 <= ad {
		goto j
	}
	return b
i:
	if !(-1 < d) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(d) {
		goto k
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	j = Y + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if k == X {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = aa + -1
	Fn2196(m, k)
	a = m.M
	n = k
l:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	h = n
m:
	w = d << 2
	if w == 0 {
		goto n
	}
	base.MemoryFill(m, h+16, int32(0), w)
n:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	o = h + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	B = h + -4
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | ab&3
	C = x + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	b = h
	goto a
f:
	b = 0
	goto a
o:
	v = Fn4136(m)
	a = m.M
	if v != 0 {
		h = v
		goto m
	}
	goto f
e:
	u = Fn4221(m, 20217248, d)
	a = m.M
	if u != 0 {
		n = u
		goto l
	}
	goto f
k:
	if 536870907 < uint32(d) {
		goto o
	}
	goto e
j:
	D = 0
	l = 16
	i = D
	E = D
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(ae+l)))
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if af != 20217248 {
		goto q
	}
	if i != 0 {
		g = i
		goto r
	}
	F = 17023593
	G = Fn12684(m, F)
	a = m.M
	if -1 < G {
		goto s
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ah, 16901505)
	a = m.M
	p = ag
t:
	if p == 0 {
		goto b
	}
	g = p
r:
	c = Fn573(m, f, 16928623)
	a = m.M
	if c != 0 {
		goto u
	}
	q = 0
v:
	if q != 0 {
		r = q
		e = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O <= 1073741823 {
		goto w
	}
	return 0
d:
	return s
g:
	Fn2143(m, W)
	a = m.M
	s = V
	goto d
w:
	T = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = 0
	if T != 0 {
		s = U
		goto d
	}
	V = U
	W = b
	goto g
x:
	if e != 0 {
		goto y
	}
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(b+l))) = r
	Q = E + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q < ao {
		l = l + 4
		i = e
		E = Q
		goto p
	}
	goto x
q:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		r = f
		e = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	r = f
	e = i
	goto c
s:
	H = 0
	ai = Fn3049(m, F, G, 1, H, H)
	a = m.M
	p = ai
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&2 == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = al
A:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	an = Fn3162(m, g, I, am)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
h:
	q = an
	goto v
z:
	I = c + 16
	goto A
y:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(R <= 1073741823) {
		return b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		s = b
		goto d
	}
	V = b
	W = e
	goto g
}
func Fn8143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var g, q, h, a, r, d, s, i, j int32
	var e, b, k, f, l, n, o, p int64
	_ = s
	g = 0
	q = m.G0
	h = 256
	a = q - h
	m.G0 = a
	base.MemoryFill(m, a, g, h)
	e = *(*int64)(unsafe.Add(c, uint32(l0)+8))
	b = *(*int64)(unsafe.Add(c, uint32(l0)))
	if l1 == g {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	r = 128
	*(*uint8)(unsafe.Add(c, uint32(a+l1))) = uint8(r)
	d = l1 + -112
	s = base.B2i32(uint32(d) < 4294967167)
	if uint32(d) < 4294967167 {
		i = 240
	} else {
		i = 112
	}
	k = e << 3
	f = k | int64(uint64(b)>>61)
	l = 56
	n = 65280
	o = 16711680
	p = 4278190080
	*(*int64)(unsafe.Add(c, uint32(a+i))) = f<<(uint(l)%64) | f&n<<40 | (f&o<<24 | f&p<<8) | (int64(uint64(e)>>5)&p | int64(uint64(e)>>21)&o | (int64(uint64(e)>>37)&n | int64(uint64(k)>>(uint(l)%64))))
	if uint32(d) < 4294967167 {
		j = 248
	} else {
		j = 120
	}
	*(*int64)(unsafe.Add(c, uint32(a+j))) = b<<59 | b<<43&71776119061217280 | (b<<27&280375465082880 | b<<11&1095216660480) | (int64(uint64(b)>>5)&4278190080 | int64(uint64(b)>>21)&16711680 | (int64(uint64(b)>>37)&65280 | int64(uint64(b<<3)>>56)))
	Fn8142(m, a, l3)
	c = m.M
	if 4294967166 < uint32(d) {
	} else {
		Fn8142(m, a+128, l3)
		c = m.M
	}
	m.G0 = a + 256
	return
}
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var g, q, h, a, r, d, s, i, j int32
	var e, b, k, f, l, n, o, p int64
	_ = s
	g = 0
	q = m.G0
	h = 256
	a = q - h
	m.G0 = a
	e = *(*int64)(unsafe.Add(c, uint32(l0)+8))
	b = *(*int64)(unsafe.Add(c, uint32(l0)))
	base.MemoryFill(m, a, g, h)
	if l1 == g {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	r = 128
	*(*uint8)(unsafe.Add(c, uint32(a+l1))) = uint8(r)
	d = l1 + -112
	s = base.B2i32(uint32(d) < 4294967167)
	if uint32(d) < 4294967167 {
		i = 240
	} else {
		i = 112
	}
	k = e << 3
	f = k | int64(uint64(b)>>61)
	l = 56
	n = 65280
	o = 16711680
	p = 4278190080
	*(*int64)(unsafe.Add(c, uint32(a+i))) = f<<(uint(l)%64) | f&n<<40 | (f&o<<24 | f&p<<8) | (int64(uint64(e)>>5)&p | int64(uint64(e)>>21)&o | (int64(uint64(e)>>37)&n | int64(uint64(k)>>(uint(l)%64))))
	if uint32(d) < 4294967167 {
		j = 248
	} else {
		j = 120
	}
	*(*int64)(unsafe.Add(c, uint32(a+j))) = b<<59 | b<<43&71776119061217280 | (b<<27&280375465082880 | b<<11&1095216660480) | (int64(uint64(b)>>5)&4278190080 | int64(uint64(b)>>21)&16711680 | (int64(uint64(b)>>37)&65280 | int64(uint64(b<<3)>>56)))
	Fn8142(m, a, l3)
	c = m.M
	if 4294967166 < uint32(d) {
	} else {
		Fn8142(m, a+128, l3)
		c = m.M
	}
	m.G0 = a + 256
	return
}
func Fn8207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, t, K, L, N, n, u, v, c, o, w, x, y, z, O int32
	var d, i, A, e, P, j, Q, R, S, p, B, q, C, T, U, D int32
	var V, f, k, E, g, W, l, X, Y, Z, r, F, s, G, aa, ab int32
	var H, ac int32
	var h, I, ad, ae, af, ag, ah, ai, aj, ak int64
	J = m.G0
	b = J - 384
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = 128
	base.MemoryCopy(m, b, N, n)
	base.MemoryFill(m, b+256, int32(0), n)
	I = h & 127
	u = base.I32_wrap_i64(I)
	if I == 0 {
		goto c
	}
	v = u
d:
	if h != 0 {
		goto e
	}
	c = u
f:
	if c == 0 {
		goto g
	}
	o = c & 127
	if o != 0 {
		goto h
	}
	w = 128
i:
	if c != 0 {
		goto j
	}
	x = o
k:
	base.MemoryCopy(m, b+256, L+c-x, c)
g:
	y = 1
	z = b + 256
	Fn8202(m, b+128, b, y, K&y, h, int64(uint64((h-base.I64_extend_i32_u(c))&(h^-1))>>63), z)
	a = m.M
	O = m.G0
	d = O - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	i = base.I32_wrap_i64(int64(128))
	if i == 0 {
		goto a
	}
	A = i & 3
	if uint32(i) < 4 {
		B = 0
		goto l
	}
	e = 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(P+e))) = uint8(j)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q+e+1))) = uint8(j)
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(R+e+2))) = uint8(j)
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(S+e+3))) = uint8(j)
	p = e + 4
	if i&-4 != p {
		e = p
		goto m
	}
	if A == 0 {
		goto a
	}
	B = p
l:
	q = B
	C = A
n:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T+q))) = uint8(U)
	D = C + -1
	if D != 0 {
		q = q + 1
		C = D
		goto n
	}
a:
	ad = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ak
	if t == 0 {
		goto o
	}
	base.MemoryCopy(m, l1, b+256, t)
o:
	V = m.G0
	f = V - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 256
	k = base.I32_wrap_i64(int64(64))
	if k == 0 {
		goto b
	}
	E = k & 3
	if uint32(k) < 4 {
		F = 0
		goto p
	}
	g = 0
q:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(W+g))) = uint8(l)
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+g+1))) = uint8(l)
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+g+2))) = uint8(l)
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+g+3))) = uint8(l)
	r = g + 4
	if k&-4 != r {
		g = r
		goto q
	}
	if E == 0 {
		goto b
	}
	F = r
p:
	s = F
	G = E
r:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+s))) = uint8(ab)
	H = G + -1
	if H != 0 {
		s = s + 1
		G = H
		goto r
	}
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	m.G0 = b + 384
	return ac
c:
	v = n
	goto d
e:
	c = v
	goto f
h:
	w = o
	goto i
j:
	x = w
	goto k
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, u, v, b, i, j, k, l, n, o, e, w, p, q, f int32
	var x, r, y, z, c, A, B, C, s, D, t, g int32
	if l2 != 0 {
		goto e
	}
	h = 0
f:
	if l1 != 0 {
		goto g
	}
	d = 0
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if u == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if v != 0 {
		goto a
	}
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if i == b {
		e = b
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == j {
		e = j
		goto c
	}
	l = i - k
	n = l + -1024
	if uint32(l) < uint32(n) {
		goto i
	}
	o = n
j:
	e = o
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if p == 0 {
		f = b
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if q == 0 {
		f = b
		goto d
	}
	f = p - q
d:
	if uint32(w<<1) <= uint32(d) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if uint32(f+e) < uint32(x) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
e:
	h = l2 - l1
	goto f
g:
	d = h
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	r = l0 + 632
k:
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	c = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, y, l2, l3)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	if A == 1 {
		goto l
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(B)
m:
	if c != 0 {
		g = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D != l1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = d
	return 0
i:
	o = 0
	goto j
b:
	return g
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C == 0 {
		goto m
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	if c == s {
		goto k
	}
	g = c
	goto b
n:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = t
	g = t
	goto b
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, e, f, g, h, c, o, p, q, r, s, t, i int32
	var u, j, v, w, x, y, d, z, A, B, C int32
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if l != 0 {
		d = l0 + 636
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
		A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		B = *(*int32)(unsafe.Add(a, uint32(l0+100)))
		m.T0[B].(func(*base.Module, int32, int32, int32))(m, A, l2, l3-l2)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = C + -1
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0+164)))
		if l1 != n {
			e = *(*int32)(unsafe.Add(a, uint32(l0+320)))
			f = e + 4
			g = e
		} else {
			f = l0 + 312
			g = l0 + 308
		}
		h = l0 + 64
		c = l0 + 636
		for {
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
			p = *(*int32)(unsafe.Add(a, uint32(l0+68)))
			q = *(*int32)(unsafe.Add(a, uint32(l1+56)))
			r = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3, b+8, p)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			t = *(*int32)(unsafe.Add(a, uint32(c)))
			i = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = t + i
			u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			j = *(*int32)(unsafe.Add(a, uint32(h)))
			v = *(*int32)(unsafe.Add(a, uint32(b)+8))
			w = *(*int32)(unsafe.Add(a, uint32(l0+100)))
			m.T0[w].(func(*base.Module, int32, int32, int32))(m, u, j, v-j)
			a = m.M
			x = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			y = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = y + -1
			if uint32(i) < uint32(r) {
				continue
			}
			break
			break
		}
	}
	m.G0 = b + 16
	return
}
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, s, j, t, u, v, b, w, x, c, d, k, y, f, z, l int32
	var n, g, A, B, h, o, p, q, C, D, r, e int32
	i = l2
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 0
	t = Fn8251(m, l5, l0+24, s, j)
	a = m.M
	if t == j {
		goto d
	}
	return 1
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = b
	n = x
f:
	g = n + l*12
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l4
	*(*uint8)(unsafe.Add(a, uint32(g+4))) = uint8(i)
	if i != 0 {
		goto g
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+8))) = uint8(A)
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = Fn8251(m, l5, l0+24, B, 12)
	a = m.M
	if h != 0 {
		goto h
	}
	return 0
d:
	if l3 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	goto a
b:
	return e
e:
	c = 0
	if b < c {
		e = c
		goto b
	}
	if b != 0 {
		goto i
	}
	d = 8
j:
	if 357913941 < uint32(d) {
		e = c
		goto b
	}
	k = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	f = Fn8337(m, l5, y, d*12, 7556)
	a = m.M
	if f == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = z
	n = f
	goto f
i:
	d = b << 1
	goto j
h:
	o = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = h + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C != 0 {
		goto k
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h+4))) = p
k:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p + r
	e = r
	goto b
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, c, h, i, y, j, k, l, d, e, n, f, o, p, q int32
	var z, A, B, r, s, t, u, v, C, D, w, g, E int32
	_ = E
	x = m.G0
	b = x - 48
	m.G0 = b
	c = l0
	for {
		h = *(*int32)(unsafe.Add(a, uint32(c+516)))
		if h != 0 {
			c = h
			continue
		}
		break
		break
	}
	i = c + 616
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 1
	k = y + j
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = c + 620
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	e = d + j
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	n = c + 624
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(e) <= uint32(f) {
		p = f
	} else {
		o = f + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		p = o
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+628)))
	if q == 0 {
	} else {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+34))))
		A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b+44))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+40))) = A
		*(*int32)(unsafe.Add(a, uint32(b+36))) = 17053604
		*(*int32)(unsafe.Add(a, uint32(b+32))) = B
		*(*int32)(unsafe.Add(a, uint32(b+20))) = 17064835
		if z != 0 {
			r = 17052576
		} else {
			r = 17052573
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = r
		s = base.B2i32(10 < d) & base.B2i32(q == 1)
		if s != 0 {
			t = 17053597
		} else {
			t = 17064835
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = t
		u = 16
		if s != 0 {
			v = u
		} else {
			v = d << 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+u))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		C = *(*int32)(unsafe.Add(a, _consts[79]))
		D = m.G0
		w = 16
		g = D - w
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		E = Fn12716(m, C, 17059883, b)
		a = m.M
		m.G0 = g + w
	}
	m.G0 = b + 48
	return
}
func Fn8349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, d, e, l, v, n, w, x, y, f, o, p, q int32
	var r, z, A, B, g, h, s, C, i, D, t, E, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+c))))
	if k == 0 {
		goto a
	}
	if k != 58 {
		goto g
	}
	if c == 0 {
		goto b
	}
	d = b + 92
	e = j
	l = c
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if n != w {
		f = n
		goto c
	}
	x = Fn8250(m, b+80)
	a = m.M
	if x != 0 {
		goto i
	}
	return 0
g:
	c = c + 1
	goto f
d:
	return u
a:
	u = 1
	goto d
b:
	q = b + 92
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if r != z {
		g = r
		goto e
	}
	A = Fn8250(m, b+80)
	a = m.M
	if A != 0 {
		goto j
	}
	return 0
c:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f + o
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	p = l + -1
	if p != 0 {
		e = e + o
		l = p
		goto h
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	f = y
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	s = b + 96
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	i = Fn8251(m, l0, b+60, C, 8)
	a = m.M
	if i == h {
		u = h
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if D != t {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = E
l:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = i
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(b+92)))
	g = B
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b+92))) = t
	goto l
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, i, b, d, n, j, o, p, q, r, s, t, e, u, v int32
	var k, c, l, w, f int32
	g = -1
	h = l3 - l2
	if h < 1 {
		f = g
		goto c
	}
	i = l1 + 72
	b = l2
	d = h
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+n))))
	switch j {
	case 0, 1, 8:
		goto a
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 12, 13:
		goto h
	}
	c = b + 1
b:
	l = l3 - c
	if 0 < l {
		b = c
		d = l
		goto d
	}
	f = g
c:
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	return 0
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))))
	f = w
	goto c
h:
	e = b + 1
	if l0 != j {
		c = e
		goto b
	}
	if 1 <= l3-e {
		goto j
	}
	return -27
g:
	if 4 <= uint32(d) {
		goto k
	}
	return -2
f:
	if 3 <= uint32(d) {
		goto l
	}
	return -2
e:
	if d == 1 {
		return -2
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+352)))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	if p != 0 {
		goto a
	}
	c = b + 2
	goto b
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1+356)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	if r != 0 {
		goto a
	}
	c = b + 3
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1+360)))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	if t != 0 {
		goto a
	}
	c = b + 4
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+u))))
	k = (v + -9) & 255
	if uint32(k) < 22 {
		goto i
	}
	return 0
}
func Fn8461(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, o, p, f, g, q, a, h, r, i, c, s, b, t, u, j int32
	var k, v, l, n int32
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l1+2))))
	if e != 59 {
		goto e
	}
	k = 0
f:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(k)+uint32(_consts[163]))))
	if v != 0 {
		l = k
		goto a
	}
	return -1
b:
	return n
a:
	n = l
	goto b
g:
	if b&-2 == 65534 {
		n = t
		goto b
	}
	l = b
	goto a
e:
	if e == 120 {
		goto h
	}
	o = 0
	p = e
	f = l1 + 3
i:
	g = base.I32_extend8_s(p) + o*10 + -48
	if g <= 1114111 {
		goto j
	}
	return -1
d:
	t = -1
	u = 8
	j = b >> (uint(u) % 32)
	if uint32(j+-216) < uint32(u) {
		n = t
		goto b
	}
	if j == 255 {
		goto g
	}
	if j != 0 {
		l = b
		goto a
	}
	k = b
	goto f
h:
	a = 0
	h = l1 + 3
k:
	r = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	i = base.I32_extend8_s(r)
	switch r + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto l
	default:
		s = a
	case 11:
		b = a
		goto d
	case 17, 18, 19, 20, 21, 22:
		goto m
	case 49, 50, 51, 52, 53, 54:
		goto n
	}
o:
	a = s
	h = h + 1
	goto k
j:
	q = int32(*(*uint8)(unsafe.Add(d, uint32(f))))
	if q != 59 {
		o = g
		p = q
		f = f + 1
		goto i
	}
	b = g
	goto d
c:
	if c <= 1114111 {
		s = c
		goto o
	}
	return -1
n:
	c = a<<4 + i + -87
	goto c
m:
	c = a<<4 + i + -55
	goto c
l:
	c = i + -48 | a<<4
	goto c
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var g, h, i, a, f, j, p, q, k, r, d, l, s, t, u, n int32
	var v, c, o, e int32
	g = -1
	h = l3 - l2
	if h < 2 {
		e = g
		goto b
	}
	i = l1 + 72
	a = l2
	f = h
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	switch j + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto g
	default:
	}
	if j != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i+q))))
	switch k {
	case 0, 1, 8:
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 12, 13:
		goto i
	}
c:
	c = a + 2
d:
	o = l3 - c
	if 1 < o {
		a = c
		f = o
		goto f
	}
	e = g
b:
	return e
i:
	d = a + 2
	if l0 == k {
		goto j
	}
	c = d
	goto d
k:
	c = a + 4
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l4))) = a
	return 0
e:
	if 4 <= uint32(f) {
		goto l
	}
	return -2
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if 253 < uint32(p) {
		goto a
	}
	goto c
h:
	if f == 2 {
		return -2
	}
	c = a + 3
	goto d
l:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if r&252 == 220 {
		goto k
	}
	goto a
j:
	if !(2 <= l3-d) {
		return -27
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = d
	l = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	if s != 0 {
		e = l
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i+t))))
	n = (u + -9) & 255
	if 22 <= uint32(n) {
		e = l
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[162]))))
	return v
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, i, H, aq, ar, I, j, w, e, x, as, at, au, av, J, aw int32
	var K, L, s, ax, N, t, ay, O, az, aA, P, Q, o, R, aB, aC int32
	var S, T, U, aD, V, W, p, X, aE, aF, Y, Z, aa, f, u, y int32
	var aG, aH, aI, aJ, ab, aK, ac, c, d, b, ad, k, z, A, aL, aM int32
	var aN, aO, ae, aP, af, ag, g, v, q, B, aQ, aR, aS, aT, ah, aU int32
	var ai, l, n, h, aj, ak, C, al, am, aV, an, D, ao, ap, E, F int32
	var r int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(2 <= l2-l1) {
		return -1
	}
	G = l0 + 72
	i = l1
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if uint32(H+-216) < 4 {
		goto k
	}
	if H != 0 {
		goto w
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G+aq))))
	switch ar + -3 {
	case 0:
		goto x
	default:
	case 3:
		E = 3
		goto l
	case 4:
		goto k
	case 6:
		goto y
	case 7:
		goto z
	case 27:
		goto A
	}
w:
	E = 2
l:
	F = i + E
	if 1 < l2-F {
		i = F
		goto v
	}
	r = F
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	return 6
y:
	if i != l1 {
		r = i
		goto e
	}
	ak = 2
	C = l1 + ak
	if ak <= l2-C {
		goto B
	}
	return -3
z:
	if i != l1 {
		r = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
A:
	if i != l1 {
		r = i
		goto e
	}
	ad = 2
	k = l1 + ad
	z = l2 - k
	if ad <= z {
		goto C
	}
	h = -1
c:
	if h == 22 {
		goto D
	}
	aj = h
E:
	return aj
x:
	if i != l1 {
		r = i
		goto e
	}
	I = 2
	j = l1 + I
	w = l2 - j
	if I <= w {
		goto F
	}
	b = -1
a:
	return b
k:
	E = 4
	goto l
F:
	e = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch x + -216 {
	case 0, 1, 2, 3:
		goto m
	case 4, 5, 6, 7:
		c = j
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto G
	default:
	}
	if x != 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+at+72))))
	switch au + -6 {
	case 0:
		goto H
	case 1:
		goto m
	default:
		c = j
		d = e
	case 13:
		goto I
	case 16, 18:
		goto n
	case 23:
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
J:
	f = K
	u = L
K:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch y + -216 {
	case 0, 1, 2, 3:
		goto o
	case 4, 5, 6, 7:
		c = f
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto L
	default:
	}
	if y != 0 {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aH))))
	switch aI + -6 {
	case 0:
		goto M
	case 1:
		goto o
	default:
		c = f
		d = e
		goto b
	case 12:
		goto N
	case 16, 18, 19, 20, 21:
		goto p
	case 23:
		goto g
	}
I:
	s = l1 + 4
	if 2 <= l2-s {
		goto O
	}
	b = -1
	goto a
m:
	if 4 <= uint32(w) {
		c = j
		d = e
		goto b
	}
	b = -2
	goto a
H:
	if w != 2 {
		c = j
		d = e
		goto b
	}
	b = -2
	goto a
n:
	K = l1 + 4
	L = l2 - K
	if 2 <= L {
		goto J
	}
	b = -1
	goto a
f:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<5|int32(uint32(J)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aw)>>(uint(J)%32))&1 == 0 {
		c = j
		d = e
		goto b
	}
	goto n
G:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(as) <= 253 {
		goto f
	}
	c = j
	d = e
	goto b
O:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if ax != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if N != 120 {
		goto P
	}
	t = l1 + 6
	if 2 <= l2-t {
		goto Q
	}
	b = -1
	goto a
P:
	U = l0 + 72
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U+N))))
	if aD == 25 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	b = 0
	goto a
Q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if ay != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = t
		b = 0
		goto a
	}
	O = l0 + 72
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O+az))))
	if aA&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = t
		b = 0
		goto a
	}
	P = l1 + 8
	Q = l2 - P
	if !(2 <= Q) {
		b = -1
		goto a
	}
	o = P
	R = Q
S:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if aB != 0 {
		c = o
		d = e
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(O+aC))))
	if uint32(S+-24) < 2 {
		goto T
	}
	if S != 18 {
		c = o
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + 2
	b = 10
	goto a
U:
	b = -1
	goto a
T:
	T = R + -2
	if 1 < T {
		o = o + 2
		R = T
		goto S
	}
	goto U
R:
	V = l1 + 6
	W = l2 - V
	if !(2 <= W) {
		b = -1
		goto a
	}
	p = V
	X = W
V:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if aE != 0 {
		c = p
		d = e
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(U+aF))))
	if Y != 25 {
		goto W
	}
	Z = 2
	aa = X + -2
	if Z <= aa {
		p = p + Z
		X = aa
		goto V
	}
	b = -1
	goto a
W:
	if Y != 18 {
		c = p
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + 2
	b = 10
	goto a
N:
	c = f + 2
	d = 9
	goto b
o:
	if 4 <= uint32(u) {
		c = f
		d = e
		goto b
	}
	b = -2
	goto a
M:
	if u != 2 {
		c = f
		d = e
		goto b
	}
	b = -2
	goto a
X:
	b = -1
	goto a
p:
	ac = u + -2
	if 1 < ac {
		f = f + 2
		u = ac
		goto K
	}
	goto X
g:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[166]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aK)>>(uint(ab)%32))&1 == 0 {
		c = f
		d = e
		goto b
	}
	goto p
L:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(aG) <= 253 {
		goto g
	}
	c = f
	d = e
	goto b
C:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch A + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		goto i
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto Y
	default:
	}
	if A == 0 {
		goto Z
	}
j:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[164]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<5|int32(uint32(ae)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aP)>>(uint(ae)%32))&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	h = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	h = n
	goto c
aa:
	g = af
	v = ag
ab:
	q = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	switch B + -216 {
	case 0, 1, 2, 3:
		goto s
	case 4, 5, 6, 7:
		l = g
		n = q
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto ac
	default:
	}
	if B != 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aR))))
	switch aS + -6 {
	case 0:
		goto ad
	case 1:
		goto s
	default:
		l = g
		n = q
		goto d
	case 12:
		goto ae
	case 16, 18, 19, 20, 21:
		goto t
	case 23:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	h = 0
	goto c
q:
	if uint32(z) < 4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	h = 0
	goto c
ag:
	if z != 2 {
		goto ah
	}
	h = -2
	goto c
r:
	af = l1 + 4
	ag = l2 - af
	if 2 <= ag {
		goto aa
	}
	h = -1
	goto c
Z:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aM+72))))
	switch aN + -6 {
	case 0:
		goto ag
	case 1:
		goto q
	default:
		goto i
	case 3, 4, 15, 24:
		l = k
		n = 22
		goto d
	case 16, 18:
		goto r
	case 23:
		goto j
	}
Y:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(aL) <= 253 {
		goto j
	}
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	h = 0
	goto c
af:
	h = -2
	goto c
ae:
	l = g + 2
	n = 28
	goto d
s:
	if 4 <= uint32(v) {
		l = g
		n = q
		goto d
	}
	h = -2
	goto c
ad:
	if v != 2 {
		l = g
		n = q
		goto d
	}
	h = -2
	goto c
ai:
	h = -1
	goto c
t:
	ai = v + -2
	if 1 < ai {
		g = g + 2
		v = ai
		goto ab
	}
	goto ai
h:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[166]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aU = *(*int32)(unsafe.Add(a, uint32(aT<<5|int32(uint32(ah)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aU)>>(uint(ah)%32))&1 == 0 {
		l = g
		n = q
		goto d
	}
	goto t
ac:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(aQ) <= 253 {
		goto h
	}
	l = g
	n = q
	goto d
D:
	aj = 0
	goto E
B:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if am != 0 {
		goto aj
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G+al))))
	ao = aV
ak:
	if ao == 10 {
		goto al
	}
	ap = C
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap
	return 7
aj:
	switch am + 40 {
	case 0, 1, 2, 3:
		an = 7
		goto an
	case 4, 5, 6, 7:
		goto ao
	default:
	case 39:
		goto ap
	}
aq:
	an = 29
an:
	D = an
u:
	ao = D
	goto ak
ap:
	if uint32(base.I32_extend8_s(al)) <= 4294967293 {
		goto aq
	}
	D = 0
	goto u
ao:
	D = 8
	goto u
al:
	ap = l1 + 4
	goto am
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	e = base.I32_div_s(l2-l1, int32(2))
	switch e + -2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
a:
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q + -97 {
	case 0:
		goto e
	default:
		goto a
	case 16:
		goto f
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if l != 109 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if o != 112 {
		goto a
	}
	return 38
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if g != 116 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if h != 0 {
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 103 {
		goto g
	}
	c = 0
h:
	if b == 108 {
		goto i
	}
	d = c
j:
	return d
g:
	c = 62
	goto h
i:
	d = 60
	goto j
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if y != 112 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if C != 115 {
		goto a
	}
	return 39
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if s != 117 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if u != 111 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if w != 116 {
		goto a
	}
	return 34
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var g, h, i, a, f, j, p, q, k, r, d, l, s, t, u, n int32
	var v, c, o, e int32
	g = -1
	h = l3 - l2
	if h < 2 {
		e = g
		goto b
	}
	i = l1 + 72
	a = l2
	f = h
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch j + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto g
	default:
	}
	if j != 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i+q))))
	switch k {
	case 0, 1, 8:
		goto a
	default:
	case 6:
		goto h
	case 7:
		goto e
	case 12, 13:
		goto i
	}
c:
	c = a + 2
d:
	o = l3 - c
	if 1 < o {
		a = c
		f = o
		goto f
	}
	e = g
b:
	return e
i:
	d = a + 2
	if l0 == k {
		goto j
	}
	c = d
	goto d
k:
	c = a + 4
	goto d
a:
	*(*int32)(unsafe.Add(b, uint32(l4))) = a
	return 0
e:
	if 4 <= uint32(f) {
		goto l
	}
	return -2
g:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if 253 < uint32(p) {
		goto a
	}
	goto c
h:
	if f == 2 {
		return -2
	}
	c = a + 3
	goto d
l:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if r&252 == 220 {
		goto k
	}
	goto a
j:
	if !(2 <= l3-d) {
		return -27
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = d
	l = 0
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if s != 0 {
		e = l
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(i+t))))
	n = (u + -9) & 255
	if 22 <= uint32(n) {
		e = l
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[162]))))
	return v
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, i, H, au, av, I, j, w, e, x, aw, ax, ay, az, J, aA int32
	var K, L, s, aB, N, t, aC, O, aD, aE, P, Q, n, R, aF, aG int32
	var S, T, U, aH, V, W, o, X, aI, aJ, Y, Z, aa, f, u, y int32
	var aK, aL, aM, aN, ab, ac, aO, ad, c, d, b, ae, p, z, A, aP int32
	var aQ, aR, aS, af, aT, ag, ah, g, v, q, B, aU, aV, aW, aX, ai int32
	var aj, aY, ak, k, l, h, al, am, C, an, ao, aZ, ap, D, aq, ar int32
	var E, F, r, as, at int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(2 <= l2-l1) {
		return -1
	}
	G = l0 + 72
	i = l1
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(H+-216) < 4 {
		goto k
	}
	if H != 0 {
		goto w
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G+au))))
	switch av + -3 {
	case 0:
		goto x
	default:
	case 3:
		E = 3
		goto l
	case 4:
		goto k
	case 6:
		goto y
	case 7:
		goto z
	case 27:
		goto A
	}
w:
	E = 2
l:
	F = i + E
	if 1 < l2-F {
		i = F
		goto v
	}
	r = F
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	return 6
y:
	if i != l1 {
		r = i
		goto e
	}
	am = 2
	C = l1 + am
	if am <= l2-C {
		goto B
	}
	return -3
z:
	if i != l1 {
		r = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
A:
	if i != l1 {
		r = i
		goto e
	}
	ae = 2
	p = l1 + ae
	z = l2 - p
	if ae <= z {
		goto C
	}
	h = -1
c:
	if h == 22 {
		goto D
	}
	al = h
E:
	return al
x:
	if i != l1 {
		r = i
		goto e
	}
	I = 2
	j = l1 + I
	w = l2 - j
	if I <= w {
		goto F
	}
	b = -1
a:
	return b
k:
	E = 4
	goto l
F:
	e = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch x + -216 {
	case 0, 1, 2, 3:
		goto m
	case 4, 5, 6, 7:
		c = j
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto G
	default:
	}
	if x != 0 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ax+72))))
	switch ay + -6 {
	case 0:
		goto H
	case 1:
		goto m
	default:
		c = j
		d = e
	case 13:
		goto I
	case 16, 18:
		goto n
	case 23:
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
J:
	f = K
	u = L
K:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch y + -216 {
	case 0, 1, 2, 3:
		goto o
	case 4, 5, 6, 7:
		c = f
		d = e
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto L
	default:
	}
	if y != 0 {
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aL))))
	switch aM + -6 {
	case 0:
		goto M
	case 1:
		goto o
	default:
		c = f
		d = e
		goto b
	case 12:
		goto N
	case 16, 18, 19, 20, 21:
		goto p
	case 23:
		goto g
	}
I:
	s = l1 + 4
	if 2 <= l2-s {
		goto O
	}
	b = -1
	goto a
m:
	if 4 <= uint32(w) {
		c = j
		d = e
		goto b
	}
	b = -2
	goto a
H:
	if w != 2 {
		c = j
		d = e
		goto b
	}
	b = -2
	goto a
n:
	K = l1 + 4
	L = l2 - K
	if 2 <= L {
		goto J
	}
	b = -1
	goto a
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[164]))))
	as = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as))))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<5|int32(uint32(J)>>(uint(as)%32))&28)+uint32(_consts[165])))
	if int32(uint32(aA)>>(uint(J)%32))&1 == 0 {
		c = j
		d = e
		goto b
	}
	goto n
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(aw) <= 253 {
		goto f
	}
	c = j
	d = e
	goto b
O:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if N != 120 {
		goto P
	}
	t = l1 + 6
	if 2 <= l2-t {
		goto Q
	}
	b = -1
	goto a
P:
	U = l0 + 72
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U+N))))
	if aH == 25 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	b = 0
	goto a
Q:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = t
		b = 0
		goto a
	}
	O = l0 + 72
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(O+aD))))
	if aE&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = t
		b = 0
		goto a
	}
	P = l1 + 8
	Q = l2 - P
	if !(2 <= Q) {
		b = -1
		goto a
	}
	n = P
	R = Q
S:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aF != 0 {
		c = n
		d = e
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(O+aG))))
	if uint32(S+-24) < 2 {
		goto T
	}
	if S != 18 {
		c = n
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 2
	b = 10
	goto a
U:
	b = -1
	goto a
T:
	T = R + -2
	if 1 < T {
		n = n + 2
		R = T
		goto S
	}
	goto U
R:
	V = l1 + 6
	W = l2 - V
	if !(2 <= W) {
		b = -1
		goto a
	}
	o = V
	X = W
V:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aI != 0 {
		c = o
		d = e
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(U+aJ))))
	if Y != 25 {
		goto W
	}
	Z = 2
	aa = X + -2
	if Z <= aa {
		o = o + Z
		X = aa
		goto V
	}
	b = -1
	goto a
W:
	if Y != 18 {
		c = o
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + 2
	b = 10
	goto a
N:
	c = f + 2
	d = 9
	goto b
o:
	if 4 <= uint32(u) {
		c = f
		d = e
		goto b
	}
	b = -2
	goto a
M:
	if u != 2 {
		c = f
		d = e
		goto b
	}
	b = -2
	goto a
X:
	b = -1
	goto a
p:
	ad = u + -2
	if 1 < ad {
		f = f + 2
		u = ad
		goto K
	}
	goto X
g:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[166]))))
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+ab))))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<5|int32(uint32(ac)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aO)>>(uint(ac)%32))&ab == 0 {
		c = f
		d = e
		goto b
	}
	goto p
L:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if uint32(aK) <= 253 {
		goto g
	}
	c = f
	d = e
	goto b
C:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch A + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		goto i
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto Y
	default:
	}
	if A == 0 {
		goto Z
	}
j:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[164]))))
	at = 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<5|int32(uint32(af)>>(uint(at)%32))&28)+uint32(_consts[165])))
	if int32(uint32(aT)>>(uint(af)%32))&1 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	h = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	h = l
	goto c
aa:
	g = ag
	v = ah
ab:
	q = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B + -216 {
	case 0, 1, 2, 3:
		goto s
	case 4, 5, 6, 7:
		k = g
		l = q
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto ac
	default:
	}
	if B != 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aV))))
	switch aW + -6 {
	case 0:
		goto ad
	case 1:
		goto s
	default:
		k = g
		l = q
		goto d
	case 12:
		goto ae
	case 16, 18, 19, 20, 21:
		goto t
	case 23:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	h = 0
	goto c
q:
	if uint32(z) < 4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	h = 0
	goto c
ag:
	if z != 2 {
		goto ah
	}
	h = -2
	goto c
r:
	ag = l1 + 4
	ah = l2 - ag
	if 2 <= ah {
		goto aa
	}
	h = -1
	goto c
Z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aQ+72))))
	switch aR + -6 {
	case 0:
		goto ag
	case 1:
		goto q
	default:
		goto i
	case 3, 4, 15, 24:
		k = p
		l = 22
		goto d
	case 16, 18:
		goto r
	case 23:
		goto j
	}
Y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(aP) <= 253 {
		goto j
	}
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	h = 0
	goto c
af:
	h = -2
	goto c
ae:
	k = g + 2
	l = 28
	goto d
s:
	if 4 <= uint32(v) {
		k = g
		l = q
		goto d
	}
	h = -2
	goto c
ad:
	if v != 2 {
		k = g
		l = q
		goto d
	}
	h = -2
	goto c
ai:
	h = -1
	goto c
t:
	ak = v + -2
	if 1 < ak {
		g = g + 2
		v = ak
		goto ab
	}
	goto ai
h:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[166]))))
	ai = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	aY = *(*int32)(unsafe.Add(a, uint32(aX<<5|int32(uint32(aj)>>3)&28)+uint32(_consts[165])))
	if int32(uint32(aY)>>(uint(aj)%32))&ai == 0 {
		k = g
		l = q
		goto d
	}
	goto t
ac:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(aU) <= 253 {
		goto h
	}
	k = g
	l = q
	goto d
D:
	al = 0
	goto E
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if ao != 0 {
		goto aj
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+an))))
	aq = aZ
ak:
	if aq == 10 {
		goto al
	}
	ar = C
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
	return 7
aj:
	switch ao + 40 {
	case 0, 1, 2, 3:
		ap = 7
		goto an
	case 4, 5, 6, 7:
		goto ao
	default:
	case 39:
		goto ap
	}
aq:
	ap = 29
an:
	D = ap
u:
	aq = D
	goto ak
ap:
	if uint32(base.I32_extend8_s(an)) <= 4294967293 {
		goto aq
	}
	D = 0
	goto u
ao:
	D = 8
	goto u
al:
	ar = l1 + 4
	goto am
}
func Fn8525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	e = base.I32_div_s(l2-l1, int32(2))
	switch e + -2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
a:
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch q + -97 {
	case 0:
		goto e
	default:
		goto a
	case 16:
		goto f
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if j != 97 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if l != 109 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if o != 112 {
		goto a
	}
	return 38
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if g != 116 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 0 {
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if b == 103 {
		goto g
	}
	c = 0
h:
	if b == 108 {
		goto i
	}
	d = c
j:
	return d
g:
	c = 62
	goto h
i:
	d = 60
	goto j
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if y != 112 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if A != 111 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if C != 115 {
		goto a
	}
	return 39
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if s != 117 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if u != 111 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if w != 116 {
		goto a
	}
	return 34
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, i, j, k, c, l, e int32
	var f, g, n int64
	h = m.G0
	b = h - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
		Fn8586(m, b+16, 17041342, b+48)
		a = m.M
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
		f = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = f | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = f | base.I64_extend_i32_u(b+40)
		Fn8586(m, b+16, 17041339, b+48)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 12
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4632))<<(uint(g)%64) | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<(uint(g)%64) | base.I64_extend_i32_u(b+16)
	Fn8586(m, b+28, 17052282, b+48)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12725(m, k)
		a = m.M
	}
	c = Fn12722(m, 12)
	a = m.M
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(c))) = n
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19765168
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
		m.G0 = b + 64
		return
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, e, j, k, l, c, n, f int32
	var d, g, h, o int64
	i = m.G0
	b = i - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		g = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g | base.I64_extend_i32_u(l1)
		Fn8586(m, b+16, 17041342, b+48)
		a = m.M
		h = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
		d = base.I64_extend_i32_u(int32(4606)) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = d | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d | base.I64_extend_i32_u(b+40)
		Fn8586(m, b+16, 17041339, b+48)
		a = m.M
		h = d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+16)
	Fn8586(m, b+28, 17052241, b+48)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12725(m, l)
		a = m.M
	}
	c = Fn12722(m, 12)
	a = m.M
	if c != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(c))) = o
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19765168
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		m.G0 = b + 64
		return
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8790(m *base.Module, l0 int32) {
	a := m.M
	var f, s, t, g, h, e, i, d, u, v, j, k, l, w, n, b int32
	var x, y, o, p, z, A, c, B, C, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 2 {
		goto c
	}
	if f != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = t
f:
	Fn12725(m, n)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[167]))
	if x < y {
		goto g
	}
	Fn8596(m, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if !(z < 1) {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12725(m, A)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[167]))
	if B < C {
		goto h
	}
	Fn8596(m, c)
	a = m.M
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto i
	}
	e = g
	i = h
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	if u < v {
		goto k
	}
	Fn8596(m, d)
	a = m.M
d:
	l = i + -1
	if l != 0 {
		e = e + 4
		i = l
		goto j
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto c
	}
	n = g
	goto f
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
b:
	return
h:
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
}
func Fn8902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, d, c, n, p, g, q, C, r, D, E, s, h, F, G, H int32
	var I, e, t, u, J, K, L, N, i, v, O, w, b, P, o, x int32
	var y, f, j, z, k, l, A int32
	var Q, R, S, T, U, V, W, X int64
	B = m.G0
	d = B - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		g = n
		goto d
	}
	p = n + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	g = p
d:
	if c == l1 {
		goto e
	}
	if 1073741823 < g {
		goto b
	}
	q = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn585(m, C, l2, l1)
	a = m.M
	if -1 < r {
		goto f
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	s = E + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	if h == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	if G == 2 {
		goto h
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = H
	u = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	J = *(*int32)(unsafe.Add(a, _consts[168]))
	if J != 2 {
		goto i
	}
	Fn4272(m, u)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = t
	L = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = e + 16
h:
	N = *(*int32)(unsafe.Add(a, _consts[170]))
	if F == N {
		goto j
	}
	i = d + 8
	v = 0
	O = m.G0
	w = 48
	b = O - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn11410(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = T
	m.G0 = b + w
k:
	k = d + 8
	U = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	A = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	m.G0 = d + 48
	return
j:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	A = 0
	goto l
f:
	l = base.B2i32(r == 1)
	goto a
g:
	y = 8
	f = d + y
	j = Fn12721(m, y)
	a = m.M
	if j != 0 {
		goto m
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 0
	if 1073741823 < g {
		l = o
		goto a
	}
	x = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		l = o
		goto a
	}
	Fn2143(m, c)
	a = m.M
	l = o
	goto a
i:
	Fn11405(m, e+4)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(z)
	goto k
}
func Fn8968(m *base.Module, l0 int32) {
	a := m.M
	var u, k, v, l, ae, w, x, af, ag, ah, y, ai, aj, n, ak, al int32
	var am, an, i, o, z, ao, A, B, C, D, E, F, ap, p, q, G int32
	var H, I, aq, b, J, ar, as, K, L, r, N, j, at, au, O, P int32
	var Q, av, R, f, aw, ax, S, T, ay, az, g, aA, aB, U, V, c int32
	var W, h, X, Y, aC, d, Z, aD, e, aE, s, t, aa, ab, ac, ad int32
	var aF, aG int32
	_, _ = ao, aF
	u = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	if k == 0 {
		goto j
	}
	v = -4
	l = l0 + v
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	w = ae & v
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = k + 4
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = af&3 | w
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	y = ah + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + -1
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj & 1
j:
	n = *(*int32)(unsafe.Add(a, _consts[167]))
	if n <= -1 {
		goto k
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = n + 1
	al = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if al == ak {
		goto l
	}
	am = 0
	an = m.G0
	i = an - 16
	m.G0 = i
	o = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if o == 1 {
		goto m
	}
	z = o
n:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(z)
	if o != 1 {
		goto c
	}
	ao = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(A)
	if A == B {
		goto o
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	if D == C {
		goto p
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[173]))
	ap = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, _consts[174])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[172])) = E
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(E)
	p = C
q:
	q = *(*int32)(unsafe.Add(a, uint32(F+p)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		goto g
	}
	Fn2143(m, q)
	a = m.M
g:
	I = p + 4
	if D<<2 != I {
		p = I
		goto q
	}
	if ap == 0 {
		goto c
	}
	Fn12724(m, F)
	a = m.M
c:
	m.G0 = i + 16
l:
	b = l0 + 36
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == 2 {
		goto d
	}
	if J != 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = as
s:
	Fn12724(m, R)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 0 {
		goto a
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[167]))
	if aw < ax {
		goto t
	}
	Fn8596(m, f)
	a = m.M
a:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay < 1 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12724(m, az)
	a = m.M
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto b
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[167]))
	if aA < aB {
		goto v
	}
	Fn8596(m, g)
	a = m.M
w:
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
x:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto y
	}
	if c == 20218840 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		t = X
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if Y != 0 {
		t = Y
		goto e
	}
	aC = m.G0
	d = aC - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(d))) = 19766744
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16780778, d+8, 19766764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto h
	}
	Fn2143(m, h)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	Fn2143(m, c)
	a = m.M
i:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = aG + -1
	return
y:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = m.G0
	s = aE - 16
	m.G0 = s
	if n != -1 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, s+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = am
	goto n
p:
	aq = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(aq)
	goto c
o:
	Fn10196(m, i+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto B
	}
	r = K
	N = L
C:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[167]))
	if at < au {
		goto D
	}
	Fn8596(m, j)
	a = m.M
f:
	Q = N + -1
	if Q != 0 {
		r = r + 4
		N = Q
		goto C
	}
B:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if av == 0 {
		goto d
	}
	R = K
	goto s
D:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto f
	}
	Fn2143(m, j)
	a = m.M
	goto f
t:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
b:
	goto w
v:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
	goto b
z:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if Z != 0 {
		t = Z
		goto e
	}
	aD = m.G0
	e = aD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(e))) = 19766780
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8589(m, 16780778, e+8, 19766820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, d, e, f, q, r, s, g, h, t int32
	var c int32
	var u, i int64
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	k = Fn8807(m, l1, b+24)
	a = m.M
	if k != 0 {
		t = m.G0
		c = t - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		i = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(i)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(i)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+16, 20091028)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		u = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(b))) = u
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b)
		Fn8586(m, l0, 16780778, b+24)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if n == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(b)+4))
			Fn12725(m, o)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if p == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			if e == 0 {
				r = 0
				s = *(*int32)(unsafe.Add(a, _consts[167]))
				if r < s {
					g = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < g {
					} else {
						h = g + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = h
						if h != 0 {
						} else {
							Fn2143(m, d)
							a = m.M
						}
					}
				} else {
					Fn8596(m, d)
					a = m.M
				}
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(d)))
				if f == 0 {
				} else {
					m.T0[f].(func(*base.Module, int32))(m, e)
					a = m.M
				}
				q = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if q == 0 {
				} else {
					Fn12725(m, e)
					a = m.M
				}
			}
		}
		m.G0 = b + 48
		return
	}
}
func Fn9169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, d, l, p, e, G, c, h, H, q, r, n, s, t, I int32
	var u, f, v, J, w, K, x, y, z, A, g, B, o, L, i, j int32
	var k, N, C, D, E int32
	var O, P, Q, R, S int64
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 19594790
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 20199788 {
		goto e
	}
	l = b + 8
	p = 19594790
	e = 16
	G = m.G0
	c = G - 48
	m.G0 = c
	if d == 20199788 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+212))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+216)))
	if H&255 != 0 {
		goto g
	}
	if h != 0 {
		goto h
	}
	q = 0
i:
	Fn8963(m, l2+144, q, p, e, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
b:
	m.G0 = c + 48
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 48
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	A = 8
	g = l0 + A
	B = 16783942
	o = b + A
	L = m.G0
	i = L - 16
	m.G0 = i
	if o&1 == 0 {
		goto k
	}
	j = Fn12721(m, 8)
	a = m.M
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = int32(uint32(o) >> 1)
	C = 19579192
	D = j
m:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
n:
	Fn8629(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = Fn12721(m, e)
	a = m.M
	if n == 0 {
		goto n
	}
	base.MemoryCopy(m, n, p, e)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	t = c + 12
	Fn8917(m, b+16, t)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l))) = 1
	Fn8790(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	goto b
g:
	if h == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 1073741824 {
		goto p
	}
	goto a
h:
	q = l2 + 212
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	J = Fn8686(m, u, l1, b+8)
	a = m.M
	w = J & 255
	if w != 39 {
		x = w
		goto r
	}
	K = Fn8687(m, u, l1)
	a = m.M
	x = K & 255
r:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	Fn9142(m, l0, x, l1, l2)
	a = m.M
	goto c
s:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8586(m, i+4, B, o)
	a = m.M
	k = Fn12721(m, 12)
	a = m.M
	if k == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = N
	S = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = S
	C = 19578088
	D = k
	goto m
}
func Fn9217(m *base.Module, l0 int32) {
	a := m.M
	var f, o, g, p, h, i, q, j, r, s, k, t, l, u, v, w int32
	var c, Q, R, x, y, z, A, d, B, C, D, E, F, G, H, I int32
	var b, J, S, T, K, L, N, U int32
	var V, n, W, O, P, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	p = o
	h = g
	i = g + 8
	n = (V ^ -1) & -9187201950435737472
j:
	if n != 0 {
		k = h
		t = i
		e = n
		goto k
	}
	q = h
	j = i
l:
	r = j + 8
	s = q + -96
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	O = -9187201950435737472
	P = W & O
	if P == O {
		q = s
		j = r
		goto l
	}
	k = s
	t = r
	e = P ^ -9187201950435737472
k:
	l = k + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3))*12
	u = l + -12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	if w != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12724(m, R)
	a = m.M
m:
	if c == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + -1
	if x != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	y = l + -8
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
	if A != 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(B) < 2 {
		goto c
	}
	switch B + -2 {
	default:
	case 1:
		goto n
	}
	Fn8589(m, 20104436, 121, 20104496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	N = f * 12 & -8
	if N+f == -25 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12725(m, U-N+-16)
	a = m.M
	goto a
f:
	G = l + -4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + -1
	if I != 1 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(G)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if uint32(J) < 2 {
		goto d
	}
	switch J + -2 {
	default:
	case 1:
		goto o
	}
	Fn8589(m, 20104436, 121, 20104496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto f
c:
	if d == -1 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F + -1
	if F != 1 {
		goto h
	}
	Fn12724(m, d)
	a = m.M
h:
	goto p
n:
	C = d + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
	if E != 1 {
		goto c
	}
	Fn8858(m, C)
	a = m.M
	goto c
g:
	L = p + -1
	if L != 0 {
		p = L
		h = k
		i = t
		n = (e + -1) & e
		goto j
	}
	goto e
d:
	if b == -1 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + -1
	if K != 1 {
		goto i
	}
	Fn12724(m, b)
	a = m.M
i:
	goto g
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12724(m, T)
	a = m.M
	goto d
}
func Fn9280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9885(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9885(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9311(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9311(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, e, F, G, o, H, I, J, c, K, L, p, N, O, P, d int32
	var l, Q, R, S, q, r, T, n, U, V, s, h, W, X, Y, Z int32
	var f, t, u, aa, ab, ac, ad, i, v, ae, w, b, af, x, g, j int32
	var y, k, z, A, B, C int32
	var ag, ah, ai, aj, ak, al, am, an, D int64
	E = m.G0
	e = E - 48
	m.G0 = e
	if -1 < l3 {
		goto g
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
a:
	if c == 0 {
		goto h
	}
	if -1 < l5 {
		goto i
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, L, 16908986)
	a = m.M
	d = K
b:
	if d == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if Q&32 != 0 {
		goto k
	}
	if l == 20194384 {
		goto l
	}
	R = Fn2626(m, l, 20194384)
	a = m.M
	if R == 0 {
		goto m
	}
l:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, S, 16792923)
	a = m.M
	n = -1
c:
	if -1 < n {
		D = 0
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	s = V + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if h == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, _consts[168]))
	if X == 2 {
		goto p
	}
	Y = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = Y
	u = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	aa = *(*int32)(unsafe.Add(a, _consts[168]))
	if aa != 2 {
		goto q
	}
	Fn4272(m, u)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = t
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if ac == ab {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	ad = *(*int32)(unsafe.Add(a, _consts[170]))
	if W == ad {
		goto r
	}
	i = e + 8
	v = 0
	ae = m.G0
	w = 48
	b = ae - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(af)
	Fn11410(m, b+36, b+47)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aj
	m.G0 = b + w
s:
	k = e + 8
	ak = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	D = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	m.G0 = e + 48
	return
r:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 != 0 {
		o = 0
		H = Fn3049(m, l2, l3, 1, o, o)
		a = m.M
		c = H
		goto a
	}
	if l3 == 0 {
		c = 20276568
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto a
i:
	if l4 != 0 {
		p = 0
		N = Fn3049(m, l4, l5, 1, p, p)
		a = m.M
		d = N
		goto b
	}
	if l5 == 0 {
		d = 20276568
		goto b
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, P, 16909038)
	a = m.M
	d = O
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
u:
	T = Fn1791(m, l1, c, d)
	a = m.M
	n = T
	goto c
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto c
o:
	x = 8
	g = e + x
	j = Fn12721(m, x)
	a = m.M
	if j != 0 {
		goto v
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, f+4)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	goto s
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, e, R, S, w, T, U, V, d, W, j, k, X, Y, i, Z int32
	var x, l, y, z, r, s, c, t, aa, ab, ac, A, B, ad, u, ae int32
	var af, C, n, ag, ah, ai, aj, f, D, E, ak, al, am, an, o, F int32
	var ao, G, b, ap, H, g, p, I, q, J, K, L, N int32
	var h, v, O, aq, ar, as, at, au, av, aw, ax, P int64
	_ = Z
	Q = m.G0
	e = Q - 48
	m.G0 = e
	if -1 < l3 {
		goto g
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, S, 16908986)
	a = m.M
	d = R
b:
	if d == 0 {
		goto h
	}
	h = base.I64_extend_i32_u(l4)
	if 1024 < uint64(h) {
		goto i
	}
	c = base.I32_wrap_i64(h)<<4 + 20253584
a:
	if c == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if aa&32 != 0 {
		goto k
	}
	if t == 20194384 {
		goto l
	}
	ab = Fn2626(m, t, 20194384)
	a = m.M
	if ab == 0 {
		goto m
	}
l:
	ac = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, ac, 16792923)
	a = m.M
	u = -1
c:
	if -1 < u {
		P = 0
		goto n
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	C = af + 88
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	if n == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, _consts[168]))
	if ah == 2 {
		goto p
	}
	ai = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ai
	E = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	ak = *(*int32)(unsafe.Add(a, _consts[168]))
	if ak != 2 {
		goto q
	}
	Fn4272(m, E)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = D
	am = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if am == al {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	an = *(*int32)(unsafe.Add(a, _consts[170]))
	if ag == an {
		goto r
	}
	o = e + 8
	F = 0
	ao = m.G0
	G = 48
	b = ao - G
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(F)
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ap)
	Fn11410(m, b+36, b+47)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = at
	m.G0 = b + G
s:
	q = e + 8
	au = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	P = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	Fn2143(m, d)
	a = m.M
f:
	m.G0 = e + 48
	return
r:
	Fn8565(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 != 0 {
		w = 0
		T = Fn3049(m, l2, l3, 1, w, w)
		a = m.M
		d = T
		goto b
	}
	if l3 == 0 {
		d = 20276568
		goto b
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, V, 16909038)
	a = m.M
	d = U
	goto b
i:
	if 1073741823 < uint64(h) {
		goto t
	}
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if k == W {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = Y + -1
	Fn2196(m, k)
	a = m.M
	l = k
v:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = base.I32_wrap_i64(h)
	y = 8
	*(*int32)(unsafe.Add(a, uint32(l+y))) = y
	c = l
	goto a
t:
	if uint64(h) < 1152921504606846976 {
		goto w
	}
	z = 3
x:
	r = Fn1645(m, z)
	a = m.M
	if r != 0 {
		goto y
	}
	c = 0
	goto a
u:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		Z = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = x + 1
z:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	l = i
	goto v
y:
	v = h
	s = r + 12
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_wrap_i64(v) & 1073741823
	O = int64(uint64(v) >> 30)
	if O != 0 {
		v = O
		s = s + 4
		goto A
	}
	c = r
	goto a
w:
	z = 2
	goto x
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
B:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
C:
	ad = Fn1791(m, l1, d, c)
	a = m.M
	u = ad
	goto c
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	u = -1
	goto c
o:
	H = 8
	g = e + H
	p = Fn12721(m, H)
	a = m.M
	if p != 0 {
		goto D
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, f+4)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19766508
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(I)
	goto s
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, e, E, F, o, G, H, I, c, d, l, J, K, L, p, q int32
	var N, n, O, P, r, h, Q, R, S, T, f, s, t, U, V, W int32
	var X, i, u, Y, v, b, Z, w, g, j, x, k, y, z, A, B int32
	var aa, ab, ac, ad, ae, af, ag, ah, C int64
	D = m.G0
	e = D - 48
	m.G0 = e
	if -1 < l3 {
		goto f
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, F, 16908986)
	a = m.M
	c = E
a:
	if c == 0 {
		goto g
	}
	d = Fn1647(m, l4)
	a = m.M
	if d == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if J&32 != 0 {
		goto i
	}
	if l == 20194384 {
		goto j
	}
	K = Fn2626(m, l, 20194384)
	a = m.M
	if K == 0 {
		goto k
	}
j:
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, L, 16792923)
	a = m.M
	n = -1
b:
	if -1 < n {
		C = 0
		goto l
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	r = P + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	if h == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, _consts[168]))
	if R == 2 {
		goto n
	}
	S = 0
	T = m.G0
	f = T - 16
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = S
	t = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	U = *(*int32)(unsafe.Add(a, _consts[168]))
	if U != 2 {
		goto o
	}
	Fn4272(m, t)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	W = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if W == V {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = f + 16
n:
	X = *(*int32)(unsafe.Add(a, _consts[170]))
	if Q == X {
		goto p
	}
	i = e + 8
	u = 0
	Y = m.G0
	v = 48
	b = Y - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Z)
	Fn11410(m, b+36, b+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	m.G0 = b + v
q:
	k = e + 8
	ae = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	C = 1
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	m.G0 = e + 48
	return
p:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l2 != 0 {
		o = 0
		G = Fn3049(m, l2, l3, 1, o, o)
		a = m.M
		c = G
		goto a
	}
	if l3 == 0 {
		c = 20276568
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, I, 16909038)
	a = m.M
	c = H
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
s:
	N = Fn1791(m, l1, c, d)
	a = m.M
	n = N
	goto b
k:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto b
m:
	w = 8
	g = e + w
	j = Fn12721(m, w)
	a = m.M
	if j != 0 {
		goto t
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11405(m, f+4)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	goto q
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var P, e, Q, R, v, S, T, U, d, V, i, j, W, X, h, Y int32
	var w, k, x, y, q, r, c, s, Z, aa, ab, z, A, ac, t, ad int32
	var ae, B, l, af, ag, ah, ai, f, C, D, aj, ak, al, am, n, E int32
	var an, F, b, ao, G, g, o, H, p, I, J, K, L int32
	var u, N, ap, aq, ar, as, at, au, av, aw, O int64
	_ = Y
	P = m.G0
	e = P - 48
	m.G0 = e
	if -1 < l3 {
		goto g
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, R, 16908986)
	a = m.M
	d = Q
b:
	if d == 0 {
		goto h
	}
	if 1024 < uint64(l4) {
		goto i
	}
	c = base.I32_wrap_i64(l4)<<4 + 20253584
a:
	if c == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if Z&32 != 0 {
		goto k
	}
	if s == 20194384 {
		goto l
	}
	aa = Fn2626(m, s, 20194384)
	a = m.M
	if aa == 0 {
		goto m
	}
l:
	ab = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, ab, 16792923)
	a = m.M
	t = -1
c:
	if -1 < t {
		O = 0
		goto n
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ae + 88
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	if l == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[168]))
	if ag == 2 {
		goto p
	}
	ah = 0
	ai = m.G0
	f = ai - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ah
	D = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	aj = *(*int32)(unsafe.Add(a, _consts[168]))
	if aj != 2 {
		goto q
	}
	Fn4272(m, D)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = C
	al = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if al == ak {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	am = *(*int32)(unsafe.Add(a, _consts[170]))
	if af == am {
		goto r
	}
	n = e + 8
	E = 0
	an = m.G0
	F = 48
	b = an - F
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(E)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ao)
	Fn11410(m, b+36, b+47)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = as
	m.G0 = b + F
s:
	p = e + 8
	at = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	O = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto f
	}
	Fn2143(m, d)
	a = m.M
f:
	m.G0 = e + 48
	return
r:
	Fn8565(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 != 0 {
		v = 0
		S = Fn3049(m, l2, l3, 1, v, v)
		a = m.M
		d = S
		goto b
	}
	if l3 == 0 {
		d = 20276568
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, U, 16909038)
	a = m.M
	d = T
	goto b
i:
	if 1073741823 < uint64(l4) {
		goto t
	}
	V = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if j == V {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = X + -1
	Fn2196(m, j)
	a = m.M
	k = j
v:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = base.I32_wrap_i64(l4)
	x = 8
	*(*int32)(unsafe.Add(a, uint32(k+x))) = x
	c = k
	goto a
t:
	if uint64(l4) < 1152921504606846976 {
		goto w
	}
	y = 3
x:
	q = Fn1645(m, y)
	a = m.M
	if q != 0 {
		goto y
	}
	c = 0
	goto a
u:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		Y = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = w + 1
z:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	k = h
	goto v
y:
	u = l4
	r = q + 12
A:
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(u) & 1073741823
	N = int64(uint64(u) >> 30)
	if N != 0 {
		u = N
		r = r + 4
		goto A
	}
	c = q
	goto a
w:
	y = 2
	goto x
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
C:
	ac = Fn1791(m, l1, d, c)
	a = m.M
	t = ac
	goto c
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	t = -1
	goto c
o:
	G = 8
	g = e + G
	o = Fn12721(m, G)
	a = m.M
	if o != 0 {
		goto D
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, f+4)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19766508
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	goto s
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, b, q, r, f, s, t, c, g, h, u, v, w, x, i int32
	var y, z, A, d, j, k, B, C, D, E, e, F, G, H, l, n int32
	var I, J int32
	var K, L, N, O, P, Q int64
	_, _ = o, G
	o = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = K
	q = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if q == 2 {
		i = 20513580
		goto d
	}
	r = 20513576
	f = b + 48
	s = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	h = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	v = *(*int32)(unsafe.Add(a, _consts[176]))
	if v != 2 {
		goto e
	}
	Fn4272(m, h)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = g
	x = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if x == w {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = c + 32
	i = 20513580
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9331(m, b+8, y, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 1 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
e:
	Fn8666(m, r, c+8)
	a = m.M
	goto b
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn9219(m, l0, b+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
	goto a
h:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if B == 3 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	switch C {
	default:
	case 2:
		goto i
	case 3:
		goto c
	}
	D = 0
	E = 2
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(E)
	e = Fn12721(m, 112)
	a = m.M
	if e == D {
		goto j
	}
	F = 32
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	G = 0
	H = 3
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(H)
	*(*int32)(unsafe.Add(a, _consts[178])) = e
c:
	l = *(*int32)(unsafe.Add(a, _consts[178]))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n <= -1 {
		goto g
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	goto a
i:
	Fn8589(m, 19764202, 113, 19765716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, e, f, D, o, i, E, c, p, q, F, G, H, j int32
	var k, r, I, J, K, l, n, s, t, u, v, L, N, O, w, g int32
	var P, Q, R, h, S, x, y, z, T, d int32
	var U, V, W, X, A int64
	_, _ = F, I
	B = m.G0
	b = B - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	e = C
c:
	if e == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	D = base.B2i32(f == e)
	if f == e {
		goto e
	}
	o = f
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	if D == 0 {
		e = f
		goto c
	}
	i = l1 + 20
	E = m.G0
	c = E - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p < 0 {
		goto g
	}
	q = 2
h:
	switch q {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	F = 0
	U = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = U
	G = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if G == 2 {
		j = 20514516
		goto k
	}
	H = Fn8644(m, 20514512, c)
	a = m.M
	j = H
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r < 1073741824 {
		t = k
		u = j
		v = r
		goto b
	}
	g = k
a:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	P = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = P + -1
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 48
	return
m:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	T = m.G0
	d = T - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 47
	A = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(A)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(A)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	Q = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if Q != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	h = Fn12722(m, 12)
	a = m.M
	if h == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(x)
	z = y
	goto l
e:
	o = e + 1
	goto f
j:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = Fn3048(m, N, O)
	a = m.M
	if w != 0 {
		g = w
		goto a
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	g = L
	goto a
i:
	I = 0
	V = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = V
	J = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if J == 2 {
		l = 20514532
		goto o
	}
	K = Fn8644(m, 20514528, c)
	a = m.M
	l = K
o:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= s {
		g = n
		goto a
	}
	t = n
	u = l
	v = s
	goto b
g:
	q = p ^ -2147483648
	goto h
}
func Fn9576(m *base.Module, l0 int32) {
	a := m.M
	var n, f, o, g, L, p, q, N, O, P, r, Q, R, h, S, T int32
	var U, V, e, i, s, W, t, u, v, w, x, y, X, j, k, z int32
	var A, B, Y, C, D, c, E, F, d, G, H, I, J, K, Z, aa int32
	var ab, l, ac, b int32
	_, _ = W, Z
	n = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto f
	}
	o = -4
	g = l0 + o
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	p = L & o
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	q = f + 4
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N&3 | p
	O = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	r = P + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + -1
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R & 1
f:
	h = *(*int32)(unsafe.Add(a, _consts[167]))
	if h <= -1 {
		goto g
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = h + 1
	T = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if T == S {
		goto h
	}
	U = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if i == 1 {
		goto i
	}
	s = i
j:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(s)
	if i != 1 {
		goto a
	}
	W = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(t)
	if t == u {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	if w == v {
		goto l
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[173]))
	X = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, _consts[174])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[172])) = x
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(x)
	j = v
m:
	k = *(*int32)(unsafe.Add(a, uint32(y+j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	B = j + 4
	if w<<2 != B {
		j = B
		goto m
	}
	if X == 0 {
		goto a
	}
	Fn12724(m, y)
	a = m.M
a:
	m.G0 = e + 16
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
	if D != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	Fn8861(m, c+8)
	a = m.M
	if c == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + -1
	if E != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	Fn8859(m, l0+8)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[183]))
	if 1073741823 < F {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = F + 1
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if G == 0 {
		goto p
	}
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, _consts[183]))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[183])) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, 20218840)
	a = m.M
e:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = aa + -1
	return
p:
	ac = m.G0
	b = ac - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19766780
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8589(m, 16780778, b+8, 19766820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = m.G0
	l = ab - 16
	m.G0 = l
	if h != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, l+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = U
	goto j
l:
	Y = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(Y)
	goto a
k:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, e, F, G, o, H, I, J, c, K, L, p, N, O, P, d int32
	var l, Q, R, S, q, r, T, n, U, V, s, h, W, X, Y, Z int32
	var f, t, u, aa, ab, ac, ad, i, v, ae, w, b, af, x, g, j int32
	var y, k, z, A, B, C int32
	var ag, ah, ai, aj, ak, al, am, an, D int64
	E = m.G0
	e = E - 48
	m.G0 = e
	if -1 < l3 {
		goto g
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
a:
	if c == 0 {
		goto h
	}
	if -1 < l5 {
		goto i
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, L, 16908986)
	a = m.M
	d = K
b:
	if d == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if Q&32 != 0 {
		goto k
	}
	if l == 20194384 {
		goto l
	}
	R = Fn2626(m, l, 20194384)
	a = m.M
	if R == 0 {
		goto m
	}
l:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, S, 16792923)
	a = m.M
	n = -1
c:
	if -1 < n {
		D = 0
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	s = V + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if h == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	X = *(*int32)(unsafe.Add(a, _consts[168]))
	if X == 2 {
		goto p
	}
	Y = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = Y
	u = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	aa = *(*int32)(unsafe.Add(a, _consts[168]))
	if aa != 2 {
		goto q
	}
	Fn4272(m, u)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = t
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if ac == ab {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	ad = *(*int32)(unsafe.Add(a, _consts[170]))
	if W == ad {
		goto r
	}
	i = e + 8
	v = 0
	ae = m.G0
	w = 48
	b = ae - w
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(v)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(af)
	Fn11410(m, b+36, b+47)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aj
	m.G0 = b + w
s:
	k = e + 8
	ak = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	D = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	m.G0 = e + 48
	return
r:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l2 != 0 {
		o = 0
		H = Fn3049(m, l2, l3, 1, o, o)
		a = m.M
		c = H
		goto a
	}
	if l3 == 0 {
		c = 20276568
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto a
i:
	if l4 != 0 {
		p = 0
		N = Fn3049(m, l4, l5, 1, p, p)
		a = m.M
		d = N
		goto b
	}
	if l5 == 0 {
		d = 20276568
		goto b
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, P, 16909038)
	a = m.M
	d = O
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
u:
	T = Fn1791(m, l1, c, d)
	a = m.M
	n = T
	goto c
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto c
o:
	x = 8
	g = e + x
	j = Fn12721(m, x)
	a = m.M
	if j != 0 {
		goto v
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, f+4)
	a = m.M
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	goto s
}
func Fn9744(m *base.Module, l0 int32) {
	a := m.M
	var f, o, g, p, h, i, q, j, r, s, k, t, l, u, v, w int32
	var c, Q, R, x, y, z, A, d, B, C, D, E, F, G, H, I int32
	var b, J, S, T, K, L, N, U int32
	var V, n, W, O, P, e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int64)(unsafe.Add(a, uint32(g)))
	p = o
	h = g
	i = g + 8
	n = (V ^ -1) & -9187201950435737472
j:
	if n != 0 {
		k = h
		t = i
		e = n
		goto k
	}
	q = h
	j = i
l:
	r = j + 8
	s = q + -96
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	O = -9187201950435737472
	P = W & O
	if P == O {
		q = s
		j = r
		goto l
	}
	k = s
	t = r
	e = P ^ -9187201950435737472
k:
	l = k + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3))*12
	u = l + -12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	if w != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12724(m, R)
	a = m.M
m:
	if c == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + -1
	if x != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	y = l + -8
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
	if A != 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if uint32(B) < 2 {
		goto c
	}
	switch B + -2 {
	default:
	case 1:
		goto n
	}
	Fn8589(m, 20104436, 121, 20104496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	N = f * 12 & -8
	if N+f == -25 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12725(m, U-N+-16)
	a = m.M
	goto a
f:
	G = l + -4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + -1
	if I != 1 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(G)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if uint32(J) < 2 {
		goto d
	}
	switch J + -2 {
	default:
	case 1:
		goto o
	}
	Fn8589(m, 20104436, 121, 20104496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto f
c:
	if d == -1 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F + -1
	if F != 1 {
		goto h
	}
	Fn12724(m, d)
	a = m.M
h:
	goto p
n:
	C = d + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
	if E != 1 {
		goto c
	}
	Fn9743(m, C)
	a = m.M
	goto c
g:
	L = p + -1
	if L != 0 {
		p = L
		h = k
		i = t
		n = (e + -1) & e
		goto j
	}
	goto e
d:
	if b == -1 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + -1
	if K != 1 {
		goto i
	}
	Fn12724(m, b)
	a = m.M
i:
	goto g
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12724(m, T)
	a = m.M
	goto d
}
func Fn9774(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, d, l, e, f, n, g, o, p, h, q, r, s, x int32
	var y, t, u, z, A, B, C, D, E, F, G int32
	var H, i, I, v, w, b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == -1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if c == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if k == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				H = *(*int64)(unsafe.Add(a, uint32(d)))
				l = k
				e = d
				f = d + 8
				i = (H ^ -1) & -9187201950435737472
				for {
					if i != 0 {
						h = e
						q = f
						b = i
					} else {
						n = e
						g = f
						for {
							o = g + 8
							p = n + -96
							I = *(*int64)(unsafe.Add(a, uint32(g)))
							v = -9187201950435737472
							w = I & v
							if w == v {
								n = p
								g = o
								continue
							}
							break
							break
						}
						h = p
						q = o
						b = w ^ -9187201950435737472
					}
					r = 0
					s = h + (r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
					x = *(*int32)(unsafe.Add(a, uint32(s+-12)))
					if x == r {
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(s+-8)))
						Fn12725(m, y)
						a = m.M
					}
					t = l + -1
					if t != 0 {
						l = t
						e = h
						f = q
						i = (b + -1) & b
						continue
					}
					break
					break
				}
			}
			u = c * 12 & -8
			if u+c == -25 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				Fn12725(m, z-u+-16)
				a = m.M
			}
		}
		if j == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			Fn12725(m, A)
			a = m.M
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B < 1 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		Fn12725(m, C)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if D < 1 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		Fn12725(m, E)
		a = m.M
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		Fn12725(m, G)
		a = m.M
	}
	return
}
func Fn9880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9801(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9801(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9306(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9306(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9939(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9939(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn9941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn9942(m, l0, l1)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
d:
	B = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = B
a:
	m.G0 = b + 32
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 20103655, 4)
	a = m.M
	c = F
	goto a
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn9942(m, l0, b+16)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19631421, 2)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn10201(m *base.Module, l0 int32) {
	a := m.M
	var C, D, i, E, F, b, G, h, l, H, I, n, o, c, d, j int32
	var J, p, k, q, e, f, g, r, s, t, u, v, w, K, L, N int64
	var O, P, Q, x, y, z, A, B int64
	_, _, _ = C, G, H
	C = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	J = int64(*(*uint32)(unsafe.Add(a, _consts[184])))
	p = base.I64_extend_i32_u(i + 8)
	k = (J^57701188)*p ^ base.I64_rotl(p*320440878, int64(32))
	*(*uint32)(unsafe.Add(a, _consts[184])) = uint32(k)
	E = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if E == 2 {
		goto a
	}
	F = m.G0
	b = F - 64
	m.G0 = b
	q = base.I64_extend_i32_u(b + 56)
	e = 3193202383
	f = 32
	g = 887688300
	r = base.I64_rotl(q*e, f) ^ q*g
	s = base.I64_extend_i32_u(base.I32_wrap_i64(r) ^ 4893)
	t = int64(uint64(r) >> (uint(f) % 64))
	u = s*g ^ t*e ^ base.I64_rotl(s*e^t*g, f)
	v = base.I64_extend_i32_u(base.I32_wrap_i64(u) ^ 20540704)
	w = int64(uint64(u) >> (uint(f) % 64))
	Fn11192(m, b+8, v*g^w*e^base.I64_rotl(v*e^w*g, f))
	a = m.M
b:
	G = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if h != 0 {
		goto c
	}
	l = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(l)
	if h == 0 {
		goto e
	}
	if h != 2 {
		goto b
	}
f:
	m.G0 = b + 64
a:
	n = Fn12722(m, 584)
	a = m.M
	if n == 0 {
		goto g
	}
	o = n + 512
	base.MemoryFill(m, o, int32(255), int32(72))
	c = Fn12722(m, 36)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	d = Fn12722(m, 36)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 50
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 240518168639
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	x = 32
	y = int64(uint64(k) >> (uint(x) % 64))
	z = 2752067618
	A = k & 4294967295
	B = 698298832
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y*z ^ A*B ^ base.I64_rotl(y*B^A*z, x)
	m.G0 = i + 16
	return
e:
	H = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[186])) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[187])) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[188])) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[189])) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[190])) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[191])) = Q
	I = 2
	*(*uint8)(unsafe.Add(a, _consts[185])) = uint8(I)
	goto f
c:
	l = h
	goto d
i:
	Fn11116(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11116(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11116(m, 584, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10207(m *base.Module, l0 int32) {
	a := m.M
	var I, aq, ar, J, l, n, o, K, p, q, L, r, s, N, b, d int32
	var as, O, P, at, au, e, t, Q, u, R, v, w, S, x, T, U int32
	var y, V, W, c, f, av, X, Y, aw, ax, Z, aa, ay, g, z, ab int32
	var A, ac, B, C, ad, D, ae, af, E, ag, h, az, aA, ah, ai, aB int32
	var aC, aD, aE int32
	var aF, F, aG, aj, ak, i, al, aH, G, aI, am, an, j, aJ, H, aK int64
	var ao, ap, k int64
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 0 {
	} else {
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aF = *(*int64)(unsafe.Add(a, uint32(l0)))
		J = I
		l = aq
		n = ar
		F = aF
		for {
			if F != 0 {
				L = l
				r = n
				i = F
			} else {
				o = l
				K = n
				for {
					p = o + 8
					q = K + -1088
					aG = *(*int64)(unsafe.Add(a, uint32(o)))
					aj = -9187201950435737472
					ak = aG & aj
					if ak == aj {
						o = p
						K = q
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
				L = p
				r = q
				i = ak ^ -9187201950435737472
			}
			s = J + -1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
			al = (i + -1) & i
			*(*int64)(unsafe.Add(a, uint32(l0))) = al
			N = 0
			b = r + (N-int32(uint32(base.I32_wrap_i64(base.I64_ctz(i)))>>3))*136
			d = *(*int32)(unsafe.Add(a, uint32(b+-136)))
			as = *(*int32)(unsafe.Add(a, _consts[167]))
			if N < as {
				O = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < O {
				} else {
					P = O + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = P
					if P != 0 {
					} else {
						Fn2143(m, d)
						a = m.M
					}
				}
			} else {
				Fn8596(m, d)
				a = m.M
			}
			at = *(*int32)(unsafe.Add(a, uint32(b+-8)))
			if uint32(at) < 2 {
			} else {
				au = *(*int32)(unsafe.Add(a, uint32(b+-16)))
				Fn12725(m, au)
				a = m.M
			}
			e = b + -120
			t = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if t == 0 {
			} else {
				Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if Q == 0 {
				} else {
					u = *(*int32)(unsafe.Add(a, uint32(e)))
					aH = *(*int64)(unsafe.Add(a, uint32(u)))
					R = Q
					v = u
					w = u + 8
					G = (aH ^ -1) & -9187201950435737472
					for {
						if G != 0 {
							y = v
							V = w
							j = G
						} else {
							S = v
							x = w
							for {
								T = x + 8
								U = S + -1088
								aI = *(*int64)(unsafe.Add(a, uint32(x)))
								am = -9187201950435737472
								an = aI & am
								if an == am {
									S = U
									x = T
									continue
								}
								break
								break
							}
							y = U
							V = T
							j = an ^ -9187201950435737472
						}
						W = 0
						c = y + (W-int32(uint32(base.I32_wrap_i64(base.I64_ctz(j)))>>3))*136
						f = *(*int32)(unsafe.Add(a, uint32(c+-136)))
						av = *(*int32)(unsafe.Add(a, _consts[167]))
						if W < av {
							X = *(*int32)(unsafe.Add(a, uint32(f)))
							if 1073741823 < X {
							} else {
								Y = X + -1
								*(*int32)(unsafe.Add(a, uint32(f))) = Y
								if Y != 0 {
								} else {
									Fn2143(m, f)
									a = m.M
								}
							}
						} else {
							Fn8596(m, f)
							a = m.M
						}
						aw = *(*int32)(unsafe.Add(a, uint32(c+-8)))
						if uint32(aw) < 2 {
						} else {
							ax = *(*int32)(unsafe.Add(a, uint32(c+-16)))
							Fn12724(m, ax)
							a = m.M
						}
						Fn10219(m, c+-120)
						a = m.M
						Fn10220(m, c+-72)
						a = m.M
						Z = R + -1
						if Z != 0 {
							R = Z
							v = y
							w = V
							G = (j + -1) & j
							continue
						}
						break
						break
					}
				}
				aa = t * 136
				if aa+t == -145 {
				} else {
					ay = *(*int32)(unsafe.Add(a, uint32(e)))
					Fn12724(m, ay-aa+-136)
					a = m.M
				}
			}
			g = b + -72
			z = *(*int32)(unsafe.Add(a, uint32(g)+4))
			if z == 0 {
			} else {
				ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
				if ab == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(g)))
					aJ = *(*int64)(unsafe.Add(a, uint32(A)))
					ac = ab
					B = A
					C = A + 8
					H = (aJ ^ -1) & -9187201950435737472
					for {
						if H != 0 {
							E = B
							ag = C
							k = H
						} else {
							ad = B
							D = C
							for {
								ae = D + 8
								af = ad + -1024
								aK = *(*int64)(unsafe.Add(a, uint32(D)))
								ao = -9187201950435737472
								ap = aK & ao
								if ap == ao {
									ad = af
									D = ae
									continue
								}
								break
								break
							}
							E = af
							ag = ae
							k = ap ^ -9187201950435737472
						}
						h = E - base.I32_wrap_i64(base.I64_ctz(k))<<4&1920
						az = *(*int32)(unsafe.Add(a, uint32(h+-8)))
						if uint32(az) < 2 {
						} else {
							aA = *(*int32)(unsafe.Add(a, uint32(h+-16)))
							Fn12724(m, aA)
							a = m.M
						}
						Fn10225(m, h+-120)
						a = m.M
						Fn10226(m, h+-72)
						a = m.M
						ah = ac + -1
						if ah != 0 {
							ac = ah
							B = E
							C = ag
							H = (k + -1) & k
							continue
						}
						break
						break
					}
				}
				ai = z << 7
				if ai+z == -137 {
				} else {
					aB = *(*int32)(unsafe.Add(a, uint32(g)))
					Fn12724(m, aB-ai+-128)
					a = m.M
				}
			}
			if s != 0 {
				J = s
				l = L
				n = r
				F = al
				continue
			}
			break
			break
		}
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aC == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if aD == 0 {
		} else {
			aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			Fn12725(m, aE)
			a = m.M
		}
	}
	return
}
func Fn10235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var o, p, q, r, s, t, u, c, v, b, w, g, d, e, h, i int32
	var j, k, x, f, l, y int32
	var n int64
	o = l2
	p = l4
	q = l5
	r = l6
	s = l9
	t = l10
	u = l11
	c = 0
	v = m.G0
	b = v - 192
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(c)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+189)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+170)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+166)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+165)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l7
	g = 8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + g
	Fn10260(m, l0, l1+g, l3, b+152)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if e == c {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = i
			if i != 0 {
			} else {
				Fn2143(m, e)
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if f == 0 {
		} else {
			l = f << 3
			if l+f == -17 {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(b)+16))
				Fn12725(m, y-l+-8)
				a = m.M
			}
		}
	}
	m.G0 = b + 192
	return
}
func Fn10309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, p, q, r, d, b, e, f, s, g int32
	var t, h, i, j, k, l int64
	_ = s
	n = m.G0
	c = n - 48
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((o+-1)&255) {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(p)
a:
	if l1 != 0 {
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	s = 0
	h = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
g:
	m.G0 = c + 48
	return
e:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+64)))
	d = base.B2i32(r != 0)
	goto c
}
func Fn10328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, e, C, D, c, f, p, q, k, E, r, g, F, G, H int32
	var i, s, t, j, I, J, l, h, n, u, v, w, x, o, K, y int32
	var L, d, z, A, N, O int32
	var P, Q, R, S, T, U, V, W, X int64
	B = m.G0
	b = B - 96
	m.G0 = b
	if l3 == 0 {
		goto a
	}
	e = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = m.G0
	c = D - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	k = Fn1798(m, C, f, c+12)
	a = m.M
	if k < q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto i
	}
	r = 0
j:
	i = r
b:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	if -1 < k {
		goto k
	}
	j = c + 24
	P = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	o = 1
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	m.G0 = c + 64
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
e:
	m.G0 = b + 96
	return
a:
	Fn8980(m, b+8, l1, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn10393(m, b+84, b+48)
	a = m.M
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	X = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = X
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto e
h:
	g = Fn4124(m)
	a = m.M
	if g == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	if G == 2 {
		goto q
	}
	Fn8559(m, c+63)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, _consts[170]))
	if F == H {
		goto r
	}
	Fn8560(m, c+24, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	i = g
	goto b
i:
	r = E
	goto j
r:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn8561(m, c+24)
	a = m.M
	i = g
	goto b
k:
	if i == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = J
	h = i
	n = I << 4
t:
	if n == 0 {
		goto u
	}
	u = Fn8986(m, l, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	if u != 0 {
		l = l + 16
		h = u
		n = n + -16
		goto t
	}
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	o = x
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	o = 0
	goto d
l:
	Fn8981(m, b+8)
	a = m.M
	goto a
n:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
}
func Fn10450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, d, W, i, x, j, X, y, p, k, z, b, c, A, B, Y int32
	var Z, l, aa, n, o, q, C, g, D, ab, r, s, t, u, E, v int32
	var F, G, H, I, J, h, K, f, L, ac, e, N, w, O, P, Q int32
	var ad, ae, af, R, S, T, ag, ah, U, ai int32
	var aj, ak, al, am int64
	var an float64
	V = m.G0
	d = V - 48
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j != 0 {
		goto h
	}
	J = 8
i:
	h = Fn12722(m, 20)
	a = m.M
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + -1
	if K != 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = ac + 4
	N = L
l:
	w = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	if w < 0 {
		goto m
	}
	O = 3
n:
	switch O {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + -1
	if Q != 1 {
		goto a
	}
	Fn9639(m, e)
	a = m.M
a:
	T = N + -1
	if T != 0 {
		e = e + 16
		N = T
		goto l
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ag == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn12724(m, ah)
	a = m.M
r:
	if f == -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U + -1
	if U != 1 {
		goto c
	}
	Fn12724(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
s:
	m.G0 = d + 48
	return
j:
	Fn11116(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8566(m, 8, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto s
h:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = j << 4
	p = Fn12722(m, y)
	a = m.M
	if p == 0 {
		goto t
	}
	k = 0
	z = j
u:
	b = d + 32
	c = X + k
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A < 0 {
		goto v
	}
	B = 3
w:
	switch B {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
b:
	G = 16
	Fn10553(m, d+G, d+32)
	a = m.M
	H = p + k
	ak = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = al
	I = z + -1
	if I != 0 {
		k = k + G
		z = I
		goto u
	}
	J = p
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	goto b
d:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8629(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8629(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
	if F < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	goto b
C:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	if 0 <= E {
		goto E
	}
	goto d
B:
	C = -1
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != C {
		goto H
	}
	s = D
	t = C
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	an = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = an
	goto b
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto I
	}
	q = 4
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(Y)
	goto b
v:
	B = A ^ -2147483648
	goto w
I:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = l << 2
	o = Fn12721(m, n)
	a = m.M
	if o == 0 {
		goto G
	}
	if n == 0 {
		q = o
		goto f
	}
	base.MemoryCopy(m, o, aa, n)
	q = o
	goto f
H:
	if g == 0 {
		s = 1
		t = 0
		goto e
	}
	r = Fn12721(m, g)
	a = m.M
	if r == 0 {
		goto F
	}
	if g == 0 {
		goto J
	}
	base.MemoryCopy(m, r, D, g)
J:
	s = r
	t = g
	goto e
q:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + -1
	if S != 1 {
		goto a
	}
	Fn9640(m, e)
	a = m.M
	goto a
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae < 1 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn12724(m, af)
	a = m.M
	goto a
o:
	if w == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12724(m, ad)
	a = m.M
	goto a
m:
	O = w ^ -2147483648
	goto n
}
func Fn10629(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, f, aa, ab, x, g, ac, ad, y, b, z, ae, af, c, ag, A int32
	var ah, ai, aj, B, C, ak, al, q, am, r, D, i, E, F, an, ao int32
	var ap, aq, ar, as, at, au, av, G, aw, d, H, s, ax, I, t, u int32
	var ay, n, az, J, aA, j, K, L, k, o, N, O, P, v, Q, aB int32
	var aC, R, S, aD, l, aE, aF, aG, aH, aI, e, p, T, U, V, W int32
	var X, aJ, h int32
	var w, Y int64
	Z = m.G0
	f = Z - 48
	m.G0 = f
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	if aa == 3 {
		y = 20514224
		goto k
	}
	ab = m.G0
	x = 16
	g = ab - x
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19603540
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn8568(m, f+8, 20514184, 4616, 19579865, 12, g+4)
	a = m.M
	m.G0 = g + x
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = ad
k:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ae == 3 {
		goto n
	}
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	if ag != A {
		goto e
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ah
	aj = Fn4271(m)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	if B == C {
		goto o
	}
	Fn4272(m, aj)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = ai
	al = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if al == ak {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	q = *(*int32)(unsafe.Add(a, _consts[198]))
	if 2 < uint32(q) {
		goto q
	}
	am = Fn11389(m, q)
	a = m.M
	i = am
r:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + -1
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if E != 1 {
		goto s
	}
	Fn11390(m, i)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	if w == Y {
		goto t
	}
p:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	an = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = F
	ao = Fn4271(m)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ap == 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Fn11403(m, l0+28, c+8)
	a = m.M
u:
	Fn4272(m, ao)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = an
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if ar == aq {
		goto v
	}
	Fn8558(m)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 1 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at != 0 {
		goto f
	}
	m.G0 = c + 16
	G = l0 + 24
w:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
x:
	s = 0
	if d == s {
		e = s
		goto a
	}
	if b == 0 {
		e = s
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if I&67108864 == 0 {
		goto y
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = Fn3720(m, u, 2)
	a = m.M
	if ay == t {
		goto z
	}
	n = u + 88
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	aA = *(*int32)(unsafe.Add(a, _consts[199]))
	j = Fn3051(m, 16925332)
	a = m.M
	if j == J {
		goto c
	}
	Fn4106(m, u, aA, j)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	k = 0
	Fn4118(m, 16925283, k)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if o == k {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = k
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		e = k
		goto a
	}
	Fn2143(m, o)
	a = m.M
	p = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	m.G0 = f + 48
	return base.B2i32(p != 0)
i:
	Fn8589(m, 19780656, 81, 19765468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = 16
	aJ = m.G0
	h = aJ - X
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 19579865
	Fn11407(m, f+X)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8589(m, 16964439, h+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au != 1 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av != 0 {
		goto i
	}
	G = l0 + 24
	goto w
f:
	Fn8668(m, 19780656, 40, 19765548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11404(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10196(m, c+8, 17064835, 20104814, 20104848)
	a = m.M
	goto j
q:
	r = q + -8
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	if D <= -1 {
		goto j
	}
	i = r
	goto r
a:
	p = e
	goto d
y:
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if aD&64 != 0 {
		goto A
	}
	l = d
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	if -1 < aF {
		goto b
	}
	if -1 < I {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if aG&1073741824 == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if aH&64 == 0 {
		goto b
	}
	aI = Fn2626(m, l, b)
	a = m.M
	p = aI
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if P < 1 {
		e = t
		goto a
	}
	v = b + 16
	Q = P
C:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = Fn4117(m, d, aB)
	a = m.M
	if aC != 0 {
		goto D
	}
	R = Q + -1
	if R == 0 {
		e = t
		goto a
	}
	v = v + 4
	Q = R
	goto C
D:
	p = 1
	goto d
b:
	e = base.B2i32(l == b)
	goto a
A:
	l = S
	goto B
}
func Fn10630(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, f, aa, ab, x, g, ac, ad, y, b, z, ae, af, c, ag, A int32
	var ah, ai, aj, B, C, ak, al, q, am, r, D, i, E, F, an, ao int32
	var ap, aq, ar, as, at, au, av, G, aw, d, H, s, ax, I, t, u int32
	var ay, n, az, J, aA, j, K, L, k, o, N, O, P, v, Q, aB int32
	var aC, R, S, aD, l, aE, aF, aG, aH, aI, e, p, T, U, V, W int32
	var X, aJ, h int32
	var w, Y int64
	Z = m.G0
	f = Z - 48
	m.G0 = f
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[200])))
	if aa == 3 {
		y = 20515568
		goto k
	}
	ab = m.G0
	x = 16
	g = ab - x
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 19606260
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Fn8568(m, f+8, 20515528, 4620, 19579895, 18, g+4)
	a = m.M
	m.G0 = g + x
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac != 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = ad
k:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ae == 3 {
		goto n
	}
	af = m.G0
	c = af - 16
	m.G0 = c
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	if ag != A {
		goto e
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ah
	aj = Fn4271(m)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(B)
	if B == C {
		goto o
	}
	Fn4272(m, aj)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = ai
	al = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if al == ak {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	q = *(*int32)(unsafe.Add(a, _consts[198]))
	if 2 < uint32(q) {
		goto q
	}
	am = Fn11389(m, q)
	a = m.M
	i = am
r:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + -1
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if E != 1 {
		goto s
	}
	Fn11390(m, i)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	if w == Y {
		goto t
	}
p:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	an = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = F
	ao = Fn4271(m)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ap == 3 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Fn11403(m, l0+28, c+8)
	a = m.M
u:
	Fn4272(m, ao)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = an
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if ar == aq {
		goto v
	}
	Fn8558(m)
	a = m.M
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 1 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at != 0 {
		goto f
	}
	m.G0 = c + 16
	G = l0 + 24
w:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
x:
	s = 0
	if d == s {
		e = s
		goto a
	}
	if b == 0 {
		e = s
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if I&67108864 == 0 {
		goto y
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = Fn3720(m, u, 2)
	a = m.M
	if ay == t {
		goto z
	}
	n = u + 88
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	aA = *(*int32)(unsafe.Add(a, _consts[199]))
	j = Fn3051(m, 16925332)
	a = m.M
	if j == J {
		goto c
	}
	Fn4106(m, u, aA, j)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	k = 0
	Fn4118(m, 16925283, k)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if o == k {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		e = k
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		e = k
		goto a
	}
	Fn2143(m, o)
	a = m.M
	p = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto g
	}
	Fn2143(m, d)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	m.G0 = f + 48
	return base.B2i32(p != 0)
i:
	Fn8589(m, 19780656, 81, 19765468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = 16
	aJ = m.G0
	h = aJ - X
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(h))) = 19579895
	Fn11407(m, f+X)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8589(m, 16964439, h+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au != 1 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av != 0 {
		goto i
	}
	G = l0 + 24
	goto w
f:
	Fn8668(m, 19780656, 40, 19765548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11404(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10196(m, c+8, 17064835, 20104814, 20104848)
	a = m.M
	goto j
q:
	r = q + -8
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	if D <= -1 {
		goto j
	}
	i = r
	goto r
a:
	p = e
	goto d
y:
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if aD&64 != 0 {
		goto A
	}
	l = d
B:
	aE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	if -1 < aF {
		goto b
	}
	if -1 < I {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if aG&1073741824 == 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if aH&64 == 0 {
		goto b
	}
	aI = Fn2626(m, l, b)
	a = m.M
	p = aI
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if P < 1 {
		e = t
		goto a
	}
	v = b + 16
	Q = P
C:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = Fn4117(m, d, aB)
	a = m.M
	if aC != 0 {
		goto D
	}
	R = Q + -1
	if R == 0 {
		e = t
		goto a
	}
	v = v + 4
	Q = R
	goto C
D:
	p = 1
	goto d
b:
	e = base.B2i32(l == b)
	goto a
A:
	l = S
	goto B
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, c, h, n, r, s, e, x, i, o, f, y, j, p int32
	var k, z, A, t, g, d, l, q, u int32
	var B, C, D, E, F, G, H, I, J, K int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == -1 {
		goto f
	}
	Fn9659(m, b, l1)
	a = m.M
	c = Fn12721(m, 72)
	a = m.M
	if c == 0 {
		goto g
	}
	if l3 == 0 {
		n = 1
		goto a
	}
	h = Fn12721(m, l3)
	a = m.M
	if h == 0 {
		goto h
	}
	if l3 == 0 {
		n = h
		goto a
	}
	base.MemoryCopy(m, h, l2, l3)
	n = h
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
i:
	m.G0 = b + 80
	return
j:
	Fn8589(m, 19766924, 145, 19582480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8566(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		o = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn12722(m, e)
	a = m.M
	if i == 0 {
		goto l
	}
	if e == 0 {
		o = i
		goto b
	}
	base.MemoryCopy(m, i, x, e)
	o = i
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == 0 {
		p = s
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = Fn12722(m, f)
	a = m.M
	if j == 0 {
		goto k
	}
	if f == 0 {
		p = j
		goto c
	}
	base.MemoryCopy(m, j, y, f)
	p = j
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k == 0 {
		goto d
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[167]))
	if A <= z {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483588
	g = b + 40
	d = Fn12721(m, 72)
	a = m.M
	if d == 0 {
		goto m
	}
	if l3 == 0 {
		q = 1
		goto e
	}
	l = Fn12721(m, l3)
	a = m.M
	if l == 0 {
		goto n
	}
	if l3 == 0 {
		q = l
		goto e
	}
	base.MemoryCopy(m, l, l2, l3)
	q = l
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto i
h:
	Fn8629(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8566(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8629(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8566(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, j, b, f, g, k, l, c, d, e, n int32
	var o, p int64
	h = l3
	i = l4
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(i)
	Fn10153(m, b+12, l1, l2, b+32)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 2 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[201])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[202]))))
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = Fn12722(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 48
	return
d:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
}
func Fn10912(m *base.Module, l0 int32) {
	a := m.M
	var p, g, q, h, N, r, s, O, P, Q, t, R, S, i, T, U int32
	var V, W, f, j, u, X, v, w, x, y, z, A, Y, k, l, B int32
	var C, D, Z, b, E, e, F, G, aa, c, H, ab, d, ac, n, o int32
	var I, J, K, L, ad, ae int32
	_, _ = X, ad
	p = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto f
	}
	q = -4
	h = l0 + q
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = N & q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = g + 4
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O&3 | r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	t = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S & 1
f:
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	if i <= -1 {
		goto g
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = i + 1
	U = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if U == T {
		goto h
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if j == 1 {
		goto i
	}
	u = j
j:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(u)
	if j != 1 {
		goto a
	}
	X = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(v)
	if v == w {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[172]))
	if y == x {
		goto l
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	Y = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, _consts[174])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[172])) = z
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(z)
	k = x
m:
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
	Fn2143(m, l)
	a = m.M
c:
	D = k + 4
	if y<<2 != D {
		k = D
		goto m
	}
	if Y == 0 {
		goto a
	}
	Fn12724(m, A)
	a = m.M
a:
	m.G0 = f + 16
h:
	Fn9350(m, l0+40)
	a = m.M
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto o
	}
	if b == 20218840 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		o = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if G != 0 {
		o = G
		goto b
	}
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = 19766744
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8589(m, 16780778, c+8, 19766764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ae + -1
	return
o:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	if i != -1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, n+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = V
	goto j
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(Z)
	goto a
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if H != 0 {
		o = H
		goto b
	}
	ab = m.G0
	d = ab - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = 19766780
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16780778, d+8, 19766820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10932(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, b, p, V, W, X, Y, l, q, z, Z, A, B, C, D, E int32
	var F, aa, r, s, G, H, I, ab, c, t, u, ac, J, ad, ae, h int32
	var v, d, af, K, n, o, f, e, ag, ah, L, N, ai, aj, ak, O int32
	var al, P, Q, am, an, g, R, S, ao, ap, aq, i, j, ar, as, w int32
	var x, at, au, T, av, aw, ax, k, ay, az, aA, aB, y int32
	_, _ = Z, az
	U = m.G0
	b = U - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[167]))
	if p <= -1 {
		goto i
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = p + 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if W == V {
		goto j
	}
	X = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	q = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if q == 1 {
		goto k
	}
	z = q
l:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(z)
	if q != 1 {
		goto c
	}
	Z = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(A)
	if A == B {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	if D == C {
		goto n
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[173]))
	aa = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, _consts[174])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[172])) = E
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(E)
	r = C
o:
	s = *(*int32)(unsafe.Add(a, uint32(F+r)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, s)
	a = m.M
f:
	I = r + 4
	if D<<2 != I {
		r = I
		goto o
	}
	if aa == 0 {
		goto c
	}
	Fn12724(m, F)
	a = m.M
c:
	m.G0 = l + 16
j:
	c = l0 + 8
	t = 24
	u = 20
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if ac != 1 {
		i = t
		j = u
		goto a
	}
	J = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 1 {
		goto p
	}
	K = l0 + 12
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(f) < uint32(e) {
		goto b
	}
	if uint32(n) < uint32(f) {
		goto b
	}
	if e == n {
		goto g
	}
	if e == 0 {
		goto r
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if ag <= -65 {
		goto b
	}
r:
	if f == n {
		goto g
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o+f))))
	if ah <= -65 {
		goto b
	}
g:
	L = f - e
	N = o + e
s:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = N
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai != 1 {
		i = t
		j = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak != 47 {
		i = t
		j = u
		goto a
	}
	O = 76
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if al == 3 {
		i = 80
		j = O
		goto a
	}
	P = 80
	Q = l0 + P
	am = 0
	an = m.G0
	g = an - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = am
	S = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	if ao == 3 {
		goto t
	}
	Fn9150(m, Q, g+4)
	a = m.M
h:
	m.G0 = g + 16
	i = P
	j = O
a:
	ar = *(*int32)(unsafe.Add(a, uint32(c+i)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+32)
	Fn8586(m, b+20, 17041677, b+40)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < x {
		goto u
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, au, 16908986)
	a = m.M
	k = at
d:
	if k != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if ay != 0 {
			Fn12725(m, w)
			a = m.M
		}
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = aA + -1
		m.G0 = b + 48
		return k
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aB = m.G0
	y = aB - 16
	m.G0 = y
	if p != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, y+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = X
	goto l
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(ab)
	goto c
m:
	Fn10196(m, l+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8630(m, o, n, e, f, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != 0 {
		K = l0 + 20
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d == 0 {
		goto e
	}
	if uint32(d) < uint32(h) {
		goto w
	}
	if h == d {
		goto e
	}
x:
	Fn8630(m, v, h, d, h, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = h - d
	N = v + d
	goto s
w:
	af = int32(*(*int8)(unsafe.Add(a, uint32(v+d))))
	if af < -64 {
		goto x
	}
	goto e
t:
	Fn4272(m, S)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = R
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if aq == ap {
		goto h
	}
	Fn8558(m)
	a = m.M
	goto h
u:
	if w != 0 {
		T = 0
		av = Fn3049(m, w, x, 1, T, T)
		a = m.M
		k = av
		goto d
	}
	if x == 0 {
		k = 20276568
		goto d
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, ax, 16909038)
	a = m.M
	k = aw
	goto d
v:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, h, d, i, e, s, t, f, u, v int32
	var w, x, y, z, g, A, B, C, D, E, j, k, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 19776324, 9)
	a = m.M
	c = r
a:
	m.G0 = b + 32
	return c
b:
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776815, 5)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t&128 != 0 {
		goto c
	}
	f = 1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	v = Fn11061(m, l0, l1)
	a = m.M
	if v != 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = w
	k = y
d:
	F = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777040, 1)
	a = m.M
	c = F
	goto a
c:
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn11061(m, l0, b+16)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19631421, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto d
}
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, d, k, u, l, v, w, x, y, n, z, o, A, f, g, B int32
	var b, C, D, h, E, c, F, e, G int32
	var i, p, q, H, j, r, s int64
	t = m.G0
	d = t - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	Fn11024(m, d, l1, l2, l5, l4)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	H = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	m.G0 = d + 32
	return
f:
	F = m.G0
	e = F - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19768424
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19768460
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 19767744
	E = m.G0
	c = E - 32
	m.G0 = c
	if uint32(l3) < uint32(l4) {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
d:
	f = 0
	g = 19767760
	B = m.G0
	b = B - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	i = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(f) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(l5) < uint32(l4) {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if !(uint32(u) <= uint32(l5-l4)) {
		Fn11024(m, d, l1, l2, l5, l4)
		a = m.M
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, d+16, k+(v+-1)&-8+8, l2+l4, l2+l5)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != 1 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = y - l2
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = z - l2
	if uint32(o) < uint32(n) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	p = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, O, j, P, Q, y, k, z, e, l, n, o, g, p, q, r int32
	var R, S, f, s, A, T, B, t, C, U, V, W, X, D, u, E int32
	var v, F, G, Y, b, Z, c, aa, H, w, ab, h, I, ac, i, J int32
	var ad, d int32
	var K, L, N int64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x) <= uint32(l2) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = O + l2*20
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = l1 + 12
	z = 0
	l = y
	o = y * 9
	p = z
	r = z
	e = l
	n = o
	g = p
	q = r
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != R {
		goto a
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	s = 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = A << 1
	if uint32(s) < uint32(B) {
		goto f
	}
	t = s
g:
	C = 1
	Fn11023(m, f+s, A, T, t, C, 9)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != C {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = m.G0
	d = ad - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = N | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N | base.I64_extend_i32_u(d+12)
	Fn8589(m, 16778292, d+16, 19624052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G0
	i = ac - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 19782496
	J = 19621736
	Fn9153(m, 0, i+8, J, i+12, J, 19624068, 55, 19624096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G0
	h = ab - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19782496
	I = 19621736
	Fn9153(m, 0, h+8, I, h+12, I, 19624112, 65, 19624144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
a:
	D = 1
	u = e + D
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = E + n
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(q)
	F = 0
	*(*int32)(unsafe.Add(a, uint32(v+5))) = F
	*(*int32)(unsafe.Add(a, uint32(v+D))) = l3
	if g == F {
		goto j
	}
	if uint32(e) < uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(E+g*9)+5)) = e
l:
	H = 255
	w = q&H + 1
	if w&H == w {
		l = u
		o = n + 9
		p = e
		r = w
		e = l
		n = o
		g = p
		q = r
		goto e
	}
	goto i
f:
	t = B
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	m.G0 = f + 16
	goto a
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+l2*20))) = e
	goto l
k:
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L | base.I64_extend_i32_u(c+12)
	Fn8589(m, 16778292, c+16, 19624160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l2) < uint32(G) {
		goto m
	}
	Y = m.G0
	b = Y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K | base.I64_extend_i32_u(b+12)
	Fn8589(m, 16778292, b+16, 19624176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11121(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, t, H, f, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 73459 {
		goto b
	}
	c = 18
c:
	q = c | 9
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[203])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d | 4
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[203])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = 2
	t = e + s
	H = *(*int32)(unsafe.Add(a, uint32(t<<(uint(s)%32))+uint32(_consts[203])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = t
i:
	u = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[203])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[203])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[203])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	k = int32(uint32(L) >> 21)
	if 34 < uint32(i) {
		B = 927
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn11158(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, t, H, f, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 69291 {
		goto b
	}
	c = 16
c:
	q = c | 8
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[207])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d | 4
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[207])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = 2
	t = e | s
	H = *(*int32)(unsafe.Add(a, uint32(t<<(uint(s)%32))+uint32(_consts[207])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = t
i:
	u = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[207])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[207])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[207])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	k = int32(uint32(L) >> 21)
	if 31 < uint32(i) {
		B = 779
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn11162(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, H, f, t, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 111356 {
		goto b
	}
	c = 30
c:
	q = c + 15
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[211])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d + 7
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[211])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = e + 4
	H = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[211])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = s
i:
	t = 2
	u = f + t
	I = *(*int32)(unsafe.Add(a, uint32(u<<(uint(t)%32))+uint32(_consts[211])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[211])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[211])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	k = int32(uint32(L) >> 21)
	if 58 < uint32(i) {
		B = 1461
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, q, e, g, r, o, p, s, t, J, u, d, v, w, x, K int32
	var y, L, z, A, f, B, N, h, O, b, i, j, P, c, C, D int32
	var E int32
	var k, F, G, l, H, I int64
	n = (l2+3)&-4 - l2
	if uint32(l3) < uint32(n) {
		g = l3
		r = l3
		goto a
	}
	q = (l3 - n) & 7
	e = l3 - q
	if uint32(l3) < uint32(q) {
		goto b
	}
	g = e
	r = n
a:
	o = l3 - g
	p = l3 + l2 + -1
c:
	if o == 0 {
		goto d
	}
	s = -1
	t = o + s
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J != l1&255 {
		o = t
		p = p + s
		goto c
	}
	C = t + g
e:
	D = C
	E = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	return
g:
	i = 0
	j = 19633052
	P = m.G0
	c = P - 32
	m.G0 = c
	if uint32(l3) < uint32(i) {
		goto h
	}
	if uint32(l3) < uint32(d) {
		goto i
	}
	l = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(i) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 19633068
	O = m.G0
	b = O - 32
	m.G0 = b
	if uint32(l3) < uint32(e) {
		goto k
	}
	if uint32(l3) < uint32(l3) {
		goto l
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(l3) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = l1 & 255 * 16843009
	d = g
n:
	if uint32(d) <= uint32(r) {
		goto o
	}
	v = -8
	w = 16843008
	x = l2 + d
	K = *(*int32)(unsafe.Add(a, uint32(x+v)))
	y = K ^ u
	L = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	z = L ^ u
	A = -2139062144
	if (w-y|y)&(w-z|z)&A == A {
		d = d + v
		goto n
	}
o:
	if uint32(l3) < uint32(d) {
		goto g
	}
	f = d
p:
	if f == 0 {
		D = f
		E = 0
		goto f
	}
	B = f + -1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-1+f))))
	if N == l1&255 {
		C = B
		goto e
	}
	f = B
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11169(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, F, d, r, G, e, s, H, f, t, u, I, g, v int32
	var J, h, w, K, x, y, z, i, j, L, k, N, A, B, O, C int32
	var l, D, b, P, E, n, o int32
	p = 0
	if uint32(l0) < 101595 {
		goto b
	}
	c = 27
c:
	q = c + 13
	F = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[215])))
	if uint32(l0) < uint32(F&2097151) {
		goto d
	}
	d = q
e:
	r = d + 7
	G = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[215])))
	if uint32(l0) < uint32(G&2097151) {
		goto f
	}
	e = r
g:
	s = e + 3
	H = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[215])))
	if uint32(l0) < uint32(H&2097151) {
		goto h
	}
	f = s
i:
	t = 2
	u = f + t
	I = *(*int32)(unsafe.Add(a, uint32(u<<(uint(t)%32))+uint32(_consts[215])))
	if uint32(l0) < uint32(I&2097151) {
		goto j
	}
	g = u
k:
	v = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[215])))
	if uint32(l0) < uint32(J&2097151) {
		goto l
	}
	h = v
m:
	w = 2
	K = *(*int32)(unsafe.Add(a, uint32(h<<(uint(w)%32))+uint32(_consts[215])))
	x = 11
	y = K << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	i = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + h
	j = i << (uint(w) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	k = int32(uint32(L) >> 21)
	if 52 < uint32(i) {
		B = 1547
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	A = int32(uint32(N) >> 21)
	if i == 0 {
		C = p
		l = A
		goto o
	}
	B = A
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	C = O & 2097151
	l = B
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	D = 0
	b = k
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))))
	E = D + P
	if uint32(l0-C) < uint32(E) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		D = E
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn11170(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, E, d, r, F, e, s, G, f, t, H, g, u, I int32
	var h, v, J, w, x, y, i, j, K, k, L, z, A, N, B, l int32
	var C, b, O, D, n, o int32
	p = 0
	if uint32(l0) < 71248 {
		goto b
	}
	c = 22
c:
	q = c + 11
	E = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[219])))
	if uint32(l0) < uint32(E&2097151) {
		goto d
	}
	d = q
e:
	r = d + 5
	F = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[219])))
	if uint32(l0) < uint32(F&2097151) {
		goto f
	}
	e = r
g:
	s = e + 3
	G = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[219])))
	if uint32(l0) < uint32(G&2097151) {
		goto h
	}
	f = s
i:
	t = f + 1
	H = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[219])))
	if uint32(l0) < uint32(H&2097151) {
		goto j
	}
	g = t
k:
	u = g + 1
	I = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[219])))
	if uint32(l0) < uint32(I&2097151) {
		goto l
	}
	h = u
m:
	v = 2
	J = *(*int32)(unsafe.Add(a, uint32(h<<(uint(v)%32))+uint32(_consts[219])))
	w = 11
	x = J << (uint(w) % 32)
	y = l0 << (uint(w) % 32)
	i = base.B2i32(x == y) + base.B2i32(uint32(x) < uint32(y)) + h
	j = i << (uint(v) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	k = int32(uint32(K) >> 21)
	if 42 < uint32(i) {
		A = 295
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	z = int32(uint32(L) >> 21)
	if i == 0 {
		B = p
		l = z
		goto o
	}
	A = z
n:
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	B = N & 2097151
	l = A
o:
	if l+(k^-1) == 0 {
		o = k
		goto a
	}
	C = 0
	b = k
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))))
	D = C + O
	if uint32(l0-B) < uint32(D) {
		o = b
		goto a
	}
	n = b + 1
	if l+-1 != n {
		C = D
		b = n
		goto p
	}
	o = n
a:
	return o & 1
b:
	c = p
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
j:
	g = f
	goto k
l:
	h = g
	goto m
}
func Fn11368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, p, r, k, c, q, s, t, u, v, e, w, f, l, x int32
	var n, o, y, g, h, i, j, z int32
	var A, B, C, D, E, F int64
	_, _, _ = t, u, v
	if l2 == 0 {
		goto e
	}
	d = l2 << 2
	b = Fn12722(m, d)
	a = m.M
	if b == 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	base.MemoryCopy(m, b, l1, d)
g:
	p = l2 << 2
	r = *(*int32)(unsafe.Add(a, uint32(b+p+-4)))
	if r == 0 {
		goto h
	}
	h = l2
	i = b
	j = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(z)
	return
i:
	e = c << 2
	w = m.G0
	f = w - 16
	m.G0 = f
	if 4 <= uint32(e) {
		goto j
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	x = Fn12729(m, f+12, 4, e)
	a = m.M
	if x != 0 {
		g = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		g = l
		goto b
	}
	if uint32(d) < uint32(e) {
		goto k
	}
	o = e
l:
	if o == 0 {
		goto m
	}
	base.MemoryCopy(m, n, b, o)
m:
	Fn12724(m, b)
	a = m.M
	g = n
b:
	m.G0 = f + 16
	if g != 0 {
		h = c
		i = g
		j = c
		goto a
	}
	Fn8566(m, 4, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn12725(m, b)
	a = m.M
	v = 0
	E = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, _consts[224]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
n:
	if c != 0 {
		goto i
	}
	goto c
f:
	Fn8566(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = 0
	C = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, _consts[224]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	Fn12725(m, b)
	a = m.M
	return
o:
	if 4 <= uint32(l2) {
		goto c
	}
	goto d
p:
	if uint32(c) < uint32(int32(uint32(l2)>>2)) {
		goto n
	}
	if c == 0 {
		goto d
	}
	h = l2
	i = b
	j = c
	goto a
e:
	t = 0
	A = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, _consts[224]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	return
h:
	k = p
	c = l2
q:
	if k == 0 {
		goto o
	}
	q = k + -4
	s = *(*int32)(unsafe.Add(a, uint32(q+b)))
	if s == 0 {
		k = q
		c = c + -1
		goto q
	}
	if uint32(c) <= uint32(l2) {
		goto p
	}
	h = l2
	i = b
	j = l2
	goto a
j:
	y = Fn12727(m, b, e)
	a = m.M
	g = y
	goto b
k:
	o = d
	goto l
}
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, i, I, J, K, L, d, j, q, N, r, s, t, u, v int32
	var w, O, k, l, x, y, z, P, e, A, B, f, Q, R, n, C int32
	var S, T, U, V, W, o, g, X, Y, D, h, E, F, Z, c, aa int32
	var ab, G, ac, ad, ae, p int32
	_, _ = N, ac
	H = m.G0
	b = H - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	if i <= -1 {
		goto d
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = i + 1
	J = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if J == I {
		goto e
	}
	K = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(q)
	if j != 1 {
		goto b
	}
	N = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[173]))
	O = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, _consts[174])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[172])) = v
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(v)
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(w+k)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2143(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if O == 0 {
		goto b
	}
	Fn12724(m, w)
	a = m.M
b:
	m.G0 = d + 16
e:
	if l1 != 0 {
		goto k
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23
	*(*int32)(unsafe.Add(a, uint32(e))) = 19764924
	o = e
	g = 19764908
m:
	if o != 0 {
		goto n
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Y + 88
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	if h == X {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
a:
	G = -1
o:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = ad + -1
	m.G0 = b + 48
	return G
l:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = m.G0
	p = ae - 16
	m.G0 = p
	if i != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, p+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = K
	goto g
i:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(P)
	goto b
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn8562(m, o, aa, ab)
	a = m.M
	goto a
q:
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8589(m, 16780778, c+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.T0[l2].(func(*base.Module, int32, int32, int32))(m, b+8, l0, l1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		G = A
		goto o
	}
	if B != 2 {
		goto r
	}
	f = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11429(m, f, A, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		goto t
	}
	Fn4104(m, n)
	a = m.M
u:
	goto a
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 1 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = W
	g = V
	goto m
s:
	Fn8563(m, 19765564, 60, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(n+4)))
	T = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8562(m, C, S, T)
	a = m.M
	goto u
p:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, i, v, b, w, d, I, j, x, y, z, J, k, f, l int32
	var n, A, K, B, e, L, o, C, D, E, N, p, g, q, O, P int32
	var h, r, F, s, t, u int32
	var G int64
	H = m.G0
	c = H - 16
	m.G0 = c
	i = 1
	v = 4
	G = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == 0 {
		goto i
	}
	s = 0
	t = i
	u = v
e:
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(G)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		s = 0
		t = i
		u = v
		goto e
	}
	if l1 == 0 {
		goto j
	}
	if 8 < uint32(l4) {
		goto k
	}
	if uint32(l4) <= uint32(b) {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l4) {
		goto m
	}
	d = w
n:
	if d != 16 {
		goto o
	}
	I = Fn12722(m, b)
	a = m.M
	k = I
p:
	if k != 0 {
		goto q
	}
	l = 48
f:
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto a
	}
	A = l5 * l1
	if A == 0 {
		goto r
	}
	base.MemoryCopy(m, n, l2, A)
r:
	Fn12725(m, l2)
	a = m.M
	r = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	F = 0
s:
	s = b
	t = F
	u = 8
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	F = i
	goto s
d:
	if h != 0 {
		r = h
		goto g
	}
	goto a
j:
	if b != 0 {
		goto t
	}
	r = l4
	goto g
l:
	K = Fn12727(m, l2, b)
	a = m.M
	h = K
	goto d
m:
	d = l4
	goto n
b:
	l = f
	goto f
o:
	j = 28
	if d&3 != 0 {
		f = j
		goto b
	}
	x = int32(uint32(d) >> 2)
	if x == 0 {
		f = j
		goto b
	}
	if 1 < uint32(base.I32_popcnt(x)) {
		f = j
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		l = 48
		goto f
	}
	y = 16
	if uint32(y) < uint32(d) {
		goto u
	}
	z = y
v:
	J = Fn12730(m, z, b)
	a = m.M
	k = J
	goto p
u:
	z = d
	goto v
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	f = 0
	goto b
t:
	if 8 < uint32(l4) {
		goto w
	}
	if uint32(l4) <= uint32(b) {
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = 4
	if uint32(B) < uint32(l4) {
		goto y
	}
	e = B
z:
	if e != 16 {
		goto A
	}
	L = Fn12722(m, b)
	a = m.M
	p = L
B:
	if p != 0 {
		goto C
	}
	q = 48
h:
	if q != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = O
	goto d
x:
	P = Fn12722(m, b)
	a = m.M
	h = P
	goto d
y:
	e = l4
	goto z
c:
	q = g
	goto h
A:
	o = 28
	if e&3 != 0 {
		g = o
		goto c
	}
	C = int32(uint32(e) >> 2)
	if C == 0 {
		g = o
		goto c
	}
	if 1 < uint32(base.I32_popcnt(C)) {
		g = o
		goto c
	}
	if !(uint32(b) <= uint32(-64-e)) {
		q = 48
		goto h
	}
	D = 16
	if uint32(D) < uint32(e) {
		goto D
	}
	E = D
E:
	N = Fn12730(m, E, b)
	a = m.M
	p = N
	goto B
D:
	E = e
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	g = 0
	goto c
}
func Fn11554(m *base.Module, l0 int32) {
	a := m.M
	var G, q, c, j, r, s, H, f, t, I, u, v, l, n, J, K int32
	var L, N, h, g, w, x, d, O, P, y, z, k, A, Q, i, B int32
	var C, o, p, R, b, S, e, T int32
	var D, E, F int64
	G = m.G0
	q = 16
	c = G - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	j = c + 4
	r = 9
	s = 1
	H = m.G0
	f = H - q
	m.G0 = f
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = 8
	v = t << 1
	if uint32(r) < uint32(v) {
		goto a
	}
	l = r
b:
	if uint32(l) < uint32(u) {
		goto c
	}
	n = l
d:
	Fn11528(m, f+4, t, I, n, s, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J != 1 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, K, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = h + g
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(x)
	d = g + 9
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P&2 == x {
		goto g
	}
	y = g & 3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if y != 0 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+9)) = int32(uint32(g+-4) >> 2)
g:
	if 2147483628 <= uint32(g) {
		goto j
	}
	z = g&2147483644 + 20
	k = Fn12722(m, z)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, k+8, h, d)
l:
	if O != 0 {
		Fn12725(m, h)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
a:
	l = v
	goto b
c:
	n = u
	goto d
e:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	m.G0 = f + 16
	goto f
k:
	Fn11116(m, z, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = m.G0
	e = S - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19760164
	T = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19625120
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = 9
	o = 13
	p = 19774020
	R = m.G0
	b = R - 32
	m.G0 = b
	if uint32(d) < uint32(C) {
		goto m
	}
	if uint32(d) < uint32(o) {
		goto n
	}
	D = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = 0
	Q = m.G0
	i = Q - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19782496
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c + 4
	B = 19631280
	Fn9153(m, A, i+8, B, i+12, B, A, c, 19774036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	E = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11589(m *base.Module, l0 int32) {
	a := m.M
	var V, j, g, k, c, l, w, h, x, n, i, y, o, z, W, X int32
	var Y, Z, d, p, A, aa, B, q, C, ab, ac, ad, ae, af, r, D int32
	var E, F, G, f, H, s, I, t, J, ag, ah, ai, aj, e, u, K int32
	var ak, L, v, N, al, am, an, ao, ap, O, P, Q, R, S, T, aq int32
	var ar, b int32
	var U int64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if V != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto d
	}
	g = 0
	k = 1
	c = j
e:
	if uint32(c) <= uint32(g) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = l + k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	x = 97
	if uint32(x) < uint32(h) {
		goto g
	}
	n = x
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = 122
	if uint32(i) < uint32(y) {
		goto i
	}
	o = y
j:
	if uint32(n) <= uint32(o) {
		goto k
	}
	G = l
	f = c
l:
	H = 65
	if uint32(H) < uint32(h) {
		goto m
	}
	s = H
n:
	I = 90
	if uint32(i) < uint32(I) {
		goto o
	}
	t = I
p:
	if uint32(s) <= uint32(t) {
		goto q
	}
	S = f
r:
	T = g + 1
	if j != T {
		g = T
		k = k + 2
		c = S
		goto e
	}
d:
	Fn11583(m, l0)
	a = m.M
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aq)
c:
	return
f:
	ar = m.G0
	b = ar - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U | base.I64_extend_i32_u(b+12)
	Fn8589(m, 16778292, b+16, 19780252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = -32
	W = o + z
	X = n + z
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != Y {
		r = l
		goto a
	}
	Z = m.G0
	d = Z - 16
	m.G0 = d
	p = 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = A << 1
	if uint32(p) < uint32(B) {
		goto s
	}
	q = p
t:
	C = 1
	Fn12062(m, d+p, A, aa, q, C, 2)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != C {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = h
	goto h
i:
	o = i
	goto j
a:
	D = 1
	E = c + D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	F = r + c<<(uint(D)%32)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(X)
	G = r
	f = E
	goto l
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = af
	goto a
s:
	q = B
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	m.G0 = d + 16
	goto v
q:
	J = 32
	ag = t + J
	ah = s + J
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != ai {
		O = G
		goto b
	}
	aj = m.G0
	e = aj - 16
	m.G0 = e
	u = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = K << 1
	if uint32(u) < uint32(L) {
		goto w
	}
	v = u
x:
	N = 1
	Fn12062(m, e+u, K, ak, v, N, 2)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al != N {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = h
	goto n
o:
	t = i
	goto p
b:
	P = 1
	Q = f + P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = O + f<<(uint(P)%32)
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ah)
	S = Q
	goto r
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = ap
	goto b
w:
	v = L
	goto x
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	m.G0 = e + 16
	goto z
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, s, I, t, f, u, i, j, k, J, v, K, L, l, w int32
	var x, y, g, N, n, O, P, z, o, A, B, Q, p, R, h, S int32
	var e, q, C, T, D, r, E, U, V, W, X, Y, Z, c, aa, d int32
	var ab, ac, ad, ae, af, ag, ah, F, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(s) <= uint32(l2) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	t = *(*int32)(unsafe.Add(a, uint32(I+l2<<2)))
	if t != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	i = int32(uint32(f) >> (uint(u) % 32))
	if 2097152 < uint32(i) {
		goto g
	}
	j = u & 31
	k = int32(1) << (uint(j) % 32)
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(J-f) < uint32(k) {
		goto h
	}
	l = f
	w = j
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = int32(8) << (uint(j) % 32)
	if y == 0 {
		goto j
	}
	base.MemoryFill(m, x+l<<3, int32(0), y)
j:
	g = int32(int64(l) + int64(k))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	N = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	n = int32(int64(i<<(uint(w)%32)) + int64(N))
	if uint32(g) <= uint32(n) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(x+n<<3))) = -4398046511104
	O = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if O != 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if uint32(P<<2+g<<3) <= uint32(z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = 45
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == -2 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
c:
	m.G0 = b + 64
	return
m:
	aa = m.G0
	d = aa - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G | base.I64_extend_i32_u(d+12)
	Fn8589(m, 16778292, d+16, 19769900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto c
e:
	Z = m.G0
	c = Z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F | base.I64_extend_i32_u(c+12)
	Fn8589(m, 16778292, c+16, 19769884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	goto b
k:
	Fn8606(m, n, g, 19769708)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	goto b
h:
	v = 8
	Fn11524(m, l1+12, f, k, v, v)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = L
	w = K & 31
	goto i
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(B) <= uint32(l2) {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(Q+l2<<2))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if p != R {
		goto d
	}
	h = l1 + 328
	S = m.G0
	e = S - 16
	m.G0 = e
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = C << 1
	if uint32(q) < uint32(D) {
		goto n
	}
	r = q
o:
	E = 4
	Fn11528(m, e+q, C, T, r, E, E)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 1 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = p + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	*(*int32)(unsafe.Add(a, uint32(Y+p<<2))) = l2
	goto c
n:
	r = D
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	m.G0 = e + 16
	goto d
}
func Fn11799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, i, d, j, f, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, z, A, B, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 255 {
		goto c
	}
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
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
	o = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if o != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[227])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))))
	r = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, p, q)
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
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20103655, 4)
	a = m.M
	c = B
	goto a
b:
	x = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777040, 1)
	a = m.M
	c = x
	goto a
d:
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))))
	v = Fn9209(m, b, t, u)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	w = Fn9209(m, b, 19631421, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn11807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, f, g, r, s, h, i, e, j, k, t, d, u int32
	var v, l, w, c, x, n int32
	var y, z int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if p == 1 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if y^2|z == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if q == 2 {
		goto d
	}
	f = l1 + 216
	g = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+354)))
	if r != 1 {
		h = 0
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+355)))
	h = s
e:
	Fn11533(m, b+16, l0, f, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 2 {
		d = i
		goto f
	}
	if e&h&1 == 0 {
		l = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11532(m, b+4, l2, i, j, j, l0, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 2 {
		l = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = t
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(u) {
		goto g
	}
	Fn12725(m, d)
	a = m.M
c:
	v = Fn11709(m, l0, l1, l2)
	a = m.M
	n = v
h:
	m.G0 = b + 32
	return n
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+28)
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19778472
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8668(m, 19632748, 43, 19773856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8589(m, 19780656, 81, 19773108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = base.B2i32(l == 1)
	goto h
}
func Fn12016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, L, i, d, e, f, w, N, l, O, r, s, t, x, y, z int32
	var A, B, u, C, P, g, Q, n, R, b, D, v, S, T, U, V int32
	var E, F, G, j, o, W, c, X, h, Y int32
	var p, H, I, q, J, K int64
	k = 0
	L = m.G0
	i = L - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(e) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N == 0 {
		goto d
	}
	if uint32(f) < uint32(d) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(d-e) < uint32(l) {
		j = k
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = 0
	if l == r {
		u = r
		goto b
	}
	s = O
	t = w + e
	x = l
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if y != z {
		goto g
	}
	A = 1
	B = x + -1
	if B != 0 {
		s = s + A
		t = t + A
		x = B
		goto f
	}
	u = r
b:
	if u != 0 {
		j = k
		goto a
	}
	C = l + e
	if uint32(l) <= uint32(C) {
		G = C
		goto c
	}
	P = m.G0
	g = P - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19768424
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11141(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = m.G0
	h = X - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19768424
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11141(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = 19777908
	W = m.G0
	c = W - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto j
	}
	if uint32(f) < uint32(d) {
		goto k
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	j = 1
	goto a
d:
	if uint32(f) < uint32(d) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	D = d - e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(D) < uint32(v) {
		j = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l1, i+8, w+e, D, S, v)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&1 == 0 {
		j = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = V + e
	F = E + v
	if uint32(F) < uint32(E) {
		goto h
	}
	G = F
	goto c
e:
	n = 19777932
	R = m.G0
	b = R - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto m
	}
	if uint32(f) < uint32(d) {
		goto n
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	u = y - z
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, g, c, d, e, h, j, k, l, i, n int32
	var o, p, q, r, s, t, u int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != -2147483646 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	o = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
a:
	return
d:
	f = l1 + 8
	if 2147483649 < uint32(b) {
		goto e
	}
	g = 4
f:
	switch g {
	default:
		c = f
	case 1, 2, 3:
		goto g
	case 4:
		goto h
	}
b:
	if l3 != 0 {
		goto i
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
	if 2147483649 < uint32(b) {
		goto a
	}
	if b < 0 {
		goto j
	}
	h = 2
k:
	switch h {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if b != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12725(m, j)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto a
	}
	i = l1 + 16
m:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn12725(m, n)
	a = m.M
	return
g:
	c = l1 + 4
	goto b
h:
	c = l1 + 28
	goto b
e:
	g = b + 2147483646
	goto f
n:
	Fn8566(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = Fn12722(m, l3)
	a = m.M
	if d == 0 {
		goto n
	}
	if l3 == 0 {
		e = d
		goto c
	}
	base.MemoryCopy(m, d, l2, l3)
	e = d
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto a
	}
	i = f
	goto m
j:
	h = b ^ -2147483648
	goto k
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, e, g, c, y, f, k, o, z, d, A, l, p, B, C, D int32
	var E, q, n, h, F, b, r, G, s, H, i int32
	var j, t, u, v, w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	if l2 != 0 {
		goto c
	}
	i = 0
a:
	m.G0 = e + 16
	return i
c:
	g = l1
	c = l2
d:
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	k = Fn12359(m, 2, f+8, 1, f+4)
	a = m.M
	if k == 0 {
		goto e
	}
	if k == 76 {
		goto f
	}
	o = k
g:
	*(*int32)(unsafe.Add(a, _consts[52])) = o
	d = -1
h:
	m.G0 = f + 16
	if d != -1 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[229]))
	if A == 20104424 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[229])) = 20104424
j:
	l = 0
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(l)
	B = *(*int32)(unsafe.Add(a, _consts[229]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if D != 0 {
		q = g
		n = c
		goto b
	}
	r = e + 8
k:
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	w = 255
	if v&w != w {
		goto l
	}
	i = 0
	goto a
m:
	h = 20106152
	F = m.G0
	b = F - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto n
	}
	if uint32(c) < uint32(c) {
		goto o
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(c) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	i = 0
	goto a
b:
	if n != 0 {
		g = q
		c = n
		goto d
	}
	goto q
i:
	E = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto r
	}
	r = 20105664
	goto k
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = z
	goto h
f:
	o = 8
	goto g
r:
	if uint32(c) < uint32(d) {
		goto m
	}
	q = g + d
	n = c - d
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 3 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[H].(func(*base.Module, int32))(m, s)
	a = m.M
s:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	i = 1
	goto a
}
func Fn12318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, g, e, q, h, r, f int32
	var c, s, t, u, v, i, d, j, k, l, n, o, w, x, y int64
	p = m.G0
	b = p - 64
	m.G0 = b
	g = Fn12347(m, l0, b)
	a = m.M
	if g == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		s = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = u
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		v = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = v
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = e
		i = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		j = base.I64_div_u_s(i, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+48))
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+40))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = o
		w = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(w)
		x = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(x)
		y = i - j*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(y)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		h = (q + -2) & 255
		if 5 < uint32(h) {
			f = e
		} else {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[230]))))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = r
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[52])) = g
		f = -1
	}
	m.G0 = b + 64
	return f
}
func Fn12387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q - 64
	m.G0 = b
	g = -1
	h = Fn12361(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h == 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = v
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r + -2) & 255
		if 5 < uint32(i) {
			f = e
		} else {
			s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[231]))))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[52])) = h
		f = g
	}
	m.G0 = b + 64
	return f
}
func Fn12503(m *base.Module, l0 int32) int32 {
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
	q = Fn12506(m, l0)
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
	u = Fn12506(m, l0)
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
	L = *(*int32)(unsafe.Add(a, _consts[232]))
	if L == 20542480 {
		goto p
	}
	N = Fn12479(m, 20542480)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, _consts[233]))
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
	C = Fn12506(m, l0)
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
	k = Fn12499(m, b, y, 20131428, 0, (g^-1)&128)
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
func Fn12507(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, t, k, u, d, v, w, l, x, n, o, p, e, q, f int32
	var g, h, b, r, s, y, i int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = c & 128
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = c & 15
	if k != 0 {
		goto d
	}
	f = 0
	g = 0
a:
	h = l0 + 4
e:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == b {
		goto f
	}
	r = b
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if b != b {
		goto e
	}
	if k == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 0
b:
	s = 0
	if t != 0 {
		goto h
	}
	if -1 < b {
		i = s
		goto c
	}
h:
	y = Fn12711(m, h, 1, 0)
	a = m.M
	i = s
c:
	return i
d:
	u = *(*int32)(unsafe.Add(a, _consts[232]))
	if u == 20542480 {
		goto i
	}
	d = 20542480
	*(*int32)(unsafe.Add(a, _consts[232])) = d
	v = 0
	*(*int32)(unsafe.Add(a, _consts[234])) = v
	*(*int32)(unsafe.Add(a, _consts[235])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[236])) = 16777216
	w = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, _consts[238])) = w
	*(*int32)(unsafe.Add(a, _consts[239])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[240])) = d
	*(*int32)(unsafe.Add(a, _consts[241])) = d
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, _consts[233]))
	if l&1073741823 != x {
		i = 63
		goto c
	}
	if c&3 != 1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + -1
		return 0
	}
j:
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[242])) = l0 + 16
k:
	o = l << 1 & (c << 29) >> 31 & 2147483647
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	q = 20542480
	if e == 20542552 {
		f = o
		g = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+-4))) = p
	f = o
	g = q
	goto a
f:
	r = f
	goto g
}
func Fn12573(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, f, x, g int64
	var b, k, y, l int32
	var z, A, B, n, o, p, C, D, c, h, E, F, G, H, I, i float64
	var q, j, r, d, s, t, u, v, w float64
	_ = y
	e = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if 63 <= uint32(b+-969) {
		goto a
	}
	k = b
b:
	y = 0
	B = *(*float64)(unsafe.Add(a, _consts[243]))
	n = *(*float64)(unsafe.Add(a, _consts[244]))
	o = base.F64_add(base.F64_mul(l0, B), n)
	p = base.F64_sub(o, n)
	C = *(*float64)(unsafe.Add(a, _consts[245]))
	D = *(*float64)(unsafe.Add(a, _consts[246]))
	c = base.F64_add(base.F64_mul(p, C), base.F64_add(base.F64_mul(p, D), l0))
	h = base.F64_mul(c, c)
	E = *(*float64)(unsafe.Add(a, _consts[247]))
	F = *(*float64)(unsafe.Add(a, _consts[248]))
	G = *(*float64)(unsafe.Add(a, _consts[249]))
	H = *(*float64)(unsafe.Add(a, _consts[250]))
	f = base.I64_reinterpret_f64(o)
	l = base.I32_wrap_i64(f) << 4 & 2032
	I = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(c, E), F)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(c, G), H)), base.F64_add(I, c)))
	x = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	g = x + f<<45
	if k != 0 {
		goto c
	}
	if f&2147483648 != 0 {
		goto d
	}
	q = base.F64_reinterpret_i64(g + -4544132024016830464)
	v = base.F64_mul(base.F64_add(base.F64_mul(q, i), q), float64(5.486124068793689e+303))
e:
	return v
a:
	if !(969 <= uint32(b)) {
		return float64(1)
	}
	if uint32(b) < 1033 {
		k = 0
		goto b
	}
	if e == -4503599627370496 {
		return float64(0)
	}
	if b == 2047 {
		return base.F64_add(l0, float64(1))
	}
	if !(-1 < e) {
		z = Fn12570(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		return z
	}
	A = Fn12570(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return A
c:
	w = base.F64_reinterpret_i64(g)
	return base.F64_add(base.F64_mul(w, i), w)
d:
	j = base.F64_reinterpret_i64(g + 4602678819172646912)
	r = base.F64_mul(j, i)
	d = base.F64_add(r, j)
	if base.F64_lt(d, float64(1)) == 0 {
		u = d
		goto f
	}
	s = float64(1)
	t = base.F64_add(d, s)
	u = base.F64_add(base.F64_add(t, base.F64_add(base.F64_add(r, base.F64_sub(j, d)), base.F64_add(d, base.F64_sub(s, t)))), float64(-1))
f:
	v = base.F64_mul(u, float64(2.2250738585072014e-308))
	goto e
}
func Fn12575(m *base.Module, l0 float64) float64 {
	a := m.M
	var c, f, y, g int64
	var b, k, l, z, n int32
	var A, B, o, p, d, h, C, D, E, F, G, H, i, q, r, j float64
	var s, e, t, u, v, w, x float64
	_ = z
	c = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(b+-969) < 63 {
		l = b
		goto a
	}
	if 969 <= uint32(b) {
		goto c
	}
	return float64(1)
a:
	z = 0
	o = *(*float64)(unsafe.Add(a, _consts[253]))
	p = base.F64_add(l0, o)
	d = base.F64_sub(l0, base.F64_sub(p, o))
	h = base.F64_mul(d, d)
	C = *(*float64)(unsafe.Add(a, _consts[254]))
	D = *(*float64)(unsafe.Add(a, _consts[255]))
	E = *(*float64)(unsafe.Add(a, _consts[256]))
	F = *(*float64)(unsafe.Add(a, _consts[257]))
	G = *(*float64)(unsafe.Add(a, _consts[258]))
	f = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(f) << 4 & 2032
	H = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(d, C), D)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(d, G), H)))
	y = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	g = f<<45 + y
	if l != 0 {
		goto d
	}
	if f&2147483648 != 0 {
		goto e
	}
	q = base.F64_reinterpret_i64(g + -4503599627370496)
	r = base.F64_add(base.F64_mul(q, i), q)
	w = base.F64_add(r, r)
f:
	return w
c:
	if uint32(b) < 1033 {
		goto b
	}
	if c != -4503599627370496 {
		goto g
	}
	return float64(0)
b:
	if 9302747980287180800 < uint64(c<<1) {
		goto h
	}
	k = b
i:
	l = k
	goto a
g:
	if b == 2047 {
		return base.F64_add(l0, float64(1))
	}
	if !(c < 0) {
		A = Fn12570(m, 0, float64(3.105036184601418e+231))
		a = m.M
		return A
	}
	if uint64(c) < 13875814752300564480 {
		goto b
	}
	B = Fn12570(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return B
h:
	k = 0
	goto i
d:
	x = base.F64_reinterpret_i64(g)
	return base.F64_add(base.F64_mul(x, i), x)
e:
	j = base.F64_reinterpret_i64(g + 4602678819172646912)
	s = base.F64_mul(j, i)
	e = base.F64_add(s, j)
	if base.F64_lt(e, float64(1)) == 0 {
		v = e
		goto j
	}
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(j, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
j:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
	goto f
}
func Fn12645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, U, V, W, X, r, c, s, w, x, i, y, z, e, A, t int32
	var B, C, j, D, k, E, b, F, G, H, I, u, Y, J, Z, K int32
	var l, aa, ab, L, N, ac, g, ad, O, n, ae, P, af, o, d, p int32
	var q, ag, h, v, f, Q, R, S, ah int32
	_ = X
	T = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if 0 <= T {
		goto e
	}
	E = 1
f:
	b = l2 * l1
	F = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if F != 0 {
		K = F
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = H + -1 | H
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I&8 == G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I | 32
	J = -1
i:
	if J != 0 {
		h = G
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	K = Z
g:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(K-l) {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	h = ab
a:
	if E != 0 {
		goto d
	}
	v = l3 + 68
k:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == f {
		goto l
	}
	Q = f
m:
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if f != f {
		goto k
	}
	if f&1073741824 == 0 {
		goto d
	}
	R = 1
	Fn12490(m, v, R, R)
	a = m.M
d:
	if h != b {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	S = 0
p:
	return S
e:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[232]))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if V == 20542480 {
		goto q
	}
	X = Fn12479(m, 20542480)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, _consts[233]))
	if W&-1073741825 == r {
		k = U
		goto b
	}
	c = l3 + 68
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto r
	}
	w = r
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 1
	if s == 0 {
		k = x
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = r | 1073741824
	if i != 0 {
		goto t
	}
	z = y
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if i == 0 {
		k = x
		goto b
	}
	e = i
v:
	if e&1073741824 != 0 {
		C = e
		goto w
	}
	A = e | 1073741824
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == e {
		goto x
	}
	B = t
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if t != e {
		goto z
	}
	C = A
w:
	Fn12491(m, c, C, 1)
	a = m.M
z:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto A
	}
	D = y
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if j != 0 {
		e = j
		goto v
	}
	k = 1
b:
	E = base.B2i32(k == 0)
	goto f
r:
	w = s
	goto s
t:
	z = i
	goto u
x:
	B = A
	goto y
A:
	D = j
	goto B
h:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = u
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = u + Y
	J = 0
	goto i
j:
	L = 0
	if b != 0 {
		goto C
	}
	o = l0
	d = b
	p = l
	q = L
c:
	if d == 0 {
		goto D
	}
	base.MemoryCopy(m, p, o, d)
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = ag + d
	h = q + d
	goto a
C:
	N = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if !(N <= ac) {
		o = l0
		d = b
		p = l
		q = L
		goto c
	}
	g = N
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+g+-1))))
	if ad == 10 {
		goto F
	}
	O = g + -1
	if b+O != 0 {
		g = O
		goto E
	}
	o = l0
	d = b
	p = l
	q = 0
	goto c
F:
	n = b + g
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	P = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, n)
	a = m.M
	if uint32(P) < uint32(n) {
		h = P
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	o = n + l0
	d = 0 - g
	p = af
	q = n
	goto c
l:
	Q = 0
	goto m
n:
	ah = base.I32_div_u_s(h, l1)
	return ah
o:
	S = l2
	goto p
}
func Fn12677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, U, i, V, j, W, x, k, X, n, d, y, z, A, B int32
	var o, C, D, E, p, F, G, Y, e, H, f, I, g, J, K, h int32
	var L, c, q, N, r, O, P, Q, s, t, R, u, S, l, T, b int32
	v = l1 & 255
	if v == 0 {
		goto f
	}
	if l0&3 == 0 {
		c = l0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		goto g
	}
	return l0
a:
	return b
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	N = -2139062144
	if (16843008-q|q)&N != N {
		u = c
		goto e
	}
	r = c
	O = q
h:
	P = O ^ v*16843009
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		u = r
		goto e
	}
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	R = -2139062144
	if (16843008-t|t)&R == R {
		r = s
		O = t
		goto h
	}
	u = s
e:
	S = u + -1
i:
	l = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		b = l
		goto a
	}
	if T != l1&255 {
		S = l
		goto i
	}
	b = l
	goto a
j:
	f = l0 + 1
	if f&3 != 0 {
		goto k
	}
	c = f
	goto b
f:
	if l0&3 == 0 {
		d = l0
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U != 0 {
		goto l
	}
	H = l0 - l0
m:
	return l0 + H
g:
	if w != l1&255 {
		goto j
	}
	return l0
d:
	H = e - l0
	goto m
c:
	y = d + -5
	z = d + -4
n:
	A = 4
	B = y + A
	o = z + A
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = o
		goto n
	}
	E = B
	p = o
o:
	F = 1
	G = E + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		E = G
		p = p + F
		goto o
	}
	e = G
	goto d
l:
	i = l0 + 1
	if i&3 == 0 {
		d = i
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		e = i
		goto d
	}
	j = l0 + 2
	if j&3 == 0 {
		d = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		e = j
		goto d
	}
	x = 3
	k = l0 + x
	if k&x == 0 {
		d = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		e = k
		goto d
	}
	n = l0 + 4
	if n&3 != 0 {
		e = n
		goto d
	}
	d = n
	goto c
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I == 0 {
		b = f
		goto a
	}
	if I == l1&255 {
		b = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J == 0 {
		b = g
		goto a
	}
	if J == l1&255 {
		b = g
		goto a
	}
	K = 3
	h = l0 + K
	if h&K == 0 {
		c = h
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		b = h
		goto a
	}
	if L == l1&255 {
		b = h
		goto a
	}
	c = l0 + 4
	goto b
}
