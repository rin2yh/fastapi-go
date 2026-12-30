//go:build !arm64 && !amd64

package p49

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p48"
	"math"
	"unsafe"
)

func Fn203(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	R = Fn64(m, l0)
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
	Fn4467(m, O, 16891482)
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
	Fn4007(m, d)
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
	W = Fn5331(m)
	a = m.M
	X = Fn4006(m, W, 1)
	a = m.M
	if X == 0 {
		goto n
	}
m:
	Fn95(m, l0)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		e = 0
		goto b
	}
	z = l0 + 8
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Fn409(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aa = Fn70(m, l0, 12)
	a = m.M
	if aa == 0 {
		goto c
	}
	ab = Fn410(m, l0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac != 0 {
		goto c
	}
	j = Fn98(m, l0, A, ab)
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
	ae = Fn4469(m)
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
	b = Fn5197(m, aj, 36)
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
	K = Fn408(m, l0)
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
func Fn224(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	V = Fn64(m, l0)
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
	Fn4467(m, S, 16891482)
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
	Fn4007(m, d)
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
	ab = Fn64(m, l0)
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
	af = Fn307(m, l0)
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
	ai = Fn64(m, l0)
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
	b = Fn5197(m, ap, 36)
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
func Fn255(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, g, r, s, P, t, u, v, w, Q, h, R, i, S int32
	var T, U, V, x, y, W, z, X, A, Y, Z, aa, j, ab, B, ac int32
	var C, D, k, E, l, ad, n, F, o, G, H, e, I, ae, af, ag int32
	var ah, ai, b, f, aj, J, ak, K, al, L, am, N, c, O, an int32
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != S {
		goto d
	}
	T = Fn64(m, l0)
	a = m.M
	if -1 < T {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	c = 0
a:
	O = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = an + -1
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, Q, 16891482)
	a = m.M
	goto c
i:
	g = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(d+788)))
	s = 8192
	if uint32(r+s) < uint32(g) {
		w = 0
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if P != 0 {
		u = 1
		v = r
		goto l
	}
	Fn4007(m, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d+788)))
	u = base.B2i32(uint32(g) <= uint32(t+s))
	v = t
l:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(g))
k:
	m.G0 = g
	if w == 0 {
		goto c
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	y = 16
	W = *(*int32)(unsafe.Add(a, uint32(x+y)))
	z = 12
	X = *(*int32)(unsafe.Add(a, uint32(x+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	if A != Y {
		j = A
		goto m
	}
	Z = Fn64(m, l0)
	a = m.M
	if Z < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = aa
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ab+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac != y {
		C = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
o:
	D = C
p:
	if D == 0 {
		goto f
	}
	k = Fn210(m, l0)
	a = m.M
	if k == 0 {
		goto f
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l+-1 < E {
		e = E
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l<<2 + ad + -4
	F = l
q:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(G+-4) < 3 {
		goto r
	}
	if G != 0 {
		e = o
		goto g
	}
r:
	H = F + -1
	if 0 < H {
		n = n + -4
		F = H
		goto q
	}
	e = o
g:
	if e == 0 {
		c = h
		goto a
	}
	I = 20
	ae = *(*int32)(unsafe.Add(a, uint32(e+I)))
	af = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if k != 0 {
		goto s
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ai, 16927810)
	a = m.M
	f = ah
h:
	if f == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj == 0 {
		c = f
		goto a
	}
t:
	J = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if K == J {
		L = J
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = al
u:
	if L == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		c = h
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am != 0 {
		c = h
		goto a
	}
	N = Fn171(m, l0)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = 0
	goto p
s:
	b = Fn5197(m, ag, 36)
	a = m.M
	if b == 0 {
		f = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = af
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+24))) = W
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	f = b
	goto h
}
func Fn300(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	aq = Fn64(m, l0)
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
	au = Fn66(m, 1, 27, l0)
	a = m.M
	if au == 0 {
		goto h
	}
	d = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = 16842447
	av = m.G0
	j = av - 16
	m.G0 = j
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw == d {
		goto s
	}
	ax = Fn4469(m)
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
	ay = Fn89(m, l0, J, q, q, q, -1, K, d)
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
	Fn4467(m, an, 16891482)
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
	Fn4007(m, c)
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
	aN = Fn64(m, l0)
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
	aR = Fn67(m, Z, 28, l0)
	a = m.M
	if aR == Z {
		goto i
	}
	f = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = 16842525
	aS = m.G0
	l = aS - 16
	m.G0 = l
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == f {
		goto B
	}
	aU = Fn4469(m)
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
	aV = Fn89(m, l0, aa, u, u, u, -1, ab, f)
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
	aA = Fn64(m, l0)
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
	aI = Fn89(m, l0, J, aG, k, aH, R, K, d)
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
	aX = Fn64(m, l0)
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
	a5 = Fn89(m, l0, aa, a3, n, a4, ah, ab, f)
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
func Fn305(m *base.Module, l0 int32) int32 {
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
	Fn5245(m, 16794901, 17018182)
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
	aq = Fn64(m, l0)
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
	au = Fn66(m, 1, 27, l0)
	a = m.M
	if au == 0 {
		goto h
	}
	d = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = 16842486
	av = m.G0
	j = av - 16
	m.G0 = j
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw == d {
		goto s
	}
	ax = Fn4469(m)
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
	ay = Fn89(m, l0, J, q, q, q, -1, K, d)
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
	Fn4467(m, an, 16891482)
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
	Fn4007(m, c)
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
	aN = Fn64(m, l0)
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
	aR = Fn67(m, Z, 28, l0)
	a = m.M
	if aR == Z {
		goto i
	}
	f = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = 16842564
	aS = m.G0
	l = aS - 16
	m.G0 = l
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == f {
		goto B
	}
	aU = Fn4469(m)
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
	aV = Fn89(m, l0, aa, u, u, u, -1, ab, f)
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
	aA = Fn64(m, l0)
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
	aI = Fn89(m, l0, J, aG, k, aH, R, K, d)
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
	aX = Fn64(m, l0)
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
	a5 = Fn89(m, l0, aa, a3, n, a4, ah, ab, f)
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
func Fn329(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, e, j, B, C, ag, D, E, F, G, ah, o, ai, p, aj int32
	var ak, al, am, H, an, I, ao, J, ap, aq, ar, q, as, K, at, L int32
	var N, f, O, r, au, s, P, t, Q, R, g, av, aw, ax, c, ay int32
	var h, S, T, k, U, l, V, n, az, i, aA, W, aB, aC, u, aD int32
	var aE, X, aF, aG, v, Y, Z, w, x, aa, aH, y, aI, ab, aJ, b int32
	var aK, ac, aL, ad, aM, ae, d, af, aN int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aj {
		goto e
	}
	ak = Fn64(m, l0)
	a = m.M
	if -1 < ak {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	d = 0
a:
	af = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ah, 16891482)
	a = m.M
	goto d
i:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ag != 0 {
		E = 1
		F = B
		goto l
	}
	Fn4007(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
l:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
k:
	m.G0 = j
	if G == 0 {
		goto d
	}
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(am+p<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(H+16)))
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(H+I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != ap {
		q = J
		goto m
	}
	aq = Fn64(m, l0)
	a = m.M
	if aq < 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = ar
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 530 {
		L = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	L = K
o:
	N = L
p:
	if N == 0 {
		goto g
	}
	f = Fn351(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	O = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < O {
		g = O
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + au + -4
	P = r
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(Q+-4) < 3 {
		goto r
	}
	if Q != 0 {
		g = t
		goto h
	}
r:
	R = P + -1
	if 0 < R {
		s = s + -4
		P = R
		goto q
	}
	g = t
h:
	if g == 0 {
		d = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if f != 0 {
		goto s
	}
	c = 0
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3889(m, c, ay)
	a = m.M
	if h == 0 {
		goto b
	}
	if c < 1 {
		goto b
	}
	S = c & 3
	if uint32(c) < 4 {
		Y = 0
		goto u
	}
	T = 0
	k = T
	U = T
v:
	l = h + k
	V = 8
	n = f + k
	az = *(*int32)(unsafe.Add(a, uint32(n+V)))
	i = 4
	aA = *(*int32)(unsafe.Add(a, uint32(az+i)))
	*(*int32)(unsafe.Add(a, uint32(l+V))) = aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(n+W)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+i)))
	*(*int32)(unsafe.Add(a, uint32(l+W))) = aC
	u = 16
	aD = *(*int32)(unsafe.Add(a, uint32(n+u)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+i)))
	*(*int32)(unsafe.Add(a, uint32(l+u))) = aE
	X = 20
	aF = *(*int32)(unsafe.Add(a, uint32(n+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+i)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aG
	v = U + i
	if c&2147483644 != v {
		k = k + u
		U = v
		goto v
	}
	if S == 0 {
		goto b
	}
	Y = v
u:
	Z = Y<<2 + 8
	w = h + Z
	x = f + Z
	aa = S
w:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH+y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	ab = aa + -1
	if ab != 0 {
		w = w + y
		x = x + y
		aa = ab
		goto w
	}
b:
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn5197(m, aJ, 48)
	a = m.M
	if b == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
y:
	if b == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		d = b
		goto a
	}
z:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ad == ac {
		ae = ac
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aM
A:
	if ae == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		d = o
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto p
s:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ax
	goto t
}
func Fn330(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, e, j, B, C, ag, D, E, F, G, ah, o, ai, p, aj int32
	var ak, al, am, H, an, I, ao, J, ap, aq, ar, q, as, K, at, L int32
	var N, f, O, r, au, s, P, t, Q, R, g, av, aw, ax, c, ay int32
	var h, S, T, k, U, l, V, n, az, i, aA, W, aB, aC, u, aD int32
	var aE, X, aF, aG, v, Y, Z, w, x, aa, aH, y, aI, ab, aJ, b int32
	var aK, ac, aL, ad, aM, ae, d, af, aN int32
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aj {
		goto e
	}
	ak = Fn64(m, l0)
	a = m.M
	if -1 < ak {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	d = 0
a:
	af = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ah, 16891482)
	a = m.M
	goto d
i:
	j = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	C = 8192
	if uint32(B+C) < uint32(j) {
		G = 0
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ag != 0 {
		E = 1
		F = B
		goto l
	}
	Fn4007(m, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	E = base.B2i32(uint32(j) <= uint32(D+C))
	F = D
l:
	G = E & base.B2i32(uint32(F+-16384) <= uint32(j))
k:
	m.G0 = j
	if G == 0 {
		goto d
	}
	goto c
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(am+p<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(H+16)))
	I = 12
	ao = *(*int32)(unsafe.Add(a, uint32(H+I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != ap {
		q = J
		goto m
	}
	aq = Fn64(m, l0)
	a = m.M
	if aq < 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = ar
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(as+q<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 531 {
		L = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	L = K
o:
	N = L
p:
	if N == 0 {
		goto g
	}
	f = Fn351(m, l0)
	a = m.M
	if f == 0 {
		goto g
	}
	O = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r+-1 < O {
		g = O
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = r<<2 + au + -4
	P = r
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(Q+-4) < 3 {
		goto r
	}
	if Q != 0 {
		g = t
		goto h
	}
r:
	R = P + -1
	if 0 < R {
		s = s + -4
		P = R
		goto q
	}
	g = t
h:
	if g == 0 {
		d = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if f != 0 {
		goto s
	}
	c = 0
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3889(m, c, ay)
	a = m.M
	if h == 0 {
		goto b
	}
	if c < 1 {
		goto b
	}
	S = c & 3
	if uint32(c) < 4 {
		Y = 0
		goto u
	}
	T = 0
	k = T
	U = T
v:
	l = h + k
	V = 8
	n = f + k
	az = *(*int32)(unsafe.Add(a, uint32(n+V)))
	i = 4
	aA = *(*int32)(unsafe.Add(a, uint32(az+i)))
	*(*int32)(unsafe.Add(a, uint32(l+V))) = aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(n+W)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+i)))
	*(*int32)(unsafe.Add(a, uint32(l+W))) = aC
	u = 16
	aD = *(*int32)(unsafe.Add(a, uint32(n+u)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+i)))
	*(*int32)(unsafe.Add(a, uint32(l+u))) = aE
	X = 20
	aF = *(*int32)(unsafe.Add(a, uint32(n+X)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+i)))
	*(*int32)(unsafe.Add(a, uint32(l+X))) = aG
	v = U + i
	if c&2147483644 != v {
		k = k + u
		U = v
		goto v
	}
	if S == 0 {
		goto b
	}
	Y = v
u:
	Z = Y<<2 + 8
	w = h + Z
	x = f + Z
	aa = S
w:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH+y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	ab = aa + -1
	if ab != 0 {
		w = w + y
		x = x + y
		aa = ab
		goto w
	}
b:
	if h != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn5197(m, aJ, 48)
	a = m.M
	if b == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 24
	*(*int32)(unsafe.Add(a, uint32(b+44))) = av
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aw
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
y:
	if b == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		d = b
		goto a
	}
z:
	ac = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ad == ac {
		ae = ac
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aM
A:
	if ae == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		d = o
		goto a
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto p
s:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	c = ax
	goto t
}
func Fn342(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, f, l, n, U, o, p, q, r, V, s, W, t, u int32
	var v, w, x, X, Y, Z, g, aa, y, ab, z, A, B, C, ac, ad int32
	var ae, h, af, D, ag, E, F, ah, c, ai, G, aj, H, ak, I, al int32
	var J, K, L, am, an, ao, i, ap, N, aq, O, P, ar, as, d, at int32
	var Q, au, R, av, S, b, T, aw int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		b = s
		goto a
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn334(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	w = Fn344(m, l0)
	a = m.M
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != X {
		g = x
		goto h
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 17 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto b
	}
	B = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C != ac {
		h = C
		goto l
	}
	ad = Fn64(m, l0)
	a = m.M
	if ad < 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+h<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag != B {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	E = D
n:
	F = E
o:
	if F == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn5197(m, ah, 8)
	a = m.M
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
p:
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = c
		goto a
	}
q:
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
r:
	if I == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
a:
	T = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, V, 16891482)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if U != 0 {
		p = 1
		q = l
		goto t
	}
	Fn4007(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
t:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
s:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		b = s
		goto a
	}
	J = Fn334(m, l0)
	a = m.M
	if J == 0 {
		goto c
	}
	K = Fn344(m, l0)
	a = m.M
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != am {
		i = L
		goto u
	}
	an = Fn64(m, l0)
	a = m.M
	if an < 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ao
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ap+i<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 17 {
		O = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
w:
	P = O
x:
	if P == 0 {
		goto c
	}
	ar = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn5197(m, as, 8)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K
y:
	if d == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at == 0 {
		b = d
		goto a
	}
z:
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
A:
	if S == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto x
}
func Fn389(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, e, f, l, n, U, o, p, q, r, V, s, W, t, u int32
	var v, w, x, X, Y, Z, g, aa, y, ab, z, A, B, C, ac, ad int32
	var ae, h, af, D, ag, E, F, ah, c, ai, G, aj, H, ak, I, al int32
	var J, K, L, am, an, ao, i, ap, N, aq, O, P, ar, as, d, at int32
	var Q, au, R, av, S, b, T, aw int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		b = s
		goto a
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn382(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	w = Fn390(m, l0)
	a = m.M
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != X {
		g = x
		goto h
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if ab != 17 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto b
	}
	B = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C != ac {
		h = C
		goto l
	}
	ad = Fn64(m, l0)
	a = m.M
	if ad < 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+h<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if ag != B {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	E = D
n:
	F = E
o:
	if F == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn5197(m, ah, 8)
	a = m.M
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
p:
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = c
		goto a
	}
q:
	G = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if H == G {
		I = G
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ak
r:
	if I == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
a:
	T = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + -1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, V, 16891482)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(e+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if U != 0 {
		p = 1
		q = l
		goto t
	}
	Fn4007(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
t:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
s:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al != 0 {
		b = s
		goto a
	}
	J = Fn382(m, l0)
	a = m.M
	if J == 0 {
		goto c
	}
	K = Fn390(m, l0)
	a = m.M
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != am {
		i = L
		goto u
	}
	an = Fn64(m, l0)
	a = m.M
	if an < 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ao
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(ap+i<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 17 {
		O = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	O = N
w:
	P = O
x:
	if P == 0 {
		goto c
	}
	ar = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn5197(m, as, 8)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K
y:
	if d == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at == 0 {
		b = d
		goto a
	}
z:
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
A:
	if S == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = 0
	goto x
}
func Fn491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, H, I, d, l, J, K, b, e, L, N, O, i, n, o int32
	var P, Q, p, q, g, R, S, r, s, j, t, T, u, U, v, V int32
	var w, W, x, h, y, z, X, A, k, B, C, D, E, F, f int32
	_ = S
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0+2752)))
	if H != 0 {
		goto f
	}
	f = 0
a:
	m.G0 = c + 16
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	I = m.G0
	d = I - 48
	m.G0 = d
	l = d + 12
	Fn3245(m, l)
	a = m.M
	J = Fn3325(m, l, l2, l3)
	a = m.M
	if -1 < J {
		goto g
	}
	Fn3249(m, d+12)
	a = m.M
	b = 0
h:
	m.G0 = d + 48
	if b == 0 {
		goto b
	}
	e = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == e {
		goto i
	}
	n = i + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto j
	}
i:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, P, 16841522)
	a = m.M
	j = -1
d:
	if -1 < j {
		goto k
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if u == t {
		v = t
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = U
l:
	V = Fn4470(m, v, l1)
	a = m.M
	if V == 0 {
		goto m
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	x = W + 88
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if h == w {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	X = m.G0
	A = 16
	k = X - A
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	B = -1
	Fn485(m, l0, 16947241, B, B, c)
	a = m.M
	m.G0 = k + A
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
	f = -1
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		f = e
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		f = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = e
	goto a
g:
	K = Fn3264(m, d+12)
	a = m.M
	b = K
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5068(m, o+5576)
	a = m.M
	if l1 != 0 {
		goto n
	}
	p = Q
o:
	q = 0
	g = Fn3704(m, i, p, b, L, N, O, e, q, q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = Fn5071(m, R+5576)
	a = m.M
	if g != 0 {
		goto p
	}
	j = -1
	goto d
n:
	p = l1
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	j = 0
	goto d
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, g, h, t, u, v, e, i, j, w, k, l, x, y int32
	var z, A, d, B, n, o, f, p, q, c int32
	r = m.G0
	b = r - 48
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto g
	}
c:
	s = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if t == 0 {
		goto d
	}
	c = -1
a:
	m.G0 = b + 48
	return c
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(w+80)))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto e
	}
	x = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+4, 1)
	a = m.M
	if x == 0 {
		goto h
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, y, 16798041)
	a = m.M
	c = -1
	goto a
d:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == u {
		goto b
	}
	Fn4458(m, g, v, e)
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
	c = -1
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		c = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B+80)))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, d, b+4)
	a = m.M
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = f
	goto a
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, f, g, h, v, i, w, b, j, k, l, n, e, o, x int32
	var y, z, p, A, q, B, r, s, t, C, D, E, F, G, c int32
	_ = G
	u = m.G0
	d = u - 16
	m.G0 = d
	if l0 == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
d:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == f {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v != 0 {
		c = f
		goto b
	}
f:
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == i {
		goto c
	}
	Fn4458(m, g, w, b)
	a = m.M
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
	c = i
b:
	m.G0 = d + 16
	return c
e:
	l = l0 + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if o == 0 {
		goto g
	}
	x = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = x
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn4454(m, F, 16927028, d)
	a = m.M
	c = E
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if y&32 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if z == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if A&32 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if q == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if B == 0 {
		goto a
	}
	r = Fn540(m, l0, l1, 0)
	a = m.M
	if r != 19620436 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
	goto a
}
func Fn737(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, y, e, z, c, A, B, b, h, C, D, E, F, f, l, G int32
	var n, o, p, g, q, r, s, i, t, H, I, J, j, u, v, w int32
	var d, x int32
	k = 0
	y = m.G0
	e = y - 48
	m.G0 = e
	z = Fn524(m, l0, e+4, 284)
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
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, B, 16883941)
	a = m.M
	d = A
a:
	Fn519(m, e+4)
	a = m.M
	x = d
d:
	m.G0 = e + 48
	return x
e:
	b = Fn2328(m, 19573120)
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
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16883995)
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
		g = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, F, 16905618)
		a = m.M
		g = E
		goto b
	}
	f = Fn2589(m, c+17)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = l + 1
i:
	Fn2386(m, f)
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
	n = Fn4493(m)
	a = m.M
	if n != 0 {
		o = n
		goto j
	}
	p = 0
	goto k
c:
	Fn2323(m, b)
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
	J = Fn2171(m, i, e+4, I, 67)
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
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, A, I, av, aw, J, K, g, s, ax, L, N, O, P, Q, ay int32
	var B, C, R, az, t, S, T, u, U, V, i, W, aA, X, aB, Y int32
	var aC, b, c, v, Z, aD, aa, h, ab, aE, l, ac, ad, n, aF, o int32
	var ae, af, p, aG, q, ag, ah, ai, r, aH, aj, f, d, e, aI, w int32
	var D, aJ, ak, al, am, E, F, x, j, k, y, an, aK, ao, G, ap int32
	var H, aL, aM, aN, aO, aP, aq, ar, as, aQ, at, z int32
	au = m.G0
	A = au - 16
	m.G0 = A
	I = A + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if l1 != 0 {
		goto o
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	i = -1
i:
	if i != -1 {
		goto p
	}
	W = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if X == W {
		Y = W
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aB
q:
	if Y == 0 {
		goto j
	}
r:
	z = 0
c:
	m.G0 = A + 16
	return z
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < c {
		goto t
	}
	if uint32(b+c) <= uint32(b) {
		goto d
	}
	v = b
	Z = c
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aD == i&255 {
		ap = v
		goto k
	}
	aa = Z + -1
	if aa != 0 {
		v = v + 1
		Z = aa
		goto u
	}
d:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aM, 16780979)
	a = m.M
	z = aL
	goto c
j:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aC, 17018645)
	a = m.M
	goto r
p:
	if uint32(i) < 256 {
		goto s
	}
	goto j
o:
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	J = aw & 16777216
	if J != 0 {
		g = l1
		goto l
	}
	K = Fn509(m, l1)
	a = m.M
	if K != 0 {
		g = K
		goto l
	}
	i = -1
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(s) {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	u = ax * (1 - s&3)
e:
	if J != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	i = u
	goto i
v:
	L = 3
	N = int32(uint32(s) >> (uint(L) % 32))
	O = s & L
	P = 1 - O
	Q = N<<2 + g
	ay = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	B = ay
	C = Q + 4
	R = N + -1
w:
	if 4 <= uint32(B) {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	t = az | B<<30
	S = R + -1
	if 0 < S {
		B = t
		C = C + -4
		R = S
		goto w
	}
	if t < 0 {
		goto x
	}
	u = t * P
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = P
	u = -1
	goto e
x:
	if uint32(O) < 2 {
		goto g
	}
	T = -2147483648
	if t == T {
		u = T
		goto e
	}
	goto g
y:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aN < 1 {
		goto z
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aP, 16923658)
	a = m.M
	z = aO
	goto c
k:
	H = ap - b
	if -1 < H {
		goto y
	}
	goto d
t:
	h = base.I32_extend8_s(i)
	ab = 0
	if b&3 == ab {
		goto m
	}
	if c == 0 {
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != h&255 {
		goto A
	}
	j = b
	k = c
b:
	y = j
	an = k
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aK != h&255 {
		goto C
	}
	G = y
D:
	if G == 0 {
		goto d
	}
	ap = G
	goto k
h:
	G = 0
	goto D
a:
	if f == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aI == h&255 {
		F = d
		x = e
		goto n
	}
	if uint32(e) < 4 {
		F = d
		x = e
		goto n
	}
	w = d
	D = e
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = aJ ^ h&255*16843009
	al = -2139062144
	if (16843008-ak|ak)&al != al {
		j = w
		k = D
		goto b
	}
	am = w + 4
	E = D + -4
	if 3 < uint32(E) {
		w = am
		D = E
		goto E
	}
	F = am
	x = E
n:
	if x == 0 {
		goto h
	}
	j = F
	k = x
	goto b
m:
	f = base.B2i32(c != ab)
	d = b
	e = c
	goto a
A:
	l = c + -1
	ac = 0
	ad = base.B2i32(l != ac)
	n = b + 1
	if n&3 == ac {
		f = ad
		d = n
		e = l
		goto a
	}
	if l == 0 {
		f = ad
		d = n
		e = l
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aF == h&255 {
		j = n
		k = l
		goto b
	}
	o = c + -2
	ae = 0
	af = base.B2i32(o != ae)
	p = b + 2
	if p&3 == ae {
		f = af
		d = p
		e = o
		goto a
	}
	if o == 0 {
		f = af
		d = p
		e = o
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aG == h&255 {
		j = p
		k = o
		goto b
	}
	q = c + -3
	ag = 0
	ah = base.B2i32(q != ag)
	ai = 3
	r = b + ai
	if r&ai == ag {
		f = ah
		d = r
		e = q
		goto a
	}
	if q == 0 {
		f = ah
		d = r
		e = q
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aH == h&255 {
		j = r
		k = q
		goto b
	}
	aj = c + -4
	f = base.B2i32(aj != 0)
	d = b + 4
	e = aj
	goto a
C:
	ao = an + -1
	if ao != 0 {
		y = y + 1
		an = ao
		goto B
	}
	goto h
z:
	aq = c - H
	if aq == 0 {
		goto F
	}
	ar = b + H
	base.MemoryCopy(m, ar, ar+1, aq)
F:
	as = 0
	aQ = Fn674(m, l0, c+-1)
	a = m.M
	if aQ < as {
		goto G
	}
	at = 19619644
H:
	z = at
	goto c
G:
	at = as
	goto H
}
func Fn778(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn674(m, i, b)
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
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, F, 16883831)
	a = m.M
	return -1
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn1228(m, D)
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, L, 16883941)
	a = m.M
	d = K
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	if d != 0 {
		goto q
	}
	return -1
n:
	J = Fn816(m, h, b)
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Q, 16883995)
	a = m.M
	g = P
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if g != 0 {
		goto s
	}
	return -1
p:
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = s
	j = Fn770(m, s, b)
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
	Fn2323(m, c)
	a = m.M
	d = 0
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(d+20)))
	C = O
	goto e
r:
	if b == 0 {
		g = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, S, 16905618)
		a = m.M
		g = R
		goto c
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = y + 1
w:
	Fn2386(m, f)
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
	z = Fn4493(m)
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
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if f == j {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = C + -1
	Fn2386(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | G&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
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
	k = 19577000
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if g&4 == l {
		q = n
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	D = *(*int32)(unsafe.Add(a, uint32(o+16)))
	E = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = D + E
	q = n + p<<2 + (p+3)&-4 + 4
i:
	d = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = r + 1
j:
	Fn2386(m, d)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if F&4 == 0 {
		goto a
	}
	Fn2054(m, d, k)
	a = m.M
a:
	if d == 0 {
		A = j
		goto h
	}
	b = d
	goto e
}
func Fn975(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2349(m, ax, 19702160)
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
	ao = 19712964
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
	ba = Fn510(m, a9, ao, r+12)
	a = m.M
	if ba != 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4462(m, bb, ao)
	a = m.M
R:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.G0 = r + 16
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	av = 17018060
	B = 0
	bd = m.G0
	e = bd - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	s = Fn5126(m, av, B)
	a = m.M
	if s < B {
		t = B
		goto d
	}
	if s != 0 {
		goto S
	}
	t = 19619644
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
	Fn2323(m, b)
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
	ai = Fn5561(m, i, b)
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
	Fn2323(m, b)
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
	Fn2323(m, i)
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
	ad = Fn9547(m, ac, 46)
	a = m.M
	if ad != 0 {
		goto aC
	}
	ae = ac
aD:
	a2 = Fn3310(m, ae)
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
		bf = Fn5127(m, e+8, e+4)
		a = m.M
		t = bf
		goto d
	}
	bg = Fn5128(m, e+8, e+4, 0, s)
	a = m.M
	t = bg
	goto d
}
func Fn1016(m *base.Module, l0 int32) int32 {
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
	h = Fn2579(m, 16)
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Q, 16883995)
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
	N = Fn1228(m, L)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	F = e << 1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*uint16)(unsafe.Add(a, uint32(b+16+F))) = uint16(ai)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[21]))))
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
		b = R*24 + 19690980
		goto a
	}
n:
	if c == 0 {
		b = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, T, 16905618)
		a = m.M
		b = S
		goto a
	}
	d = Fn2589(m, c+17)
	a = m.M
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = x + 1
p:
	Fn2386(m, d)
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
	y = Fn4493(m)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[22]))))
	if D != 0 {
		E = D
		goto v
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))))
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
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	goto d
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[7]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	I = Fn4454(m, B, 16798936, b+16)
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
	P = Fn5582(m, O, 16941637, 16823176, b)
	a = m.M
	m.G0 = o + x
	if P < 0 {
		c = L
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Q
k:
	R = Fn5519(m, l1, y)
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
	i = base.B2i32(d == 19638760)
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
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, l, d, n, g, e, o, p, q, c, h, I, r, J, i, s int32
	var K, L, N, O, P, t, u, j, v, w, Q, R, x, y, b, z int32
	var S, A, B, C, D, E, k, F, T, G, U, f int32
	_ = P
	H = m.G0
	l = 16
	d = H - l
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = l1 + l
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if n == 1 {
		q = g
		goto e
	}
b:
	e = 0
	o = 1
	p = Fn4625(m, g, n, l2, e, 19582444, o, o, e, e, d+12)
	a = m.M
	if p == e {
		f = e
		goto a
	}
	q = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	h = 0
	if c == h {
		i = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(I+56)))
	if r == 0 {
		i = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	i = base.B2i32(J != 0)
c:
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if K&6 == 0 {
		goto g
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn4454(m, O, 16833339, d)
	a = m.M
	f = N
a:
	m.G0 = d + 16
	return f
g:
	t = 19581728
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	if j&4 == u {
		y = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = *(*int32)(unsafe.Add(a, uint32(w+16)))
	R = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = Q + R
	y = v + x<<2 + (x+3)&-4 + 4
h:
	b = Fn4589(m, y, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != u))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = z + 1
i:
	Fn2386(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if S&4 == 0 {
		goto d
	}
	Fn2054(m, b, t)
	a = m.M
d:
	if b == 0 {
		f = 0
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
j:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	F = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | T&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	G = B + 3824
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	f = b
	goto a
}
func Fn1134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, c, i, j, u, v, w, x, b, y, z, A, k, l, n int32
	var o, B, C, d, p, D, E, f, q, r, e, s, g int32
	t = m.G0
	h = 16
	c = t - h
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if i != 0 {
		e = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&16 != 0 {
		goto f
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, w, 16798338)
	a = m.M
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	g = n
b:
	m.G0 = c + 16
	return g
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	g = e
	goto b
g:
	o = 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	C = m.G0
	d = C - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	p = d + o
	Fn3245(m, p)
	a = m.M
	D = Fn3325(m, p, 16956917, c)
	a = m.M
	if -1 < D {
		goto h
	}
	Fn3249(m, d+12)
	a = m.M
	f = 0
i:
	m.G0 = d + 48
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
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	if f != 0 {
		e = f
		goto c
	}
	g = 0
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2349(m, x, 19702692)
	a = m.M
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, A, 16798219)
	a = m.M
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
h:
	E = Fn3264(m, d+12)
	a = m.M
	f = E
	goto i
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn1199(m, l0, l1, l2)
	a = m.M
	b = v
a:
	return b
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, B, C, c, l, D, E, F, G, H, d, n, e, o, p int32
	var q, r, f, j, s, g, t, u, v, h, w, i, x, y, z, b int32
	_ = H
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+12)))
	C = m.G0
	c = C - 16
	m.G0 = c
	l = 1
	if l2 == 0 {
		d = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if D == 19611248 {
		goto e
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	d = 0
b:
	m.G0 = c + 16
	if d == 0 {
		return -1
	}
d:
	n = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = l1
	if e == 0 {
		goto c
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
	Fn2323(m, e)
	a = m.M
c:
	switch k {
	case 0:
		b = k
		goto a
	case 1:
		goto g
	default:
	}
	v = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	i = 0
	if h == i {
		b = i
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		b = i
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		b = i
		goto a
	}
	z = h
i:
	Fn2323(m, z)
	a = m.M
	b = 0
a:
	return b
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if E == 0 {
		d = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = Fn4454(m, G, 16804505, c)
	a = m.M
	d = F
	goto b
g:
	r = l0 + 36
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	g = 0
	if f == g {
		b = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		b = g
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		z = f
		goto i
	}
	b = g
	goto a
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if Y == 19611248 {
		goto f
	}
	Fn4503(m, 16938006, 2949)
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
	ad = Fn4626(m, 16823157, u, v, v)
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
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = ak + -1
	Fn2386(m, k)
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
	G = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2323(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16823157
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = Fn4454(m, ab, 16804505, h)
	a = m.M
	i = aa
	goto b
s:
	n = 0
	goto d
i:
	z = Fn4590(m, 19637168, y)
	a = m.M
	if z != 0 {
		c = z
		goto j
	}
	goto s
q:
	U = 461
	goto r
}
func Fn1379(m *base.Module, l0 int32) {
	a := m.M
	var G, h, f, H, i, j, k, l, I, n, J, o, K, L, p, b int32
	var q, r, c, s, t, d, u, v, e, w, x, N, y, z, g, A int32
	var O, B, P, C, Q, R, D, S, T, E, F int32
	G = Fn2331(m, l0)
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
		J = *(*int32)(unsafe.Add(a, _consts[12]))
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
					Fn2323(m, b)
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
					Fn2323(m, c)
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
					Fn2323(m, d)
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
					Fn2323(m, e)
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
			R = *(*int32)(unsafe.Add(a, _consts[12]))
			D = R + 3824
			S = *(*int32)(unsafe.Add(a, uint32(D)))
			*(*int32)(unsafe.Add(a, uint32(D))) = S + -1
		}
		T = *(*int32)(unsafe.Add(a, _consts[12]))
		E = T + 3752
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		if F < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
		}
		Fn2592(m, l0+(y<<17>>31-base.B2i32(y&24 != 0))<<3)
		a = m.M
	}
	return
}
func Fn1417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = Fn4626(m, 16782473, l2, 1, 3)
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
	X = Fn4469(m)
	a = m.M
	if X != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn4465(m, Y)
	a = m.M
k:
	Z = *(*int32)(unsafe.Add(a, _consts[30]))
	aa = Fn4474(m, Z)
	a = m.M
	if aa != 0 {
		goto l
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	ad = Fn4474(m, ac)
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
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, O, 16879709)
	a = m.M
	return N
h:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, K, 17021110)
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
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	c = Fn3310(m, 16999617)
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
	W = Fn1387(m, p, 1, S, h, i)
	a = m.M
	b = W
	goto d
q:
	f = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if q != 0 {
		goto u
	}
	r = R
v:
	s = 0
	d = Fn3700(m, c, r, 1, s, s)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	if af != 19602516 {
		k = b
		goto m
	}
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if B != 0 {
		goto x
	}
	ag = Fn888(m, A)
	a = m.M
	j = ag
y:
	if j == 0 {
		goto z
	}
	Fn4456(m, j)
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
	Fn2323(m, b)
	a = m.M
	goto a
x:
	ah = Fn903(m, A, B)
	a = m.M
	j = ah
	goto y
}
func Fn1512(m *base.Module, l0 int32) int32 {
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
	if S != 19576648 {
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
	f = Fn4477(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn1510(m, Y&-2)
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
	Fn2323(m, f)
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
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if j == T {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = V + -1
	Fn2386(m, j)
	a = m.M
	b = j
n:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = b + -4
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | W&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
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
	Fn2323(m, h)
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
	z = Fn4588(m, 19611248)
	a = m.M
	if z != 0 {
		b = z
		goto n
	}
	Fn1928(m, 19614452)
	a = m.M
	k = 0
	goto o
g:
	Z = Fn1504(m, L)
	a = m.M
	N = Z
	goto h
b:
	goto l
k:
	Fn4456(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
	*(*int32)(unsafe.Add(a, uint32(g+12))) = l0
	goto b
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4626(m, 16849342, l2, 1, 2)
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
	s = Fn1534(m, r, c, n, n)
	a = m.M
	if s == -2 {
		d = n
		goto a
	}
	t = 0
	if s < t {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, U, 16777848)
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
	Fn2323(m, l)
	a = m.M
c:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[35]))
	h = Fn903(m, ah, c)
	a = m.M
	if h == ag {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Fn4458(m, J, ai, h)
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
	Fn2323(m, h)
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
	if o == 19614240 {
		goto p
	}
	X = Fn2866(m, o, 19614240)
	a = m.M
	if X == 0 {
		goto q
	}
p:
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16855102)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	f = -1
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aa != 19646544 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if v != -1 {
		F = v
		goto i
	}
t:
	w = Fn2347(m, c)
	a = m.M
	if w != -1 {
		F = w
		goto i
	}
	g = Fn4477(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if ab == x {
		goto u
	}
	Fn4456(m, g)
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
	af = Fn1978(m, j, c, F, e)
	a = m.M
	f = af
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if y != 19614240 {
		goto v
	}
	A = 17017318
	B = x
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	ae = Fn4454(m, B, A, k)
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
	Fn2323(m, g)
	a = m.M
	goto e
v:
	ac = Fn2866(m, y, 19614240)
	a = m.M
	if ac != 0 {
		goto x
	}
	z = 17017359
y:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	A = z
	B = ad
	goto w
x:
	z = 17017318
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	d = b
	goto a
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, s, t, u, g, c, v, w, x, h, i, y, j, k, z int32
	var l, n, A, o, f, d, p, q, B, C, D, b int32
	_, _, _ = t, x, D
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19605664 {
		goto b
	}
	t = 0
	u = m.G0
	g = 16
	c = u - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937876
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 513
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4459(m, v, w, 16855515, c)
	a = m.M
	m.G0 = c + g
	b = -1
a:
	m.G0 = e + 16
	return b
b:
	if l1 == 19619644 {
		k = 0
		goto c
	}
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if y&h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
e:
	k = l1
c:
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(l) < 2 {
		goto f
	}
	n = z + l&4095<<3
	A = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	if A != l0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
f:
	o = l0 + 36
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	d = 0
	if f == d {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		b = d
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		b = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = d
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = Fn4454(m, C, 17025502, e)
	a = m.M
	b = -1
	goto a
}
func Fn1785(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 19674560
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = p + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1228(m, s)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn1228(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = k + 1
f:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1787(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 19674560
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = p + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1228(m, s)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn1228(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = k + 1
f:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1788(m *base.Module, l0 float64) int32 {
	a := m.M
	var E, h, F, G, H, I, J, f, s, l, K, L, n, i, b, N int32
	var O, P, Q, j, k, R, S, t, g, T, u, o, c, v, w, p int32
	var x, y, z, A, d int32
	var B, e, U, C, q, V, r, W float64
	var D int64
	_, _ = P, T
	E = m.G0
	h = E - 16
	m.G0 = h
	B = base.F64_abs(l0)
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto f
	}
	F = Fn1784(m, base.I32_trunc_sat_f64_s(l0))
	a = m.M
	d = F
a:
	m.G0 = h + 16
	return d
f:
	if base.F64_ne(B, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, H, 16845627)
		a = m.M
		d = G
		goto a
	}
	if base.F64_eq(l0, l0) == 0 {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, J, 16845668)
		a = m.M
		d = I
		goto a
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto g
	}
	e = l0
h:
	f = h + 12
	D = base.I64_reinterpret_f64(e)
	s = 2047
	l = base.I32_wrap_i64(int64(uint64(D)>>52)) & s
	if l == s {
		C = e
		goto b
	}
	if l != 0 {
		goto i
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	q = e
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = L + -1
	i = base.I32_div_s(n, int32(30))
	b = i + 1
	if b < 536870909 {
		goto k
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, O, 16845704)
	a = m.M
	c = N
d:
	if c != 0 {
		goto l
	}
	d = 0
	goto a
g:
	e = base.F64_neg(l0)
	goto h
b:
	q = C
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = l + -1022
	C = base.F64_reinterpret_i64(D&-9218868437227405313 | 4602678819172646912)
	goto b
j:
	U = Fn9435(m, base.F64_mul(e, float64(1.8446744073709552e+19)), f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + -64
	q = U
	goto c
l:
	if n < -29 {
		goto m
	}
	v = 2
	V = Fn9450(m, q, n-i*30+1)
	a = m.M
	r = V
	w = i + v
	p = i<<(uint(v)%32) + c + 12
n:
	x = base.I32_trunc_sat_f64_u(r)
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	W = Fn9450(m, base.F64_sub(r, base.F64_convert_i32_u(x)), 30)
	a = m.M
	y = w + -1
	if 1 < y {
		r = W
		w = y
		p = p + -4
		goto n
	}
m:
	if base.F64_lt(l0, float64(0)) == 0 {
		d = c
		goto a
	}
	z = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	d = c
	goto a
k:
	P = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if k == Q {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = S + -1
	Fn2386(m, k)
	a = m.M
	o = k
o:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b<<3 | base.B2i32(b == 0)
	c = o
	goto d
e:
	if 1 < uint32(b) {
		goto p
	}
	t = 1
q:
	g = Fn2589(m, t<<2+12)
	a = m.M
	if g == 0 {
		T = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = u + 1
r:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	o = g
	goto o
p:
	t = b
	goto q
}
func Fn1832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		K = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, K, 16786471)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4))) = J
		return
	}
	b = base.I32_div_s(y, int32(30))
	if b < 536870909 {
		goto f
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, N, 16845704)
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
	T = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[40]))))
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
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if k == P {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = R + -1
	Fn2386(m, k)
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
	e = Fn2589(m, B<<2+12)
	a = m.M
	if e == 0 {
		S = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = C + 1
n:
	Fn2386(m, e)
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
func Fn1872(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, e, o, p, c, q, r, i, f, j, b, s, t, k, g int32
	var h, l int32
	_, _ = r, t
	if !(1024 < uint32(l0)) {
		return l0<<4 + 19674560
	}
	if 1073741823 < uint32(l0) {
		goto a
	}
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if e == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = p + -1
	Fn2386(m, e)
	a = m.M
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l0
	j = 8
	*(*int32)(unsafe.Add(a, uint32(f+j))) = j
	return f
a:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1228(m, s)
	a = m.M
	return 0
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn1228(m, q)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = i + 1
e:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	f = c
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = k + 1
f:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	g = l0
	h = b + 12
g:
	*(*int32)(unsafe.Add(a, uint32(h))) = g & 1073741823
	l = int32(uint32(g) >> 30)
	if l != 0 {
		g = l
		h = h + 4
		goto g
	}
	return b
}
func Fn1936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[41]))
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
	l = Fn1934(m, l0, l1, j, d+12)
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
	Fn2323(m, l0)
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
	Fn2323(m, w)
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
func Fn1993(m *base.Module, l0 int32) int32 {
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
	if p == 19614240 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if a4&536870912 != 0 {
		goto c
	}
	ae = 19614240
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3817
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = Fn4459(m, a8, a9, 16855515, l)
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
	Fn4503(m, 16937432, 265)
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
	Fn2323(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < k {
		goto y
	}
	Fn4503(m, 16937432, 265)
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
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	if r == am {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42]))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43]))) = bc + -1
	Fn2386(m, r)
	a = m.M
	b = r
D:
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
F:
	as = *(*int32)(unsafe.Add(a, _consts[12]))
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
	an = Fn4588(m, 19608672)
	a = m.M
	if an == 0 {
		ar = am
		goto l
	}
	b = an
	goto D
E:
	ao = Fn2580(m, i, 4)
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
	Fn2323(m, b)
	a = m.M
m:
	bd = Fn4493(m)
	a = m.M
	ar = bd
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aN = f + 12
	aO = f + 8
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 19614240 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if bm&536870912 != 0 {
		goto f
	}
	bn = Fn2866(m, L, 19614240)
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
	if W == 19614240 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bA&536870912 != 0 {
		goto g
	}
	bB = Fn2866(m, W, 19614240)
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
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	if u == aB {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))) = bi + -1
	Fn2386(m, u)
	a = m.M
	c = u
M:
	if k != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
O:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aC = Fn4588(m, 19608672)
	a = m.M
	if aC == 0 {
		aG = aB
		goto n
	}
	c = aC
	goto M
N:
	aD = Fn2580(m, k, 4)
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
	Fn2323(m, c)
	a = m.M
o:
	bj = Fn4493(m)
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
func Fn1994(m *base.Module, l0 int32) int32 {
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
	if p == 19614240 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if ba&536870912 != 0 {
		goto c
	}
	ae = 19614240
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3866
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	bg = Fn4459(m, be, bf, 16855515, l)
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
	Fn4503(m, 16937432, 265)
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
	Fn2323(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if -1 < k {
		goto y
	}
	Fn4503(m, 16937432, 265)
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
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	if r == am {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43]))) = bi + -1
	Fn2386(m, r)
	a = m.M
	b = r
D:
	if i != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
F:
	as = *(*int32)(unsafe.Add(a, _consts[12]))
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
	an = Fn4588(m, 19608672)
	a = m.M
	if an == 0 {
		ar = am
		goto l
	}
	b = an
	goto D
E:
	ao = Fn2580(m, i, 4)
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
	Fn2323(m, b)
	a = m.M
m:
	bj = Fn4493(m)
	a = m.M
	ar = bj
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aN = f + 12
	aO = f + 8
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 19614240 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if bs&536870912 != 0 {
		goto f
	}
	bt = Fn2866(m, H, 19614240)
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
	if U == 19614240 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bB&536870912 != 0 {
		goto g
	}
	bC = Fn2866(m, U, 19614240)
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
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	if u == aB {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))) = bo + -1
	Fn2386(m, u)
	a = m.M
	c = u
M:
	if k != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
O:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aC = Fn4588(m, 19608672)
	a = m.M
	if aC == 0 {
		aG = aB
		goto n
	}
	c = aC
	goto M
N:
	aD = Fn2580(m, k, 4)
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
	Fn2323(m, c)
	a = m.M
o:
	bp = Fn4493(m)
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
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, Z, e, q, c, aa, ab, u, v, ac, f, g, ad, ae, w, x int32
	var r, y, z, af, ag, A, B, d, C, ah, s, ai, D, h, aj, i int32
	var E, j, F, G, k, H, I, J, l, K, n, L, N, o, O, P int32
	var Q, ak, al, p, R, am, b, an, S, T, U, V, t, W, ao, X int32
	var ap int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Y + Z
	q = e << 2
	c = Fn2579(m, q+(e+3)&-4+4)
	a = m.M
	if c == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[0]))
		ab = Fn1228(m, aa)
		a = m.M
		return ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(c+1))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
j:
	if e == 0 {
		goto h
	}
	if q == 0 {
		goto h
	}
	base.MemoryFill(m, c+4, int32(0), q)
h:
	ac = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if g == ac {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = ae + -1
	Fn2386(m, g)
	a = m.M
	b = g
l:
	an = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	W = b + -4
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ao&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = an
	X = S + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	return b
k:
	w = 19611248
	x = 0
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	if r&4 == x {
		B = y
		goto m
	}
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	af = *(*int32)(unsafe.Add(a, uint32(z+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = af + ag
	B = y + A<<2 + (A+3)&-4 + 4
m:
	d = Fn4589(m, B, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != x))<<3)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = w
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = C + 1
n:
	Fn2386(m, d)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if ah&4 == 0 {
		goto i
	}
	Fn2054(m, d, w)
	a = m.M
i:
	if d != 0 {
		b = d
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + -1
	if s != 1 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	D = int32(1) << (uint(ai) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if aj == 0 {
		goto o
	}
	if h < 1 {
		goto b
	}
	i = int32(int64(D)+int64(l0)) + 24
	E = h
p:
	j = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if j == 0 {
		goto c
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
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	J = E + -1
	if J != 0 {
		i = i + 8
		E = J
		goto p
	}
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if ak != 3 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if al != 1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	if 79 < uint32(R) {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48]))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = l0
q:
	Fn2582(m, c)
	a = m.M
	return 0
a:
	goto q
o:
	if h < 1 {
		goto b
	}
	l = int32(int64(D)+int64(l0)) + 28
	K = h
r:
	n = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	Q = K + -1
	if Q != 0 {
		l = l + 12
		K = Q
		goto r
	}
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	goto a
}
func Fn2142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, e, s, j, f, g, t, u, S, v, w, T, h, U, k int32
	var l, V, W, x, c, y, p, z, A, B, n, X, Y, q, C, D int32
	var E, F, G, H, r, I, Z, J, aa, i, K, L, d, N, O, P int32
	var Q, o int32
	R = m.G0
	b = R - 32
	m.G0 = b
	e = Fn2953(m, l0, 0)
	a = m.M
	if e != 0 {
		goto g
	}
	o = 0
b:
	m.G0 = b + 32
	return o
g:
	s = 19731580
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	j = 0
	f = Fn920(m, 19714744, b+28, -2147483647, j)
	a = m.M
	if f == j {
		d = j
		goto a
	}
	g = Fn591(m, f)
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
	if g == 0 {
		d = j
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(b+v))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	w = 5
	T = m.G0
	h = T - v
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	if l == U {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = W + -1
	Fn2386(m, l)
	a = m.M
	c = l
i:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	y = w
	p = c + 16
	z = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A + 4
	B = 1
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&B != 0 {
		q = B
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	q = int32(uint32(Y&64) >> 6)
k:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	D = y + -1
	if D != 0 {
		y = D
		p = p + 4
		z = q
		goto j
	}
	if q == 0 {
		i = c
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | Z&3
	J = E + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
	i = c
d:
	m.G0 = h + 16
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		d = i
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		d = i
		goto a
	}
	Fn2323(m, g)
	a = m.M
	d = i
a:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < P {
		o = d
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = Q
	if Q != 0 {
		o = d
		goto b
	}
	Fn2323(m, s)
	a = m.M
	o = d
	goto b
f:
	i = 0
	goto d
h:
	x = Fn4590(m, 19637168, w)
	a = m.M
	if x != 0 {
		c = x
		goto i
	}
	goto f
	goto f
}
func Fn2146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4625(m, l1, l2, g, l3, 19616404, g, 1, g, g, n+12)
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
	x = Fn2345(m, V)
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
	A = Fn2125(m, l0, b, q)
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
	ad = Fn2124(m, l0, B, b, q)
	a = m.M
	if ad < C {
		c = C
		goto b
	}
	ae = Fn1978(m, l0, b, q, h+12)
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
	Fn2323(m, b)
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
	Y = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, Y, 16777979)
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
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	if k == aj {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = al + -1
	Fn2386(m, k)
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
	L = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ag = Fn4469(m)
	a = m.M
	if ag != 0 {
		c = d
		goto b
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4462(m, ai, b)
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
	G = Fn4590(m, 19637168, 2)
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	l = r
	goto c
}
func Fn2208(m *base.Module, l0 int32) int32 {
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
			J = *(*int32)(unsafe.Add(a, _consts[6]))
			Fn4467(m, J, 16787634)
			a = m.M
			b = I
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e == 1 {
				w = 17038680
			} else {
				w = 16835006
			}
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
			F = 0
			G = *(*int32)(unsafe.Add(a, _consts[11]))
			H = Fn4454(m, G, 16832094, c)
			a = m.M
			b = F
		}
	} else {
		f = 19619644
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
					C = *(*int32)(unsafe.Add(a, _consts[12]))
					v = C + 3824
					D = *(*int32)(unsafe.Add(a, uint32(v)))
					*(*int32)(unsafe.Add(a, uint32(v))) = D + -1
					E = *(*int32)(unsafe.Add(a, uint32(g)))
					*(*int32)(unsafe.Add(a, uint32(g))) = E & u
					Fn519(m, d+16)
					a = m.M
					b = f
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn2211(m *base.Module, l0 int32, l1 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ap, 16795957)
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
	aH = Fn2212(m, l0, e, f, o, g, b)
	a = m.M
	q = aH
c:
	h = q
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	aw = Fn4454(m, av, 16834027, i)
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
	c = Fn1692(m, ay)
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
	I = Fn2176(m, l0, H, b)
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
	ax = Fn2176(m, l0, e, b)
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
	Fn2323(m, c)
	a = m.M
	R = 0
	goto t
q:
	K = 0
	u = e
	v = K
	L = K
u:
	N = Fn2176(m, l0, u, b)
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
	d = Fn1692(m, aI)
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
	aa = Fn2213(m, l0, Z, V, U, T, S, b)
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
	Fn2323(m, d)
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
	af = Fn2213(m, l0, y, V, U, T, ac, b)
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
func Fn2246(m *base.Module, l0 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn3649(m, l0)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
	a = m.M
c:
	Q = 0
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	if p == Q {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if !(15 < uint32(w)) {
		R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = R
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = w + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = l0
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
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	D = X + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + -1
h:
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	E = Z + 3752
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
i:
	Fn2592(m, l0+(y<<17>>31-base.B2i32(y&24 != 0))<<3)
	a = m.M
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if 15 < uint32(x) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = l0
	return
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, L, f, u, N, O, P, Q, R, g, e, S, b, h, v int32
	var i, j, w, x, y, k, z, T, A, l, n, B, U, V, C, D int32
	var E, o, F, p, W, X, Y, Z, q, G, H, r, s, aa, ab, ac int32
	var ad, t, I, J, c int32
	_, _ = R, V
	K = m.G0
	d = K - 16
	m.G0 = d
	if l1 == 0 {
		goto l
	}
	L = m.G0
	f = L - 16
	m.G0 = f
	u = 1
	if l1 == 0 {
		g = u
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N == 19637168 {
		goto m
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g == 0 {
		goto e
	}
l:
	e = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = Fn888(m, S)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 19619432 {
		goto f
	}
	v = 19619432
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto n
	}
	j = h
o:
	if j != v {
		goto p
	}
	n = 1
g:
	if n != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 19619432
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn4454(m, U, 16799179, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		goto c
	}
	c = B
a:
	m.G0 = d + 16
	return c
e:
	c = 0
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if O == 0 {
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16943168
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	R = Fn4454(m, Q, 16804087, f)
	a = m.M
	g = P
	goto b
c:
	Fn2323(m, b)
	a = m.M
	goto e
f:
	E = 8
	o = *(*int32)(unsafe.Add(a, uint32(b+E)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if o == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if F == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if W&536870912 != 0 {
		goto r
	}
q:
	if p == 19614240 {
		goto s
	}
	X = Fn2866(m, p, 19614240)
	a = m.M
	if X == 0 {
		goto h
	}
s:
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16789825)
	a = m.M
	q = -1
i:
	if -1 < q {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = e
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == 0 {
		goto c
	}
	c = e
	goto a
d:
	n = l
	goto g
n:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto d
	}
	k = i + 16
	z = y
u:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T == v {
		goto v
	}
	A = z + -1
	if A == 0 {
		l = x
		goto d
	}
	k = k + 4
	z = A
	goto u
w:
	l = 0
	goto d
p:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto o
	}
	goto w
v:
	n = 1
	goto g
t:
	if l2 != 0 {
		goto x
	}
	c = b
	goto a
r:
	Z = Fn1983(m, o, F, 1, 0)
	a = m.M
	q = Z
	goto i
h:
	Fn4503(m, 16937485, 4369)
	a = m.M
	q = -1
	goto i
x:
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if r == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if l2 == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if aa&536870912 != 0 {
		goto z
	}
y:
	if s == 19614240 {
		goto A
	}
	ab = Fn2866(m, s, 19614240)
	a = m.M
	if ab == 0 {
		goto j
	}
A:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ac, 16789825)
	a = m.M
	t = -1
k:
	if !(t <= -1) {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = e
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		c = e
		goto a
	}
	goto c
z:
	ad = Fn1983(m, r, l2, 1, 0)
	a = m.M
	t = ad
	goto k
j:
	Fn4503(m, 16937485, 4369)
	a = m.M
	t = -1
	goto k
}
func Fn2334(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, c, h, n, s, S, T, U, V, W, X, o, t, u, Y int32
	var Z, v, aa, w, x, p, y, ab, ac, g, z, ad, ae, A, af, e int32
	var B, C, ag, b, ah, k, ai, aj, ak, al, am, D, an, E, ao, ap int32
	var F, aq, ar, as, q, f, at, au, i, av, G, H, aw, r, I, l int32
	var J, K, j, L, N, O, P, d int32
	_, _ = am, aq
	Q = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	n = h + 12
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if s&16 == Q {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = S & -17
	Fn4587(m, h)
	a = m.M
h:
	if s&8 == 0 {
		goto e
	}
	T = Fn4669(m, h)
	a = m.M
	if 0 <= T {
		goto e
	}
	o = -1
f:
	if o == 0 {
		goto i
	}
	d = 0
a:
	m.G0 = c + 32
	return d
i:
	if l0 != 0 {
		goto j
	}
	t = 16979853
	u = Fn9540(m, t)
	a = m.M
	if -1 < u {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Z, 16876201)
	a = m.M
	w = Y
l:
	d = w
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(h+8)))
	V = Fn5362(m)
	a = m.M
	if V == 0 {
		goto g
	}
	W = Fn5336(m)
	a = m.M
	if U != W {
		goto g
	}
	X = Fn7546(m, h)
	a = m.M
	if !(0 <= X) {
		o = -1
		goto f
	}
g:
	o = 0
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if p != 0 {
		goto m
	}
	y = 12
	ab = *(*int32)(unsafe.Add(a, uint32(x+y)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = m.G0
	g = ac - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	z = g + y
	Fn3245(m, z)
	a = m.M
	ad = Fn3325(m, z, 16978498, c)
	a = m.M
	if -1 < ad {
		goto n
	}
	Fn3249(m, g+12)
	a = m.M
	A = 0
o:
	m.G0 = g + 48
	d = A
	goto a
k:
	v = 0
	aa = Fn3308(m, t, u, 1, v, v)
	a = m.M
	w = aa
	goto l
m:
	af = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(B) <= uint32(c) {
		q = p
		goto b
	}
	if uint32(c) < uint32(B+-16384) {
		q = p
		goto b
	}
	C = 16796897
	ag = m.G0
	b = ag - 112
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(ah) {
		goto p
	}
	k = e + 44
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai != 0 {
		E = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	ak = base.I32_div_s(aj-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[60]))
	am = Fn4459(m, e, al, 16832682, b+16)
	a = m.M
	D = -1
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + D
	E = D
q:
	m.G0 = b + 112
	if E == 0 {
		goto r
	}
	d = 0
	goto a
n:
	ae = Fn3264(m, g+12)
	a = m.M
	A = ae
	goto o
b:
	f = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if f == 0 {
		d = af
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto s
	}
	d = f
	goto a
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	q = as
	goto b
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	ap = base.I32_div_s(ao-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	F = b + 32
	aq = Fn9512(m, F, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	i = 0
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	G = 16
	H = c + G
	aw = m.G0
	r = aw - G
	m.G0 = r
	I = e + 88
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = H
	if l == i {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	j = Fn3324(m, 16951562, H)
	a = m.M
	if j == 0 {
		goto d
	}
	Fn4458(m, e, av, j)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	m.G0 = r + 16
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		d = i
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		d = i
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = i
	goto a
}
func Fn2359(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	u = Fn4454(m, t, 17024118, d)
	a = m.M
	e = 1
a:
	m.G0 = d + 32
	return e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if h != 978 {
		goto g
	}
	j = Fn2926(m, l0, l1, 0)
	a = m.M
	if j != 1 {
		e = j
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	x = Fn4474(m, w)
	a = m.M
	if x == v {
		goto b
	}
	y = 0
	b = Fn4477(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	A = Fn4470(m, b, z)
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
	D = Fn2355(m, b, 19717060, l1)
	a = m.M
	if D != 0 {
		goto h
	}
	E = Fn2355(m, b, 19717656, l0)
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
	Fn2323(m, b)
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
	O = *(*int32)(unsafe.Add(a, _consts[19]))
	P = Fn4474(m, O)
	a = m.M
	if P == N {
		goto d
	}
	Q = 0
	c = Fn4477(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	S = Fn4470(m, c, R)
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
	V = Fn2355(m, c, 19717060, l1)
	a = m.M
	if V != 0 {
		goto n
	}
	W = Fn2355(m, c, 19717656, l0)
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
	Fn2323(m, c)
	a = m.M
o:
	e = 1
	goto a
b:
	goto i
c:
	Fn4456(m, b)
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
	n = Fn3380(m, l1, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[19]))
	J = Fn4454(m, I, 17029700, d+16)
	a = m.M
	goto m
d:
	goto o
e:
	Fn4456(m, c)
	a = m.M
	goto d
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2427(m, 61, 17037106, b)
	a = m.M
	i = 48
b:
	m.G0 = b + 112
	return i
j:
	C = 48
	f = Fn2462(m, c, 4194304, l1, l2, b+92)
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
	V = Fn2474(m, f, c, D, -1, l3, b+72, l4)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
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
	ak = *(*int64)(unsafe.Add(a, _consts[62]))
	y = ak + -1073741824
	*(*int64)(unsafe.Add(a, _consts[62])) = y
	al = *(*int64)(unsafe.Add(a, _consts[63]))
	j = al
v:
	if y <= j {
		goto w
	}
	Z = 0
	k = *(*int64)(unsafe.Add(a, _consts[63]))
	if k == j {
		goto x
	}
	P = k
y:
	*(*int64)(unsafe.Add(a, _consts[63])) = P
	if k != j {
		j = k
		goto v
	}
w:
	aa = 0
	am = *(*int64)(unsafe.Add(a, _consts[64]))
	z = am + -1073741824
	*(*int64)(unsafe.Add(a, _consts[64])) = z
	an = *(*int64)(unsafe.Add(a, _consts[65]))
	l = an
z:
	if z <= l {
		goto e
	}
	ab = 0
	n = *(*int64)(unsafe.Add(a, _consts[65]))
	if n == l {
		goto A
	}
	Q = n
B:
	*(*int64)(unsafe.Add(a, _consts[65])) = Q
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
	Fn2464(m, 17032617, b+32)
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
	O = 17038680
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c+1023) >> 10)
	Fn2464(m, 17033447, b+16)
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
	ao = *(*int64)(unsafe.Add(a, _consts[62]))
	A = ao - base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, _consts[62])) = A
	ap = *(*int64)(unsafe.Add(a, _consts[63]))
	o = ap
N:
	if A <= o {
		goto f
	}
	ad = 0
	p = *(*int64)(unsafe.Add(a, _consts[63]))
	if p == o {
		goto O
	}
	R = p
P:
	*(*int64)(unsafe.Add(a, _consts[63])) = R
	if p != o {
		o = p
		goto N
	}
f:
	if g == 0 {
		goto a
	}
	ae = 0
	aq = *(*int64)(unsafe.Add(a, _consts[64]))
	B = aq - base.I64_extend_i32_u(g)
	*(*int64)(unsafe.Add(a, _consts[64])) = B
	ar = *(*int64)(unsafe.Add(a, _consts[65]))
	q = ar
Q:
	if B <= q {
		goto a
	}
	af = 0
	r = *(*int64)(unsafe.Add(a, _consts[65]))
	if r == q {
		goto R
	}
	S = r
S:
	*(*int64)(unsafe.Add(a, _consts[65])) = S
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
	O = 17007319
	goto D
}
func Fn2478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, w, x, y, c, k, g, z, h, l, n, o, i int32
	var A, p, d, B, q, r, C, f, s, t, j, D int32
	_, _, _ = z, B, C
	if l0 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[66]))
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
	h = *(*int32)(unsafe.Add(a, _consts[67]))
	if h != 0 {
		goto j
	}
	l = 1
k:
	*(*int32)(unsafe.Add(a, _consts[67])) = l
	if h == 0 {
		goto l
	}
	n = g + -1
	if uint32(g) < 2 {
		goto m
	}
	o = Fn9226(m)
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
	Fn2427(m, 21, 17037361, 0)
	a = m.M
l:
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[66]))
	s = f + c
	*(*int32)(unsafe.Add(a, _consts[66])) = s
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
	base.MemoryCopy(m, f+19930080, l0, j)
d:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = D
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
	B = Fn9178(m, 19551288, i, d, i)
	a = m.M
	m.G0 = d + p
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[68])) = o
	goto c
o:
	q = n
	goto p
q:
	j = f ^ t
	goto r
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	if k != 0 {
		f = k
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	if t != 0 {
		goto g
	}
	Fn2428(m, 19626720)
	a = m.M
g:
	u = 0
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(l+-1) < 2147483646 {
		goto h
	}
	c = 1
i:
	*(*int32)(unsafe.Add(a, _consts[69])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn2464(m, 17033184, b+32)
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
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	if v != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	if w != 0 {
		goto m
	}
	Fn2428(m, 19626720)
	a = m.M
m:
	x = 0
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(q+-1) < 2147483646 {
		goto n
	}
	h = 1
o:
	*(*int32)(unsafe.Add(a, _consts[69])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn2464(m, 17033184, b+16)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = m.G0
	i = y - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	if z != 0 {
		goto p
	}
	Fn2428(m, 19626440)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	if B != 0 {
		goto q
	}
	Fn2428(m, 19626400)
	a = m.M
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	if D == C {
		goto d
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	if F < E {
		goto c
	}
	G = 0
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = r + 1
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	if H < r {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	Fn2429(m, 17032128, 17033284, b)
	a = m.M
d:
	m.G0 = i + 16
	e = 48
	goto a
n:
	h = q
	goto o
}
func Fn2484(m *base.Module, l0 int32, l1 int32) {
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
	c = 17089152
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
	aC = Fn2486(m, b, F)
	a = m.M
	s = (b + -1) & -4194304
	af = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if af != 0 {
		goto C
	}
	Fn2487(m, s, F)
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
		Fn2488(m, s, F)
		a = m.M
		i = e
		j = f
		goto a
	}
	Fn2489(m, s, 0)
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
func Fn2519(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[78]))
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
	I = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 19624704
h:
	l = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn2520(m, l1, l0, l, l, Q+20)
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
	*(*int32)(unsafe.Add(a, uint32(l1+120))) = 19624704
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
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2427(m, 21, 17037722, 0)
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
	Fn2512(m, b)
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
	Fn2487(m, c, l2)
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
		Fn2427(m, 21, 17032978, 0)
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
	Fn2512(m, b)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	q = b - ac
	goto e
u:
	Fn2489(m, c, 0)
	a = m.M
	goto g
}
func Fn2587(m *base.Module, l0 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[D].(func(*base.Module, int32, int32))(m, C, c)
	a = m.M
	return
a:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = b + 41376
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	if i != 0 {
		goto d
	}
	q = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = uint8(q)
	if i != 0 {
		E = Fn5057(m, h, -1, 1)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == e {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	j = l0 + 828
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = s
	t = l0 + 832
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = b + 41380
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = j
f:
	v = b + 41380
	w = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn2586(m, v, G, w)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = base.B2i32(H != v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	I = base.B2i32(g == 1)
	if g == 1 {
		goto g
	}
	x = g
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = uint8(x)
	if g == 1 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	if y&1 == 0 {
		goto b
	}
	f = y
i:
	if f&2 == 0 {
		goto j
	}
	Fn5157(m, h, 1905, h)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))))
	J = base.B2i32(d == f&255)
	if d == f&255 {
		goto m
	}
	z = d
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = uint8(z)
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
func Fn2642(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn1784(m, I)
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
	d = Fn1784(m, J*K+L)
	a = m.M
	if d == n {
		f = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	o = Fn1784(m, N)
	a = m.M
	if o == 0 {
		f = n
		goto b
	}
	s = Fn2636(m, 19632480, h, d, o)
	a = m.M
	if s == 0 {
		f = o
		goto b
	}
	t = 19714772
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
	V = Fn510(m, U, t, j+12)
	a = m.M
	if V != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4462(m, W, t)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	A = 16963675
	p = 0
	Y = m.G0
	b = Y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	k = Fn5126(m, A, p)
	a = m.M
	if k < p {
		l = p
		goto c
	}
	if k != 0 {
		goto m
	}
	l = 19619644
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
	Fn2323(m, h)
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
	Fn2323(m, d)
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
	Fn2323(m, f)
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
		aa = Fn5127(m, b+8, b+4)
		a = m.M
		l = aa
		goto c
	}
	ab = Fn5128(m, b+8, b+4, 0, k)
	a = m.M
	l = ab
	goto c
}
func Fn2670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, G, p, q, H, I, J, r, K, ax, L, s, t, N, O, u int32
	var v, P, Q, R, w, S, ay, T, x, y, az, z, A, aA, aB, aC int32
	var j, U, aD, aE, V, W, aF, X, aG, aH, l, Y, Z, aI, n, B int32
	var d, aa, ab, aJ, C, ac, ad, ae, D, e, o, b, c, aK, f, aL int32
	var af, ag, g, aM, ah, aN, ai, E, aj, ak, aO, h, al, am, an, ao int32
	var ap, aq, ar, as, at, F, aP, au, aQ, av, aw, i int32
	_ = aN
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19634640 {
		goto e
	}
	if k == 19635216 {
		goto e
	}
	G = 19634640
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
	O = 19635216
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
	if A == 19634640 {
		goto c
	}
	if A == 19635216 {
		goto c
	}
	aA = Fn2866(m, A, 19634640)
	a = m.M
	if aA != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = Fn2866(m, aB, 19635216)
	a = m.M
	if aC != 0 {
		goto c
	}
	j = Fn2705(m, l1, l0)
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
	b = Fn591(m, l1)
	a = m.M
	if b == o {
		i = o
		goto a
	}
w:
	c = Fn592(m, b)
	a = m.M
	if c == 0 {
		goto x
	}
	aK = m.G0
	f = aK - 16
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aL != 19646544 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if af != -1 {
		ak = af
		goto j
	}
y:
	ag = Fn2347(m, c)
	a = m.M
	if ag != -1 {
		ak = ag
		goto j
	}
	g = Fn4477(m)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if aM == ah {
		goto z
	}
	Fn4456(m, g)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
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
	e = 19571624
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
	Fn2323(m, j)
	a = m.M
l:
	aF = Fn629(m, base.B2i32(aD == aE))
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
	e = 19571608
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
	if d != 19635428 {
		goto N
	}
M:
	aa = B + 1
	if aa <= Z {
		n = n + 8
		B = aa
		goto L
	}
	e = 19571608
	goto b
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	C = Fn2663(m, l0, d, aJ, z+12)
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
	Fn2323(m, d)
	a = m.M
m:
	if C != 0 {
		goto P
	}
	ae = 19571624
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
	Fn2323(m, b)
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
	aw = 19571608
V:
	i = aw
	goto a
W:
	ap = 19571624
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
	Fn2323(m, b)
	a = m.M
	return 19571624
j:
	aO = Fn2663(m, l0, c, ak, f+12)
	a = m.M
	h = aO
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	aN = Fn4454(m, ah, 17017394, f)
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
	Fn2323(m, g)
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
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, j, k, C, D, l, d, E, n, F, G, o, e, p int32
	var q, H, r, f, s, t, u, v, g, w, h, x, I, i, y, z int32
	var b int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 19646544 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j != -1 {
		t = j
		goto c
	}
d:
	k = Fn2347(m, l1)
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
	n = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2323(m, e)
	a = m.M
b:
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	u = 0
	v = Fn2663(m, l0, l1, t, c+12)
	a = m.M
	if u <= v {
		goto f
	}
	b = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	H = Fn4454(m, n, 17017394, c)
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
	Fn2323(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 19635428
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
	Fn2323(m, h)
	a = m.M
	b = i
	goto a
}
func Fn2762(m *base.Module, l0 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	I = aQ + -1
	w = aP + I*28
	J = w + 91548
	if 10 < uint32(I) {
		goto p
	}
	K = w + 97240
q:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	if aR == l0 {
		goto r
	}
	L = K
s:
	aS = *(*int32)(unsafe.Add(a, uint32(L+16)))
	n = aS
t:
	x = 19716948
	aU = m.G0
	g = aU - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if y == 19614240 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aV&536870912 != 0 {
		goto d
	}
	aW = Fn2866(m, y, 19614240)
	a = m.M
	if aW != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2624)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = Fn4454(m, a8, 16834592, d)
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
	Fn4503(m, 16937622, 714)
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
	bi = *(*int32)(unsafe.Add(a, _consts[12]))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ai = bj + -1
	C = bi + ai*28
	aj = C + 91548
	if 10 < uint32(ai) {
		goto z
	}
	ak = C + 97240
A:
	bk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	if bk == l0 {
		goto B
	}
	al = ak
C:
	bl = *(*int32)(unsafe.Add(a, uint32(al+16)))
	r = bl
D:
	D = 19716980
	bn = m.G0
	h = bn - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if E == 19614240 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if bo&536870912 != 0 {
		goto e
	}
	bp = Fn2866(m, E, 19614240)
	a = m.M
	if bp != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2624)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = Fn4454(m, bB, 16834592, d+16)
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
	aX = *(*int32)(unsafe.Add(a, _consts[87]))
	if aX != 19646544 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	if N != -1 {
		W = N
		goto j
	}
G:
	O = Fn2347(m, x)
	a = m.M
	if O != -1 {
		W = O
		goto j
	}
	o = 0
	i = Fn4477(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if aY == P {
		goto H
	}
	Fn4456(m, i)
	a = m.M
	b = o
	goto b
j:
	a2 = Fn1934(m, n, x, W, g+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = a3
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if Q != 19614240 {
		goto I
	}
	S = 17017318
	T = P
J:
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	a1 = Fn4454(m, T, S, g)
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
	Fn2323(m, i)
	a = m.M
	b = o
	goto b
I:
	aZ = Fn2866(m, Q, 19614240)
	a = m.M
	if aZ != 0 {
		goto K
	}
	R = 17017359
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	S = R
	T = a0
	goto J
K:
	R = 17017318
	goto L
w:
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&1 == 0 {
		bc = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bc, 16928100)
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
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bg, 16800745)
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
	Fn4503(m, 16937622, 714)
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
	Fn4503(m, 16938269, 2056)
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
	bq = *(*int32)(unsafe.Add(a, _consts[89]))
	if bq != 19646544 {
		goto S
	}
	am = *(*int32)(unsafe.Add(a, _consts[90]))
	if am != -1 {
		av = am
		goto n
	}
S:
	an = Fn2347(m, D)
	a = m.M
	if an != -1 {
		av = an
		goto n
	}
	s = 0
	j = Fn4477(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if br == ao {
		goto T
	}
	Fn4456(m, j)
	a = m.M
	c = s
	goto c
n:
	bv = Fn1934(m, r, D, av, h+12)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = bw
	goto c
T:
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ap != 19614240 {
		goto U
	}
	ar = 17017318
	as = ao
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	bu = Fn4454(m, as, ar, h)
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
	Fn2323(m, j)
	a = m.M
	c = s
	goto c
U:
	bs = Fn2866(m, ap, 19614240)
	a = m.M
	if bs != 0 {
		goto W
	}
	aq = 17017359
X:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = aq
	as = bt
	goto V
W:
	aq = 17017318
	goto X
O:
	bD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&1 == 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bF, 16928100)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bJ, 16800745)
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
	l = Fn4589(m, (bK+bL*e+aI)&-4, (int32(uint32(aJ)>>14)&1+base.B2i32(aJ&24 != H))<<(uint(aI)%32))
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
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = e
	aL = l
aa:
	k = aL
	goto R
}
func Fn2800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, e, A, B, C, k, g, D, E, l, n, c, o, h, p int32
	var q, i, r, s, b, F, G, H, I, t, u, v, w, j, x, J int32
	var y, K, f int32
	z = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if e == z {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = B + -1
	Fn2386(m, e)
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
	t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	C = 19637168
	k = 2
	g = 0
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	E = *(*int32)(unsafe.Add(a, _consts[92]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	c = Fn4589(m, (D+E*k+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != g))<<(uint(l)%32))
	a = m.M
	if c == g {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = o + 1
g:
	Fn2386(m, c)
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
	Fn2323(m, l0)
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
	Fn2323(m, l1)
	a = m.M
	f = i
	goto a
}
func Fn2863(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn2589(m, g+r)
	a = m.M
	if h == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		N = Fn1228(m, L)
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
	Fn2386(m, b)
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
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	goto i
}
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn9518(m, d+g, 17025606, d)
	a = m.M
	m.G0 = h + g
	v = d + 16
	D = m.G0
	c = D - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 7264
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16937679
	b = *(*int32)(unsafe.Add(a, _consts[95]))
	E = Fn9489(m, b, 17032171, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16891437
	F = Fn9489(m, b, 17032007, c+48)
	a = m.M
	G = Fn9475(m, b)
	a = m.M
	H = Fn9501(m, 16929485, 16, 1, b)
	a = m.M
	I = Fn9475(m, b)
	a = m.M
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	J = Fn9489(m, b, 16835000, c+16)
	a = m.M
j:
	K = Fn9492(m, 10, b)
	a = m.M
	L = Fn9475(m, b)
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
	N = Fn9489(m, b, 17035940, c)
	a = m.M
l:
	Q = Fn9475(m, b)
	a = m.M
	x = 16930281
	Fn5245(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(f+84)))
	O = Fn9480(m, b)
	a = m.M
	Fn5769(m, O, l0+(w<<17>>31-base.B2i32(w&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	P = Fn9492(m, 10, b)
	a = m.M
	goto l
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn2874(m, l0, 19701172, b+12, n)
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
	r = Fn2579(m, h<<2)
	a = m.M
	if r != 0 {
		d = r
		goto c
	}
	G = Fn4493(m)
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
	Fn2323(m, g)
	a = m.M
e:
	v = -1
	if c == 0 {
		e = v
		goto a
	}
	if c == 19619644 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	N = Fn4454(m, L, 17024266, b)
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
	H = Fn900(m, l, p, l1, l2)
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
	t = Fn890(m, l, p, d, h, l2)
	a = m.M
	if d == f {
		i = t
		goto d
	}
	Fn2582(m, d)
	a = m.M
	i = t
	goto d
f:
	Fn2323(m, C)
	a = m.M
	e = B
	goto a
h:
	O = 0
	y = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < y {
		e = O
		goto a
	}
	z = 0
	A = y + -1
	*(*int32)(unsafe.Add(a, _consts[96])) = A
	if A != 0 {
		e = z
		goto a
	}
	B = z
	C = 19619644
	goto f
}
func Fn3069(m *base.Module, l0 int32) {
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
	u = Fn2874(m, l0, 19699908, d+12, t)
	a = m.M
	if u < t {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = L & -2
	if u == 0 {
		goto g
	}
	N = Fn903(m, b, l0)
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
	Fn4472(m, 16960248, d, 0)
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
	Fn2323(m, k)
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
	Fn2323(m, l)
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
	R = Fn889(m, f, b, n, n, n)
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
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if b == o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	U = Fn4459(m, f, x, 16854222, c+16)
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
	Fn2323(m, g)
	a = m.M
f:
	p = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if b == p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	X = Fn4489(m, f, A, 16794399, c+48)
	a = m.M
	e = p
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	V = Fn4459(m, f, x, 16854176, c)
	a = m.M
	e = o
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	Y = Fn4489(m, f, A, 16794356, c+32)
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
	Fn2323(m, h)
	a = m.M
	goto b
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3475
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4459(m, H, I, 16855515, d)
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
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	N = Fn5310(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if O == L {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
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
	R = Fn9534(m, l1, 16980459)
	a = m.M
	if R == 0 {
		goto c
	}
	S = Fn9534(m, l1, 16980318)
	a = m.M
	if S == 0 {
		goto c
	}
	T = Fn9534(m, l1, 16873669)
	a = m.M
	if T == 0 {
		goto c
	}
	e = Fn4105(m, l1)
	a = m.M
	if e != 0 {
		goto k
	}
	j = -1
f:
	if j < 0 {
		goto l
	}
	v = 19697544
m:
	c = v
	goto e
i:
	if o&268435456 == 0 {
		goto n
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ab, 16924871)
	a = m.M
	c = aa
	goto e
j:
	Z = Fn3339(m, l0+16, p, l1, l2)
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
	U = Fn9534(m, l2, 16795051)
	a = m.M
	if U == 0 {
		goto a
	}
	V = Fn9534(m, l2, 16892375)
	a = m.M
	if V == 0 {
		goto a
	}
	W = Fn9534(m, l2, 16913575)
	a = m.M
	if W == 0 {
		goto a
	}
	X = Fn9534(m, l2, 16895008)
	a = m.M
	if X == 0 {
		goto a
	}
	Y = Fn9534(m, l2, 16806747)
	a = m.M
	if Y == 0 {
		goto a
	}
	f = Fn4125(m, l2)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
	a = m.M
	goto a
l:
	v = q
	goto m
n:
	w = 0
	ac = Fn524(m, l0, b+4, w)
	a = m.M
	if !(-1 < ac) {
		ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ae
		af = *(*int32)(unsafe.Add(a, _consts[7]))
		ag = Fn4454(m, af, 16920786, b)
		a = m.M
		c = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto p
	}
	Fn519(m, b+4)
	a = m.M
	y = 0
	if l1|l2 == y {
		goto b
	}
	ah = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = Fn5310(m, k)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if aj == ah {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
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
	am = Fn9534(m, l1, 16980459)
	a = m.M
	if am == 0 {
		goto d
	}
	an = Fn9534(m, l1, 16980318)
	a = m.M
	if an == 0 {
		goto d
	}
	ao = Fn9534(m, l1, 16873669)
	a = m.M
	if ao == 0 {
		goto d
	}
	g = Fn4105(m, l1)
	a = m.M
	if g != 0 {
		goto q
	}
	l = -1
g:
	if l < 0 {
		goto r
	}
	D = 19697544
s:
	c = D
	goto e
p:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = Fn3339(m, au, x, l1, l2)
	a = m.M
	Fn519(m, b+4)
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
	ap = Fn9534(m, l2, 16795051)
	a = m.M
	if ap == 0 {
		goto b
	}
	aq = Fn9534(m, l2, 16892375)
	a = m.M
	if aq == 0 {
		goto b
	}
	ar = Fn9534(m, l2, 16913575)
	a = m.M
	if ar == 0 {
		goto b
	}
	as = Fn9534(m, l2, 16895008)
	a = m.M
	if as == 0 {
		goto b
	}
	at = Fn9534(m, l2, 16806747)
	a = m.M
	if at == 0 {
		goto b
	}
	h = Fn4125(m, l2)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
	a = m.M
	goto b
r:
	D = y
	goto s
}
func Fn3343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, f, b, h, p, q, i, x, y, d, z, j, r, s, c, k int32
	var l, t, u, A, B, e, n, v, w, o, C int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g != 0 {
		goto f
	}
	o = l1
c:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(C)
	return 1
f:
	f = l1 + l2 + -1
	if l3 == 0 {
		goto g
	}
	b = l1
	h = l0 + 1
	p = 0
	q = g
h:
	i = q & 255
	if i == 46 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[98])))
	if x&7 != 0 {
		goto d
	}
	j = b
	r = 1
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != 0 {
		b = j
		h = h + 1
		p = r
		q = s
		goto h
	}
	o = j
	goto c
g:
	c = l1
	k = l0 + 1
	l = g
	t = 0
j:
	u = l & 255
	if u == 46 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[98])))
	if A&7 != 0 {
		goto e
	}
	n = c
	v = 1
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w != 0 {
		c = n
		k = k + 1
		l = w
		t = v
		goto j
	}
	o = n
	goto c
d:
	if p == 0 {
		d = b
		goto a
	}
	if b == l1 {
		d = b
		goto a
	}
	if b != f {
		goto l
	}
	return 0
a:
	if d != f {
		goto m
	}
	return 0
l:
	y = 95
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	d = b + 1
	goto a
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	j = d + 1
	r = 0
	goto i
e:
	if t == 0 {
		e = c
		goto b
	}
	if c == l1 {
		e = c
		goto b
	}
	if c != f {
		goto n
	}
	return 0
b:
	if e != f {
		goto o
	}
	return 0
n:
	B = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	e = c + 1
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(l)
	n = e + 1
	v = 0
	goto k
}
func Fn3371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ao, 16888779)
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
	ap = *(*int32)(unsafe.Add(a, _consts[100]))
	if ap < 1 {
		goto l
	}
	aq = Fn9540(m, l0)
	a = m.M
	ar = Fn3394(m, l0, aq, v, f, n, l2)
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
	aD = Fn1228(m, aC)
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
	aG = Fn3305(m, aE, aF)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2578(m, aH)
	a = m.M
	c = aG
	goto a
m:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aB, 16844067)
	a = m.M
	c = aA
	goto a
n:
	C = 16
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+C))) = ac + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	r = 0
	av = *(*int32)(unsafe.Add(a, _consts[101]))
	aw = m.G0
	D = aw - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn910(m, ax, av, 16811068, b)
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
	Fn4462(m, ad, g)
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
	Fn2323(m, g)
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
	at = Fn5818(m, l0, v, f, n, l2)
	a = m.M
	p = at
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, _consts[102]))
	if Q != -1 {
		S = Q
		goto u
	}
	R = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[102])) = R
	S = R
u:
	if S == 0 {
		goto g
	}
	as = Fn9540(m, l0)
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
	d = Fn2575(m, U<<2)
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
	Fn2578(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = 16838319
	i = -2
	goto d
r:
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, az, 16912834)
	a = m.M
	goto s
}
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, o, r, H, i, I, J, K, d, j, s, t, u, p, v, w int32
	var x, q, g, k, l, n, e, L, b, N, y, z, O, P, Q, R int32
	var S, T, c, h, A, U, B, V, C, f, D, E, F int32
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G <= l2 {
		E = l2
		F = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if o&32 == 0 {
		goto e
	}
	if o&64 != 0 {
		goto f
	}
	r = 28
g:
	i = l1 + r
h:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	d = K
k:
	if 255 < uint32(d) {
		goto l
	}
	j = d
m:
	if uint32(j) < 128 {
		goto n
	}
	s = j<<5 + 19723380
o:
	f = s
b:
	if f != 0 {
		goto p
	}
	D = -1
q:
	E = D
	F = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	i = H
	goto h
f:
	r = 20
	goto g
l:
	t = 1
	if 128 <= uint32(d) {
		goto r
	}
	u = 1
	g = 20
	k = u
	l = 0
	n = 64
	e = u
c:
	if uint32(t) < uint32(int32(uint32(g^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto s
	}
	L = Fn4493(m)
	a = m.M
	c = L
a:
	if c != 0 {
		goto t
	}
	f = 0
	goto b
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i+l2<<1))))
	d = J
	goto k
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+l2))))
	j = I
	goto m
n:
	s = j*24 + 19724404
	goto o
t:
	h = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if h&28 != 8 {
		goto u
	}
	if h&32 == 0 {
		goto v
	}
	if h&64 != 0 {
		goto w
	}
	A = 28
x:
	*(*uint16)(unsafe.Add(a, uint32(c+A))) = uint16(d)
	f = c
	goto b
y:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, T, 16782867)
	a = m.M
	c = S
	goto a
r:
	p = 28
	if !(256 <= uint32(d)) {
		v = 1
		w = 0
		g = p
		k = v
		l = w
		n = w
		e = v
		goto c
	}
	if !(65536 <= uint32(d)) {
		x = 0
		g = p
		k = x
		l = 1
		n = x
		e = 2
		goto c
	}
	if 1114112 <= uint32(d) {
		goto y
	}
	q = 0
	g = p
	k = q
	l = q
	n = q
	e = 4
	goto c
s:
	b = Fn2589(m, g+e*2)
	a = m.M
	if b == 0 {
		N = Fn4493(m)
		a = m.M
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = y + 1
z:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = t
	z = b + 16
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O&-256 | e<<2 | n | 32
	if !(127 < uint32(d)) {
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(P)
		c = b
		goto a
	}
	if k != 0 {
		Q = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(Q)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if l != 0 {
		R = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(R)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	c = b
	goto a
u:
	if h&32 == 0 {
		goto A
	}
	if h&64 != 0 {
		goto B
	}
	B = 28
C:
	C = c + B
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	f = c
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(d)
	f = c
	goto b
w:
	A = 20
	goto x
A:
	V = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = V
	goto D
B:
	B = 20
	goto C
p:
	D = l2 + 1
	goto q
}
func Fn3592(m *base.Module, l0 int32) int32 {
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
	F = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[104]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(F<<8|d&127<<1)+uint32(_consts[105]))))
	if uint32((u+-16)&65535) < 65526 {
		e = t
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[106]))))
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
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		K = Fn4454(m, J, 16877573, I)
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
func Fn3602(m *base.Module, l0 int32, l1 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = Fn4454(m, aN, 16833750, c)
	a = m.M
	j = aM
a:
	m.G0 = c + 32
	return j
k:
	b = Fn2328(m, 19648080)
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
	aQ = Fn3590(m, l1, k, aP, c+20, c+16, b+12, k)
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
	q = d<<4 + 19674560
c:
	i = q
o:
	if i == 0 {
		goto g
	}
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	if D == bc {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54]))) = be + -1
	Fn2386(m, D)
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
	aA = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2323(m, b)
	a = m.M
	j = k
	goto a
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto t
	}
	W = 19619644
	aW = 0
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	if w == aW {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54]))) = aY + -1
	Fn2386(m, w)
	a = m.M
	e = w
v:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = b
	*(*int32)(unsafe.Add(a, uint32(e+16))) = W
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aZ = *(*int32)(unsafe.Add(a, _consts[108]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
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
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if t == aR {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39]))) = aT + -1
	Fn2386(m, t)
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
	l = Fn2589(m, 20)
	a = m.M
	if l != 0 {
		goto B
	}
	aV = Fn4493(m)
	a = m.M
	q = 0
	goto c
z:
	p = Fn2589(m, 16)
	a = m.M
	if p == 0 {
		aU = Fn4493(m)
		a = m.M
		q = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = Q + 1
C:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	u = p
	goto A
B:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = U + 1
D:
	Fn2386(m, l)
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
	a5 = Fn3457(m, g)
	a = m.M
	o = a5
b:
	i = o
	goto o
e:
	ai = x
	goto x
u:
	X = Fn4590(m, 19637168, 2)
	a = m.M
	if X != 0 {
		e = X
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, _consts[96])) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, W)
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
	Fn2323(m, b)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[107]))
	Fn4467(m, a7, 16906276)
	a = m.M
	o = a6
	goto b
I:
	aj = 19697544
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
	ao = an*24 + 19724404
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
	bb = Fn3316(m, at, au+at*h, r)
	a = m.M
	B = bb
	goto f
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ak = a8
	goto L
M:
	n = Fn3297(m, r, 127)
	a = m.M
	if n != 0 {
		goto Q
	}
	o = 0
	goto b
N:
	ao = an<<5 + 19723380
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
	av = Fn4590(m, 19637168, 2)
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
	Fn2323(m, i)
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
	Fn2323(m, b)
	a = m.M
	E = K
	goto d
}
func Fn3707(m *base.Module, l0 int32) int32 {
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
	e = Fn4741(m, 19723932)
	a = m.M
	if e == 0 {
		goto b
	}
	u = Fn2340(m, e, 19717836, c+12)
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
	Fn2323(m, e)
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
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
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn4454(m, A, 17023190, c)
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
	Fn2323(m, b)
	a = m.M
	d = g
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = b
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	d = b
	goto a
}
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, t, Y, Z, u, aa, b, ab, l, e, ac, ad, ae, af, v, ag int32
	var ah, ai, aj, ak, al, c, w, n, x, y, o, z, A, am, an, B int32
	var C, j, ao, ap, D, E, p, F, aq, ar, G, as, f, H, I, J int32
	var q, K, at, r, L, N, au, av, O, P, k, aw, ax, Q, R, h int32
	var S, T, g, U, V, W, X, s, d int32
	_, _ = ap, ax
	i = -1
	t = Fn9540(m, l1)
	a = m.M
	if i < t {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Z, 16876201)
	a = m.M
	b = Y
l:
	if b == 0 {
		d = i
		goto a
	}
	ab = 0
	l = Fn9540(m, l2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	if ac == ab {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	af = Fn3308(m, l2, l, ad, ae, 0)
	a = m.M
	c = af
d:
	if c != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	n = -1
	x = w + n
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		s = n
		goto b
	}
	d = n
a:
	return d
k:
	u = 0
	aa = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	b = aa
	goto l
b:
	Fn2323(m, b)
	a = m.M
	d = s
	goto a
n:
	if l4 != 0 {
		goto o
	}
	y = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o == y {
		goto p
	}
	z = o + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto q
	}
p:
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, am, 16841522)
	a = m.M
	p = -1
e:
	g = p
c:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		d = g
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		d = g
		goto a
	}
	s = g
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	if v != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
		ah = Fn3339(m, l2, l, v, ag)
		a = m.M
		c = ah
		goto d
	}
	ai = Fn5310(m, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(ai+76)))
	ak = Fn3358(m, aj)
	a = m.M
	al = Fn3371(m, l2, l, ak, 0)
	a = m.M
	c = al
	goto d
o:
	F = Fn9540(m, l4)
	a = m.M
	if -1 < F {
		goto r
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ar, 16876201)
	a = m.M
	f = aq
s:
	if f != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = i
		goto a
	}
	q = -1
	K = J + q
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		s = q
		goto b
	}
	d = q
	goto a
q:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5068(m, A+5576)
	a = m.M
	if l0 != 0 {
		goto u
	}
	B = an
v:
	C = 0
	j = Fn3704(m, o, B, b, c, l3, y, l5, C, C)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = Fn5071(m, ao+5576)
	a = m.M
	if j != 0 {
		goto w
	}
	p = -1
	goto e
u:
	B = l0
	goto v
w:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	p = 0
	goto e
t:
	at = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r == at {
		goto x
	}
	L = r + 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		goto y
	}
x:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, au, 16841522)
	a = m.M
	h = -1
i:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		g = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		g = h
		goto c
	}
	Fn2323(m, f)
	a = m.M
	g = h
	goto c
r:
	G = 0
	as = Fn3308(m, l4, F, 1, G, G)
	a = m.M
	f = as
	goto s
y:
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5068(m, N+5576)
	a = m.M
	if l0 != 0 {
		goto z
	}
	O = av
A:
	P = 0
	k = Fn3704(m, r, O, b, c, l3, f, l5, P, P)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = Fn5071(m, aw+5576)
	a = m.M
	if k != 0 {
		goto B
	}
	h = -1
	goto i
z:
	O = l0
	goto A
B:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	h = 0
	goto i
}
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, S, s, h, t, u, v, T, U, V, w, W, X, Y int32
	var Z, k, x, aa, y, ab, z, ac, l, f, i, A, B, n, j, o int32
	var C, D, g, E, F, G, H, I, c, J, ad, K, p, ae, q, L int32
	var N, e, r, O, P, d int32
	_ = Z
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if l0 != 19619644 {
		goto i
	}
	d = 1
a:
	m.G0 = b + 32
	return d
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 19646544 {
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
	ac = Fn920(m, 19715960, b+24, -2147483646, 0)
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
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = Fn4454(m, Y, 16831626, h)
	a = m.M
	k = -1
	goto f
n:
	V = Fn3443(m, l0, l1)
	a = m.M
	k = V
	goto f
l:
	l = 0
	f = Fn3310(m, 16814818)
	a = m.M
	if f == l {
		c = l
		goto b
	}
	i = Fn3310(m, 16897993)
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
	q = Fn922(m, ae, J, c, b)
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
	Fn2323(m, c)
	a = m.M
	e = q
	goto c
g:
	Fn2323(m, f)
	a = m.M
	c = I
	goto b
q:
	j = Fn4799(m, f)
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
	Fn2323(m, i)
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
	o = Fn2349(m, j, i)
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
	Fn2323(m, j)
	a = m.M
	g = o
	goto d
m:
	r = Fn2345(m, e)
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
	Fn2323(m, e)
	a = m.M
	d = r
	goto a
}
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn581(m, l1)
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
	b = Fn508(m, l1, n)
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
	if p == 19614240 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if X&536870912 != 0 {
		goto b
	}
	Y = Fn2866(m, p, 19614240)
	a = m.M
	if Y != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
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
	Fn2323(m, b)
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
	Fn2323(m, b)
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
	if Z != 19646544 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w != -1 {
		F = w
		goto g
	}
o:
	x = Fn2347(m, b)
	a = m.M
	if x != -1 {
		F = x
		goto g
	}
	e = Fn4477(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	if aa == y {
		goto p
	}
	Fn4456(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto f
g:
	ae = Fn1934(m, l2, b, F, d+12)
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
	if z != 19614240 {
		goto r
	}
	B = 17017318
	C = y
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ad = Fn4454(m, C, B, d)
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
	Fn2323(m, e)
	a = m.M
	goto d
r:
	ab = Fn2866(m, z, 19614240)
	a = m.M
	if ab != 0 {
		goto t
	}
	A = 17017359
u:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	B = A
	C = ac
	goto s
t:
	A = 17017318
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
	if r == 19614240 {
		goto w
	}
	ag = Fn2866(m, r, 19614240)
	a = m.M
	if ag == 0 {
		goto x
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ah, 16789825)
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
	Fn2323(m, b)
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
	Fn2323(m, t)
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
	ai = Fn1946(m, l0, b, k)
	a = m.M
	s = ai
	goto h
x:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto h
}
func Fn3939(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, w, h, i, j, f, b, x, e, k, l, n, o, p, q, r int32
	var c, s, t, u, v, d int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = *(*int32)(unsafe.Add(a, uint32(w+112)))
	i = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j == 19619644)|base.B2i32(j == 19571784) != 0 {
		goto b
	}
	f = 0
g:
	b = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == 0 {
		d = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn903(m, x, b)
	a = m.M
	if e != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return d
b:
	c = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
h:
	n = Fn2345(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if !(n <= 0) {
		return b
	}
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
	if -1 < n {
		goto g
	}
	d = f
	goto a
e:
	d = v
	goto a
i:
	s = Fn2345(m, c)
	a = m.M
	if 0 < s {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	v = 0
	if v <= s {
		goto b
	}
	goto e
	goto e
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, G, H, I, J, K, k, c, L, N, f, g, O, P, p, q int32
	var l, d, r, s, t, u, v, n, w, Q, x, R, b, y, h, S int32
	var z, A, B, C, T, e, D, E, o, F, i int32
	j = l2 & 2147483647
	if l3 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		I = Fn889(m, H, l0, l1, j, l3)
		a = m.M
		return I
	}
e:
	if !(1 < uint32(j)) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, K, 16986635)
		a = m.M
		return J
	}
	k = 0
	c = j + -1
	if c != 0 {
		goto f
	}
	b = 19731580
b:
	if b == 0 {
		i = k
		goto a
	}
	y = c
	h = 16
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1+h+-12)))
	z = Fn591(m, S)
	a = m.M
	if z != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		i = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		i = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return i
f:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(c) {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	f = N + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if g == L {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = P + -1
	Fn2386(m, g)
	a = m.M
	l = g
j:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	d = l
k:
	r = c << 2
	if r == 0 {
		goto l
	}
	base.MemoryFill(m, d+16, int32(0), r)
l:
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	w = d + -4
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | Q&3
	x = s + 3824
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	b = d
	goto b
d:
	b = 0
	goto b
m:
	q = Fn4493(m)
	a = m.M
	if q != 0 {
		d = q
		goto k
	}
	goto d
c:
	p = Fn4590(m, 19637168, c)
	a = m.M
	if p != 0 {
		l = p
		goto j
	}
	goto d
i:
	if 536870907 < uint32(c) {
		goto m
	}
	goto c
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if e != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D <= 1073741823 {
		goto p
	}
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+h))) = z
	C = y + -1
	if C != 0 {
		y = C
		h = h + 4
		goto g
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = o
	i = e
	goto a
p:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn4025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, n, o, C, D, p, c, q, r, s, d, t, e, f, E int32
	var g, j, F, u, G, v, H, k, w, h, x, I, y, i, z, A int32
	var l int32
	_ = D
	B = m.G0
	b = B - 48
	m.G0 = b
	if l4 < 11 {
		goto c
	}
	n = Fn2579(m, l4<<2+4)
	a = m.M
	if n == 0 {
		goto d
	}
	o = n + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	c = o
e:
	q = 3
	r = l4 & q
	if uint32(l4+-1) < uint32(q) {
		w = 0
		goto f
	}
	s = 0
	d = s
	t = s
g:
	e = c + d
	f = l3 + d
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = E & g
	j = 4
	F = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = F & g
	u = 8
	G = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = G & g
	v = 12
	H = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = H & g
	k = t + j
	if l4&-4 != k {
		d = d + 16
		t = k
		goto g
	}
	if r == 0 {
		i = c
		goto a
	}
	w = k
f:
	h = w << 2
	x = r
h:
	I = *(*int32)(unsafe.Add(a, uint32(l3+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = I & -2
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto h
	}
	i = c
a:
	z = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l2, i+4, l4+-1)
	a = m.M
	A = i + -4
	if A == b {
		l = z
		goto b
	}
	Fn2582(m, A)
	a = m.M
	l = z
b:
	m.G0 = b + 48
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	p = b | 4
	if l4 < 1 {
		i = p
		goto a
	}
	c = p
	goto e
d:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Fn1228(m, C)
	a = m.M
	l = 0
	goto b
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, n, o, C, D, p, c, q, r, s, d, t, e, f, E int32
	var g, j, F, u, G, v, H, k, w, h, x, I, y, i, z, A int32
	var l int32
	_ = D
	B = m.G0
	b = B - 48
	m.G0 = b
	if l4 < 11 {
		goto c
	}
	n = Fn2579(m, l4<<2+4)
	a = m.M
	if n == 0 {
		goto d
	}
	o = n + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	c = o
e:
	q = 3
	r = l4 & q
	if uint32(l4+-1) < uint32(q) {
		w = 0
		goto f
	}
	s = 0
	d = s
	t = s
g:
	e = c + d
	f = l3 + d
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -2
	*(*int32)(unsafe.Add(a, uint32(e))) = E & g
	j = 4
	F = *(*int32)(unsafe.Add(a, uint32(f+j)))
	*(*int32)(unsafe.Add(a, uint32(e+j))) = F & g
	u = 8
	G = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = G & g
	v = 12
	H = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = H & g
	k = t + j
	if l4&-4 != k {
		d = d + 16
		t = k
		goto g
	}
	if r == 0 {
		i = c
		goto a
	}
	w = k
f:
	h = w << 2
	x = r
h:
	I = *(*int32)(unsafe.Add(a, uint32(l3+h)))
	*(*int32)(unsafe.Add(a, uint32(c+h))) = I & -2
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto h
	}
	i = c
a:
	z = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, i+4, l4+-1, 0)
	a = m.M
	A = i + -4
	if A == b {
		l = z
		goto b
	}
	Fn2582(m, A)
	a = m.M
	l = z
b:
	m.G0 = b + 48
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	p = b | 4
	if l4 < 1 {
		i = p
		goto a
	}
	c = p
	goto e
d:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = Fn1228(m, C)
	a = m.M
	l = 0
	goto b
}
func Fn4046(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, f, q, r, s, i, j, b, t, u, v, w, e, x, y int32
	var z, A, g, k, B, h, C, l, n, o, D, E, F, G, d int32
	_, _, _ = w, z, E
	p = m.G0
	c = p - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19602000 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[113]))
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
	e = Fn1359(m, b)
	a = m.M
	if e == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(b+4)))
		y = *(*int32)(unsafe.Add(a, uint32(x+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[7]))
		g = 16
		k = c + g
		B = m.G0
		h = B - g
		m.G0 = h
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
		Fn4490(m, C, A, 16831746, k)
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
	o = *(*int32)(unsafe.Add(a, _consts[114]))
	if o == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[115]))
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
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = Fn4454(m, v, 16831391, c)
	a = m.M
	d = u
	goto a
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, b, h, k, l, B, n, C, i, D, E, j, o, g, p int32
	var q, e, r, s, F, G, t, u, v, H, I, J, w, K, L, x int32
	var N, O, f, y, z, c int32
	_ = I
	A = m.G0
	d = A - 16
	m.G0 = d
	b = Fn1359(m, l0)
	a = m.M
	if b != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto h
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return c
g:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F != 19601172 {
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
	v = *(*int32)(unsafe.Add(a, _consts[114]))
	if v != 0 {
		goto i
	}
	w = 19601172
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
	Fn5245(m, 16794901, 17018182)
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
		n = 16831897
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
	D = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2323(m, g)
	a = m.M
b:
	e = Fn3324(m, n, d)
	a = m.M
	if e == 0 {
		goto c
	}
	Fn4458(m, h, D, e)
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
	Fn2323(m, e)
	a = m.M
c:
	m.G0 = j + 16
	c = i
	goto a
l:
	n = 16831808
	goto m
i:
	H = *(*int32)(unsafe.Add(a, _consts[115]))
	I = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, H)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = J
	goto j
f:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16780659)
	a = m.M
	if f == N {
		goto d
	}
	Fn4458(m, x, O, f)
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
	c = L
	goto a
	goto f
}
func Fn4152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = 16779491
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4454(m, I, 16903029, c)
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
	O = Fn4148(m, d, N+1)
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
	y = 16913516
	goto q
u:
	z = 13
	goto v
s:
	F = e
	goto t
}
func Fn4168(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = 16843226
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if y&64 == l {
		n = l
		goto c
	}
	ai = Fn9540(m, x)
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
	ak = Fn9530(m, A, x, z)
	a = m.M
	n = base.B2i32(ak == 0)
c:
	if n == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = 16941146
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if C&64 == o {
		p = o
		goto d
	}
	al = Fn9540(m, B)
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
	an = Fn9530(m, E, B, D)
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
	av = Fn1954(m, au, J, f+L)
	a = m.M
	if av < K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		R = K
		goto f
	}
	O = Fn1790(m, N)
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
	Fn2323(m, q)
	a = m.M
g:
	if -1 < O {
		R = O
		goto f
	}
	aw = Fn4469(m)
	a = m.M
	if aw != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ax, 16868393)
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
	aC = Fn1954(m, aB, J, g+T)
	a = m.M
	if aC < S {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U == 0 {
		Y = S
		goto i
	}
	V = Fn1790(m, U)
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
	Fn2323(m, s)
	a = m.M
j:
	if -1 < V {
		Y = V
		goto i
	}
	aD = Fn4469(m)
	a = m.M
	if aD != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aE, 16868393)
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
	h = 19699560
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
	aP = Fn3447(m, h, 16941146)
	a = m.M
	if aP != 0 {
		i = v
		goto b
	}
	aQ = Fn3447(m, h, 16940798)
	a = m.M
	if aQ != 0 {
		i = v
		goto b
	}
	aR = Fn3447(m, h, 16941230)
	a = m.M
	if aR != 0 {
		i = v
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = aS
z:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = Fn5557(m, ad, h)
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
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	aV = Fn4454(m, aU, 16961773, c)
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
func Fn4210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn5560(m, Y, Z, l1)
	a = m.M
	if g == 0 {
		d = w
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	h = Fn4236(m, aa, g, 1)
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
	ah = Fn4148(m, e, ag+1)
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
	Fn2323(m, g)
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
	i = Fn3926(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	if i == 0 {
		goto l
	}
	I = Fn4235(m, l0, i)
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
	Fn2323(m, i)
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
	ad = Fn4234(m, ac, h)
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
	Fn2323(m, h)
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
	at = Fn4150(m, l0, as)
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
	ax = Fn4148(m, f, aw+Q)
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
	ap = Fn4261(m, l0)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	aq = Fn5004(m, ap, 81, I, b)
	a = m.M
	J = base.B2i32(aq == -1)
	goto n
p:
	W = -1
	az = Fn4150(m, l0, l2)
	a = m.M
	if az == W {
		d = W
		goto a
	}
	goto b
	goto b
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, af, ag, ah, j, k, ai, aj, x, d, y, z, A, B int32
	var C, q, D, ak, E, al, h, e, F, am, an, G, ao, ap, H, I int32
	var r, aq, J, s, K, ar, c, as, f, at, au, av, t, aw, L, l int32
	var N, ax, ay, az, aA, u, O, P, g, Q, R, S, n, T, U, o int32
	var V, W, X, aB, v, Y, aC, Z, aa, p, ab, ac, w int32
	var i int64
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ae == 19659888 {
		goto g
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ag, 16912108)
	a = m.M
	w = af
d:
	m.G0 = b + 48
	return w
g:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	ah = 0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if k == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = aj + -1
	Fn2386(m, k)
	a = m.M
	d = k
i:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	D = d + -4
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ak&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = y
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = y
	E = z + 3824
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	h = d
j:
	if h == 0 {
		w = 0
		goto d
	}
	e = Fn4542(m, l2)
	a = m.M
	if e != 0 {
		goto k
	}
	g = 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	if e == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if S == 0 {
		goto m
	}
	n = S
n:
	T = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if T == 0 {
		goto o
	}
	Fn2582(m, T)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2582(m, n)
	a = m.M
	if U != 0 {
		n = U
		goto n
	}
m:
	Fn2582(m, e)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if o == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	X = b + 32
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn2582(m, aB)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = v
	Y = b + 16
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn2582(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	Z = b + 44
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == v {
		goto b
	}
	Fn5009(m, aa)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto b
	}
	Fn2323(m, p)
	a = m.M
b:
	w = g
	goto d
h:
	x = Fn4588(m, 19611248)
	a = m.M
	if x != 0 {
		d = x
		goto i
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto j
k:
	F = -1
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = Fn4529(m, am)
	a = m.M
	if an == F {
		I = F
		goto p
	}
	G = -1
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = Fn4530(m, ao)
	a = m.M
	if ap == G {
		goto q
	}
	H = 0
r:
	I = H
p:
	if I < 0 {
		g = 0
		goto a
	}
	r = 0
	aq = Fn4544(m, e, l0, b+4, b, b+8)
	a = m.M
	if aq < r {
		g = r
		goto a
	}
	J = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	K = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	as = *(*int32)(unsafe.Add(a, uint32(s+J)))
	f = Fn1692(m, as)
	a = m.M
	if f == K {
		goto f
	}
	at = Fn1939(m, s, c+4, c+12, c+8)
	a = m.M
	if at == 0 {
		goto f
	}
s:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = Fn1790(m, au)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aw != 19637168 {
		l = t
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	l = L
t:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
u:
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(ax+av<<2))) = l
	ay = Fn1939(m, s, c+4, c+12, c+8)
	a = m.M
	if ay != 0 {
		goto s
	}
f:
	m.G0 = c + 16
	if f == 0 {
		g = r
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	u = Fn3891(m, l0, h, f, az, b+8, aA, 0, l1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		g = u
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		g = u
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = u
	goto a
q:
	H = G
	goto r
}
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, k, F, l, G, n, o, H, f, p, d, q, r int32
	var c, s, t, u, I, v, w, g, x, y, h, i, z, J, K, A int32
	var j, B, e int32
	var L int64
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D == 19655200 {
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
			y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[116]))))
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
								*(*int32)(unsafe.Add(a, uint32(b))) = 16973416
								K = m.G0
								A = 16
								j = K - A
								m.G0 = j
								*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
								Fn4472(m, 16960295, b, 0)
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
			G = *(*int32)(unsafe.Add(a, _consts[4]))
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
						Fn2323(m, d)
						a = m.M
					}
				}
			}
			c = Fn3324(m, 16928389, o)
			a = m.M
			if c == 0 {
			} else {
				Fn4458(m, l0, G, c)
				a = m.M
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
			m.G0 = f + 16
			e = -1
		}
	} else {
		E = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, E, 16926739)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn4298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, c, h, i, j, u, v, k, l, n, e, f int32
	var g, o, p, d int32
	var w, x, y, z, A, B int64
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19655544 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, s, 16926775)
	a = m.M
f:
	d = -1
a:
	m.G0 = b + 16
	return d
e:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if h == t {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	x = *(*int64)(unsafe.Add(a, uint32(c+152)))
	if w != x {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	z = *(*int64)(unsafe.Add(a, uint32(c+144)))
	if y == z {
		f = i
		goto b
	}
c:
	j = 12
	u = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = Fn4681(m, u, l0, b+j)
	a = m.M
	k = v + -1
	if k < 0 {
		goto h
	}
	if k == 1 {
		goto i
	}
g:
	if l1 != 0 {
		f = l1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != 0 {
		f = l
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
d:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	g = f
	goto d
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	A = *(*int64)(unsafe.Add(a, uint32(c+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = A
	B = *(*int64)(unsafe.Add(a, uint32(c+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = B
	if e != 0 {
		g = e
		goto d
	}
	d = 0
	goto a
}
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, k, d, l, b, E, g, n, o, e, p, q, r, F, G, H int32
	var s, h, I, J, t, f, u, v, w, x, y, K, i, L, z, j int32
	var c, A, B, N int32
	var C, O int64
	if l2 != 0 {
		goto g
	}
	d = 0
h:
	l = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != -4 {
		goto d
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		c = g
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
a:
	if d == 0 {
		goto e
	}
	if c != 0 {
		goto e
	}
	A = 8
	B = l1 + A
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = B
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(B))) = O
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
e:
	return c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == -1 {
		goto i
	}
	k = l2
j:
	d = k
	goto h
i:
	k = 0
	goto j
d:
	e = Fn4399(m, l1+20, b)
	a = m.M
	if e == 0 {
		goto b
	}
	p = l1 + 8
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if r != 0 {
		goto k
	}
	F = Fn4470(m, 0, q)
	a = m.M
	s = F
l:
	if s != 0 {
		goto m
	}
	C = 4294967294
n:
	*(*int64)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = p
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = h
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	t = J + 88
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if f == h {
		goto b
	}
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
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if y == 0 {
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if K == 0 {
		c = e
		goto a
	}
	i = 0
	L = m.G0
	z = 16
	j = L - z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	Fn4472(m, e, i, i)
	a = m.M
	m.G0 = j + z
	c = e
	goto a
c:
	if b != 0 {
		goto d
	}
	c = 0
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	H = Fn4470(m, G, q)
	a = m.M
	s = H
	goto l
m:
	C = 4294967293
	goto n
}
func Fn4453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, g, A, e, p, B, C, q, k, D, h, f, E, b, j, F int32
	var l, r, G, H, I, s, t, n, u, J, K, d, v, L, N, O int32
	var P, Q, R, c, w, S, T, o, U, V, x, y, i int32
	_, _, _, _, _ = G, H, J, K, V
	z = m.G0
	g = z - 16
	m.G0 = g
	if l1 == 0 {
		goto e
	}
	if l1 != 19619644 {
		goto f
	}
e:
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if B&8 == A {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if q != 0 {
		goto h
	}
g:
	k = 0
	D = Fn889(m, e, l0, k, k, k)
	a = m.M
	c = D
c:
	if c != 0 {
		goto i
	}
	i = 0
b:
	m.G0 = g + 16
	return i
f:
	v = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&v == 0 {
		goto j
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn900(m, P, l0, l1, O)
	a = m.M
	c = Q
	goto c
h:
	h = 0
	f = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, h, h)
	a = m.M
	E = m.G0
	b = E - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f != 0 {
		goto k
	}
	if j == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if F != 0 {
		d = 0
		goto a
	}
l:
	l = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	G = Fn4459(m, e, r, 16854222, b+16)
	a = m.M
	d = l
a:
	m.G0 = b + 64
	c = d
	goto c
k:
	if j == 0 {
		d = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if I == 0 {
		d = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	n = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	J = Fn4489(m, e, u, 16794399, b+48)
	a = m.M
	d = n
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	H = Fn4459(m, e, r, 16854176, b)
	a = m.M
	d = l
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	K = Fn4489(m, e, u, 16794356, b+32)
	a = m.M
	d = n
	goto a
j:
	R = Fn903(m, l0, l1)
	a = m.M
	c = R
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if S&64 != 0 {
		i = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	o = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn4454(m, U, 16833270, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		i = o
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		i = o
		goto b
	}
	Fn2323(m, c)
	a = m.M
	i = o
	goto b
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, aj, ak, al, am, an, ao, ap, k, l, aq, ar, B, c, C, D int32
	var E, F, G, s, H, as, I, at, h, d, e, au, av, aw, ax, ay int32
	var b, az, i, t, u, v, J, j, aA, aB, K, aC, L, w, N, aD int32
	var f, x, aE, aF, O, aG, P, Q, R, aH, aI, aJ, y, S, n, aK int32
	var aL, aM, T, aN, U, aO, z, o, V, W, X, aP, A, Y, aQ, Z int32
	var aa, p, ab, ac, g, ad, ae, af, q, ag, ah int32
	var r, aR, aS int64
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ai != 19659888 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ak, 16912108)
		a = m.M
		return aj
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&2 == 0 {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ao, 16785261)
		a = m.M
		return an
	}
	ap = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if l == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = ar + -1
	Fn2386(m, l)
	a = m.M
	c = l
i:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	H = c + -4
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | as&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = C
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = C
	I = D + 3824
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	h = c
j:
	if h == 0 {
		return 0
	}
	d = Fn4542(m, l0)
	a = m.M
	if d != 0 {
		goto k
	}
	g = 0
a:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	if d == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af == 0 {
		goto m
	}
	q = af
n:
	ag = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if ag == 0 {
		goto o
	}
	Fn2582(m, ag)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2582(m, q)
	a = m.M
	if ah != 0 {
		q = ah
		goto n
	}
m:
	Fn2582(m, d)
	a = m.M
l:
	return g
h:
	B = Fn4588(m, 19611248)
	a = m.M
	if B != 0 {
		c = B
		goto i
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto j
k:
	e = 0
	au = Fn4528(m, d, l1, h, l2, e, l0)
	a = m.M
	if au < e {
		g = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = Fn4545(m, av)
	a = m.M
	if aw == -1 {
		g = e
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = Fn4546(m, ax)
	a = m.M
	if ay != 0 {
		g = e
		goto a
	}
	b = Fn4588(m, 19659888)
	a = m.M
	if b == 0 {
		goto p
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = r
	*(*int64)(unsafe.Add(a, uint32(b+24))) = r
	*(*int64)(unsafe.Add(a, uint32(b+16))) = r
	*(*int64)(unsafe.Add(a, uint32(b+8))) = r
	Fn4583(m, b)
	a = m.M
p:
	if b == 0 {
		g = e
		goto a
	}
	az = m.G0
	i = az - 16
	m.G0 = i
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto e
	}
	u = 0
	v = t
q:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = u
	J = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if J != 0 {
		u = u + 1
		v = J
		goto q
	}
	j = t
r:
	aA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aB = Fn5002(m, b, aA)
	a = m.M
	if aB != -1 {
		goto s
	}
	z = -1
f:
	m.G0 = i + 16
	if !(z <= -1) {
		g = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if o == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	X = b + 24
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn2582(m, aP)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	Y = b + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn2582(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = A
	Z = b + 36
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == A {
		goto b
	}
	Fn5009(m, aa)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto b
	}
	Fn2323(m, p)
	a = m.M
b:
	g = e
	goto a
e:
	aO = Fn5003(m, b)
	a = m.M
	z = aO >> 31
	goto f
s:
	K = j + 20
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if aC < 1 {
		goto t
	}
	L = 0
	w = L
	N = L
u:
	aD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	f = aD + w
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(x+-263) < 3 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x<<3)+uint32(_consts[117])))
	if aE&8 != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Q = aF
v:
	aR = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(i))) = aS
	R = -1
	aH = Fn5004(m, b, x, Q, i)
	a = m.M
	if aH == R {
		z = R
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = aI + aJ*44
	S = y + -20
	n = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if n == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n+44)))
	*(*int32)(unsafe.Add(a, uint32(y+-16))) = aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+48))))
	*(*int32)(unsafe.Add(a, uint32(y+-12))) = aM & 1
x:
	T = N + 1
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if T < aN {
		w = w + 32
		N = T
		goto u
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if U != 0 {
		j = U
		goto r
	}
	goto e
g:
	O = 4
	aG = *(*int32)(unsafe.Add(a, uint32(f+24)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+O)))
	*(*int32)(unsafe.Add(a, uint32(f+O))) = P
	Q = P
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(S))) = -1
	goto x
}
func Fn4582(m *base.Module, l0 int32) {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	n = l0 + 3804
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2578(m, A)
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
func Fn4664(m *base.Module, l0 int32, l1 int32) int32 {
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
		H = Fn5057(m, b, -1, 1)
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
	Fn5157(m, b, 1905, b)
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
	Fn2578(m, d)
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
	Fn5245(m, 16871547, 16930547)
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
func Fn4668(m *base.Module, l0 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if s != 0 {
		goto h
	}
	A = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(A)
	if s == 0 {
		goto j
	}
	au = Fn5057(m, 19666088, -1, 0)
	a = m.M
j:
	av = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if av == 0 {
		goto k
	}
	h = 19670968
l:
	ax = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	ay = base.B2i32(i == 1)
	if i == 1 {
		goto m
	}
	D = i
n:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(D)
	if i == 1 {
		goto o
	}
	Fn5083(m, 19666088)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if h != 0 {
		goto p
	}
	if E == 0 {
		goto q
	}
	Fn4341(m, l0)
	a = m.M
q:
	F = l0 + 16
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az & -17
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = j
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4654(m, aA, l0, j)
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
	Fn4007(m, l0)
	a = m.M
u:
	Fn4653(m, l0)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	L = 8
	aL = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	*(*int32)(unsafe.Add(a, _consts[12])) = aL
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	N = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O&L != 0 {
		R = O
		goto v
	}
	aM = 0
	P = *(*int32)(unsafe.Add(a, _consts[118]))
	if P == aM {
		goto w
	}
	Q = P + 16
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN & -9
w:
	*(*int32)(unsafe.Add(a, _consts[118])) = l0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = aO | 8
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = R | 16
	aP = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if aP == 0 {
		goto e
	}
	Fn4342(m, l0)
	a = m.M
e:
	if c&2 == 0 {
		goto a
	}
	S = l0 + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ & -3
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = Fn5698(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, _consts[121]))
	if base.B2i32(aS == aT) == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[122]))
	if aR != aU {
		goto a
	}
	aV = Fn7546(m, l0)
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[123]))))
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
	Fn4341(m, l0)
	a = m.M
z:
	G = l0 + 16
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB & -17
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 2
	t = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = t
	*(*int32)(unsafe.Add(a, _consts[0])) = t
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4654(m, aC, l0, t)
	a = m.M
	aD = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if u != 0 {
		goto A
	}
	H = 1
B:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(H)
	if u == 0 {
		goto C
	}
	aE = Fn5057(m, 19666088, -1, 0)
	a = m.M
C:
	I = h + 8
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto D
	}
	Fn5063(m, h+4)
	a = m.M
D:
	aG = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aH = base.B2i32(k == 1)
	if k == 1 {
		goto E
	}
	K = k
F:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(K)
	if k == 1 {
		goto G
	}
	Fn5083(m, 19666088)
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
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn5245(m, 16875604, 17018182)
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
	Fn5082(m, b)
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
	Fn5083(m, b)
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
	bf = *(*int32)(unsafe.Add(a, _consts[12]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+3732)))
	if bg == be {
		goto f
	}
	bh = Fn4575(m, l0, -1, 0)
	a = m.M
f:
	if c&1 == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if bi == 0 {
		goto O
	}
	Fn4341(m, l0)
	a = m.M
O:
	ah = l0 + 16
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bj & -17
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = p
	*(*int32)(unsafe.Add(a, _consts[12])) = p
	*(*int32)(unsafe.Add(a, _consts[0])) = p
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4654(m, bk, l0, p)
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
	Fn4007(m, l0)
	a = m.M
R:
	Fn4653(m, l0)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = l0
	ai = 8
	bo = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	*(*int32)(unsafe.Add(a, _consts[12])) = bo
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	aj = l0 + 16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&ai != 0 {
		an = ak
		goto S
	}
	bp = 0
	al = *(*int32)(unsafe.Add(a, _consts[118]))
	if al == bp {
		goto T
	}
	am = al + 16
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bq & -9
T:
	*(*int32)(unsafe.Add(a, _consts[118])) = l0
	br = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	an = br | 8
S:
	*(*int32)(unsafe.Add(a, uint32(aj))) = an | 16
	bs = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if bs == 0 {
		goto g
	}
	Fn4342(m, l0)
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
	Fn5083(m, b)
	a = m.M
X:
	ab = 12
	o = l0 + ab
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 & -5
	a3 = Fn4664(m, e, d+ab)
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
	a7 = Fn5362(m)
	a = m.M
	if a7 == 0 {
		goto c
	}
	a8 = Fn5336(m)
	a = m.M
	if v != a8 {
		goto c
	}
	a9 = Fn4664(m, 19667108, d+12)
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
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn5245(m, 16875604, 17018182)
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
	Fn4458(m, l0, g, 0)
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
	Fn2323(m, g)
	a = m.M
	q = z
d:
	return q
}
func Fn4681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, f, A, b, d, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, B, e, u, C, v, w, D, E, x, c, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == 0 {
		return 1
	}
	f = Fn2347(m, l1)
	a = m.M
	if f == -1 {
		return 0
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = A
	d = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g != 19658056 {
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
	p = Fn2344(m, l1, n, 2)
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
	if g != 19657844 {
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
	v = Fn2344(m, l1, C, 2)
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
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, al, e, f, g, h, C, D, am, an, E, F, G, x, H, I int32
	var J, K, o, d, ao, L, ap, aq, j, N, O, y, z, P, ar, b int32
	var q, Q, as, at, au, R, av, p, aw, S, A, r, ax, T, ay, U int32
	var B, s, az, V, t, aA, W, c, X, Y, Z, aa, aB, k, u, ab int32
	var ac, aC, i, aD, ad, aE, ae, af, ag, ah, aF, aG, aH, aI, v, w int32
	var ai, aj, ak, l int32
	_, _ = aE, aI
	n = 0
	al = m.G0
	e = al - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn4747(m, f, l0)
	a = m.M
	if g == n {
		o = n
		goto c
	}
	h = Fn2277(m, g)
	a = m.M
	C = 19699392
	D = Fn2016(m, h, C)
	a = m.M
	if D != 0 {
		E = D
		goto n
	}
	am = Fn4081(m)
	a = m.M
	an = Fn1964(m, h, C, am)
	a = m.M
	E = an
n:
	if -1 < E {
		goto o
	}
	Fn4785(m, f, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		o = n
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	x = 0
	if G == x {
		K = x
		goto e
	}
	o = x
c:
	d = o
p:
	if d == 0 {
		l = n
		goto b
	}
	if l2 != 0 {
		L = l2
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	L = ao
q:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3856)))
	j = Fn2348(m, aq, 16870169)
	a = m.M
	if j != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		l = n
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	y = 0
	if O == y {
		ak = y
		goto f
	}
	l = y
b:
	m.G0 = e + 32
	return l
e:
	Fn2323(m, g)
	a = m.M
	o = K
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
s:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(I <= 1073741823) {
		d = h
		goto p
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		o = h
		goto c
	}
	K = h
	goto e
f:
	Fn2323(m, d)
	a = m.M
	l = ak
	goto b
r:
	z = 0
	P = 16
	*(*int32)(unsafe.Add(a, uint32(e+P))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	ar = m.G0
	b = ar - P
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == z {
		goto t
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j | R
	av = Fn2368(m, q, b+12, 19704968, b+8)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < av {
		goto u
	}
	if p&1 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	A = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r&1 != 0 {
		c = A
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	T = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		c = A
		goto a
	}
	Fn2323(m, r)
	a = m.M
	c = A
a:
	m.G0 = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	if c == 0 {
		w = z
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	aB = m.G0
	k = aB - 16
	m.G0 = k
	u = Fn4013(m, l1, d, d)
	a = m.M
	if u != 0 {
		goto w
	}
	Fn4785(m, f, l0)
	a = m.M
	v = 0
d:
	m.G0 = k + 16
	w = v
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		l = w
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		l = w
		goto b
	}
	ak = w
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if Q == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if as != 0 {
		c = 0
		goto a
	}
x:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, q, au, 16896653)
	a = m.M
	c = at
	goto a
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	U = -2
	B = Fn922(m, q, ay&U, p&U, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&1 != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	V = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t&1 != 0 {
		c = B
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	W = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W != 0 {
		c = B
		goto a
	}
	Fn2323(m, t)
	a = m.M
	c = B
	goto a
w:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto k
	}
	Fn2323(m, u)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	i = *(*int32)(unsafe.Add(a, uint32(aC+3848)))
	if i != 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, f, aD, 16820272)
	a = m.M
l:
	ah = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if ah == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aF != 0 {
		v = 0
		goto d
	}
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[124]))
	aI = Fn4459(m, f, aH, 16820298, k)
	a = m.M
	v = aG
	goto d
y:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
A:
	aE = Fn510(m, i, l0, k+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto m
	}
	Fn2323(m, i)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ag != 0 {
		v = ag
		goto d
	}
	goto l
	goto l
}
func Fn4922(m *base.Module, l0 int32) int32 {
	a := m.M
	var aq, c, d, E, ar, F, e, ae, G, H, I, f, af, g, h, ag int32
	var ah, J, i, K, L, N, j, ai, k, l, O, n, P, Q, R, o int32
	var aj, p, q, S, r, T, U, V, s, ak, t, u, W, v, X, Y int32
	var Z, w, al, x, y, aa, z, ab, ac, ad, A, am, B, C, b, as int32
	var an, at, ao, au, av, aw, ax, ap, ay, az, D int32
	_ = ax
	aq = m.G0
	c = aq - 16
	m.G0 = c
	d = 17256016
	E = 16783275
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ar == 0 {
		goto j
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 0 {
		g = F
		h = e
		goto b
	}
	if e != F&255 {
		g = F
		h = e
		goto b
	}
	ae = 1
	G = l0 + ae
	H = E + ae
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if f == 0 {
		g = I
		h = f
		goto b
	}
	af = 1
	if f == I&255 {
		G = G + af
		H = H + af
		goto k
	}
	g = I
	h = f
b:
	if h-g&255 == 0 {
		goto l
	}
j:
	ag = d + 36
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 0 {
		d = ag
		E = ah
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i == 0 {
		k = J
		l = i
		goto c
	}
	if i != J&255 {
		k = J
		l = i
		goto c
	}
	K = l0 + 1
	L = 16837875
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if j == 0 {
		k = N
		l = j
		goto c
	}
	ai = 1
	if j == N&255 {
		K = K + ai
		L = L + ai
		goto m
	}
	k = N
	l = j
c:
	if l-k&255 != 0 {
		goto n
	}
	b = 17258656
a:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	an = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[126])))
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if at != 3 {
		goto o
	}
	if an != 0 {
		goto p
	}
	ao = 19571624
q:
	D = ao
d:
	m.G0 = c + 16
	return D
l:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	if ap != 0 {
		goto r
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn4454(m, aw, 16834974, c)
	a = m.M
	D = av
	goto d
n:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n == 0 {
		p = O
		q = n
		goto e
	}
	if n != O&255 {
		p = O
		q = n
		goto e
	}
	P = l0 + 1
	Q = 16905194
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		p = R
		q = o
		goto e
	}
	aj = 1
	if o == R&255 {
		P = P + aj
		Q = Q + aj
		goto t
	}
	p = R
	q = o
e:
	if q-p&255 == 0 {
		b = 17258692
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		t = S
		u = r
		goto f
	}
	if r != S&255 {
		t = S
		u = r
		goto f
	}
	T = l0 + 1
	U = 16853106
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if s == 0 {
		t = V
		u = s
		goto f
	}
	ak = 1
	if s == V&255 {
		T = T + ak
		U = U + ak
		goto u
	}
	t = V
	u = s
f:
	if u-t&255 == 0 {
		b = 17258728
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v == 0 {
		x = W
		y = v
		goto g
	}
	if v != W&255 {
		x = W
		y = v
		goto g
	}
	X = l0 + 1
	Y = 16905177
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if w == 0 {
		x = Z
		y = w
		goto g
	}
	al = 1
	if w == Z&255 {
		X = X + al
		Y = Y + al
		goto v
	}
	x = Z
	y = w
g:
	if y-x&255 == 0 {
		b = 17258764
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z == 0 {
		B = aa
		C = z
		goto h
	}
	if z != aa&255 {
		B = aa
		C = z
		goto h
	}
	ab = l0 + 1
	ac = 16910526
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if A == 0 {
		B = ad
		C = A
		goto h
	}
	am = 1
	if A == ad&255 {
		ab = ab + am
		ac = ac + am
		goto w
	}
	B = ad
	C = A
h:
	if C-B&255 != 0 {
		goto s
	}
	b = 17258800
	goto a
o:
	au = Fn1784(m, an)
	a = m.M
	D = au
	goto d
p:
	ao = 19571608
	goto q
x:
	az = Fn4886(m, ay+4136, d, 1)
	a = m.M
	D = az
	goto d
r:
	ay = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	goto x
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, c, j, t, k, l, n, u, g, e, v, o, w, h, i int32
	var p, x, y, d, q, r, f int32
	s = m.G0
	b = s - 16
	m.G0 = b
	c = Fn1784(m, l3)
	a = m.M
	if c != 0 {
		goto e
	}
	f = -1
a:
	m.G0 = b + 16
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if j < l2 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, t, 16884651)
	a = m.M
	d = j
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		f = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		f = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = d
	goto a
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k&255 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = 8
	u = *(*int32)(unsafe.Add(a, uint32(l+n)))
	g = k
g:
	e = g & 255
	if 15 < uint32(e) {
		goto h
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))))
	h = v
i:
	i = int32(1) << (uint(h) % 32)
	p = Fn4942(m, u, l, b+n, -2147483646, base.I32_extend8_s(h), 5)
	a = m.M
	if p == 0 {
		goto d
	}
	if 0 <= p {
		goto j
	}
	d = -1
	goto b
c:
	d = 0
	goto b
h:
	o = 4
	w = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(o)%32)))+uint32(_consts[131]))))
	h = w + o
	goto i
d:
	if e != i&255 {
		g = int32(int64(g) ^ int64(i))
		goto g
	}
	goto c
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = x & int32(int64(i)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	goto d
}
func Fn4981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, q, r, s, e, t, u, v, d, w, x, y, h, f int32
	var z, A, B, C, i, D, j, E, F, G, k, l, H, n, I, o int32
	var J, K, L, c int32
	_, _, _ = y, G, L
	p = m.G0
	b = p - 48
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	g = 2
	q = Fn4626(m, 16923241, l2, g, g)
	a = m.M
	if q != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 48
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = m.G0
	e = s - 16
	m.G0 = e
	t = Fn1789(m, r, e+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		d = t
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, v, 16788227)
	a = m.M
	d = -1
c:
	m.G0 = e + 16
	if d == -1 {
		goto d
	}
	if uint32(d) < 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn4454(m, x, 17018688, b+16)
	a = m.M
	c = w
	goto a
d:
	l = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if n == l {
		o = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = I
f:
	if o == 0 {
		goto g
	}
	c = 0
	goto a
e:
	h = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	z = *(*int32)(unsafe.Add(a, uint32(f+h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 == 0 {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, C, 16835413)
		a = m.M
		c = B
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	j = D + d<<2
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if E != i {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = Fn4454(m, F, 16891292, b+32)
		a = m.M
		c = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
h:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = f
	c = 19619644
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = Fn4454(m, K, 17018688, b)
	a = m.M
	c = J
	goto a
}
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, Y, d, e, Z, aa, o, p, i, c, q, r, s, t, u, j int32
	var v, ab, w, ac, b, x, k, ad, ae, y, af, z, ag, ah, A, f int32
	var B, C, D, E, ai, aj, F, ak, g, al, am, G, h, H, I, J int32
	var K, L, N, O, l, P, Q, R, S, T, U, an, n, V, W int32
	if l3 != 0 {
		goto l
	}
	b = 19731580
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
	z = Fn5127(m, l0, l1)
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
	Fn2323(m, f)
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
	Fn2323(m, b)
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
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, an, 16800391)
	a = m.M
	return
l:
	if !(-1 < l3) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l3) {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	d = Y + l3<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if e == X {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = aa + -1
	Fn2386(m, e)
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
	r = *(*int32)(unsafe.Add(a, _consts[12]))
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
	p = Fn4493(m)
	a = m.M
	if p != 0 {
		c = p
		goto t
	}
	goto j
i:
	o = Fn4590(m, 19637168, l3)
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
	g = Fn5127(m, l0, l1)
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
	Fn2323(m, h)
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
	Fn2323(m, g)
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
func Fn5199(m *base.Module, l0 int32, l1 float64) int32 {
	b := m.M
	var G, d, o, p, q, r, c, s, f, H, t, g, u, v, h, i int32
	var w, j, e, I, J, k, x, l, y, z, n int32
	var A int64
	var K, B, a, C, D, E, F float64
	G = m.G0
	d = G - 16
	m.G0 = d
	if uint64(base.I64_reinterpret_f64(l1)<<1) < 18437736874454810624 {
		goto d
	}
	if base.F64_ne(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_gt(l1, float64(0)) != 0 {
		goto f
	}
	o = -314159
g:
	n = o
a:
	m.G0 = d + 16
	return n
d:
	c = d + 12
	A = base.I64_reinterpret_f64(l1)
	s = 2047
	f = base.I32_wrap_i64(int64(uint64(A)>>52)) & s
	if f == s {
		B = l1
		goto b
	}
	if f != 0 {
		goto h
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	a = l1
c:
	t = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if base.F64_ne(a, float64(0)) != 0 {
		goto j
	}
	j = 0
	e = t
k:
	if e < 0 {
		goto l
	}
	I = base.I32_rem_u_s(e, int32(31))
	k = I
m:
	x = j<<(uint(k)%32)&2147483647 | int32(uint32(j)>>(uint(k^31)%32))
	if base.F64_lt(a, float64(0)) != 0 {
		goto n
	}
	l = x
o:
	y = -2
	if uint32(l) < uint32(y) {
		goto p
	}
	z = y
q:
	n = z
	goto a
e:
	p = base.I32_rotl(l0, int32(28))
	q = -2
	if uint32(p) < uint32(q) {
		goto r
	}
	r = q
s:
	n = r
	goto a
f:
	o = 314159
	goto g
r:
	r = p
	goto s
b:
	a = B
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = f + -1022
	B = base.F64_reinterpret_i64(A&-9218868437227405313 | 4602678819172646912)
	goto b
i:
	K = Fn9435(m, base.F64_mul(l1, float64(1.8446744073709552e+19)), c)
	b = m.M
	H = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = H + -64
	a = K
	goto c
j:
	if base.F64_lt(a, float64(0)) != 0 {
		goto t
	}
	C = a
u:
	g = 0
	D = C
	u = t
v:
	E = base.F64_mul(D, float64(2.68435456e+08))
	v = base.I32_trunc_sat_f64_u(E)
	h = g<<28&1879048192 | int32(uint32(g)>>3) + v
	if 2147483646 < uint32(h) {
		goto w
	}
	i = h
x:
	w = u + -28
	F = base.F64_sub(E, base.F64_convert_i32_u(v))
	if base.F64_ne(F, float64(0)) != 0 {
		g = i
		D = F
		u = w
		goto v
	}
	j = i
	e = w
	goto k
t:
	C = base.F64_neg(a)
	goto u
w:
	i = h + -2147483647
	goto x
l:
	J = base.I32_rem_u_s(e^-1, int32(31))
	k = 30 - J
	goto m
n:
	l = 0 - x
	goto o
p:
	z = l
	goto q
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4503(m, 16937432, 1095)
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
	Fn4503(m, 16937432, 569)
	a = m.M
	n = -1
	goto e
j:
	J = Fn1700(m, e, l1)
	a = m.M
	n = J
	goto e
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	p = -1
	goto g
o:
	U = Fn1700(m, h, l1)
	a = m.M
	p = U
	goto g
p:
	if c != r {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	i = Fn1703(m, c, 0, X)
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
	Y = Fn1708(m, c, B, d, 0)
	a = m.M
	j = Y
	goto b
r:
	C = Fn1708(m, c, B, d, i)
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
	Fn2323(m, i)
	a = m.M
	j = C
	goto b
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if l == B {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43]))) = ad + -1
	Fn2386(m, l)
	a = m.M
	e = l
m:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	if s == 19634640 {
		goto c
	}
	if s == 19635216 {
		goto c
	}
	ai = Fn2866(m, s, 19634640)
	a = m.M
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ak = Fn2866(m, aj, 19635216)
	a = m.M
	if ak != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3069)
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
	V = 17010710
	v = 0
	at = m.G0
	c = at - U
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	o = Fn5126(m, V, v)
	a = m.M
	if o < v {
		b = v
		goto d
	}
	if o != 0 {
		goto o
	}
	b = 19619644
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
	C = Fn4588(m, 19608672)
	a = m.M
	if C == 0 {
		goto q
	}
	e = C
	goto m
e:
	T = Fn5561(m, ag, l1)
	a = m.M
	if T != 0 {
		u = T
		goto f
	}
	j = 0
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al != 19646544 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != -1 {
		R = L
		goto g
	}
r:
	N = Fn2347(m, l1)
	a = m.M
	if N != -1 {
		R = N
		goto g
	}
	h = Fn4477(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if am == O {
		goto s
	}
	Fn4456(m, h)
	a = m.M
	f = -1
	goto a
g:
	ao = Fn2663(m, n, l1, R, g+12)
	a = m.M
	f = ao
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	an = Fn4454(m, O, 17017394, g)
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
	Fn2323(m, h)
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
	Fn2323(m, b)
	a = m.M
j:
	j = base.B2i32(x == 0)
	goto b
o:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	if o == 1 {
		av = Fn5127(m, c+8, c+4)
		a = m.M
		b = av
		goto d
	}
	aw = Fn5128(m, c+8, c+4, 0, o)
	a = m.M
	b = aw
	goto d
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto i
u:
	aC = Fn1700(m, i, b)
	a = m.M
	x = aC
	goto i
}
func Fn5586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, V, f, j, W, s, k, X, t, u, Y, Z, aa, v, w, x int32
	var h, y, z, A, B, C, b, ab, l, D, ac, E, n, F, o, ad int32
	var i, ae, G, H, I, g, e, af, J, p, ag, ah, ai, aj, c, d int32
	var K, ak, al, am, L, N, O, P, q, Q, an, R, ao, S, T, r int32
	_, _, _, _, _ = ab, ac, ad, ae, af
	U = *(*int32)(unsafe.Add(a, _consts[133]))
	if U == 0 {
		goto f
	}
	V = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == V {
		goto g
	}
	j = 0
	W = m.G0
	s = 16
	k = W - s
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	X = Fn5582(m, f, 16871225, j, j)
	a = m.M
	m.G0 = k + s
	if -1 < X {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if u != 0 {
		goto i
	}
	Y = Fn4470(m, 0, t)
	a = m.M
	v = Y
j:
	if v == 0 {
		p = -1
		goto a
	}
	w = 0
	x = f + 88
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if h == w {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	return 0
k:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ai == ag {
		goto l
	}
	aj = 0
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	if d == aj {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 19731580
	K = d + 8
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = ak
	al = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = am + -1
	Fn2386(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	Q = d + -4
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | an&3
	R = L + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	r = d
d:
	Fn4451(m, f, r)
	a = m.M
	return -1
a:
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	ab = 5864
	l = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if l != 0 {
		goto n
	}
	D = 1
o:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(D)
	if l != 0 {
		ac = Fn5057(m, 19671032, -1, 1)
		a = m.M
	}
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	if E != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = b
q:
	o = 0
	ad = 5864
	i = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	ae = base.B2i32(i == 1)
	if i == 1 {
		goto r
	}
	G = i
s:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(G)
	if i == 1 {
		p = o
		goto a
	}
	H = 19671032
	I = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if I&1 == 0 {
		goto e
	}
	g = I
t:
	if g&2 == 0 {
		goto u
	}
	Fn5157(m, H, 1905, H)
	a = m.M
v:
	p = o
	goto a
h:
	C = Fn2575(m, 12)
	a = m.M
	if C == 0 {
		goto k
	}
	b = C
	goto c
f:
	B = Fn2575(m, 12)
	a = m.M
	if B != 0 {
		b = B
		goto c
	}
	return -1
g:
	A = Fn2575(m, 12)
	a = m.M
	if A != 0 {
		b = A
		goto c
	}
	return -1
i:
	Z = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aa = Fn4470(m, Z, t)
	a = m.M
	v = aa
	goto j
n:
	D = l
	goto o
p:
	n = E
w:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		n = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	goto q
r:
	G = o
	goto s
e:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto e
u:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	af = base.B2i32(e == g&255)
	if e == g&255 {
		goto y
	}
	J = e
z:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(J)
	if e == g&255 {
		goto v
	}
	if e&1 != 0 {
		g = e
		goto t
	}
	goto x
y:
	J = 0
	goto z
l:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	S = c + 114812
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	if 1073741823 < T {
		r = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = T + 1
	r = S
	goto d
}
func Fn5594(m *base.Module) {
	a := m.M
	var aa, c, v, w, x, h, y, ab, ac, ad, p, ae, af, ag, z, i int32
	var A, B, ah, j, q, r, ai, d, s, aj, ak, al, C, D, e, am int32
	var E, F, an, G, ao, H, I, ap, J, K, L, aq, f, N, O, P int32
	var k, l, t, Q, ar, R, n, S, T, b, as, at, u, U, au, av int32
	var aw, g, ax, V, W, ay, X, o, Y, Z int32
	_, _, _, _ = af, ap, ax, ay
	aa = m.G0
	c = aa - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto k
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = w
	if x == w {
		goto a
	}
	h = x
l:
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9580(m, ab)
	a = m.M
	Fn9580(m, h)
	a = m.M
	if y != 0 {
		h = y
		goto l
	}
a:
	m.G0 = c + 16
	return
k:
	ac = *(*int32)(unsafe.Add(a, _consts[139]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&16 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 19723964
	p = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = Fn4454(m, ae, 17030080, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	z = ag + 88
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	if i == p {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	goto a
m:
	ah = *(*int32)(unsafe.Add(a, uint32(v+8)))
	j = *(*int32)(unsafe.Add(a, uint32(ah+3840)))
	if j == 0 {
		goto a
	}
	q = 19723964
	r = c + 12
	ai = m.G0
	d = ai - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if s == 19614240 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if aj&536870912 != 0 {
		goto d
	}
	ak = Fn2866(m, s, 19614240)
	a = m.M
	if ak != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
h:
	m.G0 = d + 16
	if -1 < t {
		goto n
	}
	Q = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ar + 88
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if n == Q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	goto a
n:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&2 == 0 {
		o = b
		goto o
	}
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&2 != 0 {
		goto p
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
b:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X == 0 {
		goto a
	}
	o = X
o:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
	goto a
d:
	al = *(*int32)(unsafe.Add(a, _consts[139]))
	if al != 19646544 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	if C != -1 {
		L = C
		goto i
	}
q:
	D = Fn2347(m, q)
	a = m.M
	if D != -1 {
		L = D
		goto i
	}
	e = Fn4477(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if am == E {
		goto r
	}
	Fn4456(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto h
i:
	aq = Fn1934(m, j, q, L, d+12)
	a = m.M
	if aq != -3 {
		goto s
	}
	k = 0
	l = -1
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	t = l
	goto h
r:
	F = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if F != 19614240 {
		goto t
	}
	H = 17017318
	I = E
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ap = Fn4454(m, I, H, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
	goto f
t:
	an = Fn2866(m, F, 19614240)
	a = m.M
	if an != 0 {
		goto v
	}
	G = 17017359
w:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	H = G
	I = ao
	goto u
v:
	G = 17017318
	goto w
s:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		N = 0
		k = N
		l = N
		goto g
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		k = f
		l = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	k = f
	l = O
	goto g
p:
	if b != u {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = Fn1703(m, b, 0, aw)
	a = m.M
	if g != 0 {
		goto y
	}
	goto b
j:
	goto b
x:
	ay = Fn1708(m, b, u, U, 0)
	a = m.M
	goto b
y:
	ax = Fn1708(m, b, u, U, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
	goto b
}
func Fn5673(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, j)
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
	ac = Fn5582(m, ab, 16936707, 16963175, b)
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
	z = Fn9258(m, ad+y, n+12, 19949976, 19949980, 1)
	a = m.M
	A = -1
	if z != A {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 44
	B = A
k:
	m.G0 = n + 16
	if B == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	if C == 2 {
		goto m
	}
	if C != 44 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn4467(m, ai, 16784580)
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
	Fn2323(m, o)
	a = m.M
	h = G
	goto c
h:
	c = Fn7427(m, l1)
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
	X = Fn9540(m, d+16)
	a = m.M
	if W == X {
		goto q
	}
	u = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Y, 16888779)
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
	Fn2323(m, d)
	a = m.M
	f = 0
	goto b
o:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	if L == K {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	P = Fn3356(m, c, N, O)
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
	Fn2323(m, c)
	a = m.M
g:
	if g != 0 {
		d = g
		goto p
	}
	f = 0
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	if r != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
		R = Fn3357(m, c, r, Q)
		a = m.M
		g = R
		goto f
	}
	S = Fn5310(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(S+76)))
	U = Fn3358(m, T)
	a = m.M
	V = Fn3354(m, c, U, 0)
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
	am = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn4467(m, am, 16932758)
	a = m.M
	goto a
l:
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, al, 16866803)
	a = m.M
	goto a
j:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[144]))
	ah = Fn9240(m, z, ag, 4, af)
	a = m.M
	B = ah
	goto k
n:
	D = 0
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	ak = Fn4495(m, aj, D, D)
	a = m.M
	goto a
	goto a
}
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn4625(m, l1, l2, e, l3, 19850352, h, h, e, e, b+28)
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
	v = Fn1789(m, t, g+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == 0 {
		c = v
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, x, 16788227)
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
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn4454(m, z, 16925825, b+16)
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
	f = Fn1784(m, c)
	a = m.M
	if f == 0 {
		d = 0
		goto a
	}
	B = Fn5601(m, 17, f)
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
	Fn2323(m, f)
	a = m.M
d:
	n = 0
	if B < n {
		d = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = c
	d = 19619644
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 640
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn4454(m, F, 16925825, b)
	a = m.M
	d = E
	goto a
}
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, f, t, u, j, v, w, x, y, b, z, g, k, A, B, l int32
	var C, D, E, e, F, h, G, n, o, p, d, c, H, q, i, I int32
	var J, r int32
	_, _, _, _, _, _ = u, z, A, F, H, J
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	f = Fn9335(m, s)
	a = m.M
	if f == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[148]))
		u = Fn9343(m, t, 19571608)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, j, l2, l3)
	a = m.M
	b = w
f:
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	z = 5744
	g = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if g != 0 {
		goto g
	}
	k = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(k)
	if g == 0 {
		goto i
	}
	A = Fn5057(m, 19670912, -1, 0)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	if B != 0 {
		goto j
	}
	e = b
b:
	F = 5744
	h = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	G = base.B2i32(h == 1)
	if h == 1 {
		goto k
	}
	n = h
l:
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(n)
	if G == 0 {
		goto m
	}
	i = e
c:
	I = *(*int32)(unsafe.Add(a, _consts[148]))
	J = Fn9343(m, I, 0)
	a = m.M
	r = i
n:
	return r
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, j, l3*l2)
	a = m.M
	b = y
	goto f
a:
	if f != 0 {
		r = b
		goto n
	}
	i = b
	goto c
g:
	k = g
	goto h
j:
	l = 0
	C = Fn5766(m, l, b, l3*l2)
	a = m.M
	if !(C <= -1) {
		e = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	m.T0[E].(func(*base.Module, int32, int32))(m, D, b)
	a = m.M
	e = l
	goto b
k:
	n = 0
	goto l
m:
	o = 19670912
	p = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if p&1 == 0 {
		goto d
	}
	d = p
o:
	if d&2 == 0 {
		goto p
	}
	Fn5157(m, o, 1905, o)
	a = m.M
q:
	i = e
	goto c
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto d
p:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	H = base.B2i32(c == d&255)
	if c == d&255 {
		goto s
	}
	q = c
t:
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(q)
	if c == d&255 {
		goto q
	}
	if c&1 != 0 {
		d = c
		goto o
	}
	goto r
s:
	q = 0
	goto t
}
func Fn5794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, d, n, o, s, p, t, b, u, v, e, h, f, c, i, q int32
	var j, w, x, y, z, A, k, l, g int32
	_ = A
	r = m.G0
	d = r - 16
	m.G0 = d
	n = 95
	o = Fn9533(m, l0, n)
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
	b = Fn2579(m, l1+1)
	a = m.M
	if b != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1228(m, u)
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
	Fn2582(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn4454(m, z, 16961873, d)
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
	Fn2582(m, b)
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
func Fn5796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, d, k, B, C, D, c, E, l, n, F, G, b, o, p int32
	var H, f, g, e, I, J, q, r, h, K, s, L, t, N, u, O int32
	var v, P, Q, R, w, i, x, j, S, T, y, U, V, W int32
	_, _ = I, S
	if !(l1 < 1073741823) {
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		A = Fn1228(m, z)
		a = m.M
		return A
	}
	d = l1 << 1
	if d != 0 {
		goto c
	}
	b = 19697544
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
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(y)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[151]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(W)
b:
	return b
c:
	k = 1
	if !(-1 < d) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, C, 16782917)
		a = m.M
		b = B
		goto a
	}
	if !(uint32(d) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(k))%32)))) {
		D = Fn4493(m)
		a = m.M
		b = D
		goto a
	}
	c = Fn2589(m, 20+k*(d+1))
	a = m.M
	if c == 0 {
		E = Fn4493(m)
		a = m.M
		b = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = l + 1
j:
	Fn2386(m, c)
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
	J = *(*int32)(unsafe.Add(a, _consts[151]))
	q = l0 + g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	h = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(r)>>(uint(h)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	s = 1
	L = *(*int32)(unsafe.Add(a, _consts[151]))
	t = 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+r&t))))
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(N)
	u = 2
	O = *(*int32)(unsafe.Add(a, _consts[151]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(q+s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(v)>>(uint(h)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, _consts[151]))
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
func Fn5806(m *base.Module, l0 int32, l1 int32) float64 {
	f := m.M
	var u, v, g, C, j, h, a, D, k, c, E, l, d, F, n, e int32
	var G, o, p, w, b, x, H, y, z, I, i, q, r, A, J, B int32
	var s, t int32
	_, _, _, _ = D, E, F, G
	u = 0
	v = 16
	g = l0 + 20
	C = *(*int32)(unsafe.Add(f, uint32(l0+v)))
	j = g + C<<2
	h = j + -4
	a = *(*int32)(unsafe.Add(f, uint32(h)))
	D = base.B2i32(uint32(a) < 65536)
	if uint32(a) < 65536 {
		k = v
	} else {
		k = u
	}
	if uint32(a) < 65536 {
		c = a << 16
	} else {
		c = a
	}
	E = base.B2i32(uint32(c) < 16777216)
	if uint32(c) < 16777216 {
		l = k | 8
	} else {
		l = k
	}
	if uint32(c) < 16777216 {
		d = c << 8
	} else {
		d = c
	}
	F = base.B2i32(uint32(d) < 268435456)
	if uint32(d) < 268435456 {
		n = l | 4
	} else {
		n = l
	}
	if uint32(d) < 268435456 {
		e = d << 4
	} else {
		e = d
	}
	G = base.B2i32(uint32(e) < 1073741824)
	if uint32(e) < 1073741824 {
		o = n | 2
	} else {
		o = n
	}
	if uint32(e) < 1073741824 {
		p = e << 2
	} else {
		p = e
	}
	if uint32(p) < 1073741824 {
		w = 32
	} else {
		w = o + 1
	}
	if p < 0 {
		b = o
	} else {
		b = w
	}
	*(*int32)(unsafe.Add(f, uint32(l1))) = 32 - b
	if 10 < uint32(b) {
		if uint32(h) <= uint32(g) {
			i = u
			q = h
		} else {
			z = j + -8
			I = *(*int32)(unsafe.Add(f, uint32(z)))
			i = I
			q = z
		}
		r = b + -11
		if r != 0 {
			A = 43 - b
			if uint32(q) <= uint32(g) {
				B = 0
			} else {
				J = *(*int32)(unsafe.Add(f, uint32(q+-4)))
				B = J
			}
			s = int32(int64(int32(uint32(B)>>(uint(A)%32))) | int64(i<<(uint(r)%32)))
			t = int32(int64(a<<(uint(r)%32)) | int64(int32(uint32(i)>>(uint(A)%32))))
		} else {
			s = i
			t = a
		}
	} else {
		x = 11 - b
		if uint32(h) <= uint32(g) {
			y = 0
		} else {
			H = *(*int32)(unsafe.Add(f, uint32(j+-8)))
			y = H
		}
		s = int32(int64(int32(uint32(y)>>(uint(x)%32))) | int64(a<<(uint(b+21)%32)))
		t = int32(uint32(a) >> (uint(x) % 32))
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(t|1072693248)<<32 | base.I64_extend_i32_u(s))
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, b, s, t, u, v, e, i, w, x, y, z, A, B, j int32
	var C, D, E, f, k, F, G, H, I, J, K, l, L, N, h, O int32
	var n, P, g, o, Q, R, S, T, U, V, p, W, q, X, d int32
	c = 0
	r = m.G0
	b = r - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch s + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, u, 16804749)
	a = m.M
	d = t
a:
	m.G0 = b + 64
	return d
b:
	d = 19619644
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	n = 16
	P = m.G0
	g = P - n
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + n
	o = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&o != 0 {
		goto f
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, T, 16900702)
	a = m.M
	p = S
g:
	m.G0 = g + 16
	if p == 0 {
		d = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(q+3764))) = X
	*(*int32)(unsafe.Add(a, uint32(q+3748))) = W
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	E = m.G0
	f = E - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 32
	k = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&k != 0 {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, I, 16900702)
	a = m.M
	l = H
i:
	m.G0 = f + 16
	if l == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(h+3780))) = O
	*(*int32)(unsafe.Add(a, uint32(h+3764))) = N
	*(*int32)(unsafe.Add(a, uint32(h+3748))) = L
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	i = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&i != 0 {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, z, 16900702)
	a = m.M
	j = y
k:
	m.G0 = e + 16
	if j == 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(C+3748))) = D
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = Fn4600(m, l1, l1+16, A, 16921779, e+12, 0)
	a = m.M
	j = B
	goto k
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4600(m, l1, l1+16, J, 16921777, f+12, 0)
	a = m.M
	l = K
	goto i
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	V = Fn4600(m, l1, l1+16, U, 16921778, g+12, 0)
	a = m.M
	p = V
	goto g
}
func Fn5894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn4625(m, l1, l2, e, l3, 19852764, e, 1, e, e, c+44)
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
	if n == 19619644 {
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
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	F = Fn507(m, n, af)
	a = m.M
	if F != -1 {
		goto l
	}
	ag = Fn4469(m)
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
	ao = Fn5582(m, an, 16806032, 16866201, G)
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = Fn4454(m, ap, 17010769, c+16)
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
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	b = Fn1692(m, K)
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
	ax = Fn1701(m, b, N)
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
	ay = Fn1701(m, b, Q)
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
	aw = Fn5582(m, av, 16806032, 16866201, c)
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
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = Fn4454(m, aj, 17024217, h)
	a = m.M
	i = ai
	goto e
m:
	if -2 < j {
		q = j
		goto h
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, as, 16884908)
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
	Fn2323(m, b)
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
	az = Fn1701(m, b, T)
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
	aA = Fn1701(m, b, W)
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
func Fn5975(m *base.Module) {
	a := m.M
	var K, o, s, L, N, O, t, d, P, Q, u, f, b, v, g, R int32
	var S, w, p, h, T, x, U, V, W, q, i, X, y, Y, z, j int32
	var A, B, C, D, E, Z, aa, ab, ac, k, ad, F, ae, l, af, G int32
	var H, I, e, c, ag, J int32
	var ah, n, r int64
	_, _, _, _, _, _, _, _, _, _, _ = K, L, N, P, S, T, W, X, ad, af, ag
	K = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if o != 0 {
		goto d
	}
	s = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(s)
	if o != 0 {
		L = Fn5057(m, 19949440, -1, 1)
		a = m.M
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[153]))
	t = O + -1
	*(*int32)(unsafe.Add(a, _consts[153])) = t
	if t != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[154]))
	P = Fn5057(m, d, -1, 0)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, _consts[155]))
	if ah < 1 {
		goto a
	}
	Q = 0
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	if u == Q {
		goto a
	}
	f = u
g:
	b = *(*int32)(unsafe.Add(a, uint32(f+20)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn2578(m, f)
	a = m.M
	g = b + 4
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = Fn5057(m, R, -1, 0)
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
	Fn5083(m, p)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U < 1 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = Fn5057(m, V, -1, 0)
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
	Fn5083(m, q)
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
	Z = Fn4477(m)
	a = m.M
	aa = Fn4396(m, E)
	a = m.M
	if -1 < aa {
		goto s
	}
	Fn4479(m)
	a = m.M
s:
	Fn4456(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
r:
	Fn2578(m, j)
	a = m.M
	if B != 0 {
		j = B
		goto q
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5712(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn2578(m, b)
	a = m.M
	if v != 0 {
		f = v
		goto g
	}
a:
	ac = 0
	r = 0
	*(*int64)(unsafe.Add(a, _consts[157])) = r
	*(*int64)(unsafe.Add(a, _consts[155])) = r
	*(*int64)(unsafe.Add(a, _consts[154])) = r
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
	Fn5083(m, d)
	a = m.M
v:
	Fn2578(m, d)
	a = m.M
f:
	ae = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	af = base.B2i32(l == 1)
	if l == 1 {
		goto w
	}
	G = l
x:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(G)
	if l == 1 {
		goto b
	}
	H = 19949440
	I = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if I&1 == 0 {
		goto c
	}
	e = I
y:
	if e&2 == 0 {
		goto z
	}
	Fn5157(m, H, 1905, H)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto c
z:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	ag = base.B2i32(c == e&255)
	if c == e&255 {
		goto B
	}
	J = c
C:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(J)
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
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn2348(m, l1, 16923262)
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
	aF = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(d))) = aG
	X = m.G0
	b = X - 64
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		goto h
	}
	i = 16972970
i:
	Y = Fn575(m, c)
	a = m.M
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = Fn1816(m, c, b+60)
	a = m.M
	if y != -1 {
		goto k
	}
	Z = Fn4469(m)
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = Fn4454(m, ac, 16959614, b+16)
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
	Fn2323(m, c)
	a = m.M
f:
	s = -1
	if j == 0 {
		h = s
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, _consts[154]))
	am = Fn5057(m, al, -1, 0)
	a = m.M
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[156]))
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
	t = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn5083(m, t)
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
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = Fn4454(m, aj, 16831319, b)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn4454(m, ae, 16959330, b+48)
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
	u = *(*int32)(unsafe.Add(a, _consts[154]))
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
	Fn5083(m, u)
	a = m.M
u:
	v = Fn2575(m, 8)
	a = m.M
	if v != 0 {
		goto v
	}
	H = 0
	at = *(*int32)(unsafe.Add(a, _consts[154]))
	au = Fn5715(m, at, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[156]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn5714(m, aE)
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
	aL = Fn5294(m, R)
	a = m.M
	U = aL
A:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 2186
	*(*int64)(unsafe.Add(a, uint32(l2+8))) = U
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = 2187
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
	*(*int32)(unsafe.Add(a, _consts[156])) = N
C:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	aK = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, _consts[155])) = aK + -1
	O = e + 20
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	Fn2578(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn5714(m, av)
	a = m.M
	q = g + 4
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	P = 1
	ax = Fn5715(m, aw, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = x
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn5714(m, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az < P {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = Fn5715(m, aA, 1)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn5714(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < aD {
		goto E
	}
D:
	Fn5994(m, g)
	a = m.M
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(I))) = N
	goto C
}
func Fn6018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			s = *(*int32)(unsafe.Add(a, _consts[7]))
			t = Fn4454(m, s, 16918345, b+16)
			a = m.M
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		q = *(*int32)(unsafe.Add(a, _consts[7]))
		r = Fn4454(m, q, 16952122, b)
		a = m.M
		e = -1
	}
	m.G0 = b + 32
	return e
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, i, j, x, ab, k, ac, p, ad, y, z, q, A, B, ae, r int32
	var af, C, ag, ah, ai, aj, s, ak, l, al, am, an, ao, d, D, E int32
	var ap, t, b, F, G, H, I, aq, J, c, K, L, N, O, u, P int32
	var ar, Q, as, R, h, at, au, e, f, v, av, g, S, n, T, U int32
	var V, W, X, w, Y, aw, Z, ax, aa int32
	_ = aj
	o = 0
	if o < l1 {
		goto j
	}
	i = o
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 19857096
	ab = m.G0
	k = ab - 16
	m.G0 = k
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if ac&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ad == x {
		s = p
		goto d
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto c
	}
	q = y + 20
	A = z + -1
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if ae&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if r == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if af == x {
		s = r
		goto d
	}
e:
	C = A + -1
	if C != 0 {
		q = q + 4
		A = C
		goto m
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = Fn4454(m, ai, 16899538, k)
	a = m.M
	s = ah
d:
	m.G0 = k + 16
	ak = *(*int32)(unsafe.Add(a, uint32(s+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == 0 {
		goto f
	}
	al = base.I32_div_s(int32(2147483647), l)
	if i <= al {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn1228(m, am)
	a = m.M
	return an
j:
	i = l1
	goto k
f:
	ao = *(*int32)(unsafe.Add(a, uint32(ak)))
	d = l * i
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if -1 < d {
		goto n
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	c = 0
g:
	if c == 0 {
		aa = o
		goto o
	}
	if d != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = c + -4
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ar&3
	Q = K + 3824
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
q:
	aa = c
o:
	return aa
n:
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ap = base.I32_div_s(int32(2147483647), E)
	if ap < d {
		goto a
	}
	t = 0
	b = Fn2863(m, ao, t)
	a = m.M
	if b == t {
		J = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	c = b
	goto g
h:
	c = J
	goto g
a:
	aq = Fn4493(m)
	a = m.M
	J = aq
	goto h
r:
	F = E * d
	if -1 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
t:
	G = Fn2579(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = G
	if G != 0 {
		goto s
	}
	goto u
p:
	R = 12
	h = *(*int32)(unsafe.Add(a, uint32(c+R)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	e = au * l
	f = e * i
	v = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if f == 0 {
		goto b
	}
	if e != 1 {
		goto v
	}
	if f == 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	base.MemoryFill(m, h, av, f)
w:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	w = c + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	Y = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aw&3
	Z = U + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	goto q
b:
	goto w
v:
	if v == h {
		goto i
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, h, v, e)
i:
	if f <= e {
		goto b
	}
	g = e
x:
	S = f - g
	if g < S {
		goto y
	}
	n = S
z:
	if n == 0 {
		goto A
	}
	base.MemoryCopy(m, h+g, h, n)
A:
	T = n + g
	if T < f {
		g = T
		goto x
	}
	goto b
y:
	n = g
	goto z
}
func Fn6092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, E, j, c, F, G, e, p, q, r, k, s, f, g, i, H int32
	var I, J, t, K, l, u, v, L, b, N, O, P, Q, R, S, T int32
	var w, U, x, y, z, V, A, n, B, W, C, X, h, D, Y, Z int32
	var aa, d int32
	_ = X
	o = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if E < 1 {
		goto c
	}
	j = 0
	c = j
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	e = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if e == 0 {
		d = j
		goto a
	}
	p = Fn2344(m, e, l1, 2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if p < 1 {
		goto i
	}
	k = 19619644
	s = c + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s < f {
		goto j
	}
	g = f
k:
	if c < f {
		goto l
	}
	i = f
m:
	if g == i {
		d = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if H < 1 {
		goto n
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, J, 16809213)
	a = m.M
	return I
a:
	return d
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aa, 16781128)
	a = m.M
	d = Z
	goto a
i:
	if p != 0 {
		d = j
		goto a
	}
	D = c + 1
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if D < Y {
		c = D
		goto h
	}
	goto c
j:
	g = s
	goto k
l:
	i = c
	goto m
n:
	t = g - i
	if t < 1 {
		d = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = l * (f - g)
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, v+l*i, v+l*g, u)
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = L - t
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if N < 1 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, P, 16809213)
	a = m.M
	h = -1
b:
	if h != -1 {
		d = k
		goto a
	}
	return 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Q < b {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		h = 0
		goto b
	}
f:
	if b == 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, T)
		a = m.M
		w = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = w
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		h = w
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(U+x)))
	z = 7
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < V {
		goto p
	}
	A = 3
q:
	n = b>>(uint(x)%32) + b + A
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y)*base.I64_extend_i32_u(n))>>32)) != 0 {
		goto g
	}
	B = n * y
	if B < 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = Fn2581(m, W, B)
	a = m.M
	if C != 0 {
		goto r
	}
g:
	X = Fn4493(m)
	a = m.M
	h = -1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	h = 0
	goto b
p:
	A = z
	goto q
}
func Fn6165(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, k, f, g, l, n, o, p, q, r, s, c, t, D, h, u int32
	var E, v, w, x, i, F, y, z, A, e, G, j, B, H, C, a int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d < 2501 {
		goto d
	}
	k = 1
	f = int32(uint32(d) >> (uint(k) % 32))
	g = f + k
	l = 0
e:
	n = 1
	o = l + n
	p = int32(uint32(g) >> (uint(n) % 32))
	if 3 < uint32(g) {
		g = p
		l = o
		goto e
	}
	q = p << (uint(o) % 32)
	r = int32(int64(q) + int64(int32(-2)))
	s = int32(uint32(d) >> 2)
	if r < s {
		goto c
	}
	c = r
f:
	t = 0
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, c)
	b = m.M
	if D != 0 {
		a = t
		goto a
	}
	h = c
g:
	if h&1 == 0 {
		goto h
	}
	u = h >> 1
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, u)
	b = m.M
	if E != 0 {
		a = t
		goto a
	}
	h = u
	goto g
a:
	return a
b:
	a = 0
	goto a
c:
	z = 19619644
	A = int32(int64(q) + int64(int32(-1)))
	if f <= A {
		a = z
		goto a
	}
	e = f + -1
i:
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	if G != 0 {
		goto b
	}
	j = e
j:
	if j&1 == 0 {
		goto k
	}
	B = j >> 1
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, B)
	b = m.M
	if H != 0 {
		goto b
	}
	j = B
	goto j
d:
	v = 19619644
	w = 1
	x = d >> (uint(w) % 32)
	if x < w {
		a = v
		goto a
	}
	i = x + 1
l:
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, i+-2)
	b = m.M
	if F != 0 {
		goto b
	}
	y = i + -1
	if y < 2 {
		a = v
		goto a
	}
	i = y
	goto l
h:
	if s < c {
		c = c + -1
		goto f
	}
	goto c
k:
	C = e + -1
	if C < A {
		a = z
		goto a
	}
	e = C
	goto i
}
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = Fn4454(m, aA, 16951421, g)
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
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = Fn4454(m, aR, 16951421, h)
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
		aF = *(*int32)(unsafe.Add(a, _consts[7]))
		aG = Fn4454(m, aF, 16835249, g+16)
		a = m.M
		b = aE
		goto a
	}
	D = 19697544
	if d == D {
		aH = Fn3336(m, f)
		a = m.M
		b = aH
		goto a
	}
	if f == D {
		aI = Fn3336(m, d)
		a = m.M
		b = aI
		goto a
	}
	E = 8
	l = *(*int32)(unsafe.Add(a, uint32(d+E)))
	t = *(*int32)(unsafe.Add(a, uint32(f+E)))
	if !(l <= t^2147483647) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, aK, 16800623)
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
	o = Fn3297(m, t+l, Q)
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
	aL = Fn3298(m, o, j, d, j, l, j)
	a = m.M
	aM = Fn3298(m, o, l, f, j, t, j)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
	a = m.M
	goto d
e:
	Fn2323(m, b)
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
	Fn2323(m, c)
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
		aW = *(*int32)(unsafe.Add(a, _consts[7]))
		aX = Fn4454(m, aW, 16835249, h+16)
		a = m.M
		c = aV
		goto b
	}
	S = 19697544
	if e == S {
		aY = Fn3336(m, b)
		a = m.M
		c = aY
		goto b
	}
	if b == S {
		aZ = Fn3336(m, e)
		a = m.M
		c = aZ
		goto b
	}
	T = 8
	p = *(*int32)(unsafe.Add(a, uint32(e+T)))
	v = *(*int32)(unsafe.Add(a, uint32(b+T)))
	if !(p <= v^2147483647) {
		a0 = 0
		a1 = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, a1, 16800623)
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
	r = Fn3297(m, v+p, ae)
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
	a2 = Fn3298(m, r, k, e, k, p, k)
	a = m.M
	a3 = Fn3298(m, r, p, b, k, v, k)
	a = m.M
	c = r
	goto b
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	y = -1
	goto h
D:
	a8 = Fn1700(m, l2, c)
	a = m.M
	y = a8
	goto h
i:
	Fn4503(m, 16937432, 569)
	a = m.M
	A = -1
	goto j
G:
	bd = Fn1700(m, l2, b)
	a = m.M
	A = bd
	goto j
}
func Fn6220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, D, 16803431)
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
		Fn4467(m, H, 16879896)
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
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if g == n {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = K + -1
	Fn2386(m, g)
	a = m.M
	c = g
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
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
	P = Fn6236(m, O, 2371, b+v)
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
	o = Fn4588(m, 19608672)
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
	Fn2323(m, h)
	a = m.M
	d = e
	goto a
}
func Fn6256(m *base.Module, l0 int32) int32 {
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
	q = Fn816(m, i, D)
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
				Fn2323(m, j)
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
			d = Fn903(m, E, c)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < t {
			} else {
				u = t + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = u
				if u != 0 {
				} else {
					Fn2323(m, c)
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
						Fn2323(m, d)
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
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, g, H, I, p, h, q, J, r, K, s, L, i, N, O int32
	var t, j, u, P, v, Q, w, R, k, l, x, y, z, A, c, n int32
	var S, T, U, B, C, e, D, V, f, o, E, F, d int32
	_ = U
	G = m.G0
	b = G - 16
	m.G0 = b
	g = -1
	if l1 == 19619644 {
		d = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 == 0 {
		goto b
	}
	p = 16942191
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q&64 == h {
		i = h
		goto c
	}
	J = Fn9540(m, p)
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
	L = Fn9530(m, s, p, r)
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
	t = 16942081
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == j {
		k = j
		goto d
	}
	P = Fn9540(m, t)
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
	R = Fn9530(m, w, t, v)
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
	U = Fn2340(m, c, T, b+12)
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
	Fn2323(m, c)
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
	Fn2323(m, f)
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
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, ag, p, q, ah, ai, D, E, v, k, F, G, H, I, J int32
	var w, K, aj, L, ak, b, N, O, l, r, s, P, al, x, d, Q int32
	var R, y, z, am, an, e, ao, ap, aq, ar, as, g, S, at, T, n int32
	var A, i, au, B, U, V, c, t, av, aw, ax, ay, az, h, W, aA int32
	var X, o, C, j, aB, aC, u, Y, aD, Z, aa, ab, ac, ad, ae int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != 0 {
		goto k
	}
	b = 19731580
c:
	if b == 0 {
		return 0
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		goto l
	}
	return b
k:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto c
	}
	if 20 < uint32(f) {
		goto m
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	p = ag + f<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if q == af {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = ai + -1
	Fn2386(m, q)
	a = m.M
	v = q
n:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	k = v
o:
	F = f << 2
	if F == 0 {
		goto p
	}
	base.MemoryFill(m, k+16, int32(0), F)
p:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	w = k + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	K = k + -4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | aj&3
	L = G + 3824
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	b = k
	goto c
g:
	b = 0
	goto c
q:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		k = E
		goto o
	}
	goto g
f:
	D = Fn4590(m, 19637168, f)
	a = m.M
	if D != 0 {
		v = D
		goto n
	}
	goto g
m:
	if 536870907 < uint32(f) {
		goto q
	}
	goto f
l:
	l = N
	r = O
	s = 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if P == 0 {
		aa = s
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+4)))
	x = l + 8
	d = l1 + al
	Q = s
	R = P
	y = b + 16 + s<<2
t:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch am + -112 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l2, d, r)
	a = m.M
	u = aC
i:
	if u == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	Y = Q + 1
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = R + -1
	if Z != 0 {
		d = d + aD
		Q = Y
		R = Z
		y = y + 4
		goto t
	}
	aa = Y
s:
	ab = l + 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		l = ab
		r = ac
		s = aa
		goto r
	}
	return b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	return 0
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if au != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if B != 0 {
		goto x
	}
	c = 0
y:
	t = d + 1
	if -1 < c {
		goto z
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aw, 16883995)
	a = m.M
	j = av
a:
	u = j
	goto i
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if an != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if -1 < e {
		goto A
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ap, 16883995)
	a = m.M
	i = ao
b:
	u = i
	goto i
A:
	if d == 0 {
		goto B
	}
	if e == 1 {
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		i = aq*24 + 19690980
		goto b
	}
B:
	if e == 0 {
		i = 19690960
		goto b
	}
	if !(uint32(e) < 2147483631) {
		ar = 0
		as = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, as, 16905618)
		a = m.M
		i = ar
		goto b
	}
	g = Fn2589(m, e+17)
	a = m.M
	if g == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = S + 1
D:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(at)
	n = g
E:
	if d == 0 {
		A = n
		goto d
	}
	if e == 0 {
		A = n
		goto d
	}
	base.MemoryCopy(m, n+16, d, e)
	i = n
	goto b
d:
	i = A
	goto b
C:
	T = Fn4493(m)
	a = m.M
	if T != 0 {
		n = T
		goto E
	}
	A = 0
	goto d
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U < B {
		goto F
	}
	V = B + -1
G:
	c = V
	goto y
F:
	V = U
	goto G
z:
	if t == 0 {
		goto H
	}
	if c == 1 {
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		j = ax*24 + 19690980
		goto a
	}
H:
	if c == 0 {
		j = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, az, 16905618)
		a = m.M
		j = ay
		goto a
	}
	h = Fn2589(m, c+17)
	a = m.M
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = W + 1
J:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c+16))) = uint8(aA)
	o = h
K:
	if t == 0 {
		C = o
		goto e
	}
	if c == 0 {
		C = o
		goto e
	}
	base.MemoryCopy(m, o+16, t, c)
	j = o
	goto a
e:
	j = C
	goto a
I:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		o = X
		goto K
	}
	C = 0
	goto e
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn4625(m, l1, l2, f, l3, 19865328, 1, 2, f, f, b+56)
	a = m.M
	if z == f {
		p = f
		goto b
	}
	q = z
j:
	A = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	S = Fn524(m, R, b+8, A)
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
	af = Fn2907(m, ae, 19864640)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ag != 0 {
		goto l
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ai, 16923935)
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
	Fn519(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return p
k:
	T = *(*int32)(unsafe.Add(a, uint32(q+4)))
	d = Fn509(m, T)
	a = m.M
	if d == 0 {
		goto n
	}
	if d != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, d)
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
		W = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, W, 16928100)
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
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aa, 16800745)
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
	ao = Fn4454(m, an, 17014273, c+32)
	a = m.M
	h = 0
	goto a
w:
	ar = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	as = Fn4454(m, ar, 16846893, c+16)
	a = m.M
	h = 0
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(u+e < 1) {
		al = *(*int32)(unsafe.Add(a, uint32(n+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = u
		am = Fn4454(m, al, 16914691, c)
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
	aq = Fn6400(m, l0, ap+g, n)
	a = m.M
	h = aq
	goto a
}
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, i, B, j, c, C, d, o, p, k, l, q, n, r, e, f int32
	var D, s, E, t, g, h, u, v, w, x, F, G int32
	var y, z, A, H, I, J, K int64
	_, _ = B, G
	if l5 == 0 {
		goto a
	}
	b = l5 << 3
	i = Fn2579(m, b)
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
	j = Fn2579(m, b)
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
	G = Fn1228(m, F)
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
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn4625(m, l1, l2, f, l3, 19880356, 1, 2, f, f, k+8)
	a = m.M
	if q == f {
		j = f
		goto b
	}
	n = q
	r = l
j:
	if r == 1 {
		h = 19619644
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
	if o == 19614240 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if P&536870912 != 0 {
		goto c
	}
	Q = Fn2866(m, o, 19614240)
	a = m.M
	if Q != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2624)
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
	Fn2323(m, c)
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
	if R != 19646544 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if u != -1 {
		D = u
		goto h
	}
o:
	v = Fn2347(m, g)
	a = m.M
	if v != -1 {
		D = v
		goto h
	}
	i = 0
	e = Fn4477(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if S == w {
		goto p
	}
	Fn4456(m, e)
	a = m.M
	b = i
	goto a
h:
	W = Fn1934(m, c, g, D, d+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = X
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x != 19614240 {
		goto q
	}
	z = 17017318
	A = w
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	V = Fn4454(m, A, z, d)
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
	Fn2323(m, e)
	a = m.M
	b = i
	goto a
q:
	T = Fn2866(m, x, 19614240)
	a = m.M
	if T != 0 {
		goto s
	}
	y = 17017359
t:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	z = y
	A = U
	goto r
s:
	y = 17017318
	goto t
}
func Fn7005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, T, t, U, u, h, V, v, W, X, Y, i, Z, w, x, e int32
	var aa, j, y, z, o, A, B, ab, b, ac, k, ad, l, ae, C, n int32
	var af, p, c, D, E, F, G, q, H, I, J, r, K, L, ag, f int32
	var N, g, ah, O, P, Q, d, R, S int32
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if t == s {
		u = s
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = U
g:
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = 60
	W = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	X = *(*int32)(unsafe.Add(a, uint32(W+v)))
	if V != X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if Y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+64)))
	if i == 0 {
		goto a
	}
	Z = 19619644
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
i:
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = x + 1
j:
	e = Fn2800(m, i, Z)
	a = m.M
	if e == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h+48)))
	j = Fn903(m, aa, e)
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
	if j == 0 {
		goto a
	}
	o = 19619644
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		d = o
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		d = o
		goto d
	}
	Fn2323(m, j)
	a = m.M
	d = o
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	return
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ab == 0 {
		goto a
	}
	if l1 != 0 {
		goto k
	}
	b = 17038680
l:
	if b&3 == 0 {
		c = b
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac != 0 {
		goto m
	}
	N = b - b
n:
	g = Fn3308(m, b, N, 0, 16795051, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	O = Fn903(m, ah, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	if O == 0 {
		goto a
	}
	d = O
	goto d
k:
	b = l1
	goto l
c:
	N = f - b
	goto n
b:
	D = c + -5
	E = c + -4
o:
	F = 4
	G = D + F
	q = E + F
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = q
		goto o
	}
	J = G
	r = q
p:
	K = 1
	L = J + K
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag != 0 {
		J = L
		r = r + K
		goto p
	}
	f = L
	goto c
m:
	k = b + 1
	if k&3 == 0 {
		c = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		f = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		c = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		f = l
		goto c
	}
	C = 3
	n = b + C
	if n&C == 0 {
		c = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		f = n
		goto c
	}
	p = b + 4
	if p&3 != 0 {
		f = p
		goto c
	}
	c = p
	goto b
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn3247(m, l4, 1, b)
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
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	if z == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	o = V ^ 128
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[161]))))
	if uint32(o) < uint32(A) {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))))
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
	Z = Fn3247(m, l4, 1, d)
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
	D = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))))
	if uint32(t) < uint32(E) {
		h = s
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))))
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
	ag = Fn3247(m, l4, 1, f)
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
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Q = Fn3247(m, l4, 1, b)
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
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	if y == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
	if uint32(o) < uint32(z) {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))))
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
	X = Fn3247(m, l4, 1, e)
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
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[170]))))
	if uint32(s) < uint32(D) {
		i = r
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))))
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
	ae = Fn3247(m, l4, 1, g)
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
func Fn7148(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn3380(m, j, b+28)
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
	C = Fn1802(m, r, i+8, 1, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b+f))) = 16905725
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	x = m.G0
	g = x - f
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn910(m, y, w, 16811062, b)
	a = m.M
	m.G0 = g + f
	if e == 0 {
		c = o
		goto a
	}
	h = 0
	z = *(*int32)(unsafe.Add(a, _consts[172]))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, A, z, e)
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
	Fn2323(m, e)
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
func Fn7207(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, o, h, p, l, q, g, Q, r, s, i, b, R, S, T, U int32
	var t, u, v, w, x, n, y, z, V, W, A, B, c, C, X, j int32
	var Y, D, E, F, G, H, Z, I, aa, J, K, ab, L, N, d, f int32
	var ac, O, P, e int32
	k = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = -1
	p = Fn2882(m, k, 19884436, k, l0, k)
	a = m.M
	if p == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	l = 0
	q = Fn2882(m, l, 19884456, l, l0, l)
	a = m.M
	if q == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = q
	g = Fn3310(m, 16983991)
	a = m.M
	Q = Fn5134(m, l0, 16862987, g)
	a = m.M
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	if Q < 0 {
		e = h
		goto a
	}
	i = 0
	b = Fn2882(m, i, 19884476, i, i, i)
	a = m.M
	if b == 0 {
		e = h
		goto a
	}
	R = Fn2836(m, b)
	a = m.M
	if R != 0 {
		goto e
	}
	S = Fn2928(m, b)
	a = m.M
	if 0 <= S {
		goto e
	}
	t = -1
i:
	if -1 < t {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = -1
		goto a
	}
	v = -1
	w = u + v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = v
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
a:
	return e
j:
	x = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+84)))
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&4 == x {
		B = y
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+444)))
	V = *(*int32)(unsafe.Add(a, uint32(z+16)))
	W = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = V + W
	B = y + A<<2 + (A+3)&-4 + 4
k:
	c = Fn4589(m, B, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != x))<<3)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
l:
	Fn2386(m, c)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if X&4 == 0 {
		goto f
	}
	Fn2054(m, c, b)
	a = m.M
f:
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 3202
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 3203
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16983951
	j = c + -8
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		goto m
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = Fn2857(m, b)
	a = m.M
	U = Fn5134(m, l0, T, b)
	a = m.M
	t = U
	goto i
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	ab = Fn5134(m, l0, 16983638, c)
	a = m.M
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	if 0 <= ab {
		goto n
	}
	return -1
m:
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	H = c + -4
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | Z&3
	I = D + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	goto g
n:
	d = Fn4588(m, 19576388)
	a = m.M
	if d != 0 {
		goto o
	}
	f = 0
p:
	ac = Fn5134(m, l0, 16967135, f)
	a = m.M
	if f == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	e = ac >> 31
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 16967123
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 19884744
	f = d
	goto p
}
func Fn7230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4626(m, 16840901, l2, 1, 2)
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
	j = Fn1425(m, B)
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
	l = Fn1806(m, C, f+14, 2, 31)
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
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, E, 16786276)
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
	b = Fn1784(m, j)
	a = m.M
	if b == 0 {
		c = d
		goto a
	}
	e = Fn1784(m, n)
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
	Fn2323(m, b)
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
	if h == 19614240 {
		goto j
	}
	H = Fn2866(m, h, 19614240)
	a = m.M
	if H == 0 {
		goto k
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, I, 16789825)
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
	Fn2323(m, b)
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
	Fn2323(m, e)
	a = m.M
f:
	x = 0
	if i < x {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	c = 19619644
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
	J = Fn1946(m, q, b, e)
	a = m.M
	i = J
	goto d
k:
	Fn4503(m, 16937485, 2799)
	a = m.M
	i = -1
	goto d
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, an, L, g, e, h, N, c, n, i, o, p, O, P, Q, q int32
	var R, ao, S, r, s, d, t, u, v, T, U, V, w, W, ap, X int32
	var x, y, aq, f, j, k, z, A, Y, Z, aa, B, ab, ar, ac, C int32
	var D, E, l, F, G, ad, ae, af, H, ag, as, ah, I, J, b, ai int32
	var aj, at, ak, au, av, al, am int32
	if l2 == 2 {
		goto m
	}
	K = 2
	an = Fn4626(m, 16780829, l2, K, K)
	a = m.M
	if an == 0 {
		return 0
	}
m:
	L = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(e+L)))
	N = 12
	c = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	n = *(*int32)(unsafe.Add(a, uint32(c+N)))
	if h == n {
		f = n
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == i {
		f = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if o != 0 {
		goto n
	}
	p = h
o:
	if p != i {
		goto p
	}
	s = 1
h:
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if s != 0 {
		f = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if t == d {
		f = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto q
	}
	v = t
r:
	if v != d {
		goto s
	}
	y = 1
i:
	if y == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = aq
b:
	j = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if j == f {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if j == k {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if z != 0 {
		goto t
	}
	A = j
u:
	if A != k {
		goto v
	}
	D = 1
j:
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if E == l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto w
	}
	G = E
x:
	if G != l {
		goto y
	}
	J = 1
k:
	if J == 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if b == 0 {
		goto a
	}
	if b != g {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	am = 19619644
A:
	return am
d:
	s = r
	goto h
n:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if Q < 1 {
		r = P
		goto d
	}
	q = o + 16
	R = Q
B:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if ao == i {
		goto C
	}
	S = R + -1
	if S == 0 {
		r = P
		goto d
	}
	q = q + 4
	R = S
	goto B
D:
	r = base.B2i32(i == 19638760)
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if O != 0 {
		p = O
		goto o
	}
	goto D
C:
	s = 1
	goto h
e:
	y = x
	goto i
q:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if V < 1 {
		x = U
		goto e
	}
	w = u + 16
	W = V
E:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == d {
		goto F
	}
	X = W + -1
	if X == 0 {
		x = U
		goto e
	}
	w = w + 4
	W = X
	goto E
G:
	x = base.B2i32(d == 19638760)
	goto e
s:
	T = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if T != 0 {
		v = T
		goto r
	}
	goto G
F:
	y = 1
	goto i
f:
	D = C
	goto j
t:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aa < 1 {
		C = Z
		goto f
	}
	B = z + 16
	ab = aa
H:
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if ar == k {
		goto I
	}
	ac = ab + -1
	if ac == 0 {
		C = Z
		goto f
	}
	B = B + 4
	ab = ac
	goto H
J:
	C = base.B2i32(k == 19638760)
	goto f
v:
	Y = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if Y != 0 {
		A = Y
		goto u
	}
	goto J
I:
	D = 1
	goto j
g:
	J = I
	goto k
w:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if af < 1 {
		I = ae
		goto g
	}
	H = F + 16
	ag = af
K:
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if as == l {
		goto L
	}
	ah = ag + -1
	if ah == 0 {
		I = ae
		goto g
	}
	H = H + 4
	ag = ah
	goto K
M:
	I = base.B2i32(l == 19638760)
	goto g
y:
	ad = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if ad != 0 {
		G = ad
		goto x
	}
	goto M
L:
	J = 1
	goto k
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+57))))
	if at == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ak == 19634640 {
		goto l
	}
	au = Fn2866(m, ak, 19634640)
	a = m.M
	if au != 0 {
		goto l
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	al = -1
N:
	if al < 0 {
		am = 0
		goto A
	}
	goto a
l:
	av = Fn2689(m, b, g)
	a = m.M
	al = av
	goto N
}
func Fn7400(m *base.Module) {
	a := m.M
	var k, h, l, n, c, o, p, q, r, d, s, t, u, v, e, w int32
	var x, y, z, f, A, B, C, D, g, E, b, i, j int32
	k = *(*int32)(unsafe.Add(a, _consts[173]))
	if k == 0 {
	} else {
		h = 0
		*(*int32)(unsafe.Add(a, _consts[173])) = h
		l = *(*int32)(unsafe.Add(a, _consts[174]))
		if l == h {
		} else {
			n = 0
			*(*int32)(unsafe.Add(a, _consts[174])) = n
			c = *(*int32)(unsafe.Add(a, _consts[175]))
			o = *(*int32)(unsafe.Add(a, _consts[176]))
			if uint32(c) < 65 {
				switch c + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[68])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[177]))) = o
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[68])) = 28
			}
		}
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[178]))
		if q == p {
		} else {
			r = 0
			*(*int32)(unsafe.Add(a, _consts[178])) = r
			d = *(*int32)(unsafe.Add(a, _consts[179]))
			s = *(*int32)(unsafe.Add(a, _consts[180]))
			if uint32(d) < 65 {
				switch d + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[68])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[177]))) = s
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[68])) = 28
			}
		}
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[181]))
		if u == t {
		} else {
			v = 0
			*(*int32)(unsafe.Add(a, _consts[181])) = v
			e = *(*int32)(unsafe.Add(a, _consts[182]))
			w = *(*int32)(unsafe.Add(a, _consts[183]))
			if uint32(e) < 65 {
				switch e + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[68])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[177]))) = w
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[68])) = 28
			}
		}
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[184]))
		if y == x {
		} else {
			z = 0
			*(*int32)(unsafe.Add(a, _consts[184])) = z
			f = *(*int32)(unsafe.Add(a, _consts[185]))
			A = *(*int32)(unsafe.Add(a, _consts[186]))
			if uint32(f) < 65 {
				switch f + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[68])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[177]))) = A
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[68])) = 28
			}
		}
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[187]))
		if C == B {
		} else {
			D = 0
			*(*int32)(unsafe.Add(a, _consts[187])) = D
			g = *(*int32)(unsafe.Add(a, _consts[188]))
			E = *(*int32)(unsafe.Add(a, _consts[189]))
			if uint32(g) < 65 {
				switch g + -9 {
				case 0, 10:
					*(*int32)(unsafe.Add(a, _consts[68])) = 28
				default:
					*(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[177]))) = E
				}
			} else {
				*(*int32)(unsafe.Add(a, _consts[68])) = 28
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[190]))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[190])) = 0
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
	return
}
func Fn7415(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, o, p, q, r, s, t, u, f, b, v, w, g, d int32
	var h, i, j, k, x, y, e int32
	_ = y
	l = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[175]))
	if o == l0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[179]))
	if p == l0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	if q == l0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[185]))
	if r == l0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[188]))
	if s == l0 {
		goto a
	}
	if 4294967232 <= uint32(l0+-65) {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, u, 16906531)
	a = m.M
	e = t
b:
	m.G0 = c + 16
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = Fn4454(m, x, 16931981, c)
	a = m.M
	e = l
	goto b
e:
	f = *(*int32)(unsafe.Add(a, _consts[191]))
	if f == 0 {
		e = 19571624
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
	k = 19571624
i:
	e = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if uint32(l0) < 65 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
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
	Fn2323(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[177]))) = w
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
	goto d
h:
	k = 19571608
	goto i
}
func Fn7429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, e, k, f, g, l, n, o, h, p, w, q, i, j, x int32
	var y, z, A, B, C, r, D, b, E, s, F, t, G, H, u, I int32
	var J, K, d int32
	_ = B
	v = m.G0
	c = v - 16
	m.G0 = c
	if l2 == 19619644 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 19896592 {
		goto a
	}
	k = 19896592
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
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn4454(m, A, 17026917, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, C, 16876014)
	a = m.M
	d = z
b:
	m.G0 = c + 16
	return d
a:
	r = base.B2i32(l2 != 19619644)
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
	if l2 == 19619644 {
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
func Fn7684(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 19896428
	h = *(*int32)(unsafe.Add(a, _consts[194]))
	if 1073741823 < h {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = h + 1
	b = g
b:
	m.G0 = c + 16
	return b
a:
	if l1 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[193]))
	if l0 == t {
		b = 19896428
		goto b
	}
f:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[192]))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 19900944, f)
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
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = Fn4454(m, r, 16958723, c)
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
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, e, k, f, g, l, n, o, h, p, v, q, i, j, w int32
	var x, y, z, A, B, r, C, b, D, s, E, F, t, G, H, I int32
	var d int32
	var J int64
	_ = A
	u = m.G0
	c = u - 16
	m.G0 = c
	if l2 == 19619644 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 19896592 {
		goto a
	}
	k = 19896592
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
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = Fn4454(m, z, 17026917, c)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, B, 16876014)
	a = m.M
	d = y
b:
	m.G0 = c + 16
	return d
a:
	r = base.B2i32(l2 != 19619644)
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
	if l2 == 19619644 {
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
func Fn7705(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[29]))
	c = Fn3310(m, 17001785)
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
	ab = Fn9177(m, 19551288, d)
	a = m.M
	if ab == B {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[145]))
	ad = Fn4497(m, ac)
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
	Fn5442(m, aq, i+8, b+44, 2)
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
	ah = Fn9374(m, j+8, b+64)
	a = m.M
	if ah != 0 {
		G = F
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, _consts[68]))
	if ai != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = 28
n:
	aj = *(*int32)(unsafe.Add(a, _consts[145]))
	ak = Fn4497(m, aj)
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
	if l0 != 19900044 {
		goto q
	}
	an = Fn7580(m, K, J, O, N, L, p, E, 19619644, 0, 19900044)
	a = m.M
	f = an
a:
	m.G0 = b + 112
	return f
h:
	l = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	if t != 0 {
		goto r
	}
	u = Z
s:
	v = 0
	g = Fn3700(m, c, u, 1, v, v)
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
	Fn2323(m, c)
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
	Fn2323(m, g)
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
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ae, 16800950)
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
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 19619644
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
	e = Fn5130(m, 16963165, b)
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
	ap = Fn901(m, l0, e, 0)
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
	Fn2323(m, e)
	a = m.M
g:
	S = ap
	goto y
}
func Fn7748(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, b, ai, h, aj, ak, C, al, D, q, am, c, r, s, an, d int32
	var t, ao, ap, aq, E, F, e, ar, G, H, as, I, at, J, K, au int32
	var L, N, O, av, g, P, Q, R, i, j, u, f, v, S, aw, T int32
	var ax, ay, k, w, l, n, o, U, V, x, W, X, Y, Z, aa, az int32
	var aA, y, aB, aC, aD, ab, ac, aE, z, A, aF, ad, B, aG, aH, ae int32
	var p, af, ag int32
	_ = au
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn7749(m, ai)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	if h != 0 {
		goto q
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	C = ak + 88
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	D = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	if D != 0 {
		c = D
		goto i
	}
	q = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = q
	if q != 0 {
		c = q
		goto i
	}
	Fn4479(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	c = am
i:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 19707652
	s = b + 12
	an = m.G0
	d = an - 16
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t == 19614240 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if ao&536870912 != 0 {
		goto b
	}
	ap = Fn2866(m, t, 19614240)
	a = m.M
	if ap != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
j:
	m.G0 = d + 16
	if u <= -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto c
	}
	if f == 19619644 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	v = b + 8
	if f != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn4503(m, 16937649, 983)
	a = m.M
	n = -1
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		goto l
	}
	Fn2323(m, x)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n < 0 {
		goto s
	}
	if Y == l0 {
		goto c
	}
s:
	if Y == l0 {
		goto t
	}
	Z = 3
u:
	if -1 < n {
		goto v
	}
	aa = 2
w:
	switch aa {
	default:
	case 1:
		goto x
	case 2:
		goto a
	case 3:
		goto m
	}
c:
	az = 19707652
	aA = 19619644
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aB&32 != 0 {
		goto y
	}
	if y == 19614240 {
		goto z
	}
	aC = Fn2866(m, y, 19614240)
	a = m.M
	if aC == 0 {
		goto A
	}
z:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aD, 16789825)
	a = m.M
	z = -1
n:
	if -1 < z {
		goto m
	}
a:
	A = 0
	aF = m.G0
	ad = 16
	B = aF - ad
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	Fn4472(m, 16899663, A, A)
	a = m.M
	m.G0 = B + ad
m:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aH + 88
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = al
	if p == aG {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	m.G0 = b + 16
	return 0
x:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = *(*int32)(unsafe.Add(a, _consts[196]))
	if aq != 19646544 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, _consts[197]))
	if E != -1 {
		O = E
		goto o
	}
B:
	F = Fn2347(m, r)
	a = m.M
	if F != -1 {
		O = F
		goto o
	}
	e = Fn4477(m)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if ar == G {
		goto C
	}
	Fn4456(m, e)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto j
o:
	av = Fn1934(m, c, r, O, d+12)
	a = m.M
	if av != -3 {
		goto D
	}
	i = 0
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	u = j
	goto j
C:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H != 19614240 {
		goto E
	}
	J = 17017318
	K = G
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	au = Fn4454(m, K, J, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
	goto f
E:
	as = Fn2866(m, H, 19614240)
	a = m.M
	if as != 0 {
		goto G
	}
	I = 17017359
H:
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	J = I
	K = at
	goto F
G:
	I = 17017318
	goto H
D:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		P = 0
		i = P
		j = P
		goto g
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		i = g
		j = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
	i = g
	j = Q
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if S == 19649256 {
		goto h
	}
	aw = Fn2866(m, S, 19649256)
	a = m.M
	if aw != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if T == 19649712 {
		goto h
	}
	if T != 19649924 {
		ax = 0
		*(*int32)(unsafe.Add(a, uint32(v))) = ax
		ay = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ay, 16882270)
		a = m.M
		n = -1
		goto k
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if k == 19619644 {
		l = 0
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w < 1 {
		l = 0
		goto p
	}
	if 1073741823 < uint32(w) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
I:
	l = k
p:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	n = base.B2i32(l != 0)
	goto k
t:
	Z = 0
	goto u
v:
	aa = Z
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, _consts[198]))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[198])) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, _consts[96]))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = ac + 1
K:
	aE = Fn1946(m, c, az, aA)
	a = m.M
	z = aE
	goto n
A:
	Fn4503(m, 16937485, 2799)
	a = m.M
	z = -1
	goto n
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4626(m, 16910829, l2, 1, 2)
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910829
	V = Fn4454(m, S, 16823403, e)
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
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16842662)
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
	K = Fn3361(m, i, u, -1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910829
	aj = Fn4454(m, ag, 16823403, f)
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
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4626(m, 16910863, l2, 1, 2)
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910863
	V = Fn4454(m, S, 16823403, e)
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
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16842662)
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
	K = Fn3361(m, i, u, 1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910863
	aj = Fn4454(m, ag, 16823403, f)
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
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4626(m, 16910846, l2, 1, 2)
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910846
	V = Fn4454(m, S, 16823403, e)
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
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16842662)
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
	K = Fn3362(m, i, u, -1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910846
	aj = Fn4454(m, ag, 16823403, f)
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
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4626(m, 16910880, l2, 1, 2)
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if i != 19619644 {
		goto h
	}
	w = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16910880
	V = Fn4454(m, S, 16823403, e)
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
	if j == 19619644 {
		u = 0
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&16 == 0 {
		goto j
	}
	b = Fn3380(m, j, d+12)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16842662)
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
	K = Fn3362(m, i, u, 1)
	a = m.M
	if K == 0 {
		h = x
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	L = 16866112
	v = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	p = Fn5126(m, L, v)
	a = m.M
	if p < v {
		q = v
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 19619644
e:
	m.G0 = c + 16
	h = q
	goto a
j:
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if j != 19619644 {
		goto o
	}
	J = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16910880
	aj = Fn4454(m, ag, 16823403, f)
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
		an = Fn5127(m, c+8, c+4)
		a = m.M
		q = an
		goto e
	}
	ao = Fn5128(m, c+8, c+4, 0, p)
	a = m.M
	q = ao
	goto e
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if b == 19619644 {
		goto d
	}
	if i != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, u, 16895770)
	a = m.M
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = d
	v = *(*int32)(unsafe.Add(a, _consts[199]))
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
	Fn2323(m, c)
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
	Fn2323(m, e)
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
	c = 19731580
	d = 0
	goto a
f:
	j = Fn587(m, l1, 1, g)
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
	f = Fn587(m, l1, 1, g)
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
func Fn7863(m *base.Module, l0 int32, l1 int32) int32 {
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
	if b != 19619644 {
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
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if p == aa {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))) = ac + -1
	Fn2386(m, p)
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
	H = *(*int32)(unsafe.Add(a, _consts[12]))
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
	am = Fn889(m, h, b, w, w, w)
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
	ah = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, ai, ah, f)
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
	Fn2323(m, f)
	a = m.M
	k = v
	goto b
r:
	f = 0
	goto c
h:
	A = Fn4590(m, 19637168, z)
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
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if b == x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	ap = Fn4459(m, h, S, 16854222, c+16)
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
	Fn2323(m, i)
	a = m.M
d:
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if b == y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	as = Fn4489(m, h, V, 16794399, c+48)
	a = m.M
	g = y
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	aq = Fn4459(m, h, S, 16854176, c)
	a = m.M
	g = x
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	at = Fn4489(m, h, V, 16794356, c+32)
	a = m.M
	g = y
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	au = Fn1998(m, l0, l1, j, d+12, 1)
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
	Fn2323(m, j)
	a = m.M
e:
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = av
	goto b
}
func Fn7901(m *base.Module, l0 int32) {
	a := m.M
	var u, v, d, w, f, g, e, x, h, i, j, k, l, y, n, z int32
	var o, A, B, b, C, p, c, q, r, D, s, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto c
	}
	Fn2330(m, l0)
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
	z = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn3649(m, l0)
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
	Fn2323(m, c)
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
		Fn2323(m, b)
		a = m.M
		return
	}
a:
	return
c:
	v = Fn2331(m, l0)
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
func Fn7958(m *base.Module, l0 int32) {
	a := m.M
	var w, f, e, x, g, h, i, j, k, y, z, l, A, B, n, b int32
	var C, D, E, F, o, c, p, q, r, d, s, t, G, H, u, v int32
	_ = D
	w = 0
	f = -4
	e = l0 + f
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = x & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = 4
	k = i + j
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	l = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B & n
	b = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if C < n {
	} else {
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, E, 16809387)
		a = m.M
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn5378(m, F, 1)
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
	r = l0 + 20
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
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if G == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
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
func Fn8058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, s, g, b, t, u, v, w, h, i, j, k, l, n, x int32
	var y, o, c, z, A, B, C, e, p, q, d int32
	_, _ = t, z
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, s, 16798682)
		a = m.M
		return r
	}
	g = 19714560
	b = Fn2349(m, f, g)
	a = m.M
	if b == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[19]))
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, v, u, g)
		a = m.M
		return 0
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn907(m, w, b)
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
	if h != 19571624 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[200]))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[200])) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, 19571624)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, y, 16798682)
	a = m.M
	return x
a:
	return d
d:
	o = 19714560
	c = Fn2349(m, n, o)
	a = m.M
	if c == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[19]))
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, B, A, o)
		a = m.M
		return 0
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn907(m, C, c)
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
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
}
func Fn8079(m *base.Module, l0 int32, l1 int32) int32 {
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
			g = 19619644
		case 1:
			u = 17032563
			v = Fn9540(m, u)
			a = m.M
			if -1 < v {
				w = 0
				W = Fn3308(m, u, v, 1, w, w)
				a = m.M
				x = W
			} else {
				U = 0
				V = *(*int32)(unsafe.Add(a, _consts[10]))
				Fn4467(m, V, 16876201)
				a = m.M
				x = U
			}
			g = x
		case 2:
			y = 17038673
			z = Fn9540(m, y)
			a = m.M
			if -1 < z {
				A = 0
				Z = Fn3308(m, y, z, 1, A, A)
				a = m.M
				B = Z
			} else {
				X = 0
				Y = *(*int32)(unsafe.Add(a, _consts[10]))
				Fn4467(m, Y, 16876201)
				a = m.M
				B = X
			}
			g = B
		case 3:
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038673
			*(*int32)(unsafe.Add(a, uint32(b))) = 17032563
			G = 16807334
			q = 0
			ad = m.G0
			c = ad - 16
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c))) = b
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
			h = Fn5126(m, G, q)
			a = m.M
			if h < q {
				i = q
			} else {
				if h != 0 {
					ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
					if h != 1 {
						ag = Fn5128(m, c+8, c+4, 0, h)
						a = m.M
						i = ag
					} else {
						af = Fn5127(m, c+8, c+4)
						a = m.M
						i = af
					}
				} else {
					i = 19619644
				}
			}
			m.G0 = c + 16
			g = i
		case 4:
			C = 17038572
			D = Fn9540(m, C)
			a = m.M
			if -1 < D {
				E = 0
				ac = Fn3308(m, C, D, 1, E, E)
				a = m.M
				F = ac
			} else {
				aa = 0
				ab = *(*int32)(unsafe.Add(a, _consts[10]))
				Fn4467(m, ab, 16876201)
				a = m.M
				F = aa
			}
			g = F
		case 5:
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17038572
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 17032563
			H = 16807334
			I = 16
			J = b + I
			r = 0
			ah = m.G0
			d = ah - I
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d))) = J
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
			j = Fn5126(m, H, r)
			a = m.M
			if j < r {
				k = r
			} else {
				if j != 0 {
					ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
					if j != 1 {
						ak = Fn5128(m, d+8, d+4, 0, j)
						a = m.M
						k = ak
					} else {
						aj = Fn5127(m, d+8, d+4)
						a = m.M
						k = aj
					}
				} else {
					k = 19619644
				}
			}
			m.G0 = d + 16
			g = k
		case 6:
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = 17038572
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 17038673
			K = 16807334
			L = b + 32
			s = 0
			al = m.G0
			e = al - 16
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e))) = L
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
			l = Fn5126(m, K, s)
			a = m.M
			if l < s {
				n = s
			} else {
				if l != 0 {
					am = *(*int32)(unsafe.Add(a, uint32(e)+12))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
					if l != 1 {
						ao = Fn5128(m, e+8, e+4, 0, l)
						a = m.M
						n = ao
					} else {
						an = Fn5127(m, e+8, e+4)
						a = m.M
						n = an
					}
				} else {
					n = 19619644
				}
			}
			m.G0 = e + 16
			g = n
		case 7:
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 17038572
			*(*int32)(unsafe.Add(a, uint32(b)+52)) = 17038673
			*(*int32)(unsafe.Add(a, uint32(b)+48)) = 17032563
			N = 16806565
			O = b + 48
			t = 0
			ap = m.G0
			f = ap - 16
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f))) = O
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
			o = Fn5126(m, N, t)
			a = m.M
			if o < t {
				p = t
			} else {
				if o != 0 {
					aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
					*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
					if o != 1 {
						as = Fn5128(m, f+8, f+4, 0, o)
						a = m.M
						p = as
					} else {
						ar = Fn5127(m, f+8, f+4)
						a = m.M
						p = ar
					}
				} else {
					p = 19619644
				}
			}
			m.G0 = f + 16
			g = p
		}
	} else {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, S, 16929108)
		a = m.M
		g = R
	}
	m.G0 = b + 64
	return g
}
func Fn8144(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2581(m, A, c<<2)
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
	Fn2323(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	if B != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))) = b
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
	Fn2323(m, f)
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
	Fn2323(m, g)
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
	Fn2323(m, h)
	a = m.M
d:
	return 19619644
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn1228(m, D)
	a = m.M
	return 0
f:
	goto j
i:
	Fn2582(m, b)
	a = m.M
	goto f
}
func Fn8213(m *base.Module, l0 int32) {
	a := m.M
	var b, j, h, k, i, B, l, n, C, D, E, o, F, G, c, p int32
	var q, d, r, s, e, t, u, f, v, w, g, x, y, H, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
	} else {
		k = -4
		i = l0 + k
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		l = B & k
		*(*int32)(unsafe.Add(a, uint32(l))) = h
		n = h + 4
		C = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = C&3 | l
		D = 0
		*(*int32)(unsafe.Add(a, uint32(j))) = D
		E = *(*int32)(unsafe.Add(a, _consts[12]))
		o = E + 3824
		F = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = F + -1
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = G & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if g == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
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
func Fn8223(m *base.Module, l0 int32) int32 {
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
	Fn2323(m, e)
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
	Fn2323(m, g)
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
func Fn8338(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = 19731580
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
	b = f<<4 + 19674560
a:
	if b == 0 {
		goto b
	}
	if 1029 < uint32(e+5) {
		goto o
	}
	d = e<<4 + 19674560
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
	Fn2323(m, b)
	a = m.M
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax <= 1073741823 {
		goto q
	}
	return 0
l:
	if !(-1 < h) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(h) {
		goto r
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	p = aD + h<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	if q == aC {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39]))) = aF + -1
	Fn2386(m, q)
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
	R = *(*int32)(unsafe.Add(a, _consts[12]))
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
	P = Fn4493(m)
	a = m.M
	if P != 0 {
		l = P
		goto t
	}
	goto i
h:
	O = Fn4590(m, 19637168, h)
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
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if t == aJ {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39]))) = aL + -1
	Fn2386(m, t)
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
	i = Fn2589(m, 20)
	a = m.M
	if i != 0 {
		goto B
	}
	aN = Fn4493(m)
	a = m.M
	b = 0
	goto a
z:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		aM = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	Y = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = Y + 1
C:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	u = n
	goto A
B:
	ab = f >> 31
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ac + 1
D:
	Fn2386(m, i)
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
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	if z == aT {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = aV + -1
	Fn2386(m, z)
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
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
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
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	if w == aO {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39]))) = aQ + -1
	Fn2386(m, w)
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
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto M
	}
	aS = Fn4493(m)
	a = m.M
	d = 0
	goto c
K:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		aR = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	ae = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ae + 1
N:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	x = o
	goto L
M:
	ah = e >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = ai + 1
O:
	Fn2386(m, j)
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
	am = Fn4590(m, 19637168, 2)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
	a = m.M
	A = I
	goto d
q:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		return 0
	}
	Fn2323(m, c)
	a = m.M
	return 0
}
func Fn8436(m *base.Module, l0 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, p, 16906490)
	a = m.M
	return o
a:
	if uint32(c) < 12 {
		goto b
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, j, 16906666)
	a = m.M
	return i
c:
	if uint32(e) < 32 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, l, 16906659)
	a = m.M
	return k
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if !(uint32(q) < 60) {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, s, 16906802)
		a = m.M
		return r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(uint32(t) < 62) {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16906469)
		a = m.M
		return u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if !(-1 < w) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, y, 16906634)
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
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, A, 16906558)
	a = m.M
	h = z
f:
	return h
}
func Fn8624(m *base.Module, l0 int32) int32 {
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
	b = 19731580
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
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(d) {
		goto k
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	j = Y + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if k == X {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = aa + -1
	Fn2386(m, k)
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
	x = *(*int32)(unsafe.Add(a, _consts[12]))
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
	v = Fn4493(m)
	a = m.M
	if v != 0 {
		h = v
		goto m
	}
	goto f
e:
	u = Fn4590(m, 19637168, d)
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
	if af != 19637168 {
		goto q
	}
	if i != 0 {
		g = i
		goto r
	}
	F = 17002941
	G = Fn9540(m, F)
	a = m.M
	if -1 < G {
		goto s
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ah, 16876201)
	a = m.M
	p = ag
t:
	if p == 0 {
		goto b
	}
	g = p
r:
	c = Fn594(m, f, 16903895)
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
	Fn2323(m, g)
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
	Fn2323(m, W)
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
	ai = Fn3308(m, F, G, 1, H, H)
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
	an = Fn3437(m, g, I, am)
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
	Fn2323(m, c)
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
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8770(m, a, l3)
	c = m.M
	if 4294967166 < uint32(d) {
	} else {
		Fn8770(m, a+128, l3)
		c = m.M
	}
	m.G0 = a + 256
	return
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8770(m, a, l3)
	c = m.M
	if 4294967166 < uint32(d) {
	} else {
		Fn8770(m, a+128, l3)
		c = m.M
	}
	m.G0 = a + 256
	return
}
func Fn8825(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, d, e, l, n, h, b, o, i, f, p, j, c, q, g int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn9578(m, h)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if o&3 == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), h)
a:
	if b == 0 {
		goto e
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	f = Fn9578(m, i)
	a = m.M
	if f == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+-4))))
	if p&3 == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, f, int32(0), i)
b:
	if f == 0 {
		goto c
	}
	j = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(4)))
	c = Fn9578(m, j)
	a = m.M
	if c == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if q&3 == 0 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), j)
d:
	if c != 0 {
		goto f
	}
	Fn9581(m, f)
	a = m.M
c:
	Fn9581(m, b)
	a = m.M
e:
	return 0
f:
	A = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	g = Fn9578(m, 24)
	a = m.M
	if g != 0 {
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(g))) = k&1<<16 | l<<8 | n
		return g
	}
	Fn9581(m, f)
	a = m.M
	Fn9581(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8835(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8830(m, b+128, b, y, K&y, h, int64(uint64((h-base.I64_extend_i32_u(c))&(h^-1))>>63), z)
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
func Fn8931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	t = Fn8879(m, l5, l0+24, s, j)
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
	h = Fn8879(m, l5, l0+24, B, 12)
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
	f = Fn8965(m, l5, y, d*12, 7556)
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
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(b+36))) = 17031713
		*(*int32)(unsafe.Add(a, uint32(b+32))) = B
		*(*int32)(unsafe.Add(a, uint32(b+20))) = 17038680
		if z != 0 {
			r = 17031056
		} else {
			r = 17031053
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = r
		s = base.B2i32(10 < d) & base.B2i32(q == 1)
		if s != 0 {
			t = 17031706
		} else {
			t = 17038680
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
		C = *(*int32)(unsafe.Add(a, _consts[95]))
		D = m.G0
		w = 16
		g = D - w
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		E = Fn9572(m, C, 17038006, b)
		a = m.M
		m.G0 = g + w
	}
	m.G0 = b + 48
	return
}
func Fn8977(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn8878(m, b+80)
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
	A = Fn8878(m, b+80)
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
	i = Fn8879(m, l0, b+60, C, 8)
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
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))))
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
func Fn9089(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, o, p, f, g, q, a, h, r, i, c, s, b, t, u, j int32
	var k, v, l, n int32
	e = int32(*(*uint8)(unsafe.Add(d, uint32(l1+2))))
	if e != 59 {
		goto e
	}
	k = 0
f:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(k)+uint32(_consts[204]))))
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
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[203]))))
	return v
}
func Fn9119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[205]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aw = *(*int32)(unsafe.Add(a, uint32(av<<5|int32(uint32(J)>>3)&28)+uint32(_consts[206])))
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[206])))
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
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[205]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<5|int32(uint32(ae)>>3)&28)+uint32(_consts[206])))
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[207]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aU = *(*int32)(unsafe.Add(a, uint32(aT<<5|int32(uint32(ah)>>3)&28)+uint32(_consts[206])))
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
func Fn9124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, t, u, a, d, v, e, o, f, i, j, g, w, p, q, r int32
	var c, k, s, l, x, h int32
	n = l1 + 4
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1+5))))
	if t != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if u != 120 {
		goto d
	}
	a = 0
	d = l1 + 6
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d+1))))
	if v != 0 {
		i = a
		goto e
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	o = e & 255
	if o == 59 {
		c = a
		goto f
	}
	switch o + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto h
	default:
		i = a
	case 17, 18, 19, 20, 21, 22:
		goto i
	case 49, 50, 51, 52, 53, 54:
		goto j
	}
e:
	a = i
	d = d + 2
	goto g
f:
	k = -1
	s = 8
	l = c >> (uint(s) % 32)
	if uint32(l+-216) < uint32(s) {
		h = k
		goto b
	}
	if l == 255 {
		goto k
	}
	if l != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[204]))))
	if x != 0 {
		goto a
	}
	h = k
b:
	return h
d:
	j = 0
	g = n
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	if w != 0 {
		q = -49
		goto m
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if p == 59 {
		c = j
		goto f
	}
	q = p + -48
m:
	r = q + j*10
	if r < 1114112 {
		j = r
		g = g + 2
		goto l
	}
	return -1
c:
	if f <= 1114111 {
		i = f
		goto e
	}
	return -1
j:
	f = a<<4 + e + -87
	goto c
i:
	f = a<<4 + e + -55
	goto c
h:
	f = e + -48 | a<<4
	goto c
a:
	h = c
	goto b
k:
	if c&-2 == 65534 {
		h = k
		goto b
	}
	goto a
	goto a
}
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[203]))))
	return v
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[205]))))
	as = 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as))))
	aA = *(*int32)(unsafe.Add(a, uint32(az<<5|int32(uint32(J)>>(uint(as)%32))&28)+uint32(_consts[206])))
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[207]))))
	ab = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+ab))))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<5|int32(uint32(ac)>>3)&28)+uint32(_consts[206])))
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[205]))))
	at = 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	aT = *(*int32)(unsafe.Add(a, uint32(aS<<5|int32(uint32(af)>>(uint(at)%32))&28)+uint32(_consts[206])))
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[207]))))
	ai = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+ai))))
	aY = *(*int32)(unsafe.Add(a, uint32(aX<<5|int32(uint32(aj)>>3)&28)+uint32(_consts[206])))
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
func Fn9152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, t, u, a, d, v, e, o, f, i, j, g, w, p, q, r int32
	var c, k, s, l, x, h int32
	n = l1 + 4
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1+5))))
	if u != 120 {
		goto d
	}
	a = 0
	d = l1 + 6
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v != 0 {
		i = a
		goto e
	}
	e = int32(*(*int8)(unsafe.Add(b, uint32(d+1))))
	o = e & 255
	if o == 59 {
		c = a
		goto f
	}
	switch o + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto h
	default:
		i = a
	case 17, 18, 19, 20, 21, 22:
		goto i
	case 49, 50, 51, 52, 53, 54:
		goto j
	}
e:
	a = i
	d = d + 2
	goto g
f:
	k = -1
	s = 8
	l = c >> (uint(s) % 32)
	if uint32(l+-216) < uint32(s) {
		h = k
		goto b
	}
	if l == 255 {
		goto k
	}
	if l != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[204]))))
	if x != 0 {
		goto a
	}
	h = k
b:
	return h
d:
	j = 0
	g = n
l:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if w != 0 {
		q = -49
		goto m
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(g+1))))
	if p == 59 {
		c = j
		goto f
	}
	q = p + -48
m:
	r = q + j*10
	if r < 1114112 {
		j = r
		g = g + 2
		goto l
	}
	return -1
c:
	if f <= 1114111 {
		i = f
		goto e
	}
	return -1
j:
	f = a<<4 + e + -87
	goto c
i:
	f = a<<4 + e + -55
	goto c
h:
	f = e + -48 | a<<4
	goto c
a:
	h = c
	goto b
k:
	if c&-2 == 65534 {
		h = k
		goto b
	}
	goto a
	goto a
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, g, e, q, h, r, f int32
	var c, s, t, u, v, i, d, j, k, l, n, o, w, x, y int64
	p = m.G0
	b = p - 64
	m.G0 = b
	g = Fn9201(m, l0, b)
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
			r = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[208]))))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = r
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[68])) = g
		f = -1
	}
	m.G0 = b + 64
	return f
}
func Fn9241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q - 64
	m.G0 = b
	g = -1
	h = Fn9215(m, l0, (l3^g)&1, l1, b)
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
			s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[209]))))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[68])) = h
		f = g
	}
	m.G0 = b + 64
	return f
}
func Fn9362(m *base.Module, l0 int32) int32 {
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
	y = Fn9567(m, h, 1, 0)
	a = m.M
	i = s
c:
	return i
d:
	u = *(*int32)(unsafe.Add(a, _consts[210]))
	if u == 19951440 {
		goto i
	}
	d = 19951440
	*(*int32)(unsafe.Add(a, _consts[210])) = d
	v = 0
	*(*int32)(unsafe.Add(a, _consts[211])) = v
	*(*int32)(unsafe.Add(a, _consts[212])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[213])) = 16777216
	w = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[215])) = w
	*(*int32)(unsafe.Add(a, _consts[216])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[217])) = d
	*(*int32)(unsafe.Add(a, _consts[218])) = d
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, _consts[219]))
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
	*(*int32)(unsafe.Add(a, _consts[220])) = l0 + 16
k:
	o = l << 1 & (c << 29) >> 31 & 2147483647
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	q = 19951440
	if e == 19951512 {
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
func Fn9428(m *base.Module, l0 float64) float64 {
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
	B = *(*float64)(unsafe.Add(a, _consts[221]))
	n = *(*float64)(unsafe.Add(a, _consts[222]))
	o = base.F64_add(base.F64_mul(l0, B), n)
	p = base.F64_sub(o, n)
	C = *(*float64)(unsafe.Add(a, _consts[223]))
	D = *(*float64)(unsafe.Add(a, _consts[224]))
	c = base.F64_add(base.F64_mul(p, C), base.F64_add(base.F64_mul(p, D), l0))
	h = base.F64_mul(c, c)
	E = *(*float64)(unsafe.Add(a, _consts[225]))
	F = *(*float64)(unsafe.Add(a, _consts[226]))
	G = *(*float64)(unsafe.Add(a, _consts[227]))
	H = *(*float64)(unsafe.Add(a, _consts[228]))
	f = base.I64_reinterpret_f64(o)
	l = base.I32_wrap_i64(f) << 4 & 2032
	I = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(c, E), F)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(c, G), H)), base.F64_add(I, c)))
	x = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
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
		z = Fn9425(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		return z
	}
	A = Fn9425(m, 0, float64(3.105036184601418e+231))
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
func Fn9430(m *base.Module, l0 float64) float64 {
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
	o = *(*float64)(unsafe.Add(a, _consts[231]))
	p = base.F64_add(l0, o)
	d = base.F64_sub(l0, base.F64_sub(p, o))
	h = base.F64_mul(d, d)
	C = *(*float64)(unsafe.Add(a, _consts[232]))
	D = *(*float64)(unsafe.Add(a, _consts[233]))
	E = *(*float64)(unsafe.Add(a, _consts[234]))
	F = *(*float64)(unsafe.Add(a, _consts[235]))
	G = *(*float64)(unsafe.Add(a, _consts[236]))
	f = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(f) << 4 & 2032
	H = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(d, C), D)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(d, G), H)))
	y = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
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
		A = Fn9425(m, 0, float64(3.105036184601418e+231))
		a = m.M
		return A
	}
	if uint64(c) < 13875814752300564480 {
		goto b
	}
	B = Fn9425(m, 0, float64(1.2882297539194267e-231))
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
func Fn9436(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, n, o, b, c, i, p, q, r, s, g, j, t float64
	var h, k, u float64
	var y int32
	var l, v, w, x int64
	_ = y
	d = base.F64_abs(l0)
	e = base.F64_abs(l1)
	y = base.B2i32(uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)))
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto c
	}
	f = e
d:
	l = base.I64_reinterpret_f64(f)
	v = int64(uint64(l) >> 52)
	if v == 2047 {
		u = f
		goto a
	}
	if uint64(base.I64_reinterpret_f64(d)) < uint64(base.I64_reinterpret_f64(e)) {
		goto e
	}
	a = d
f:
	if base.B2i32(l == 0) == 0 {
		goto g
	}
	return a
a:
	return u
c:
	f = d
	goto d
e:
	a = e
	goto f
g:
	w = base.I64_reinterpret_f64(a)
	x = int64(uint64(w) >> 52)
	if x == 2047 {
		return a
	}
	if !(base.I32_wrap_i64(x)-base.I32_wrap_i64(v) < 65) {
		return base.F64_add(d, e)
	}
	if uint64(w) < 6908521828386340864 {
		goto h
	}
	n = float64(1.90109156629516e-211)
	b = base.F64_mul(f, n)
	c = base.F64_mul(a, n)
	i = float64(5.260135901548374e+210)
b:
	p = base.F64_mul(c, c)
	q = base.F64_mul(b, b)
	r = float64(1.34217729e+08)
	s = base.F64_mul(b, r)
	g = base.F64_add(s, base.F64_sub(b, s))
	j = base.F64_sub(b, g)
	t = base.F64_mul(c, r)
	h = base.F64_add(t, base.F64_sub(c, t))
	k = base.F64_sub(c, h)
	u = base.F64_mul(i, base.F64_sqrt(base.F64_add(p, base.F64_add(q, base.F64_add(base.F64_add(base.F64_mul(j, j), base.F64_add(base.F64_mul(base.F64_add(g, g), j), base.F64_sub(base.F64_mul(g, g), q))), base.F64_add(base.F64_mul(k, k), base.F64_add(base.F64_mul(base.F64_add(h, h), k), base.F64_sub(base.F64_mul(h, h), p))))))))
	goto a
h:
	if 2580562586483294207 < uint64(l) {
		b = f
		c = a
		i = float64(1)
		goto b
	}
	o = float64(5.260135901548374e+210)
	b = base.F64_mul(f, o)
	c = base.F64_mul(a, o)
	i = float64(1.90109156629516e-211)
	goto b
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9345(m, v, R, R)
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
	V = *(*int32)(unsafe.Add(a, _consts[210]))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if V == 19951440 {
		goto q
	}
	X = Fn9334(m, 19951440)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, _consts[219]))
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
	Fn9346(m, c, C, 1)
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
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var t, H, g, u, v, h, I, i, w, x, j, J, k, y, z, A int32
	var l, K, B, c, a, b, L, n, q, N, C, D, E, r, s, o int32
	var e, f, p, F, O, G int32
	t = 0
	if l0&3 == t {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if H != l1&255 {
		goto f
	}
	e = l0
	f = l2
b:
	p = e
	F = f
g:
	O = int32(*(*uint8)(unsafe.Add(d, uint32(p))))
	if O != l1&255 {
		goto h
	}
	return p
c:
	return 0
a:
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if L == l1&255 {
		s = a
		o = b
		goto e
	}
	if uint32(b) < 4 {
		s = a
		o = b
		goto e
	}
	n = a
	q = b
i:
	N = *(*int32)(unsafe.Add(d, uint32(n)))
	C = N ^ l1&255*16843009
	D = -2139062144
	if (16843008-C|C)&D != D {
		e = n
		f = q
		goto b
	}
	E = n + 4
	r = q + -4
	if 3 < uint32(r) {
		n = E
		q = r
		goto i
	}
	s = E
	o = r
e:
	if o == 0 {
		goto c
	}
	e = s
	f = o
	goto b
d:
	c = base.B2i32(l2 != t)
	a = l0
	b = l2
	goto a
f:
	g = l2 + -1
	u = 0
	v = base.B2i32(g != u)
	h = l0 + 1
	if h&3 == u {
		c = v
		a = h
		b = g
		goto a
	}
	if g == 0 {
		c = v
		a = h
		b = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(d, uint32(h))))
	if I == l1&255 {
		e = h
		f = g
		goto b
	}
	i = l2 + -2
	w = 0
	x = base.B2i32(i != w)
	j = l0 + 2
	if j&3 == w {
		c = x
		a = j
		b = i
		goto a
	}
	if i == 0 {
		c = x
		a = j
		b = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if J == l1&255 {
		e = j
		f = i
		goto b
	}
	k = l2 + -3
	y = 0
	z = base.B2i32(k != y)
	A = 3
	l = l0 + A
	if l&A == y {
		c = z
		a = l
		b = k
		goto a
	}
	if k == 0 {
		c = z
		a = l
		b = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if K == l1&255 {
		e = l
		f = k
		goto b
	}
	B = l2 + -4
	c = base.B2i32(B != 0)
	a = l0 + 4
	b = B
	goto a
h:
	G = F + -1
	if G != 0 {
		p = p + 1
		F = G
		goto g
	}
	goto c
	goto c
}
func Fn9533(m *base.Module, l0 int32, l1 int32) int32 {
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
