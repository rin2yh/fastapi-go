//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p50"
	"unsafe"
)

func Fn212(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, e, f, t, u, S, v, w, x, y, T, U, z, d, A int32
	var B, V, W, g, X, h, Y, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var ah, i, D, ai, aj, ak, j, al, am, b, E, an, ao, F, ap, G int32
	var aq, H, ar, as, at, k, au, I, av, J, l, aw, K, ax, ay, az int32
	var n, aA, L, aB, N, o, aC, O, aD, aE, aF, p, aG, P, aH, Q int32
	var q, c, R, aI int32
	r = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s == 4000 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		goto a
	}
	z = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto j
	}
	V = Fn5331(m)
	a = m.M
	W = Fn4006(m, V, 1)
	a = m.M
	if W == 0 {
		goto k
	}
j:
	Fn95(m, l0)
	a = m.M
k:
	g = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X != 0 {
		b = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != Y {
		goto g
	}
	Z = Fn64(m, l0)
	a = m.M
	if -1 < Z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	b = 0
c:
	E = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an + -1
	if b != 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		goto a
	}
	F = Fn225(m, l0)
	a = m.M
	if F != 0 {
		c = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		goto a
	}
	G = Fn226(m, l0)
	a = m.M
	if G != 0 {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	aq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aq != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != ar {
		k = H
		goto m
	}
	as = Fn64(m, l0)
	a = m.M
	if as < 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = at
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(au+k<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	if av != 627 {
		J = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	J = I
o:
	l = J
p:
	if l != 0 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != ax {
		n = K
		goto q
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aA+n<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if aB != 628 {
		N = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
s:
	o = N
t:
	if o != 0 {
		c = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aD {
		p = O
		goto u
	}
	aE = Fn64(m, l0)
	a = m.M
	if aE < 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aF
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aG+p<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if aH != 629 {
		Q = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	Q = P
w:
	q = Q
x:
	if q != 0 {
		c = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
a:
	c = 0
b:
	R = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, T, 16891482)
	a = m.M
	goto f
i:
	f = m.G0
	t = *(*int32)(unsafe.Add(a, uint32(e+788)))
	u = 8192
	if uint32(t+u) < uint32(f) {
		y = 0
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if S != 0 {
		w = 1
		x = t
		goto z
	}
	Fn4007(m, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e+788)))
	w = base.B2i32(uint32(f) <= uint32(v+u))
	x = v
z:
	y = w & base.B2i32(uint32(x+-16384) <= uint32(f))
y:
	m.G0 = f
	if y == 0 {
		goto f
	}
	goto e
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(ab+h<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(C+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ae = Fn70(m, l0, 9)
	a = m.M
	if ae == 0 {
		goto d
	}
	af = Fn307(m, l0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag != 0 {
		goto d
	}
	ah = Fn70(m, l0, 10)
	a = m.M
	if ah == 0 {
		goto d
	}
	i = Fn76(m, l0)
	a = m.M
	if i == 0 {
		b = g
		goto c
	}
	D = 20
	ai = *(*int32)(unsafe.Add(a, uint32(i+D)))
	aj = *(*int32)(unsafe.Add(a, uint32(i+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	j = Fn3796(m, af, 1, ad, ac, ai, aj, ak)
	a = m.M
	if j == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		b = j
		goto c
	}
A:
	am = Fn4469(m)
	a = m.M
	if am == 0 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		b = g
		goto c
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto x
}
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
	Fn5245(m, 16794901, 17018182)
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
	v = Fn793(m, W)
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
	ad = Fn68(m, z, 5, l0, 7)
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
	an = Fn89(m, l0, al, ak, F, aj, H, 16976308, c)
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
	Fn4467(m, P, 16891482)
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
	Fn4007(m, e)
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
	ac = Fn3795(m, w, 1, X, Y, Z, aa, ab)
	a = m.M
	y = ac
	goto f
l:
	A = b + 4
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = Fn3444(m, af, 16787782)
	a = m.M
	if ag == 0 {
		j = 1
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = Fn3444(m, ah, 16936750)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, L, 16891482)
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
	Fn4007(m, d)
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
	b = Fn5197(m, ac, 48)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, L, 16891482)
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
	Fn4007(m, d)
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
	b = Fn5197(m, ac, 48)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, L, 16891482)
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
	Fn4007(m, d)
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
	b = Fn5197(m, ac, 48)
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
	Fn5245(m, 16794901, 17018182)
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
	B = Fn793(m, al)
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
	Fn4467(m, ad, 16891482)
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
	Fn4007(m, e)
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
	aB = Fn5331(m)
	a = m.M
	aC = Fn4006(m, aB, 1)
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
	aG = Fn4469(m)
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
	ar = Fn3795(m, C, 1, am, an, ao, ap, aq)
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
	aL = Fn4469(m)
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, X, 16891482)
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
	Fn4007(m, e)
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
	af = Fn5331(m)
	a = m.M
	ag = Fn4006(m, af, 1)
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
	Fn4467(m, aI, 16835916)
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
	o = Fn3784(m, I, H, G, ao, ap, aq)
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
	as = Fn4469(m)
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
	q = Fn3783(m, av, H, G, ax, ay, az)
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
	aB = Fn4469(m)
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
	c = Fn5197(m, aG, 48)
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
func Fn357(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, p, q, c, e, r, s, S, t, u, v, w, T, U, x int32
	var i, V, W, X, j, Y, y, Z, z, A, k, aa, B, C, D, E int32
	var ab, f, ac, ad, F, l, ae, G, af, ag, d, H, n, o, I, ah int32
	var g, ai, aj, ak, J, K, al, am, L, N, an, O, ao, P, h, Q int32
	var ap int32
	_, _ = ae, al
	R = m.G0
	b = R - 16
	m.G0 = b
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		h = 0
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != V {
		j = i
		goto h
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = X
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(Y+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z != 22 {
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
	k = Fn165(m, l0)
	a = m.M
	if k == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < aa {
		goto l
	}
	B = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16893040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 16842889
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac == C {
		goto m
	}
	ad = Fn4469(m)
	a = m.M
	if ad != 0 {
		goto f
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = 0
	ae = Fn89(m, l0, D, l, l, l, -1, E, b)
	a = m.M
f:
	m.G0 = f + 16
	L = C
o:
	N = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if O == N {
		P = N
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = ao
p:
	if P == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	h = 0
a:
	Q = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + -1
	m.G0 = b + 16
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, T, 16891482)
	a = m.M
	goto d
g:
	e = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(c+788)))
	s = 8192
	if uint32(r+s) < uint32(e) {
		w = 0
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if S != 0 {
		u = 1
		v = r
		goto s
	}
	Fn4007(m, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c+788)))
	u = base.B2i32(uint32(e) <= uint32(t+s))
	v = t
s:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(e))
r:
	m.G0 = e
	if w == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		h = k
		goto a
	}
	L = k
	goto o
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if G != 0 {
		d = G
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(F+-1)<<2)))
	d = ag
t:
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if H != -1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != I {
		goto v
	}
	g = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+20)))
	J = ai + 1
	if J != 0 {
		goto w
	}
	K = -1
x:
	al = Fn89(m, l0, D, aj, g, ak, K, E, b)
	a = m.M
	goto f
u:
	g = H + 1
	goto b
v:
	if I == 0 {
		g = o - 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n+2708)))
	g = o - ah
	goto b
w:
	K = J
	goto x
}
func Fn359(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, b, p, q, c, e, r, s, S, t, u, v, w, T, U, x int32
	var i, V, W, X, j, Y, y, Z, z, A, k, aa, B, C, D, E int32
	var ab, f, ac, ad, F, l, ae, G, af, ag, d, H, n, o, I, ah int32
	var g, ai, aj, ak, J, K, al, am, L, N, an, O, ao, P, h, Q int32
	var ap int32
	_, _ = ae, al
	R = m.G0
	b = R - 16
	m.G0 = b
	p = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + 1
	if q == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		h = 0
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != V {
		j = i
		goto h
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = X
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(Y+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z != 22 {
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
	k = Fn269(m, l0)
	a = m.M
	if k == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if 12 < aa {
		goto l
	}
	B = l0 + 60
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16893040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 16842889
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac == C {
		goto m
	}
	ad = Fn4469(m)
	a = m.M
	if ad != 0 {
		goto f
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = 0
	ae = Fn89(m, l0, D, l, l, l, -1, E, b)
	a = m.M
f:
	m.G0 = f + 16
	L = C
o:
	N = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if O == N {
		P = N
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = ao
p:
	if P == 0 {
		h = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	h = 0
a:
	Q = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + -1
	m.G0 = b + 16
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, T, 16891482)
	a = m.M
	goto d
g:
	e = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(c+788)))
	s = 8192
	if uint32(r+s) < uint32(e) {
		w = 0
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if S != 0 {
		u = 1
		v = r
		goto s
	}
	Fn4007(m, c)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c+788)))
	u = base.B2i32(uint32(e) <= uint32(t+s))
	v = t
s:
	w = u & base.B2i32(uint32(v+-16384) <= uint32(e))
r:
	m.G0 = e
	if w == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		h = k
		goto a
	}
	L = k
	goto o
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if G != 0 {
		d = G
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(F+-1)<<2)))
	d = ag
t:
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if H != -1 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != I {
		goto v
	}
	g = 0
b:
	ai = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+20)))
	J = ai + 1
	if J != 0 {
		goto w
	}
	K = -1
x:
	al = Fn89(m, l0, D, aj, g, ak, K, E, b)
	a = m.M
	goto f
u:
	g = H + 1
	goto b
v:
	if I == 0 {
		g = o - 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n+2708)))
	g = o - ah
	goto b
w:
	K = J
	goto x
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
	Fn5245(m, 16794901, 17018182)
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
	Fn4467(m, P, 16891482)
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
	Fn4007(m, d)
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
	D = Fn793(m, ac)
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
	b = Fn5197(m, ai, 36)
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
	ad = Fn9534(m, D, 16943626)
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
func Fn489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, J, g, o, K, e, p, L, N, c, f, q, O, P, Q int32
	var k, r, s, R, S, t, u, h, T, U, v, w, l, i, x, y int32
	var V, W, z, X, A, Y, B, Z, C, j, D, E, aa, F, n, G int32
	var H, d int32
	_ = U
	I = m.G0
	b = I - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0+2752)))
	if J != 0 {
		goto f
	}
	d = 0
a:
	m.G0 = b + 32
	return d
f:
	g = base.I32_extend8_s(l1)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	o = b + 16
	K = m.G0
	e = K - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	p = e + 12
	Fn3245(m, p)
	a = m.M
	L = Fn3325(m, p, 16990233, o)
	a = m.M
	if -1 < L {
		goto g
	}
	Fn3249(m, e+12)
	a = m.M
	c = 0
h:
	m.G0 = e + 48
	if c == 0 {
		d = -1
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k == f {
		goto i
	}
	r = k + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto j
	}
i:
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, R, 16841522)
	a = m.M
	l = -1
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < l {
		goto k
	}
	if 1073741823 < i {
		goto d
	}
	x = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if z == y {
		A = y
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = X
l:
	Y = Fn4470(m, A, V)
	a = m.M
	if Y != 0 {
		goto m
	}
	d = -1
	goto a
g:
	N = Fn3264(m, e+12)
	a = m.M
	c = N
	goto h
j:
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn5068(m, s+5576)
	a = m.M
	if q != 0 {
		goto n
	}
	t = S
o:
	u = 0
	h = Fn3704(m, k, t, c, O, P, Q, f, u, u)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = Fn5071(m, T+5576)
	a = m.M
	if h != 0 {
		goto p
	}
	l = -1
	goto c
n:
	t = q
	goto o
p:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	l = 0
	goto c
k:
	if 1073741823 < i {
		d = f
		goto a
	}
	H = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		d = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = f
	goto a
m:
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Z + 88
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if j == B {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aa = m.G0
	F = 16
	n = aa - F
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	G = -1
	Fn485(m, l0, 16990367, G, G, b)
	a = m.M
	m.G0 = n + F
	d = 67
	goto a
}
func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, d, e, f, g, h, i, q, j, k, l, r, n, s int32
	var t, u, v, w, c int32
	_ = w
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+l2)))
	if e == 0 {
		goto a
	}
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if f != 19620436 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = h
	if h != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
a:
	i = Fn540(m, l0, l1, l3)
	a = m.M
	if i != 19620436 {
		c = i
		goto b
	}
	q = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = k
	if k != 0 {
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
c:
	l = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = 12
	s = *(*int32)(unsafe.Add(a, uint32(r+n)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	u = *(*int32)(unsafe.Add(a, uint32(t+n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = Fn4454(m, v, 17025835, b)
	a = m.M
	c = q
b:
	m.G0 = b + 16
	return c
}
func Fn591(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, f, j, x, k, y, z, e, l, n, o, p, q, g, r int32
	var A, s, B, h, C, D, E, F, c, G, t, i, H, I, u, v int32
	var d int32
	_, _ = F, I
	w = m.G0
	b = w - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(f+108)))
	if j != 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if x&32 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if k == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if y == 0 {
		goto b
	}
	z = Fn580(m, l0)
	a = m.M
	if z != 0 {
		goto e
	}
	Fn4503(m, 16937568, 23)
	a = m.M
	h = 0
c:
	d = h
a:
	m.G0 = b + 32
	return d
d:
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c != 0 {
		goto f
	}
	d = 0
	goto a
b:
	C = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4454(m, E, 16903733, b)
	a = m.M
	d = D
	goto a
e:
	e = Fn4588(m, 19607328)
	a = m.M
	if e == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
g:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = e + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = e + -4
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | A&3
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l0
	s = n + 3824
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	h = e
	goto c
f:
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, uint32(G+112)))
	if t == 0 {
		goto h
	}
	if t != 51 {
		d = c
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16951649, b+16)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		d = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		d = i
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = i
	goto a
}
func Fn805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, j, C, k, g, h, D, l, E, n, o, b, p, F, G, H int32
	var I, c, q, i, r, s, t, u, v, J, d, K, L, N, O, P int32
	var e, w, Q, x, y, z, f, A int32
	if !(-1 < l1) {
		B = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, B, 16984571)
		a = m.M
		return -1
	}
	j = l0 + 260
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 <= C {
		goto b
	}
	k = 256
	g = l0 + k
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		l = k
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	l = D
e:
	if l1 <= l {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if E == 0 {
		b = l1
		goto f
	}
	n = int32(uint32(l1) >> 2)
	if uint32(n^2147483647) < uint32(l1) {
		goto g
	}
	o = n
h:
	b = o + l1
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if h == 0 {
		goto i
	}
	if p == 0 {
		goto j
	}
	F = Fn674(m, h, b)
	a = m.M
	if F != 0 {
		return -1
	}
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	return 0
g:
	o = 0
	goto h
i:
	if p == 0 {
		goto k
	}
	if -1 < b {
		goto l
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, I, 16883941)
	a = m.M
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	if d != 0 {
		goto m
	}
	return -1
j:
	G = Fn816(m, g, b)
	a = m.M
	if G == 0 {
		goto b
	}
	return -1
d:
	base.MemoryCopy(m, A, l0, int32(256))
	goto b
k:
	if -1 < b {
		goto n
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, N, 16883995)
	a = m.M
	f = L
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if f != 0 {
		goto o
	}
	return -1
l:
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	i = Fn770(m, q, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+28))) = i
	if i != 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 1073741823 {
		goto q
	}
	d = 0
	goto a
p:
	t = 16
	u = i + t
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	*(*int32)(unsafe.Add(a, uint32(c+t))) = u
	v = 8
	J = *(*int32)(unsafe.Add(a, uint32(i+v)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = J
	*(*int32)(unsafe.Add(a, uint32(c+v))) = b
	d = c
	goto a
q:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		d = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	A = K
	goto d
n:
	if b == 0 {
		f = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, P, 16905618)
		a = m.M
		f = O
		goto c
	}
	e = Fn2589(m, b+17)
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = w + 1
s:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b+16))) = uint8(Q)
	y = e
t:
	z = y
u:
	f = z
	goto c
r:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		y = x
		goto t
	}
	z = 0
	goto u
o:
	A = f + 16
	goto d
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, f, N, i, p, q, r, s, O, j, t, g, u, v, d int32
	var w, x, y, P, k, z, h, A, B, e, C, D, Q, E, F, l int32
	var G, H, R, I, n, J, S, K, o, c int32
	L = m.G0
	b = L - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if l2 != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if N != 0 {
		c = 0
		goto a
	}
h:
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	q = 16
	r = b + q
	s = 0
	O = m.G0
	j = O - q
	m.G0 = j
	t = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	if g == s {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	d = Fn3324(m, 16854222, r)
	a = m.M
	if d == 0 {
		goto c
	}
	Fn4458(m, l0, p, d)
	a = m.M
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
c:
	m.G0 = j + 16
	c = i
a:
	m.G0 = b + 64
	return c
g:
	if f == 0 {
		c = l2
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Q == 0 {
		c = l2
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, l2)
	a = m.M
f:
	l = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == l {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	H = b + 48
	R = m.G0
	I = 16
	n = R - I
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	Fn4490(m, l0, G, 16794399, H)
	a = m.M
	m.G0 = n + I
	c = l
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	y = 0
	P = m.G0
	k = P - 16
	m.G0 = k
	z = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	if h == y {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	e = Fn3324(m, 16854176, b)
	a = m.M
	if e == 0 {
		goto e
	}
	Fn4458(m, l0, p, e)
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
	m.G0 = k + 16
	c = i
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	J = b + 32
	S = m.G0
	K = 16
	o = S - K
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	Fn4490(m, l0, G, 16794356, J)
	a = m.M
	m.G0 = o + K
	c = l
	goto a
}
func Fn888(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, b, e, p, B, C, q, i, D, j, c, g, E, k, F int32
	var G, l, r, h, s, t, f, u, v, H, w, x, I, J, n, y int32
	var K, o, d int32
	z = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if B&8 == z {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if q != 0 {
		goto f
	}
e:
	i = 0
	D = Fn889(m, e, l0, i, i, i)
	a = m.M
	d = D
a:
	m.G0 = b + 32
	return d
f:
	j = 0
	c = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, j, j)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if c != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 0 {
		d = 0
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	k = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = m.G0
	l = G - 16
	m.G0 = l
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	if h == k {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	f = Fn3324(m, 16854222, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4458(m, e, F, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	m.G0 = l + 16
	d = k
	goto a
g:
	if g == 0 {
		d = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	n = 16
	y = b + n
	K = m.G0
	o = K - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	Fn4490(m, e, J, 16794399, y)
	a = m.M
	m.G0 = o + n
	d = I
	goto a
}
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn889(m, e, l0, l1, l2&2147483647, l3)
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
	D = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2323(m, h)
	a = m.M
b:
	f = Fn3324(m, 16854222, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4458(m, e, D, f)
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
	Fn2323(m, f)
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
	Fn2323(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	k = 16
	w = b + k
	I = m.G0
	l = I - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = w
	Fn4490(m, e, H, 16794399, w)
	a = m.M
	m.G0 = l + k
	d = G
	goto a
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, o, z, A, p, h, B, i, c, f, C, j, D, E, k int32
	var q, g, r, s, e, t, u, F, v, w, G, H, l, x, I, n int32
	var d int32
	y = m.G0
	b = y - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+85))))
	if z&8 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(o+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	if p != 0 {
		goto f
	}
e:
	h = 0
	B = Fn889(m, l0, l1, h, h, h)
	a = m.M
	d = B
a:
	m.G0 = b + 32
	return d
f:
	i = 0
	c = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, i, i, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if c != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if C != 0 {
		d = 0
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = m.G0
	k = E - 16
	m.G0 = k
	q = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	if g == j {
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
	e = Fn3324(m, 16854222, b)
	a = m.M
	if e == 0 {
		goto c
	}
	Fn4458(m, l0, D, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	m.G0 = k + 16
	d = j
	goto a
g:
	if f == 0 {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if F == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	l = 16
	x = b + l
	I = m.G0
	n = I - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	Fn4490(m, l0, H, 16794399, x)
	a = m.M
	m.G0 = n + l
	d = G
	goto a
}
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16937512
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 68
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		E = *(*int32)(unsafe.Add(a, _consts[10]))
		F = Fn4459(m, D, E, 16855515, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if f == j {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = H + -1
	Fn2386(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | L&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 224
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
	k = 19577000
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if g&4 == l {
		q = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, uint32(o+16)))
	J = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = I + J
	q = n + p<<2 + (p+3)&-4 + 4
g:
	c = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = r + 1
h:
	Fn2386(m, c)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if K&4 == 0 {
		goto a
	}
	Fn2054(m, c, k)
	a = m.M
a:
	if c == 0 {
		A = j
		goto f
	}
	b = c
	goto c
}
func Fn958(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, t, b, i, u, j, v, k, l, w, n, e, x, y, o, p int32
	var z, A, c, q, B, C, f, g, r, s, d int32
	h = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	i = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn2340(m, j, 19702692, b+i)
	a = m.M
	if v < h {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		e = k
		goto c
	}
	l = 0
	w = Fn2340(m, j, 19702160, b+12)
	a = m.M
	if w < l {
		d = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto b
	}
	e = n
c:
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if y&16 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	A = m.G0
	c = A - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	q = c + 12
	Fn3245(m, q)
	a = m.M
	B = Fn3325(m, q, 16979816, b)
	a = m.M
	if -1 < B {
		goto d
	}
	Fn3249(m, c+12)
	a = m.M
	f = 0
e:
	m.G0 = c + 48
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		d = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = f
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		d = f
		goto a
	}
	Fn2323(m, g)
	a = m.M
	d = f
a:
	m.G0 = b + 16
	return d
d:
	C = Fn3264(m, c+12)
	a = m.M
	f = C
	goto e
}
func Fn968(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, u, v, w, j, e, x, y, z, k, A, B, l, f, C int32
	var D, E, n, F, g, G, H, o, p, I, J, c, q, K, L, h int32
	var i, r, s, d int32
	_, _, _, _ = v, z, A, E
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 19577304 {
		goto c
	}
	v = 0
	w = m.G0
	j = 16
	e = w - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16937512
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 361
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = Fn4459(m, x, y, 16855515, e)
	a = m.M
	m.G0 = e + j
d:
	A = 0
	B = m.G0
	l = 16
	f = B - l
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16937512
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 476
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = Fn4459(m, C, D, 16855515, f)
	a = m.M
	m.G0 = f + l
	d = 0
a:
	m.G0 = b + 16
	return d
e:
	n = 0
	F = Fn2340(m, k, 19702160, b+12)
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
	Fn2323(m, g)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	J = m.G0
	c = J - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	q = c + 12
	Fn3245(m, q)
	a = m.M
	K = Fn3325(m, q, 16978735, b)
	a = m.M
	if -1 < K {
		goto f
	}
	Fn3249(m, c+12)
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
	Fn2323(m, i)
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
	L = Fn3264(m, c+12)
	a = m.M
	h = L
	goto g
}
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, C, D, d, h, E, F, G, H, I, e, i, j, J, c int32
	var K, L, k, N, O, l, n, f, o, p, P, Q, q, r, b, s int32
	var R, t, u, v, w, x, g, y, S, z, T int32
	_ = I
	if l0 == 19577304 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	A = 148
	B = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	if B == C {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 1 {
		goto d
	}
	j = 1
	J = Fn4626(m, 16919861, i, j, j)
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
	if E == 19611248 {
		goto g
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16919861
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16804505, d)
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
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, O, 16904241)
		a = m.M
		return N
	}
	l = 19577304
	n = 0
	f = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	if f&4 == n {
		r = o
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	P = *(*int32)(unsafe.Add(a, uint32(p+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = P + Q
	r = o + q<<2 + (q+3)&-4 + 4
j:
	b = Fn4589(m, r, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = s + 1
k:
	Fn2386(m, b)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if R&4 == 0 {
		goto e
	}
	Fn2054(m, b, l)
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
	u = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn1274(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = Fn1194(m, l0, f, l1, 1, e+8)
	a = m.M
	if V < w {
		n = w
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != 0 {
		goto k
	}
	c = 19619644
l:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != 0 {
		goto m
	}
	d = 19619644
n:
	W = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if h == W {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = Y + -1
	Fn2386(m, h)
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
	E = *(*int32)(unsafe.Add(a, _consts[9]))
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
	if p != 19637168 {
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
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, U, 17005392)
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
	z = Fn4590(m, 19637168, 2)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
	a = m.M
	i = k
	goto a
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, s, t, b, i, c, u, d, j, v, e, k, l, f, n int32
	var w, o, g, p, q int32
	h = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	t = Fn2818(m, l0, l3+s+h)
	a = m.M
	if t != 0 {
		q = h
		goto b
	}
	if l3 < 1 {
		goto a
	}
	if l3 == 1 {
		n = 0
		goto c
	}
	b = l1<<2 + 20
	i = 0
	c = l2
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(u+b+-4))) = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
f:
	*(*int32)(unsafe.Add(a, uint32(v+b))) = e
	l = 8
	f = i + 2
	if l3&2147483646 != f {
		b = b + l
		i = f
		c = c + l
		goto d
	}
	if l3&1 == 0 {
		goto a
	}
	n = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n << 2
	g = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
g:
	*(*int32)(unsafe.Add(a, uint32(w+l1<<2+o+16))) = g
a:
	q = l3 + l1
b:
	return q
}
func Fn1324(m *base.Module, l0 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	l = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x & 1
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if y == f {
	} else {
		Fn3649(m, l0)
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
				Fn2323(m, d)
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
func Fn1410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, N, O, P, p, e, q, b, r, f, s, t, u, v, i int32
	var w, g, h, Q, R, x, y, j, z, A, S, T, B, C, d, D int32
	var U, c, E, F, V, G, H, I, J, k, K, W, L, X, l int32
	n = 0
	o = l0 + 32
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N == n {
		goto g
	}
	i = 0
b:
	if i != 0 {
		l = n
		goto c
	}
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if h == w {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = R + -1
	Fn2386(m, h)
	a = m.M
	c = h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
	if l1 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
d:
	V = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	K = c + -4
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | W&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = V
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l1
	L = G + 3824
	X = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	l = c
c:
	return l
g:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	P = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(p+132)))
	if e == P {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = e
k:
	b = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if b == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
m:
	f = Fn903(m, b, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if f != 0 {
		goto n
	}
	i = 1
	goto b
a:
	i = 0
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
h:
	x = 19602304
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	if j&4 == y {
		C = z
		goto o
	}
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	S = *(*int32)(unsafe.Add(a, uint32(A+16)))
	T = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = S + T
	C = z + B<<2 + (B+3)&-4 + 4
o:
	d = Fn4589(m, C, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != y))<<3)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = x
	D = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = D + 1
p:
	Fn2386(m, d)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if U&4 == 0 {
		goto f
	}
	Fn2054(m, d, x)
	a = m.M
f:
	if d == 0 {
		l = w
		goto c
	}
	c = d
	goto i
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, b, s, t, d, h, i, j, e, k, l, n, o, g, p int32
	var q, c int32
	if l1 == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, r, 16902401)
		a = m.M
		return -1
	}
	f = -1
	b = Fn2349(m, l1, 19724252)
	a = m.M
	if b == 0 {
		c = f
		goto a
	}
	if l2&1 == 0 {
		goto d
	}
	s = Fn2333(m, l0)
	a = m.M
	d = s
e:
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		c = f
		goto a
	}
	i = -1
	j = h + i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
a:
	return c
d:
	t = Fn2334(m, l0)
	a = m.M
	d = t
	goto e
f:
	e = Fn903(m, b, d)
	a = m.M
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
	if e == 0 {
		c = f
		goto a
	}
	g = 0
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
	Fn2323(m, e)
	a = m.M
	c = g
	goto a
}
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 19619644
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ac, 16900702)
	a = m.M
	x = ab
j:
	m.G0 = i + 16
	if x == 0 {
		e = q
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = Fn3380(m, af, b+8)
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
	ak = Fn4657(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = al
	s = Fn9189(m, aj, E, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn4658(m, ak)
	a = m.M
	if -1 < s {
		goto f
	}
	if H != 27 {
		goto f
	}
	am = Fn7545(m)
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
	Fn2323(m, f)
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
	Fn2323(m, l)
	a = m.M
c:
	e = 19619644
	goto a
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = Fn4600(m, l1, l1+16, ad, 16947242, i+12, 0)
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
	Fn2323(m, j)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn3356(m, ai, 0, 16913536)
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
	ao = Fn4497(m, an)
	a = m.M
	I = H
	goto n
q:
	if 1029 < uint32(c+5) {
		goto r
	}
	h = c<<4 + 19674560
b:
	e = h
	goto a
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	at = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if o == at {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = av + -1
	Fn2386(m, o)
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
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	ax = Fn4493(m)
	a = m.M
	h = 0
	goto b
t:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		aw = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Q + 1
w:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto u
v:
	T = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = U + 1
x:
	Fn2386(m, d)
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
func Fn1504(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, r, K, f, L, h, i, N, O, s, d, t, l, u, v int32
	var w, j, P, Q, n, x, y, z, A, B, C, o, D, R, E, S int32
	var c, F, T, U, V, g, W, X, Y, Z, p, aa, q, G, e, H int32
	var I, k int32
	_, _ = V, Z
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	r = 1
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 32
	L = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	if i == L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38]))) = O + -1
	Fn2386(m, i)
	a = m.M
	d = i
e:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	t = r
	l = d + 16
	u = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v + 4
	w = 1
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	if u&w != 0 {
		n = w
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	n = int32(uint32(Q&64) >> 6)
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = j
	y = t + -1
	if y != 0 {
		t = y
		l = l + 4
		u = n
		goto f
	}
	if n == 0 {
		c = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	o = d + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	D = d + -4
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | R&3
	E = z + 3824
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	c = d
c:
	m.G0 = f + 16
	if c != 0 {
		goto i
	}
	k = 0
a:
	m.G0 = b + 48
	return k
i:
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if F == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4454(m, U, 16914178, b+16)
	a = m.M
	e = T
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		k = e
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		k = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	k = e
	goto a
k:
	c = 0
	goto c
d:
	s = Fn4590(m, 19637168, r)
	a = m.M
	if s != 0 {
		d = s
		goto e
	}
	goto k
j:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W != 19605132 {
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[8]))
		Z = Fn4454(m, Y, 16953367, b)
		a = m.M
		e = X
		goto b
	}
	p = 0
	aa = *(*int32)(unsafe.Add(a, _consts[39]))
	q = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, 19604592, p)
	a = m.M
	if q == p {
		e = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
l:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = g
	e = q
	goto b
}
func Fn1538(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, z, A, q, d, j, B, C, D, r, k, s, t, l, e, n int32
	var o, E, F, b, G, u, H, p, v, w, f, c, I, g, h, x int32
	var y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(i+12)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	q = A & -2
	d = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if d != 0 {
		goto f
	}
	k = 0
g:
	s = q + 48
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 1 {
		y = k
		goto h
	}
	l = 40
	e = k
	n = t
	o = 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(i+12)))
	F = *(*int32)(unsafe.Add(a, uint32(E+l)))
	b = F & -2
	if b == 0 {
		g = e
		h = n
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(q+76)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(G+o+16))))
	if u == 128 {
		goto j
	}
	if u&64 == 0 {
		goto d
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 19576648 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if p == 0 {
		g = e
		h = n
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v < 1073741824 {
		f = p
		c = v
		goto e
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	g = e + 1
	h = I
c:
	x = o + 1
	if x < h {
		l = l + 4
		e = g
		n = h
		o = x
		goto i
	}
	y = g
h:
	return y
f:
	if d == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if j == 19614240 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if B&536870912 != 0 {
		goto b
	}
	C = Fn2866(m, j, 19614240)
	a = m.M
	if C != 0 {
		goto b
	}
k:
	Fn4503(m, 16937485, 4611)
	a = m.M
	r = -1
l:
	k = r
	goto g
b:
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	r = D
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 1
	if 1073741822 < c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	if c != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	f = b
	c = w
	goto e
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, T, 16804829)
	a = m.M
	f = S
a:
	m.G0 = b + 16
	return f
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 2 {
		g = 19619644
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = U
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	t = Fn1534(m, s, c, 1, b+12)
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
	if p == 19614240 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if W&536870912 != 0 {
		goto c
	}
	X = Fn2866(m, p, 19614240)
	a = m.M
	if X != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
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
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
	af = Fn4454(m, ae, 16928826, b)
	a = m.M
b:
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == l {
		K = l
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
m:
	aj = Fn4470(m, K, ag)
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
	Fn2323(m, n)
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
	if Y != 19646544 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if u != -1 {
		D = u
		goto h
	}
o:
	v = Fn2347(m, c)
	a = m.M
	if v != -1 {
		D = v
		goto h
	}
	e = Fn4477(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if Z == w {
		goto p
	}
	Fn4456(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	q = -1
	goto g
h:
	ad = Fn1934(m, i, c, D, d+12)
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
	if x != 19614240 {
		goto r
	}
	z = 17017318
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ac = Fn4454(m, A, z, d)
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
	Fn2323(m, e)
	a = m.M
	goto e
r:
	aa = Fn2866(m, x, 19614240)
	a = m.M
	if aa != 0 {
		goto t
	}
	y = 17017359
u:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	z = y
	A = ab
	goto s
t:
	y = 17017318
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
func Fn1582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, e, b, r, s, t, u, v, f, g, h, c, i, d int32
	var j, k, l, n, w int32
	_, _ = p, t
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o != 19605664 {
		p = 0
		q = m.G0
		e = 16
		b = q - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937876
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 599
		r = *(*int32)(unsafe.Add(a, _consts[1]))
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = Fn4459(m, r, s, 16855515, b)
		a = m.M
		m.G0 = b + e
		return -1
	}
	if l1 == 19619644 {
		g = 0
		goto d
	}
	if l1 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&32 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
e:
	g = l1
d:
	h = l0 + 56
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	i = l0 + 60
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	if d == 0 {
		goto b
	}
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
	return 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, w, 16810597)
	a = m.M
	return -1
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if aC == 19611248 {
		goto l
	}
	Fn4503(m, 16938006, 2949)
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
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aL, 16900653)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16919849
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = Fn4454(m, aF, 16804505, l)
	a = m.M
	n = aE
	goto c
n:
	h = 0
	b = Fn2863(m, l0, h)
	a = m.M
	if b == h {
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aX&64 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aM = Fn4626(m, 16919849, i, L, L)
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
	Fn2323(m, k)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	ai = 19702064
	a1 = Fn2340(m, q, ai, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 0 {
		r = a1
		goto e
	}
	B = Fn2355(m, b, ai, aj)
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
	Fn2323(m, C)
	a = m.M
	r = B
e:
	D = -1
	if r < 0 {
		v = D
		goto f
	}
	am = 19702160
	a2 = Fn2340(m, q, am, c+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		s = a2
		goto g
	}
	E = Fn2355(m, b, am, an)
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
	Fn2323(m, F)
	a = m.M
	s = E
g:
	if s < 0 {
		v = D
		goto f
	}
	aq = 19702692
	a3 = Fn2340(m, q, aq, c+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		t = a3
		goto h
	}
	G = Fn2355(m, b, aq, ar)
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
	Fn2323(m, H)
	a = m.M
	t = G
h:
	if t < 0 {
		v = D
		goto f
	}
	au = 19700160
	a4 = Fn2340(m, q, au, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		u = a4
		goto i
	}
	I = Fn2355(m, b, au, av)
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
	Fn2323(m, J)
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
	Fn2323(m, b)
	a = m.M
	e = h
	goto a
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if aC == 19611248 {
		goto l
	}
	Fn4503(m, 16938006, 2949)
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
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aL, 16900653)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 16919876
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = Fn4454(m, aF, 16804505, l)
	a = m.M
	n = aE
	goto c
n:
	h = 0
	b = Fn2863(m, l0, h)
	a = m.M
	if b == h {
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aX&64 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aM = Fn4626(m, 16919876, i, L, L)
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
	Fn2323(m, k)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = m.G0
	c = a0 - 16
	m.G0 = c
	ai = 19702064
	a1 = Fn2340(m, q, ai, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj == 0 {
		r = a1
		goto e
	}
	B = Fn2355(m, b, ai, aj)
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
	Fn2323(m, C)
	a = m.M
	r = B
e:
	D = -1
	if r < 0 {
		v = D
		goto f
	}
	am = 19702160
	a2 = Fn2340(m, q, am, c+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an == 0 {
		s = a2
		goto g
	}
	E = Fn2355(m, b, am, an)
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
	Fn2323(m, F)
	a = m.M
	s = E
g:
	if s < 0 {
		v = D
		goto f
	}
	aq = 19702692
	a3 = Fn2340(m, q, aq, c+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		t = a3
		goto h
	}
	G = Fn2355(m, b, aq, ar)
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
	Fn2323(m, H)
	a = m.M
	t = G
h:
	if t < 0 {
		v = D
		goto f
	}
	au = 19700160
	a4 = Fn2340(m, q, au, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av == 0 {
		u = a4
		goto i
	}
	I = Fn2355(m, b, au, av)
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
	Fn2323(m, J)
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
	Fn2323(m, b)
	a = m.M
	e = h
	goto a
}
func Fn1663(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, e, r, b, h, s, t, u, d, g, i, j, v, k, l int32
	var w, x, n, o, p, c int32
	_ = x
	f = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn1359(m, r)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	s = *(*int32)(unsafe.Add(a, uint32(h+112)))
	if s == 0 {
		goto d
	}
	c = b
a:
	m.G0 = e + 16
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(h+40)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	d = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto e
	}
	if 1073741823 < g {
		c = f
		goto a
	}
	i = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i == 0 {
		p = b
		goto b
	}
	c = f
	goto a
b:
	Fn2323(m, p)
	a = m.M
	c = 0
	goto a
e:
	if 1073741823 < g {
		goto c
	}
	j = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = *(*int32)(unsafe.Add(a, uint32(v+112)))
	if base.B2i32(k != 0)&base.B2i32(k != 51) != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	l = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn4454(m, w, 16953673, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		c = l
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		c = l
		goto a
	}
	p = d
	goto b
}
func Fn1704(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, A, B, i, j, f, k, l, C, D, n, o, c, p int32
	var E, b, F, q, r, s, t, g, u, G, v, H, w, x, y, I int32
	var J, z int32
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if e == h {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = B + -1
	Fn2386(m, e)
	a = m.M
	b = e
e:
	F = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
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
	w = Fn2579(m, l0<<2)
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
	Fn2323(m, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = Fn1228(m, I)
	a = m.M
	return J
b:
	return z
d:
	i = 19608672
	j = 0
	f = *(*int32)(unsafe.Add(a, _consts[42]))
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if f&4 == j {
		o = k
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	C = *(*int32)(unsafe.Add(a, uint32(l+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = C + D
	o = k + n<<2 + (n+3)&-4 + 4
h:
	c = Fn4589(m, o, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != j))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = i
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = p + 1
i:
	Fn2386(m, c)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if E&4 == 0 {
		goto c
	}
	Fn2054(m, c, i)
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
func Fn1759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, i, l, B, C, n, D, g, c, o, E, j, p, q, F int32
	var G, H, I, r, J, K, L, e, s, t, b, u, N, v, O, w int32
	var P, Q, R, S, T, U, x, k, y, V, W, X, Y, h, z, d int32
	_, _ = L, U
	A = m.G0
	f = A - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if l == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+132)))
	if B == 0 {
		goto d
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[47]))
	D = m.G0
	g = D - 16
	m.G0 = g
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto f
	}
	b = -1
c:
	m.G0 = g + 16
	if b != -1 {
		goto g
	}
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if v == u {
		w = u
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = O
h:
	if w != 0 {
		d = C
		goto a
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = x + b
	y = x
j:
	if uint32(k) < uint32(y) {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[47]))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, X, W, 19697728)
	a = m.M
	d = V
a:
	m.G0 = f + 16
	return d
d:
	if i != 19636064 {
		goto l
	}
	Q = Fn1733(m, l0, l1)
	a = m.M
	d = Q
	goto a
g:
	if b < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = b
	y = P
	goto j
f:
	o = Fn1792(m, c)
	a = m.M
	if o != -1 {
		e = o
		goto e
	}
	E = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if p == E {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4470(m, q, G)
	a = m.M
	if H == F {
		goto b
	}
	Fn4460(m, j)
	a = m.M
	if n != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if I&3 == 2 {
		goto n
	}
	r = 2147483647
o:
	e = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		b = e
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		b = e
		goto c
	}
	Fn2323(m, c)
	a = m.M
	b = e
	goto c
b:
	e = -1
	goto e
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = Fn4459(m, j, n, 16846570, g)
	a = m.M
	goto b
n:
	r = -2147483648
	goto o
l:
	R = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	U = Fn4454(m, T, 16825099, f)
	a = m.M
	d = S
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(Y+k<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	d = h
	goto a
}
func Fn1786(m *base.Module, l0 int64) int32 {
	a := m.M
	var t, f, g, u, v, c, w, x, o, h, p, b, y, z, A, B int32
	var i, j, C, D, q, d, E, r, k, e, l int32
	var n, s int64
	_, _, _ = x, A, E
	if !(1024 < uint64(l0)) {
		return base.I32_wrap_i64(l0)<<4 + 19674560
	}
	if 1073741823 < uint64(l0) {
		goto c
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if g == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = v + -1
	Fn2386(m, g)
	a = m.M
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = base.I32_wrap_i64(l0)
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	return h
c:
	if uint64(l0) < 1152921504606846976 {
		goto f
	}
	b = 3
g:
	if b < 536870909 {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, z, 16845704)
	a = m.M
	e = y
a:
	if e != 0 {
		goto i
	}
	return 0
d:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		x = Fn1228(m, w)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = o + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto e
i:
	n = l0
	l = e + 12
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(n) & 1073741823
	s = int64(uint64(n) >> 30)
	if s != 0 {
		n = s
		l = l + 4
		goto k
	}
	return e
f:
	b = 2
	goto g
h:
	A = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto b
	}
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if j == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = D + -1
	Fn2386(m, j)
	a = m.M
	k = j
l:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b<<3 | base.B2i32(b == 0)
	e = k
	goto a
b:
	if 1 < uint32(b) {
		goto m
	}
	q = 1
n:
	d = Fn2589(m, q<<2+12)
	a = m.M
	if d == 0 {
		E = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = r + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	k = d
	goto l
m:
	q = b
	goto n
}
func Fn1789(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(c))) = 16937622
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 604
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		z = *(*int32)(unsafe.Add(a, _consts[10]))
		A = Fn4459(m, y, z, 16855515, c)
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
	k = Fn509(m, l0)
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
	Fn2323(m, b)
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
func Fn1843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, r, j, k, s, t, u, v, e, f, w, x, c, l, g int32
	var n, y, o, p, q, h int32
	var b int64
	_ = y
	d = 1
	i = 8
	r = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = 3
	k = 12
	s = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	b = base.I64_extend_i32_s((d-r&j)*s) + base.I64_extend_i32_s((d-t&j)*u)
	if !(1029 < uint64(b+5)) {
		return base.I32_wrap_i64(b)<<4 + 19674561
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = x + -1
	Fn2386(m, f)
	a = m.M
	g = f
c:
	n = 8
	y = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(g+n))) = o
	p = base.I32_wrap_i64(b)
	if b < 0 {
		goto f
	}
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	h = g
a:
	return h
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = l + 1
h:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto c
d:
	o = 10
	goto e
f:
	q = 0 - p
	goto g
}
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, r, j, k, s, t, u, v, e, f, w, x, c, l, g int32
	var n, y, o, p, q, h int32
	var b int64
	_ = y
	d = 1
	i = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = 3
	k = 12
	s = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	t = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	b = base.I64_extend_i32_s((d-r&j)*s) - base.I64_extend_i32_s((d-t&j)*u)
	if !(1029 < uint64(b+5)) {
		return base.I32_wrap_i64(b)<<4 + 19674561
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = x + -1
	Fn2386(m, f)
	a = m.M
	g = f
c:
	n = 8
	y = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(g+n))) = o
	p = base.I32_wrap_i64(b)
	if b < 0 {
		goto f
	}
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	h = g
a:
	return h
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = l + 1
h:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto c
d:
	o = 10
	goto e
f:
	q = 0 - p
	goto g
}
func Fn1845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, r, j, k, s, t, u, v, e, f, w, x, c, l, g int32
	var n, y, o, p, q, h int32
	var b int64
	_ = y
	d = 1
	i = 8
	r = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = 3
	k = 12
	s = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	b = base.I64_extend_i32_s((d-r&j)*s) * base.I64_extend_i32_s((d-t&j)*u)
	if !(1029 < uint64(b+5)) {
		return base.I32_wrap_i64(b)<<4 + 19674561
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = x + -1
	Fn2386(m, f)
	a = m.M
	g = f
c:
	n = 8
	y = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(g+n))) = o
	p = base.I32_wrap_i64(b)
	if b < 0 {
		goto f
	}
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = q
	h = g
a:
	return h
b:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = l + 1
h:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto c
d:
	o = 10
	goto e
f:
	q = 0 - p
	goto g
}
func Fn1850(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, A, T, U, l, n, V, W, h, X, B, o, u, C, D, v int32
	var p, w, i, c, Y, Z, aa, ab, q, r, ac, ad, E, j, ae, F int32
	var x, f, G, H, I, af, J, ag, K, d, ah, ai, aj, ak, s, t int32
	var al, am, L, k, an, N, y, g, O, P int32
	var e, Q, R, z, S int64
	_, _, _, _, _ = X, aa, ae, aj, an
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = b & 3
	if A != 2 {
		goto g
	}
	if 15 < uint32(b) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = 0 - base.I64_extend_i32_s(0-T)
	if 1029 < uint64(e+5) {
		goto i
	}
	i = base.I32_wrap_i64(e)<<4 + 19674560
a:
	return i
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if af != 19610276 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J <= 1073741823 {
		goto k
	}
	return l0
h:
	c = int32(uint32(b) >> 3)
	if c < 536870909 {
		goto l
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Z, 16845704)
	a = m.M
	f = Y
b:
	if f != 0 {
		goto m
	}
	return 0
i:
	if uint64(e+-1073741824) < 18446744071562067969 {
		goto n
	}
	U = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	if n == U {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))) = W + -1
	Fn2386(m, n)
	a = m.M
	o = n
p:
	u = base.I32_wrap_i64(e)
	C = u >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = u ^ C - C
	D = 8
	*(*int32)(unsafe.Add(a, uint32(o+D))) = int32(uint32(u)>>30)&2 | D
	i = o
	goto a
n:
	Q = e >> 63
	R = e ^ Q - Q
	if uint64(R) < 1152921504606846976 {
		goto q
	}
	v = 3
r:
	p = Fn1781(m, v)
	a = m.M
	if p != 0 {
		goto s
	}
	i = 0
	goto a
o:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		X = Fn4493(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = B + 1
t:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	o = h
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = v<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	w = p + 12
	z = R
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(z) & 1073741823
	S = int64(uint64(z) >> 30)
	if S != 0 {
		w = w + 4
		z = S
		goto u
	}
	i = p
	goto a
q:
	v = 2
	goto r
m:
	G = f + 8
	*(*int32)(unsafe.Add(a, uint32(G))) = b & -6
	H = c << 2
	if H == 0 {
		goto v
	}
	I = 12
	base.MemoryCopy(m, f+I, l0+I, H)
v:
	*(*int32)(unsafe.Add(a, uint32(G))) = b & -8
	return f
l:
	aa = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto c
	}
	ab = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	if r == ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = ad + -1
	Fn2386(m, r)
	a = m.M
	x = r
w:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = c<<3 | base.B2i32(c == 0)
	f = x
	goto b
c:
	if 1 < uint32(c) {
		goto x
	}
	E = 1
y:
	j = Fn2589(m, E<<2+12)
	a = m.M
	if j == 0 {
		ae = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = F + 1
z:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	x = j
	goto w
x:
	E = c
	goto y
j:
	if 15 < uint32(b) {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = ag * (1 - A)
	if uint32(K+-1025) < 4294966266 {
		goto d
	}
	return K<<4 + 19674560
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	return l0
d:
	d = int32(uint32(b) >> 3)
	if d < 536870909 {
		goto A
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ai, 16845704)
	a = m.M
	g = ah
e:
	if g == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b & -5
	O = d << 2
	if O == 0 {
		goto B
	}
	P = 12
	base.MemoryCopy(m, g+P, l0+P, O)
B:
	return g
A:
	aj = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto f
	}
	ak = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	if t == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35]))) = am + -1
	Fn2386(m, t)
	a = m.M
	y = t
C:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = d<<3 | base.B2i32(d == 0)
	g = y
	goto e
f:
	if 1 < uint32(d) {
		goto D
	}
	L = 1
E:
	k = Fn2589(m, L<<2+12)
	a = m.M
	if k == 0 {
		an = Fn4493(m)
		a = m.M
		g = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = N + 1
F:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	y = k
	goto C
D:
	L = d
	goto E
}
func Fn1874(m *base.Module, l0 int64) int32 {
	a := m.M
	var t, f, g, u, v, c, w, x, o, h, p, b, y, z, A, B int32
	var i, j, C, D, q, d, E, r, k, e, l int32
	var n, s int64
	_, _, _ = x, A, E
	if !(1024 < uint64(l0)) {
		return base.I32_wrap_i64(l0)<<4 + 19674560
	}
	if 1073741823 < uint64(l0) {
		goto c
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if g == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = v + -1
	Fn2386(m, g)
	a = m.M
	h = g
e:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = base.I32_wrap_i64(l0)
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = p
	return h
c:
	if uint64(l0) < 1152921504606846976 {
		goto f
	}
	b = 3
g:
	if b < 536870909 {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, z, 16845704)
	a = m.M
	e = y
a:
	if e != 0 {
		goto i
	}
	return 0
d:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		x = Fn1228(m, w)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = o + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto e
i:
	n = l0
	l = e + 12
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(n) & 1073741823
	s = int64(uint64(n) >> 30)
	if s != 0 {
		n = s
		l = l + 4
		goto k
	}
	return e
f:
	b = 2
	goto g
h:
	A = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto b
	}
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if j == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = D + -1
	Fn2386(m, j)
	a = m.M
	k = j
l:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = b<<3 | base.B2i32(b == 0)
	e = k
	goto a
b:
	if 1 < uint32(b) {
		goto m
	}
	q = 1
n:
	d = Fn2589(m, q<<2+12)
	a = m.M
	if d == 0 {
		E = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = r + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	k = d
	goto l
m:
	q = b
	goto n
}
func Fn1911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, k, l, c, b, C, D, n, o, p, q, E, r, F, s int32
	var e, t, f, u, v, w, x, G, H, y, g, z, h, d, I, A int32
	var B int32
	if l3 == 0 {
		goto a
	}
	i = 0
	if l3 == 1 {
		u = i
		v = i
		goto b
	}
	j = 0
	k = j
	l = j
	c = l2
	b = l0
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = C + k + D
	o = 1073741823
	*(*int32)(unsafe.Add(a, uint32(b))) = n & o
	p = 4
	q = b + p
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 30
	F = *(*int32)(unsafe.Add(a, uint32(c+p)))
	s = E + int32(uint32(n)>>(uint(r)%32)) + F
	*(*int32)(unsafe.Add(a, uint32(q))) = s & o
	e = int32(uint32(s) >> (uint(r) % 32))
	t = 8
	f = l + 2
	if l3&536870910 != f {
		k = e
		l = f
		c = c + t
		b = b + t
		goto c
	}
	if l3&1 == 0 {
		g = e
		goto d
	}
	u = e
	v = f
b:
	w = v << 2
	x = l0 + w
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	H = *(*int32)(unsafe.Add(a, uint32(l2+w)))
	y = G + u + H
	*(*int32)(unsafe.Add(a, uint32(x))) = y & 1073741823
	g = int32(uint32(y) >> 30)
d:
	if g == 0 {
		goto a
	}
	if l1 <= l3 {
		goto a
	}
	z = g
	h = l3 + 1
	d = l0 + l3<<2
e:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	A = I + z
	*(*int32)(unsafe.Add(a, uint32(d))) = A & 1073741823
	B = int32(uint32(A) >> 30)
	if B == 0 {
		goto a
	}
	if h < l1 {
		z = B
		h = h + 1
		d = d + 4
		goto e
	}
a:
	return
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, H, n, o, I, J, p, b, K, q, L, N, r, e, s int32
	var t, f, u, g, h, v, w, x, i, y, O, z, j, k, A, P int32
	var B, C, Q, D, l, E, F, R, d int32
	_ = Q
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H != 19646544 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n != -1 {
		F = n
		goto d
	}
f:
	o = Fn2347(m, l1)
	a = m.M
	if o != -1 {
		F = o
		goto d
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	p = J + 88
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == q {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	r = N + 88
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	if e == L {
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
	Fn2323(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = c + 16
	return d
d:
	R = Fn1934(m, l0, l1, F, l2)
	a = m.M
	d = R
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 19614240 {
		goto h
	}
	B = 17017318
	C = q
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Q = Fn4454(m, C, B, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = -1
		goto a
	}
	l = -1
	E = D + l
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = l
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = l
	goto a
h:
	u = 19614240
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
	A = 17017359
n:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	B = A
	C = P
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == u {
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
	A = 17017318
	goto n
}
func Fn1958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, i, j, g, p, c, k, e, q, d, l, h, f int32
	_ = q
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o != 19646544 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if i != -1 {
		g = i
		goto b
	}
e:
	j = Fn2347(m, l2)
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
	p = Fn1934(m, l0, l2, g, b+8)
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
	q = Fn1934(m, l1, l2, g, b+12)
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
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, u, X, Y, v, Z, k, aa, w, ab, ac, i, ad, x, l int32
	var n, y, z, A, o, B, ae, C, p, q, af, ag, ah, D, e, ai int32
	var aj, ak, b, E, F, al, f, am, G, H, d, an, I, J, ao, K int32
	var ap, L, N, aq, O, P, Q, R, S, r, T, s, ar, as, at, g int32
	var h, t, U, V, j int32
	_, _, _ = ag, ak, aq
	W = m.G0
	c = W - 16
	m.G0 = c
	u = Fn9540(m, l1)
	a = m.M
	if -1 < u {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Y, 16876201)
	a = m.M
	k = X
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		goto k
	}
	j = -1
b:
	m.G0 = c + 16
	return j
i:
	v = 0
	Z = Fn3308(m, l1, u, 1, v, v)
	a = m.M
	k = Z
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	w = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = Fn3312(m, aa, ab, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if ad&32 != 0 {
		goto l
	}
	if i == 19614240 {
		goto m
	}
	x = 19614240
	l = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if l != 0 {
		goto n
	}
	n = i
o:
	if n != x {
		goto p
	}
	q = 1
e:
	if q == 0 {
		goto q
	}
m:
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, af, 16789825)
	a = m.M
	h = -1
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		j = h
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		j = h
		goto b
	}
	Fn2323(m, t)
	a = m.M
	j = h
	goto b
l:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
r:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F + 1
s:
	al = m.G0
	f = al - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if am != 19646544 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G != -1 {
		s = G
		goto g
	}
t:
	H = Fn2347(m, b)
	a = m.M
	if H != -1 {
		s = H
		goto g
	}
	d = Fn4477(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == I {
		goto u
	}
	Fn4456(m, d)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < S {
		g = -1
		goto a
	}
	r = -1
	T = S + r
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	if T != 0 {
		g = r
		goto a
	}
	Fn2323(m, l2)
	a = m.M
	g = r
a:
	m.G0 = f + 16
	h = g
	goto f
q:
	ag = 0
	ah = m.G0
	D = 16
	e = ah - D
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2799
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = Fn4459(m, ai, aj, 16855515, e)
	a = m.M
	m.G0 = e + D
	h = -1
	goto f
d:
	q = p
	goto e
n:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto d
	}
	o = l + 16
	B = A
v:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if ae == x {
		goto w
	}
	C = B + -1
	if C == 0 {
		p = z
		goto d
	}
	o = o + 4
	B = C
	goto v
x:
	p = 0
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto o
	}
	goto x
w:
	q = 1
	goto e
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ar != 19614452 {
		goto y
	}
	as = Fn1961(m, l0, b, s, l2)
	a = m.M
	g = as
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J != 19614240 {
		goto z
	}
	L = 17017318
	N = I
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	aq = Fn4454(m, N, L, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
z:
	ao = Fn2866(m, J, 19614240)
	a = m.M
	if ao != 0 {
		goto B
	}
	K = 17017359
C:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	L = K
	N = ap
	goto A
B:
	K = 17017318
	goto C
y:
	at = Fn1962(m, l0, b, s, l2)
	a = m.M
	g = at
	goto a
}
func Fn2051(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, j, s, t, U, V, u, v, b, w, W, x, y, e int32
	var z, f, g, h, X, Y, A, B, C, k, D, E, c, Z, aa, ab int32
	var ac, F, G, H, I, l, J, ad, K, ae, i, n, L, N, O, P int32
	var Q, R, o, S, af, T, ag, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		return 19619644
	}
	q = 19611944
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[48]))
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	if j&4 == r {
		v = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	U = *(*int32)(unsafe.Add(a, uint32(t+16)))
	V = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = U + V
	v = s + u<<2 + (u+3)&-4 + 4
e:
	b = Fn4589(m, v, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != r))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = w + 1
f:
	Fn2386(m, b)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if W&4 == 0 {
		goto c
	}
	Fn2054(m, b, q)
	a = m.M
c:
	if b == 0 {
		return 0
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
g:
	y = 8
	*(*int32)(unsafe.Add(a, uint32(b+y))) = d
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = z
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	f = 19619644
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if h == e {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = Y + -1
	Fn2386(m, h)
	a = m.M
	c = h
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aa&64 != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+85))))
	if ac&64 == 0 {
		i = c
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = l
	J = c + -4
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ad&3
	K = F + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	n = c
k:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = n
	if n != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		p = e
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		p = e
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	n = i
	goto k
h:
	A = Fn4590(m, 19637168, 2)
	a = m.M
	if A != 0 {
		c = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < D {
		i = k
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = E
	if E != 0 {
		i = k
		goto a
	}
	Fn2323(m, f)
	a = m.M
	i = k
	goto a
b:
	return p
l:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	S = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | af&3
	T = O + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	p = b
	goto b
}
func Fn2055(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, aG, g, aH, d, G, H, aI, aJ, h, I, J, K, L, N, e int32
	var O, aK, i, aL, aM, aN, x, y, P, Q, R, z, S, aO, T, U int32
	var A, aP, j, k, aQ, aR, V, b, W, X, Y, Z, B, aa, aS, ab int32
	var aT, ac, aU, l, n, aV, aW, ad, ae, C, af, ag, aX, aY, ah, ai int32
	var f, aj, aZ, ak, D, a0, al, o, a1, p, am, q, an, ao, r, ap int32
	var aq, ar, s, as, t, at, au, u, av, aw, ax, a2, a3, v, ay, a4 int32
	var c, az, aA, aB, aC, aD, E, aE, a5, aF, a6, w int32
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(F+16)))
	g = l0 + aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aH == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(F+444)))
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	h = aI + aJ
	if h == 0 {
		A = G
		goto h
	}
	I = 3
	J = h & I
	K = 0
	if uint32(h+-1) < uint32(I) {
		P = K
		Q = K
		goto m
	}
	L = 0
	N = L
	e = g + 16
	O = L
n:
	aK = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	i = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	aM = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	x = N + base.B2i32(aK != i) + base.B2i32(aL != i) + base.B2i32(aM != i) + base.B2i32(aN != i)
	y = O + 4
	if h&-4 != y {
		N = x
		e = e + 16
		O = y
		goto n
	}
	if J == 0 {
		A = x
		goto h
	}
	P = x
	Q = y
m:
	R = P
	z = Q<<2 + g + 4
	S = J
o:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	T = R + base.B2i32(aO != 0)
	U = S + -1
	if U != 0 {
		R = T
		z = z + 4
		S = U
		goto o
	}
	A = T
h:
	aP = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if k == aP {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))) = aR + -1
	Fn2386(m, k)
	a = m.M
	b = k
q:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = b + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	aa = b + -4
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | aS&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = A
	ab = W + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = B
	ac = b
r:
	w = ac
i:
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = w
	return w
k:
	aU = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	if n == aU {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = aW + -1
	Fn2386(m, n)
	a = m.M
	c = n
t:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	E = c + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = E
	aE = c + -4
	a5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | a5&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = az
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = az
	aF = aA + 3824
	a6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = E
	w = c
	goto i
p:
	V = Fn4588(m, 19611248)
	a = m.M
	if V != 0 {
		b = V
		goto q
	}
	Fn1928(m, d)
	a = m.M
	ac = 0
	goto r
s:
	ad = 19611248
	ae = 0
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	if C&4 == ae {
		ai = af
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[57]))
	aX = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ah = aX + aY
	ai = af + ah<<2 + (ah+3)&-4 + 4
u:
	f = Fn4589(m, ai, (int32(uint32(C)>>14)&1+base.B2i32(C&24 != ae))<<3)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ad
	aj = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < aj {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = aj + 1
v:
	Fn2386(m, f)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aZ&4 == 0 {
		goto j
	}
	Fn2054(m, f, ad)
	a = m.M
j:
	if f != 0 {
		c = f
		goto t
	}
	ak = 19614452
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	if D < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = D + -1
	if D != 1 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	al = int32(1) << (uint(a0) % 32)
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if a1 == 0 {
		goto w
	}
	if o < 1 {
		goto b
	}
	p = int32(int64(al) + int64(int32(19614476)))
	am = o
x:
	q = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if q == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto c
	}
	Fn2323(m, q)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto d
	}
	Fn2323(m, r)
	a = m.M
d:
	ar = am + -1
	if ar != 0 {
		p = p + 8
		am = ar
		goto x
	}
b:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if a2 != 3 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if a3 != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65])))
	if 79 < uint32(ay) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, _consts[59])) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66]))) = ak
y:
	w = 0
	goto i
a:
	goto y
w:
	if o < 1 {
		goto b
	}
	s = int32(int64(al) + int64(int32(19614480)))
	as = o
z:
	t = *(*int32)(unsafe.Add(a, uint32(s+-4)))
	if t == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	if u == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	ax = as + -1
	if ax != 0 {
		s = s + 12
		as = ax
		goto z
	}
	goto b
e:
	Fn2582(m, ak)
	a = m.M
	goto a
}
func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, f, p, q, r, b, h, s, i, j, k, t, g, c, u int32
	var l, n, d int32
	_ = r
	o = m.G0
	e = o - 16
	m.G0 = e
	if l1 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f < 2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn4454(m, q, 17010156, e)
	a = m.M
	d = p
b:
	m.G0 = e + 16
	return d
a:
	if l2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if t == 0 {
		goto c
	}
	g = 0
	c = Fn1995(m, l2)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	u = Fn2137(m, l0, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if u == -1 {
		d = g
		goto b
	}
c:
	d = 19619644
	goto b
f:
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
g:
	s = Fn2135(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto e
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	k = 0
	if s < k {
		d = k
		goto b
	}
	goto a
	goto a
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn2579(m, int32(4)<<(uint(j)%32))
	a = m.M
	if e != 0 {
		goto k
	}
j:
	V = Fn4493(m)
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
	Fn2323(m, p)
	a = m.M
e:
	Fn2582(m, b)
	a = m.M
	q = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	n = Fn1934(m, l0, l2, l3, c+12)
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
	k = Fn1934(m, l0, X, W, c+8)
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
	Fn2582(m, e)
	a = m.M
	d = -1
	goto b
t:
	v = h
	goto u
g:
	z = l0 + 40
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2582(m, aa)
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
func Fn2164(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, y, f, g, c, h, i, z, A, j, k, b, l, B, d int32
	var n, o, p, q, e, r, C, s, t, D, E, F, u, v int32
	var G, H, I, J, K int64
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		f = 19616524
		g = 0
		c = *(*int32)(unsafe.Add(a, _consts[67]))
		h = *(*int32)(unsafe.Add(a, _consts[68]))
		if c&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[69]))
			z = *(*int32)(unsafe.Add(a, uint32(i+16)))
			A = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = z + A
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4589(m, k, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[70]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[70])) = l + 1
			}
			Fn2386(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
			if B&4 == 0 {
			} else {
				Fn2054(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			d = 0
			n = *(*int32)(unsafe.Add(a, _consts[9]))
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
			F = Fn2162(m, b, d)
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
			return F
		}
		return 0
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, y, 16965505)
	a = m.M
	return x
}
func Fn2199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, H, I, J, K, L, k, N, f, r, O, P, Q, R, S int32
	var T, U, V, W, X, Y, s, b, i, t, u, v, w, x, y, c int32
	var l, j, Z, aa, n, ab, z, o, ac, ad, ae, af, ag, p, A, B int32
	var ah, ai, aj, C, ak, al, am, an, ao, q, D, E, ap, d, F, aq int32
	var ar, as, e, at, g int32
	_, _, _, _ = U, ae, am, as
	G = m.G0
	h = G - 16
	m.G0 = h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if H&1 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+8))))
	if J&1 == 0 {
		goto g
	}
f:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, L, 16795957)
	a = m.M
	g = K
c:
	m.G0 = h + 16
	return g
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = k + base.B2i32(N == 64)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if r != 90 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if P == 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if Q != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if V <= O {
		goto i
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn4467(m, X, 16925728)
	a = m.M
	g = W
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[71]))
	U = Fn4454(m, T, 16834027, h)
	a = m.M
	g = S
	goto c
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if R == 0 {
		goto e
	}
	goto d
i:
	Y = m.G0
	s = 48
	b = Y - s
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t < i {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if i < 1 {
		e = u
		goto a
	}
	v = l0 + 56
	w = l0 + 60
	x = l0 + 64
	y = 0
	c = y
	l = u
	j = y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+16+c)))
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	n = Fn507(m, Z, aa)
	a = m.M
	if n == -1 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+c)))
	o = n>>31&z + n
	if o < 0 {
		goto m
	}
	if o < z {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 1
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
	ae = Fn4454(m, ad, 16933664, b+32)
	a = m.M
	e = ac
a:
	m.G0 = b + 48
	if e == 0 {
		g = 0
		goto c
	}
	at = Fn2176(m, l0, e, f)
	a = m.M
	g = at
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	as = Fn4454(m, ar, 16900145, b)
	a = m.M
	e = aq
	goto a
b:
	if d != 0 {
		goto o
	}
	e = 0
	goto a
l:
	ai = Fn4469(m)
	a = m.M
	if ai == 0 {
		goto p
	}
	e = 0
	goto a
n:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+c)))
	p = l + ag*o
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if A == 0 {
		d = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+c)))
	if B < 0 {
		d = p
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ah + B
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	C = *(*int32)(unsafe.Add(a, uint32(aj+c)))
	if !(0 < C) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 1
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[47]))
		am = Fn4454(m, al, 16933664, b+16)
		a = m.M
		e = ak
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+c)))
	q = l + ao*(C+-1)
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if D == 0 {
		d = q
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(D+c)))
	if E < 0 {
		d = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ap + E
	goto b
o:
	F = j + 1
	if i != F {
		c = c + 4
		l = d
		j = F
		goto k
	}
	e = d
	goto a
}
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, d, c, D, f, g, E, F, k, l, i, n, o, h, p int32
	var q, r, s, t, u, G, b, H, j, I, J, K, L, N, v, O int32
	var w, P, Q, x, R, y, z, S, T, A, U, e int32
	_, _ = N, R
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if l3 == B {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if D == 0 {
		goto e
	}
	f = Fn2339(m, l0)
	a = m.M
	if f != 0 {
		goto f
	}
	e = 0
a:
	m.G0 = d + 16
	return e
e:
	t = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(t) <= uint32(d) {
		goto b
	}
	if uint32(d) < uint32(t+-16384) {
		goto b
	}
	u = 16796784
	G = m.G0
	b = G - 112
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(H) {
		goto g
	}
	j = c + 44
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	J = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	K = base.I32_div_s(J-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, _consts[72]))
	N = Fn4459(m, c, L, 16832682, b+16)
	a = m.M
	v = -1
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + v
	w = v
h:
	m.G0 = b + 112
	if w == 0 {
		goto b
	}
	e = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = m.G0
	k = F - 16
	m.G0 = k
	l = c + 88
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	if i == g {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	h = Fn3324(m, 16804475, d)
	a = m.M
	if h == 0 {
		goto d
	}
	Fn4458(m, c, E, h)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	m.G0 = k + 16
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		e = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		e = g
		goto a
	}
	Fn2323(m, f)
	a = m.M
	e = g
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z != 0 {
		goto i
	}
	e = 0
	goto a
g:
	P = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Q = base.I32_div_s(P-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	x = b + 32
	R = Fn9512(m, x, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if S&32 != 0 {
		A = 0
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = T
j:
	U = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, A, l1, l2&2147483647)
	a = m.M
	e = U
	goto a
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, w, x, y, j, W, l, z, X, Y, Z, aa, h, ab int32
	var k, A, B, e, f, ac, ad, C, ae, af, ag, ah, ai, aj, D, E int32
	var n, F, G, H, o, p, ak, al, I, J, i, d, am, K, L, c int32
	var an, ao, ap, aq, ar, N, O, q, r, as, at, au, av, s, P, Q int32
	var R, aw, ax, ay, az, aA, S, T, t, u, aB, aC, aD, aE, v, g int32
	U = m.G0
	b = U - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(V+12)))
	x = Fn9547(m, w, 46)
	a = m.M
	if x != 0 {
		goto i
	}
	y = w
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = -1
	W = m.G0
	l = W - 16
	m.G0 = l
	z = 4
	X = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&z != 0 {
		goto k
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aa, 16900653)
	a = m.M
	i = Z
b:
	m.G0 = l + 16
	if i == 0 {
		g = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if am != 19611248 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	c = d
c:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&32 != 0 {
		goto n
	}
	Fn4503(m, 16938006, 1642)
	a = m.M
	O = 0
o:
	if O != 0 {
		goto p
	}
	P = 0
q:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if P == 0 {
		g = j
		goto a
	}
l:
	if l2 != 0 {
		goto r
	}
	g = 0
a:
	m.G0 = b + 16
	return g
i:
	y = x + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4626(m, y, h, 0, 1)
	a = m.M
	if ab == 0 {
		i = 0
		goto b
	}
	k = 1
	if h < k {
		i = k
		goto b
	}
	A = h & 3
	if uint32(h) < 4 {
		F = 0
		G = b
		goto s
	}
	B = 0
	e = l1 + 28
	f = b
t:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	C = 4
	ae = *(*int32)(unsafe.Add(a, uint32(f+C)))
	af = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	D = 16
	E = f + D
	n = B + C
	if h&2147483644 != n {
		B = n
		e = e + D
		f = E
		goto t
	}
	if A == 0 {
		i = k
		goto b
	}
	F = n
	G = E
s:
	H = A
	o = F<<2 + l1 + 16
	p = G
u:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	I = 4
	J = H + -1
	if J != 0 {
		H = J
		o = o + I
		p = p + I
		goto u
	}
	i = k
	goto b
m:
	L = Fn903(m, 19611248, d)
	a = m.M
	if L == 0 {
		g = j
		goto a
	}
	c = L
	goto c
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if c == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if as&536870912 != 0 {
		goto w
	}
v:
	if r == 19614240 {
		goto x
	}
	at = Fn2866(m, r, 19614240)
	a = m.M
	if at == 0 {
		goto e
	}
x:
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, au, 16789825)
	a = m.M
	s = -1
f:
	P = base.B2i32(-1 < s)
	goto q
n:
	ap = Fn1937(m, c)
	a = m.M
	if ap != 0 {
		N = 1
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ar, 16814689)
	a = m.M
	N = aq
y:
	O = N
	goto o
w:
	av = Fn1983(m, q, c, 1, 0)
	a = m.M
	s = av
	goto f
e:
	Fn4503(m, 16937485, 4369)
	a = m.M
	s = -1
	goto f
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&32 != 0 {
		goto z
	}
	Fn4503(m, 16938006, 1642)
	a = m.M
	T = 0
A:
	if T == 0 {
		g = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if l2 == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if aB&536870912 != 0 {
		goto C
	}
B:
	if u == 19614240 {
		goto D
	}
	aC = Fn2866(m, u, 19614240)
	a = m.M
	if aC == 0 {
		goto g
	}
D:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aD, 16789825)
	a = m.M
	v = -1
h:
	g = v
	goto a
z:
	ay = Fn1937(m, l2)
	a = m.M
	if ay != 0 {
		S = 1
		goto E
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aA, 16814689)
	a = m.M
	S = az
E:
	T = S
	goto A
C:
	aE = Fn1983(m, t, l2, 1, 0)
	a = m.M
	v = aE
	goto h
g:
	Fn4503(m, 16937485, 4369)
	a = m.M
	v = -1
	goto h
}
func Fn2441(m *base.Module, l0 int32) int32 {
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
	bg = Fn9168(m)
	a = m.M
	K = b + 164
s:
	t = *(*int32)(unsafe.Add(a, uint32(K)))
	L = t & 3
	if L != 1 {
		goto t
	}
	bh = Fn9168(m)
	a = m.M
	N = b + 164
u:
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	O = u & 3
	if O != 1 {
		goto v
	}
	bi = Fn9168(m)
	a = m.M
	P = b + 164
w:
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = v & 3
	if Q != 1 {
		goto x
	}
	bj = Fn9168(m)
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
	Fn2427(m, 21, 17037722, 0)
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
		Fn2427(m, 21, 17032978, 0)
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
	Fn2444(m, am+D*12+712, am+1600, h)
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
	Fn2485(m, ai, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	ak = bL + 20
	bM = Fn2486(m, h, ak)
	a = m.M
	n = (b + 123) & -4194304
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if aZ != 0 {
		goto ai
	}
	Fn2487(m, n, ak)
	a = m.M
	goto f
M:
	aV = 32
	goto N
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(n+80)))
	if aZ == bN {
		Fn2488(m, n, ak)
		a = m.M
		goto f
	}
	Fn2489(m, n, 0)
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
func Fn2454(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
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
	p = Fn2465(m, c, c, x, c, c, d+15, w, b+28)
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
	Fn2466(m, 17038268, b)
	a = m.M
o:
	H = 0
	Q = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[74])) = Q + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == H {
		e = q
		goto c
	}
	I = 0
	R = *(*int64)(unsafe.Add(a, _consts[75]))
	h = base.I64_extend_i32_u(c)
	r = R + h
	*(*int64)(unsafe.Add(a, _consts[75])) = r
	S = *(*int64)(unsafe.Add(a, _consts[76]))
	i = S
p:
	if r <= i {
		goto q
	}
	J = 0
	j = *(*int64)(unsafe.Add(a, _consts[76]))
	if j == i {
		goto r
	}
	B = j
s:
	*(*int64)(unsafe.Add(a, _consts[76])) = B
	if j != i {
		i = j
		goto p
	}
q:
	K = 0
	T = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, _consts[77])) = T + h
	L = 0
	U = *(*int64)(unsafe.Add(a, _consts[78]))
	s = U + h
	*(*int64)(unsafe.Add(a, _consts[78])) = s
	V = *(*int64)(unsafe.Add(a, _consts[79]))
	k = V
t:
	if s <= k {
		goto u
	}
	N = 0
	l = *(*int64)(unsafe.Add(a, _consts[79]))
	if l == k {
		goto v
	}
	C = l
w:
	*(*int64)(unsafe.Add(a, _consts[79])) = C
	if l != k {
		k = l
		goto t
	}
u:
	O = 0
	W = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[80])) = W + h
	e = q
	goto c
r:
	B = r
	goto s
v:
	C = s
	goto w
}
func Fn2498(m *base.Module, l0 int32) {
	a := m.M
	var v, w, ag, ah, x, y, l, d, z, e, A, ai, b, c, aj, ak int32
	var B, al, C, am, D, E, F, G, an, H, ao, ap, f, n, I, J int32
	var K, L, N, g, o, p, aq, ar, as, O, at, au, P, av, q, k int32
	var Q, aw, R, ax, S, ay, az, r, aA, h, T, aB, aC, i, aD, aE int32
	var U, V, W, X, aF, s, t, Y, aG, Z, aH, aa, aI, aJ, j, aK int32
	var ab, ac, ad, ae, aL, u, af int32
	_ = aA
	if l0 == 17089216 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if w == l0 {
		goto a
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	if l0 != ah {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = w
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
	if aj != 19624704 {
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
	Fn2434(m, c, e, l0-u, l0)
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
	Fn2432(m, c)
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
	Fn2485(m, p, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	r = az + 20
	aA = Fn2486(m, c, r)
	a = m.M
	h = (b + 123) & -4194304
	T = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if T != 0 {
		goto B
	}
	Fn2487(m, h, r)
	a = m.M
	goto d
s:
	P = 32
	goto t
B:
	aB = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if T == aB {
		Fn2488(m, h, r)
		a = m.M
		goto d
	}
	Fn2489(m, h, 0)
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
	Fn2427(m, 21, 17037643, i)
	a = m.M
	s = 0
	goto h
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if aI&1 == 0 {
		goto i
	}
	Fn2433(m, c)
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
	Fn2427(m, 21, 17037643, j)
	a = m.M
	u = 0
	goto g
}
func Fn2499(m *base.Module) {
	a := m.M
	var aB, aC, aD, c, x, y, z, A, B, aE, d, e, C, D, E, F int32
	var G, aF, f, g, H, I, J, K, L, aG, N, aH, aI, aJ, O, h int32
	var aK, i, P, Q, aL, aM, R, S, aN, j, T, k, U, aO, aP, aQ int32
	var V, aR, b, aS, W, aT, aU, aV, aW, aX, aY, aZ, a0, a1, X, a2 int32
	var Y, l, n, Z, aa, a3, a4, ab, ac, a5, o, ad, a6, a7, a8, a9 int32
	var ba, bb, p, ae, af, ag, ah, ai, bc, q, r, aj, ak, al, am, an int32
	var bd, s, t, ao, ap, aq, ar, as, be, at, bf, au, bg, av, u, v int32
	var aw, ax, bh, bi, ay, az, bj, w, aA, bk, bl, bm int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aH, aK, aL, aM, aQ, aU, aX, a2, a3, a4, a5, a6, ba, bf, bg
	_, _, _ = bh, bi, bj
	aB = *(*int32)(unsafe.Add(a, _consts[82]))
	if aB != 0 {
		goto c
	}
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, _consts[84]))
	c = aD
d:
	if 0 < c {
		y = c
		goto e
	}
	Fn2448(m, 19624796)
	a = m.M
	x = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = x
	y = x
e:
	z = (16 - y) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85]))) = B
	aE = *(*int32)(unsafe.Add(a, _consts[84]))
	d = aE + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	if A == B {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = A
	e = d
f:
	if 0 < e {
		D = e
		goto g
	}
	Fn2448(m, 19624796)
	a = m.M
	C = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = C
	D = C
g:
	E = (16 - D) << 2
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85]))) = G
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
	f = aF + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = f
	if F == G {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = F
	g = f
h:
	if 0 < g {
		I = g
		goto i
	}
	Fn2448(m, 19624796)
	a = m.M
	H = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = H
	I = H
i:
	J = (16 - I) << 2
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85]))) = L
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	N = aG + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = N
	if K == L {
		g = N
		goto h
	}
	aH = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = K
c:
	aI = 0
	aJ = 1
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aJ)
	O = 10000
	h = aI
j:
	aK = 0
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	if i != 0 {
		goto k
	}
	P = 1
l:
	*(*int32)(unsafe.Add(a, _consts[90])) = P
	if i == 0 {
		goto m
	}
	Q = h + -1
	if uint32(h) < 2 {
		goto n
	}
	aL = Fn9168(m)
	a = m.M
o:
	if uint32(Q) < 100 {
		goto p
	}
	R = 100
q:
	S = O + -1
	if S != 0 {
		O = S
		h = R
		goto j
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
m:
	aN = 0
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	T = 16384
	if uint32(j) < uint32(T) {
		goto r
	}
	k = T
s:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = uint8(U)
	*(*int32)(unsafe.Add(a, _consts[91])) = j + 1
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if aO == U {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, _consts[93]))
	aQ = Fn9493(m, 19930080, aP)
	a = m.M
t:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = 992
	aR = 10
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = uint8(aR)
	*(*int32)(unsafe.Add(a, _consts[90])) = V
	*(*int32)(unsafe.Add(a, _consts[95])) = V
	b = aN
u:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if aS != 0 {
		goto v
	}
	Fn2428(m, b+19626400)
	a = m.M
v:
	W = b + 20
	if W != 760 {
		b = W
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, _consts[97]))
	if aT != 0 {
		goto w
	}
	Fn2428(m, 19626780)
	a = m.M
w:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[100]))
	if aW != 0 {
		goto x
	}
	Fn2428(m, 19626800)
	a = m.M
x:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[103]))
	if aZ != 0 {
		goto y
	}
	Fn2428(m, 19626440)
	a = m.M
y:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[104]))
	if a1 == a0 {
		goto z
	}
	Fn2502(m)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, _consts[105]))
	if X == 1 {
		goto a
	}
	if X == 19624704 {
		goto a
	}
	a2 = 19930064
	Y = 10000
	l = 0
A:
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	if n != 0 {
		goto B
	}
	Z = 1
C:
	*(*int32)(unsafe.Add(a, _consts[106])) = Z
	if n == 0 {
		goto D
	}
	aa = l + -1
	if uint32(l) < 2 {
		goto E
	}
	a3 = Fn9168(m)
	a = m.M
F:
	if uint32(aa) < 100 {
		goto G
	}
	ab = 100
H:
	ac = Y + -1
	if ac != 0 {
		Y = ac
		l = ab
		goto A
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
D:
	a5 = 0
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	if o != 0 {
		goto I
	}
	ad = 19624704
J:
	*(*int32)(unsafe.Add(a, _consts[105])) = ad
	if o != 0 {
		goto K
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 19624768
	a7 = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(a7) <= 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
K:
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = a8
a:
	a9 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a9 != 0 {
		goto L
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[84]))
	p = bb
M:
	if 0 < p {
		af = p
		goto N
	}
	Fn2448(m, 19624796)
	a = m.M
	ae = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = ae
	af = ae
N:
	ag = (16 - af) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85]))) = ai
	bc = *(*int32)(unsafe.Add(a, _consts[84]))
	q = bc + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = q
	if ah == ai {
		p = q
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = ah
	r = q
O:
	if 0 < r {
		ak = r
		goto P
	}
	Fn2448(m, 19624796)
	a = m.M
	aj = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = aj
	ak = aj
P:
	al = (16 - ak) << 2
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85])))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[85]))) = an
	bd = *(*int32)(unsafe.Add(a, _consts[84]))
	s = bd + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = s
	if am == an {
		r = s
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = am
	t = s
Q:
	if 0 < t {
		ap = t
		goto R
	}
	Fn2448(m, 19624796)
	a = m.M
	ao = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = ao
	ap = ao
R:
	aq = (16 - ap) << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85]))) = as
	be = *(*int32)(unsafe.Add(a, _consts[84]))
	at = be + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = at
	if ar == as {
		t = at
		goto Q
	}
	bf = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
L:
	au = *(*int32)(unsafe.Add(a, _consts[107]))
	if au == 1 {
		goto b
	}
	if au == 19624704 {
		goto b
	}
	bg = 19927864
	av = 10000
	u = 0
S:
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	if v != 0 {
		goto T
	}
	aw = 1
U:
	*(*int32)(unsafe.Add(a, _consts[108])) = aw
	if v == 0 {
		goto V
	}
	ax = u + -1
	if uint32(u) < 2 {
		goto W
	}
	bh = Fn9168(m)
	a = m.M
X:
	if uint32(ax) < 100 {
		goto Y
	}
	ay = 100
Z:
	az = av + -1
	if az != 0 {
		av = az
		u = ay
		goto S
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
V:
	bj = 0
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	if w != 0 {
		goto aa
	}
	aA = 19624704
ab:
	*(*int32)(unsafe.Add(a, _consts[107])) = aA
	if w != 0 {
		goto ac
	}
	Fn2493(m)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(bk) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
ac:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = bl
b:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bm != 1 {
		goto ad
	}
	Fn2496(m, 19624796)
	a = m.M
ad:
	return
k:
	P = i
	goto l
n:
	aM = Fn9187(m, 0)
	a = m.M
	goto o
p:
	R = Q
	goto q
r:
	k = j
	goto s
B:
	Z = n
	goto C
E:
	a4 = Fn9187(m, 0)
	a = m.M
	goto F
G:
	ab = aa
	goto H
I:
	ad = o
	goto J
T:
	aw = v
	goto U
W:
	bi = Fn9187(m, 0)
	a = m.M
	goto X
Y:
	ay = ax
	goto Z
aa:
	aA = w
	goto ab
}
func Fn2502(m *base.Module) {
	a := m.M
	var x, b, j, k, y, l, d, c, z, A, B, n, o, p, q, C int32
	var r, e, s, t, D, u, f, g, v, E, h, F, w, i int32
	x = m.G0
	b = x - 96
	m.G0 = b
	j = 17038680
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 21474836482
	k = b + 64
	y = m.G0
	l = 16
	d = y - l
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	Fn2429(m, 17032179, 17033509, k)
	a = m.M
	m.G0 = d + l
	c = 0
	for {
		z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
		if z != 0 {
		} else {
			Fn2428(m, c+19626400)
			a = m.M
		}
		A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
		B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
		n = 16974481
		if c == 460 {
			o = n
		} else {
			o = 17038680
		}
		if c == 180 {
			p = n
		} else {
			p = o
		}
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
		q = b + 48
		C = m.G0
		r = 16
		e = C - r
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		Fn2429(m, 17032179, 17033598, q)
		a = m.M
		m.G0 = e + r
		s = c + 20
		if s != 760 {
			c = s
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	t = b + 32
	D = m.G0
	u = 16
	f = D - u
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	Fn2429(m, 17032179, 17035284, t)
	a = m.M
	m.G0 = f + u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 16
	v = b + g
	E = m.G0
	h = E - g
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	Fn2429(m, 17032179, 17035266, v)
	a = m.M
	m.G0 = h + g
	*(*int32)(unsafe.Add(a, uint32(b))) = 16895272
	F = m.G0
	w = 16
	i = F - w
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	Fn2429(m, 17032179, 17033812, b)
	a = m.M
	m.G0 = i + w
	m.G0 = b + 96
	return
}
func Fn2505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bI, bJ, bK, I, U, V, W, X, Y, bL, J, K, Z, aa, ab, ac int32
	var ad, bM, L, N, ae, af, ag, ah, ai, bN, aj, bO, ak, bP, al, O int32
	var P, am, an, bQ, bR, ao, ap, bS, Q, aq, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b, ar, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, R int32
	var c, S, as int32
	var cY, T, cZ, d, e, at, c0, au, c1, av, c2, c3, aw, c4, f, g int64
	var ax, ay, c5, az, c6, c7, aA, c8, h, i, aB, aC, c9, aD, da, db int64
	var aE, dc, j, k, aF, aG, dd, aH, de, aI, df, aJ, dg, dh, aK, di int64
	var l, n, aL, aM, dj, aN, dk, dl, aO, dm, o, p, aP, aQ, dn, aR int64
	var do, dp, aS, dq, q, r, aT, aU, dr, aV, ds, dt, aW, du, s, t int64
	var aX, aY, dv, aZ, dw, dx, a0, dy, u, v, a1, a2, dz, a3, dA, dB int64
	var a4, dC, w, x, a5, a6, dD, a7, dE, a8, dF, a9, dG, ba, dH, bb int64
	var dI, bc, dJ, bd, dK, be, dL, bf, dM, bg, dN, bh, dO, bi, dP, bj int64
	var dQ, bk, dR, bl, dS, dT, bm, dU, y, z, bn, bo, dV, bp, dW, dX int64
	var bq, dY, A, B, br, bs, dZ, bt, d0, d1, bu, d2, C, D, bv, bw int64
	var d3, bx, d4, d5, by, d6, E, F, bz, bA, d7, bB, d8, bC, d9, bD int64
	var ea, bE, eb, bF, ec, ed, bG, ee, G, H, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bJ, bO, bP, bQ, bR, bS, bW, bX, bY, b1, b2, b3, b4, b5, b6, b7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT
	_, _, _, _ = cU, cV, cW, cX
	bI = *(*int32)(unsafe.Add(a, _consts[82]))
	if bI != 0 {
		goto b
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = 1
	*(*int32)(unsafe.Add(a, _consts[83])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[84]))
	I = bK
c:
	if 0 < I {
		V = I
		goto d
	}
	Fn2448(m, 19624796)
	a = m.M
	U = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = U
	V = U
d:
	W = (16 - V) << 2
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85])))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[85]))) = Y
	bL = *(*int32)(unsafe.Add(a, _consts[84]))
	J = bL + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = J
	if X == Y {
		I = J
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = X
	K = J
e:
	if 0 < K {
		aa = K
		goto f
	}
	Fn2448(m, 19624796)
	a = m.M
	Z = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = Z
	aa = Z
f:
	ab = (16 - aa) << 2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85])))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[85]))) = ad
	bM = *(*int32)(unsafe.Add(a, _consts[84]))
	L = bM + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = L
	if ac == ad {
		K = L
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ac
	N = L
g:
	if 0 < N {
		af = N
		goto h
	}
	Fn2448(m, 19624796)
	a = m.M
	ae = 16
	*(*int32)(unsafe.Add(a, _consts[84])) = ae
	af = ae
h:
	ag = (16 - af) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85])))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[85]))) = ai
	bN = *(*int32)(unsafe.Add(a, _consts[84]))
	aj = bN + -1
	*(*int32)(unsafe.Add(a, _consts[84])) = aj
	if ah == ai {
		N = aj
		goto g
	}
	bO = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = ah
b:
	ak = *(*int32)(unsafe.Add(a, _consts[107]))
	if ak == 1 {
		goto a
	}
	if ak == 19624704 {
		goto a
	}
	bP = 19927864
	al = 10000
	O = 0
i:
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	if P != 0 {
		goto j
	}
	am = 1
k:
	*(*int32)(unsafe.Add(a, _consts[108])) = am
	if P == 0 {
		goto l
	}
	an = O + -1
	if uint32(O) < 2 {
		goto m
	}
	bQ = Fn9168(m)
	a = m.M
n:
	if uint32(an) < 100 {
		goto o
	}
	ao = 100
p:
	ap = al + -1
	if ap != 0 {
		al = ap
		O = ao
		goto i
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
l:
	bS = 0
	Q = *(*int32)(unsafe.Add(a, _consts[107]))
	if Q != 0 {
		goto q
	}
	aq = 19624704
r:
	*(*int32)(unsafe.Add(a, _consts[107])) = aq
	if Q != 0 {
		goto s
	}
	Fn2493(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(bT) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
s:
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = bU
a:
	bV = Fn2494(m)
	a = m.M
	if bV != 0 {
		goto t
	}
	bW = 0
	cY = *(*int64)(unsafe.Add(a, _consts[112]))
	T = cY + 1
	*(*int64)(unsafe.Add(a, _consts[112])) = T
	cZ = *(*int64)(unsafe.Add(a, _consts[113]))
	d = cZ
u:
	if T <= d {
		goto v
	}
	bX = 0
	e = *(*int64)(unsafe.Add(a, _consts[113]))
	if e == d {
		goto w
	}
	at = e
x:
	*(*int64)(unsafe.Add(a, _consts[113])) = at
	if e != d {
		d = e
		goto u
	}
v:
	bY = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = c0 + 1
	bZ = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bZ + 1
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[81]))
	b = *(*int32)(unsafe.Add(a, uint32(b0)))
	ar = b + 480
	if ar == 19620544 {
		goto y
	}
	au = *(*int64)(unsafe.Add(a, uint32(b+488)))
	if au == 0 {
		goto z
	}
	b1 = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, _consts[116])) = c1 + au
z:
	b2 = 0
	av = *(*int64)(unsafe.Add(a, _consts[117]))
	c2 = *(*int64)(unsafe.Add(a, uint32(b+504)))
	*(*int64)(unsafe.Add(a, _consts[117])) = av + c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b+496)))
	aw = av + c3
	c4 = *(*int64)(unsafe.Add(a, _consts[118]))
	f = c4
A:
	if aw <= f {
		goto B
	}
	b3 = 0
	g = *(*int64)(unsafe.Add(a, _consts[118]))
	if g == f {
		goto C
	}
	ax = g
D:
	*(*int64)(unsafe.Add(a, _consts[118])) = ax
	if g != f {
		f = g
		goto A
	}
B:
	ay = *(*int64)(unsafe.Add(a, uint32(b+512)))
	if ay == 0 {
		goto E
	}
	b4 = 0
	c5 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, _consts[77])) = c5 + ay
E:
	b5 = 0
	az = *(*int64)(unsafe.Add(a, _consts[75]))
	c6 = *(*int64)(unsafe.Add(a, uint32(b+528)))
	*(*int64)(unsafe.Add(a, _consts[75])) = az + c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b+520)))
	aA = az + c7
	c8 = *(*int64)(unsafe.Add(a, _consts[76]))
	h = c8
F:
	if aA <= h {
		goto G
	}
	b6 = 0
	i = *(*int64)(unsafe.Add(a, _consts[76]))
	if i == h {
		goto H
	}
	aB = i
I:
	*(*int64)(unsafe.Add(a, _consts[76])) = aB
	if i != h {
		h = i
		goto F
	}
G:
	aC = *(*int64)(unsafe.Add(a, uint32(b+536)))
	if aC == 0 {
		goto J
	}
	b7 = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[80])) = c9 + aC
J:
	b8 = 0
	aD = *(*int64)(unsafe.Add(a, _consts[78]))
	da = *(*int64)(unsafe.Add(a, uint32(b+552)))
	*(*int64)(unsafe.Add(a, _consts[78])) = aD + da
	db = *(*int64)(unsafe.Add(a, uint32(b+544)))
	aE = aD + db
	dc = *(*int64)(unsafe.Add(a, _consts[79]))
	j = dc
K:
	if aE <= j {
		goto L
	}
	b9 = 0
	k = *(*int64)(unsafe.Add(a, _consts[79]))
	if k == j {
		goto M
	}
	aF = k
N:
	*(*int64)(unsafe.Add(a, _consts[79])) = aF
	if k != j {
		j = k
		goto K
	}
L:
	aG = *(*int64)(unsafe.Add(a, uint32(b+560)))
	if aG == 0 {
		goto O
	}
	ca = 0
	dd = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = dd + aG
O:
	aH = *(*int64)(unsafe.Add(a, uint32(b+568)))
	if aH == 0 {
		goto P
	}
	cb = 0
	de = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, _consts[120])) = de + aH
P:
	aI = *(*int64)(unsafe.Add(a, uint32(b+576)))
	if aI == 0 {
		goto Q
	}
	cc = 0
	df = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, _consts[121])) = df + aI
Q:
	cd = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[122]))
	dg = *(*int64)(unsafe.Add(a, uint32(b+592)))
	*(*int64)(unsafe.Add(a, _consts[122])) = aJ + dg
	dh = *(*int64)(unsafe.Add(a, uint32(b+584)))
	aK = aJ + dh
	di = *(*int64)(unsafe.Add(a, _consts[123]))
	l = di
R:
	if aK <= l {
		goto S
	}
	ce = 0
	n = *(*int64)(unsafe.Add(a, _consts[123]))
	if n == l {
		goto T
	}
	aL = n
U:
	*(*int64)(unsafe.Add(a, _consts[123])) = aL
	if n != l {
		l = n
		goto R
	}
S:
	aM = *(*int64)(unsafe.Add(a, uint32(b+600)))
	if aM == 0 {
		goto V
	}
	cf = 0
	dj = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, _consts[124])) = dj + aM
V:
	cg = 0
	aN = *(*int64)(unsafe.Add(a, _consts[125]))
	dk = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, _consts[125])) = aN + dk
	dl = *(*int64)(unsafe.Add(a, uint32(b+608)))
	aO = aN + dl
	dm = *(*int64)(unsafe.Add(a, _consts[126]))
	o = dm
W:
	if aO <= o {
		goto X
	}
	ch = 0
	p = *(*int64)(unsafe.Add(a, _consts[126]))
	if p == o {
		goto Y
	}
	aP = p
Z:
	*(*int64)(unsafe.Add(a, _consts[126])) = aP
	if p != o {
		o = p
		goto W
	}
X:
	aQ = *(*int64)(unsafe.Add(a, uint32(b+624)))
	if aQ == 0 {
		goto aa
	}
	ci = 0
	dn = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = dn + aQ
aa:
	cj = 0
	aR = *(*int64)(unsafe.Add(a, _consts[112]))
	do = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, _consts[112])) = aR + do
	dp = *(*int64)(unsafe.Add(a, uint32(b+632)))
	aS = aR + dp
	dq = *(*int64)(unsafe.Add(a, _consts[113]))
	q = dq
ab:
	if aS <= q {
		goto ac
	}
	ck = 0
	r = *(*int64)(unsafe.Add(a, _consts[113]))
	if r == q {
		goto ad
	}
	aT = r
ae:
	*(*int64)(unsafe.Add(a, _consts[113])) = aT
	if r != q {
		q = r
		goto ab
	}
ac:
	aU = *(*int64)(unsafe.Add(a, uint32(b+648)))
	if aU == 0 {
		goto af
	}
	cl = 0
	dr = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, _consts[127])) = dr + aU
af:
	cm = 0
	aV = *(*int64)(unsafe.Add(a, _consts[128]))
	ds = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, _consts[128])) = aV + ds
	dt = *(*int64)(unsafe.Add(a, uint32(b+656)))
	aW = aV + dt
	du = *(*int64)(unsafe.Add(a, _consts[129]))
	s = du
ag:
	if aW <= s {
		goto ah
	}
	cn = 0
	t = *(*int64)(unsafe.Add(a, _consts[129]))
	if t == s {
		goto ai
	}
	aX = t
aj:
	*(*int64)(unsafe.Add(a, _consts[129])) = aX
	if t != s {
		s = t
		goto ag
	}
ah:
	aY = *(*int64)(unsafe.Add(a, uint32(b+672)))
	if aY == 0 {
		goto ak
	}
	co = 0
	dv = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, _consts[130])) = dv + aY
ak:
	cp = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[131]))
	dw = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, _consts[131])) = aZ + dw
	dx = *(*int64)(unsafe.Add(a, uint32(b+680)))
	a0 = aZ + dx
	dy = *(*int64)(unsafe.Add(a, _consts[132]))
	u = dy
al:
	if a0 <= u {
		goto am
	}
	cq = 0
	v = *(*int64)(unsafe.Add(a, _consts[132]))
	if v == u {
		goto an
	}
	a1 = v
ao:
	*(*int64)(unsafe.Add(a, _consts[132])) = a1
	if v != u {
		u = v
		goto al
	}
am:
	a2 = *(*int64)(unsafe.Add(a, uint32(b+696)))
	if a2 == 0 {
		goto ap
	}
	cr = 0
	dz = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, _consts[133])) = dz + a2
ap:
	cs = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[134]))
	dA = *(*int64)(unsafe.Add(a, uint32(b+712)))
	*(*int64)(unsafe.Add(a, _consts[134])) = a3 + dA
	dB = *(*int64)(unsafe.Add(a, uint32(b+704)))
	a4 = a3 + dB
	dC = *(*int64)(unsafe.Add(a, _consts[135]))
	w = dC
aq:
	if a4 <= w {
		goto ar
	}
	ct = 0
	x = *(*int64)(unsafe.Add(a, _consts[135]))
	if x == w {
		goto as
	}
	a5 = x
at:
	*(*int64)(unsafe.Add(a, _consts[135])) = a5
	if x != w {
		w = x
		goto aq
	}
ar:
	a6 = *(*int64)(unsafe.Add(a, uint32(b+720)))
	if a6 == 0 {
		goto au
	}
	cu = 0
	dD = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[74])) = dD + a6
au:
	a7 = *(*int64)(unsafe.Add(a, uint32(b+728)))
	if a7 == 0 {
		goto av
	}
	cv = 0
	dE = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, _consts[136])) = dE + a7
av:
	a8 = *(*int64)(unsafe.Add(a, uint32(b+736)))
	if a8 == 0 {
		goto aw
	}
	cw = 0
	dF = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = dF + a8
aw:
	a9 = *(*int64)(unsafe.Add(a, uint32(b+744)))
	if a9 == 0 {
		goto ax
	}
	cx = 0
	dG = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, _consts[138])) = dG + a9
ax:
	ba = *(*int64)(unsafe.Add(a, uint32(b+752)))
	if ba == 0 {
		goto ay
	}
	cy = 0
	dH = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, _consts[139])) = dH + ba
ay:
	bb = *(*int64)(unsafe.Add(a, uint32(b+760)))
	if bb == 0 {
		goto az
	}
	cz = 0
	dI = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, _consts[140])) = dI + bb
az:
	bc = *(*int64)(unsafe.Add(a, uint32(b+768)))
	if bc == 0 {
		goto aA
	}
	cA = 0
	dJ = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, _consts[141])) = dJ + bc
aA:
	bd = *(*int64)(unsafe.Add(a, uint32(b+776)))
	if bd == 0 {
		goto aB
	}
	cB = 0
	dK = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, _consts[142])) = dK + bd
aB:
	be = *(*int64)(unsafe.Add(a, uint32(b+784)))
	if be == 0 {
		goto aC
	}
	cC = 0
	dL = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, _consts[143])) = dL + be
aC:
	bf = *(*int64)(unsafe.Add(a, uint32(b+792)))
	if bf == 0 {
		goto aD
	}
	cD = 0
	dM = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, _consts[144])) = dM + bf
aD:
	bg = *(*int64)(unsafe.Add(a, uint32(b+800)))
	if bg == 0 {
		goto aE
	}
	cE = 0
	dN = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = dN + bg
aE:
	bh = *(*int64)(unsafe.Add(a, uint32(b+808)))
	if bh == 0 {
		goto aF
	}
	cF = 0
	dO = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, _consts[146])) = dO + bh
aF:
	bi = *(*int64)(unsafe.Add(a, uint32(b+816)))
	if bi == 0 {
		goto aG
	}
	cG = 0
	dP = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = dP + bi
aG:
	bj = *(*int64)(unsafe.Add(a, uint32(b+824)))
	if bj == 0 {
		goto aH
	}
	cH = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, _consts[148])) = dQ + bj
aH:
	bk = *(*int64)(unsafe.Add(a, uint32(b+832)))
	if bk == 0 {
		goto aI
	}
	cI = 0
	dR = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, _consts[149])) = dR + bk
aI:
	cJ = 0
	bl = *(*int64)(unsafe.Add(a, _consts[150]))
	dS = *(*int64)(unsafe.Add(a, uint32(b+848)))
	*(*int64)(unsafe.Add(a, _consts[150])) = bl + dS
	dT = *(*int64)(unsafe.Add(a, uint32(b+840)))
	bm = bl + dT
	dU = *(*int64)(unsafe.Add(a, _consts[151]))
	y = dU
aJ:
	if bm <= y {
		goto aK
	}
	cK = 0
	z = *(*int64)(unsafe.Add(a, _consts[151]))
	if z == y {
		goto aL
	}
	bn = z
aM:
	*(*int64)(unsafe.Add(a, _consts[151])) = bn
	if z != y {
		y = z
		goto aJ
	}
aK:
	bo = *(*int64)(unsafe.Add(a, uint32(b+856)))
	if bo == 0 {
		goto aN
	}
	cL = 0
	dV = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, _consts[152])) = dV + bo
aN:
	cM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[153]))
	dW = *(*int64)(unsafe.Add(a, uint32(b+872)))
	*(*int64)(unsafe.Add(a, _consts[153])) = bp + dW
	dX = *(*int64)(unsafe.Add(a, uint32(b+864)))
	bq = bp + dX
	dY = *(*int64)(unsafe.Add(a, _consts[154]))
	A = dY
aO:
	if bq <= A {
		goto aP
	}
	cN = 0
	B = *(*int64)(unsafe.Add(a, _consts[154]))
	if B == A {
		goto aQ
	}
	br = B
aR:
	*(*int64)(unsafe.Add(a, _consts[154])) = br
	if B != A {
		A = B
		goto aO
	}
aP:
	bs = *(*int64)(unsafe.Add(a, uint32(b+880)))
	if bs == 0 {
		goto aS
	}
	cO = 0
	dZ = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, _consts[155])) = dZ + bs
aS:
	cP = 0
	bt = *(*int64)(unsafe.Add(a, _consts[156]))
	d0 = *(*int64)(unsafe.Add(a, uint32(b+896)))
	*(*int64)(unsafe.Add(a, _consts[156])) = bt + d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b+888)))
	bu = bt + d1
	d2 = *(*int64)(unsafe.Add(a, _consts[157]))
	C = d2
aT:
	if bu <= C {
		goto aU
	}
	cQ = 0
	D = *(*int64)(unsafe.Add(a, _consts[157]))
	if D == C {
		goto aV
	}
	bv = D
aW:
	*(*int64)(unsafe.Add(a, _consts[157])) = bv
	if D != C {
		C = D
		goto aT
	}
aU:
	bw = *(*int64)(unsafe.Add(a, uint32(b+904)))
	if bw == 0 {
		goto aX
	}
	cR = 0
	d3 = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = d3 + bw
aX:
	cS = 0
	bx = *(*int64)(unsafe.Add(a, _consts[159]))
	d4 = *(*int64)(unsafe.Add(a, uint32(b+920)))
	*(*int64)(unsafe.Add(a, _consts[159])) = bx + d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b+912)))
	by = bx + d5
	d6 = *(*int64)(unsafe.Add(a, _consts[160]))
	E = d6
aY:
	if by <= E {
		goto aZ
	}
	cT = 0
	F = *(*int64)(unsafe.Add(a, _consts[160]))
	if F == E {
		goto a0
	}
	bz = F
a1:
	*(*int64)(unsafe.Add(a, _consts[160])) = bz
	if F != E {
		E = F
		goto aY
	}
aZ:
	bA = *(*int64)(unsafe.Add(a, uint32(b+928)))
	if bA == 0 {
		goto a2
	}
	cU = 0
	d7 = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, _consts[161])) = d7 + bA
a2:
	bB = *(*int64)(unsafe.Add(a, uint32(b+936)))
	if bB == 0 {
		goto a3
	}
	cV = 0
	d8 = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, _consts[162])) = d8 + bB
a3:
	bC = *(*int64)(unsafe.Add(a, uint32(b+944)))
	if bC == 0 {
		goto a4
	}
	cW = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, _consts[163])) = d9 + bC
a4:
	bD = *(*int64)(unsafe.Add(a, uint32(b+952)))
	if bD == 0 {
		goto a5
	}
	cX = 0
	ea = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, _consts[164])) = ea + bD
a5:
	R = 0
a6:
	c = R * 24
	S = b + 2864 + c
	bE = *(*int64)(unsafe.Add(a, uint32(S)))
	if bE == 0 {
		goto a7
	}
	eb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = eb + bE
a7:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	ec = *(*int64)(unsafe.Add(a, uint32(S+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = bF + ec
	ed = *(*int64)(unsafe.Add(a, uint32(S+8)))
	bG = bF + ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	G = ee
a8:
	if bG <= G {
		goto a9
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	if H == G {
		goto ba
	}
	bH = H
bb:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = bH
	if H != G {
		G = H
		goto a8
	}
a9:
	as = R + 1
	if as != 74 {
		R = as
		goto a6
	}
	base.MemoryFill(m, ar, int32(0), int32(4160))
y:
	Fn2528(m, 19620544, l0, l1)
	a = m.M
	return
j:
	am = P
	goto k
m:
	bR = Fn9187(m, 0)
	a = m.M
	goto n
o:
	ao = an
	goto p
q:
	aq = Q
	goto r
w:
	at = T
	goto x
C:
	ax = aw
	goto D
H:
	aB = aA
	goto I
M:
	aF = aE
	goto N
T:
	aL = aK
	goto U
Y:
	aP = aO
	goto Z
ad:
	aT = aS
	goto ae
ai:
	aX = aW
	goto aj
an:
	a1 = a0
	goto ao
as:
	a5 = a4
	goto at
aL:
	bn = bm
	goto aM
aQ:
	br = bq
	goto aR
aV:
	bv = bu
	goto aW
a0:
	bz = by
	goto a1
ba:
	bH = bG
	goto bb
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2323(m, p)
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
	aa = *(*int32)(unsafe.Add(a, _consts[168]))
	ab = *(*int32)(unsafe.Add(a, _consts[169]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[168]))
	ad = *(*int32)(unsafe.Add(a, _consts[169]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, ac, b)
	a = m.M
	goto a
}
func Fn2648(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[9]))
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
				Fn2323(m, b)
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
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+160)))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2687(m *base.Module, l0 int32, l1 int32) int32 {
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
	if f == 19634640 {
		goto b
	}
	if f == 19635216 {
		goto b
	}
	t = 19634640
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
	A = 19635216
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16937459
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 3069
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = Fn4459(m, X, Y, 16855515, e)
	a = m.M
	m.G0 = e + G
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa != 19646544 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if H != -1 {
		R = H
		goto h
	}
o:
	I = Fn2347(m, l1)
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn2323(m, g)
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
	ah = Fn2663(m, l0, l1, R, b+12)
	a = m.M
	d = ah
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ag = Fn4454(m, K, 17017394, b)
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
	Fn2323(m, c)
	a = m.M
	d = s
	goto a
}
func Fn2709(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, j, k, u, v, w, l, x, R, y, n, o, z, c, f int32
	var p, A, B, C, D, S, T, E, F, U, V, G, q, r, W, d int32
	var X, H, g, Y, Z, b, s, aa, I, J, K, L, N, O, t, P int32
	var ab, Q, ac, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19634640 {
		c = e
		goto c
	}
	if e == 19635216 {
		c = e
		goto c
	}
	i = 19634640
	j = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if j != 0 {
		goto e
	}
	k = e
f:
	if k != i {
		goto g
	}
	o = 1
d:
	if o != 0 {
		goto h
	}
	z = 19635216
i:
	c = z
c:
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	A = 1
	B = int32(uint32(p)>>14)&A + base.B2i32(p&24 != f)
	C = 3
	D = B << (uint(C) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	E = (S + T*A + C) & -4
	if p&4 == f {
		q = E
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+444)))
	U = *(*int32)(unsafe.Add(a, uint32(F+16)))
	V = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = U + V
	q = E + G<<2 + (G+3)&-4 + 4
j:
	r = Fn2589(m, q+D)
	a = m.M
	if r != 0 {
		goto k
	}
	W = Fn4493(m)
	a = m.M
	b = W
l:
	if b == 0 {
		h = f
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = s
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	aa = Fn2697(m, b, l0)
	a = m.M
	if -1 < aa {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		h = s
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		h = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
b:
	o = n
	goto d
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if w < 1 {
		n = v
		goto b
	}
	l = j + 16
	x = w
n:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R == i {
		goto o
	}
	y = x + -1
	if y == 0 {
		n = v
		goto b
	}
	l = l + 4
	x = y
	goto n
p:
	n = 0
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if u != 0 {
		k = u
		goto f
	}
	goto p
o:
	o = 1
	goto d
h:
	z = i
	goto i
a:
	return h
k:
	if B == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
q:
	d = r + D
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if X&64 == 0 {
		goto r
	}
	Fn4586(m, d)
	a = m.M
r:
	H = q + -8
	if H == 0 {
		goto s
	}
	base.MemoryFill(m, d+8, int32(0), H)
s:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Y != 0 {
		goto t
	}
	if 1073741823 < g {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
u:
	Fn2386(m, d)
	a = m.M
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if Z&4 == 0 {
		goto w
	}
	Fn2054(m, d, c)
	a = m.M
w:
	b = d
	goto l
t:
	if 1073741823 < g {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
x:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	goto v
m:
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = t
	P = b + -4
	ab = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ab&3
	Q = K + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = t
	h = b
	goto a
}
func Fn2721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, u, v, w, l, x, V, y, n, o, z, c, e, p int32
	var A, B, C, D, W, X, E, F, Y, Z, G, q, r, aa, d, ab int32
	var H, f, ac, ad, b, I, s, ae, J, af, ag, ah, K, ai, aj, ak int32
	var g, L, N, O, P, Q, R, S, t, T, al, U, am, h int32
	if l0 == 19634640 {
		c = l0
		goto e
	}
	if l0 == 19635216 {
		c = l0
		goto e
	}
	i = 19634640
	j = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if j != 0 {
		goto h
	}
	k = l0
i:
	if k != i {
		goto j
	}
	o = 1
f:
	if o != 0 {
		goto k
	}
	z = 19635216
l:
	c = z
e:
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	A = 1
	B = int32(uint32(p)>>14)&A + base.B2i32(p&24 != e)
	C = 3
	D = B << (uint(C) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = *(*int32)(unsafe.Add(a, uint32(c+20)))
	E = (W + X*A + C) & -4
	if p&4 == e {
		q = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Y = *(*int32)(unsafe.Add(a, uint32(F+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = Y + Z
	q = E + G<<2 + (G+3)&-4 + 4
m:
	r = Fn2589(m, q+D)
	a = m.M
	if r != 0 {
		goto n
	}
	aa = Fn4493(m)
	a = m.M
	b = aa
o:
	if b == 0 {
		h = e
		goto a
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if l1 == I {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 19634640 {
		goto b
	}
	if s == 19635216 {
		goto b
	}
	ae = Fn2866(m, s, 19634640)
	a = m.M
	if ae != 0 {
		goto b
	}
	J = l1 + 4
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	ag = Fn2866(m, af, 19635216)
	a = m.M
	if ag == 0 {
		goto p
	}
b:
	ah = Fn2697(m, b, l1)
	a = m.M
	g = ah
c:
	if g == 0 {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		h = L
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		h = L
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
d:
	o = n
	goto f
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if w < 1 {
		n = v
		goto d
	}
	l = j + 16
	x = w
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V == i {
		goto r
	}
	y = x + -1
	if y == 0 {
		n = v
		goto d
	}
	l = l + 4
	x = y
	goto q
s:
	n = 0
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if u != 0 {
		k = u
		goto i
	}
	goto s
r:
	o = 1
	goto f
k:
	z = i
	goto l
a:
	return h
n:
	if B == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
t:
	d = r + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if ab&64 == 0 {
		goto u
	}
	Fn4586(m, d)
	a = m.M
u:
	H = q + -8
	if H == 0 {
		goto v
	}
	base.MemoryFill(m, d+8, int32(0), H)
v:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ac != 0 {
		goto w
	}
	if 1073741823 < f {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
x:
	Fn2386(m, d)
	a = m.M
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if ad&4 == 0 {
		goto z
	}
	Fn2054(m, d, c)
	a = m.M
z:
	b = d
	goto o
w:
	if 1073741823 < f {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
A:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	goto y
g:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	T = b + -4
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | al&3
	U = P + 3824
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	h = b
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 19611248 {
		ai = Fn2698(m, b, l1)
		a = m.M
		g = ai
		goto c
	}
	if K == 19614240 {
		aj = Fn2698(m, b, l1)
		a = m.M
		g = aj
		goto c
	}
	ak = Fn2699(m, b, l1)
	a = m.M
	g = ak
	goto c
}
func Fn2792(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, k, b, A, B, C, D, E, e, f, F, G, H, g, I int32
	var J, l, n, c, o, p, h, K, q, i, d, r, s, t, u, v int32
	var j, w, L, x, N int32
	_, _ = y, C
	if l0 == 0 {
		return 19731580
	}
	if !(-1 < l0) {
		y = 0
		z = m.G0
		k = 16
		b = z - k
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937735
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		B = *(*int32)(unsafe.Add(a, _consts[10]))
		C = Fn4459(m, A, B, 16855515, b)
		a = m.M
		m.G0 = b + k
		return 0
	}
	if 20 < uint32(l0) {
		goto c
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	e = E + l0<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if f == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = G + -1
	Fn2386(m, f)
	a = m.M
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	d = i
e:
	r = l0 << 2
	if r == 0 {
		goto f
	}
	base.MemoryFill(m, d+16, int32(0), r)
f:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = d + -4
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | L&3
	x = s + 3824
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	return d
b:
	return 0
g:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn1228(m, K)
	a = m.M
	if q != 0 {
		d = q
		goto e
	}
	goto b
a:
	H = 19637168
	if -1 < l0 {
		goto h
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	h = 0
i:
	if h != 0 {
		i = h
		goto d
	}
	goto b
c:
	if 536870907 < uint32(l0) {
		goto g
	}
	goto a
h:
	g = 0
	I = *(*int32)(unsafe.Add(a, _consts[170]))
	J = *(*int32)(unsafe.Add(a, _consts[171]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[172]))
	c = Fn4589(m, (I+J*l0+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != g))<<(uint(l)%32))
	a = m.M
	if c == g {
		p = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = o + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
	p = c
j:
	h = p
	goto i
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 19620436
	u = *(*int32)(unsafe.Add(a, _consts[7]))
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
	i = 19620436
	j = *(*int32)(unsafe.Add(a, _consts[7]))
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
	f = 19620436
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
	f = 19571608
	goto h
f:
	c = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 2)
	a = m.M
	if c == 0 {
		b = c
		goto a
	}
	if c == 19620436 {
		b = c
		goto a
	}
	k = Fn2345(m, c)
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
	Fn2323(m, c)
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
	p = 19571624
	q = *(*int32)(unsafe.Add(a, _consts[175]))
	if q < 1073741824 {
		e = q
		d = p
		goto b
	}
	b = p
	goto a
i:
	r = 19571608
	s = *(*int32)(unsafe.Add(a, _consts[174]))
	if s < 1073741824 {
		e = s
		d = r
		goto b
	}
	b = r
	goto a
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16843226
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = Fn4454(m, y, 16804549, e)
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
	A = Fn4626(m, 17020080, f, h, 2)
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
	H = Fn2989(m, c, l, k)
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
	Fn2323(m, c)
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
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		F = Fn4454(m, E, 16825865, d)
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
func Fn3014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, J, l, g, n, o, K, p, q, b, r, s, L, h, N int32
	var O, P, t, u, Q, i, v, R, f, S, e, j, T, U, V, W int32
	var X, w, x, c, Y, y, z, Z, A, aa, B, C, ab, D, E, F int32
	var ac, d, ad, ae, af, G, ag, k int32
	_, _ = ab, ad
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if H&2 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	l = J + -1
	g = I + l*28
	n = g + 91548
	if 10 < uint32(l) {
		goto h
	}
	o = g + 97240
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	if K == l0 {
		goto j
	}
	p = o
k:
	q = p + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	if l1 == 0 {
		goto m
	}
	r = -1
	s = Fn2345(m, l1)
	a = m.M
	if s < 0 {
		k = r
		goto c
	}
	L = 19698788
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if N&32 != 0 {
		goto n
	}
	if h == 19614240 {
		goto o
	}
	O = Fn2866(m, h, 19614240)
	a = m.M
	if O == 0 {
		goto p
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, P, 16789825)
	a = m.M
	i = -1
d:
	if i < 0 {
		k = r
		goto c
	}
	Fn2854(m, l0)
	a = m.M
	if s == 0 {
		goto e
	}
	v = l0 + 84
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R | 1048576
q:
	k = 0
c:
	return k
g:
	q = l0 + 132
	goto l
h:
	o = n
	goto i
j:
	p = n
	goto k
e:
	G = l0 + 84
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag & -1048577
	goto q
m:
	f = 19698788
	S = m.G0
	e = S - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if T&32 != 0 {
		goto r
	}
	if j == 19614240 {
		goto s
	}
	U = Fn2866(m, j, 19614240)
	a = m.M
	if U == 0 {
		goto t
	}
s:
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, V, 16855102)
	a = m.M
	d = -1
a:
	m.G0 = e + 16
	if d != 0 {
		goto u
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[179]))
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, af, ae, f)
	a = m.M
	return -1
n:
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = t + 1
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
w:
	Q = Fn1946(m, b, L, l1)
	a = m.M
	i = Q
	goto d
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	i = -1
	goto d
u:
	if 0 <= d {
		goto x
	}
	return -1
r:
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if W != 0 {
		goto y
	}
	d = 0
	goto a
t:
	Fn4503(m, 16937485, 3288)
	a = m.M
	d = -1
	goto a
y:
	X = *(*int32)(unsafe.Add(a, _consts[177]))
	if X != 19646544 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, _consts[178]))
	if w != -1 {
		F = w
		goto f
	}
z:
	x = Fn2347(m, f)
	a = m.M
	if x != -1 {
		F = x
		goto f
	}
	c = Fn4477(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	if Y == y {
		goto A
	}
	Fn4456(m, c)
	a = m.M
b:
	d = -1
	goto a
f:
	ac = Fn1978(m, b, f, F, 0)
	a = m.M
	d = ac
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z != 19614240 {
		goto B
	}
	B = 17017318
	C = y
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	ab = Fn4454(m, C, B, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
B:
	Z = Fn2866(m, z, 19614240)
	a = m.M
	if Z != 0 {
		goto D
	}
	A = 17017359
E:
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	B = A
	C = aa
	goto C
D:
	A = 17017318
	goto E
x:
	Fn2854(m, l0)
	a = m.M
	goto e
}
func Fn3045(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, b, O, o, P, p, Q, q, R, r, e, S, T, U, V int32
	var W, X, s, t, Y, Z, aa, ab, f, ac, u, v, w, x, ad, l int32
	var n, y, ae, g, z, A, af, B, h, C, ag, D, ah, E, F, ai int32
	var G, i, H, I, aj, ak, j, J, k, K, L, c int32
	_ = V
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b = Fn2873(m, l0, 19700848, d+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
h:
	o = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if p == o {
		q = o
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = Q
j:
	if q != 0 {
		c = -1
		goto a
	}
	R = m.G0
	r = 16
	e = R - r
	m.G0 = e
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4454(m, U, 17025215, e)
	a = m.M
	m.G0 = e + r
	c = -1
a:
	m.G0 = d + 16
	return c
i:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&1 != 0 {
		goto k
	}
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
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, Y, 16845819)
	a = m.M
	c = -1
	goto a
k:
	if b != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	B = -1
m:
	h = B
f:
	if h != -1 {
		j = h
		goto g
	}
	C = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if D == C {
		E = C
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ah
n:
	if E == 0 {
		j = -1
		goto g
	}
	F = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ai + 88
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if i == F {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, _consts[181]))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = ak
g:
	J = -2
	if uint32(j) < uint32(J) {
		goto o
	}
	k = J
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		c = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		c = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = k
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ab, 16928100)
		a = m.M
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(f)) {
		ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = ac * (1 - f&3)
		goto f
	}
	u = 3
	v = int32(uint32(f) >> (uint(u) % 32))
	w = f & u
	x = v<<2 + b
	ad = *(*int32)(unsafe.Add(a, uint32(x+8)))
	l = ad
	n = x + 4
	y = v + -1
q:
	if 3 < uint32(l) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	g = ae | l<<30
	z = y + -1
	if 0 < z {
		l = g
		n = n + -4
		y = z
		goto q
	}
	if g < 0 {
		goto r
	}
	h = g * (1 - w)
	goto f
c:
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, af, 16800745)
	a = m.M
	goto e
r:
	if uint32(w) < 2 {
		goto c
	}
	A = -2147483648
	if g == A {
		B = A
		goto m
	}
	goto c
o:
	k = j
	goto p
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, N, 16900653)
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
	if Z == 19617476 {
		goto e
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ab, 16796007)
	a = m.M
	e = aa
a:
	m.G0 = b + 16
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = Fn4626(m, 16941905, f, s, s)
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
	Fn4467(m, ad, 16796197)
	a = m.M
	e = ac
	goto a
c:
	e = 19619644
	goto a
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i+20))))
	if ae&1 != 0 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ag, 16927598)
		a = m.M
		e = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	p = 0
	j = Fn920(m, 19719924, b+12, -2147483647, p)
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
	Fn2323(m, j)
	a = m.M
	goto c
}
func Fn3127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	F = m.G0
	f = F - n
	m.G0 = f
	d = Fn509(m, o)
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
	if V == 19637168 {
		goto n
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, X, 16900653)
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
	q = Fn1792(m, d)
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
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn4470(m, s, I)
	a = m.M
	if J == H {
		goto a
	}
	Fn4460(m, i)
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
	Fn2323(m, d)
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
	O = Fn4459(m, i, p, 16846570, f)
	a = m.M
	goto a
p:
	t = -2147483648
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17038680
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = Fn4454(m, Z, 16914567, c)
	a = m.M
	h = Y
	goto c
}
func Fn3137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, c, d, g, h, z, A, i, j, b, k, B, l, n, o int32
	var p, q, C, r, s, t, u, e, v, D, w, x, E int32
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		z = *(*int32)(unsafe.Add(a, uint32(h+16)))
		A = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = z + A
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		B = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if B&4 == 0 {
		} else {
			Fn2054(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
		}
		n = 0
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		if l1 == n {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
			}
		}
		p = 0
		*(*int32)(unsafe.Add(a, uint32(b+20))) = p
		*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
		if l2 == p {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < q {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = q + 1
			}
		}
		*(*int64)(unsafe.Add(a, uint32(b+28))) = 0
		C = 0
		*(*uint16)(unsafe.Add(a, uint32(b+36))) = uint16(C)
		r = *(*int32)(unsafe.Add(a, _consts[9]))
		s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
		t = s + 4
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		v = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = u | D&3
		*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
		w = 1
		*(*uint8)(unsafe.Add(a, uint32(b+38))) = uint8(w)
		x = r + 3824
		E = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = E + w
		*(*int32)(unsafe.Add(a, uint32(e))) = s
		*(*int32)(unsafe.Add(a, uint32(t))) = e
	}
	return b
}
func Fn3149(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, V, W, n, u, X, Y, v, Z, aa, i, j, ab, ac, w, x int32
	var o, g, y, z, A, B, C, p, D, ad, E, ae, c, af, ag, F int32
	var k, f, ah, q, d, h, G, H, r, s, I, J, K, L, N, O int32
	var e, P, Q, R, S, t, T, U, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	n = l0 + 16
	u = b
j:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if Y == W {
		goto k
	}
	v = u + -1
	if v == 0 {
		goto e
	}
	n = n + 4
	u = v
	goto j
b:
	return l
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		l = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	l = l0
	goto b
k:
	if b != 0 {
		goto l
	}
	c = 19731580
c:
	if c == 0 {
		return 0
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	F = b
	k = 16
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ah != ag {
		goto n
	}
	q = 0
	d = Fn4798(m, 16879333)
	a = m.M
	if d == q {
		e = q
		goto a
	}
	h = Fn2348(m, d, 16872680)
	a = m.M
	if h != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		e = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	r = 0
	if H == r {
		N = r
		O = d
		goto f
	}
	e = r
a:
	if e != 0 {
		t = e
		goto d
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		l = P
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		l = P
		goto b
	}
	Fn2323(m, c)
	a = m.M
	return 0
l:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto c
	}
	if 20 < uint32(b) {
		goto p
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	i = aa + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if j == Z {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = ac + -1
	Fn2386(m, j)
	a = m.M
	o = j
q:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	g = o
r:
	y = b << 2
	if y == 0 {
		goto s
	}
	base.MemoryFill(m, g+16, int32(0), y)
s:
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	p = g + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	D = g + -4
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ad&3
	E = z + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	c = g
	goto c
h:
	c = 0
	goto c
t:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		g = x
		goto r
	}
	goto h
g:
	w = Fn4590(m, 19637168, b)
	a = m.M
	if w != 0 {
		o = w
		goto q
	}
	goto h
p:
	if 536870907 < uint32(b) {
		goto t
	}
	goto g
u:
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(c+k))) = t
	T = F + -1
	if T != 0 {
		F = T
		k = k + 4
		goto m
	}
	goto u
n:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		t = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	t = f
	goto d
f:
	Fn2323(m, O)
	a = m.M
	e = N
	goto a
o:
	s = Fn506(m, h, f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		e = s
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		e = s
		goto a
	}
	N = s
	O = h
	goto f
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn2065(m, l0, l1, l2)
	a = m.M
	b = t
a:
	return b
}
func Fn3283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[184]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[185]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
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
	p = k + 17119552 + c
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
	f = s + k + 17119552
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
func Fn3284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[184]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[185]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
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
	p = k + 17119552 + c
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
	f = s + k + 17119552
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
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, i, d, y, b, j, k, l, c, n, o, p, q, e int32
	var r, s, f, g, t, z, u, v int32
	var A, B int64
	if 1114111 < uint32(l0) {
		h = 0
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[184]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<8|l0&127<<1)+uint32(_consts[185]))))
	h = x
b:
	i = h << 4
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[187]))))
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
	p = k + 17119552 + c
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
	f = s + k + 17119552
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
func Fn3457(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, K, L, N, s, g, O, P, Q, d, t, u, v, w, x int32
	var e, y, l, z, A, B, n, h, i, j, k, f, R, S, T, b int32
	var U, C, D, V, W, o, X, Y, Z, aa, c, E, F, ab, G, p int32
	var H, ac, I, J int32
	_, _ = L, Q
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 19646544 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r <= 1073741823 {
		goto d
	}
	return l0
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if K&16 != 0 {
		goto e
	}
	L = 0
	N = m.G0
	s = 16
	g = N - s
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2441
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = Fn4459(m, O, P, 16855515, g)
	a = m.M
	m.G0 = g + s
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	return l0
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&64 != 0 {
		e = 127
		goto f
	}
	u = 2
	v = int32(uint32(t)>>(uint(u)%32)) & 7
	if v == u {
		goto g
	}
	w = 1114111
h:
	if v == 1 {
		goto i
	}
	x = w
j:
	e = x
f:
	if d != 0 {
		goto k
	}
	c = 19697544
a:
	if c != 0 {
		goto l
	}
	return 0
g:
	w = 65535
	goto h
i:
	x = 255
	goto j
l:
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if E&32 == 0 {
		goto m
	}
	if E&64 != 0 {
		goto n
	}
	F = 28
o:
	G = c + F
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto q
	}
	if p&64 != 0 {
		goto r
	}
	H = 28
s:
	I = l0 + H
t:
	J = int32(uint32(p)>>2) & 7 * d
	if J == 0 {
		goto u
	}
	base.MemoryCopy(m, G, I, J)
u:
	return c
k:
	if 128 <= uint32(e) {
		goto v
	}
	y = 1
	h = 20
	i = y
	j = 0
	k = 64
	f = y
b:
	if -1 < d {
		goto w
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, S, 16782917)
	a = m.M
	c = R
	goto a
x:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aa, 16782867)
	a = m.M
	c = Z
	goto a
v:
	l = 28
	if !(256 <= uint32(e)) {
		z = 1
		A = 0
		h = l
		i = z
		j = A
		k = A
		f = z
		goto b
	}
	if !(65536 <= uint32(e)) {
		B = 0
		h = l
		i = B
		j = 1
		k = B
		f = 2
		goto b
	}
	if 1114112 <= uint32(e) {
		goto x
	}
	n = 0
	h = l
	i = n
	j = n
	k = n
	f = 4
	goto b
w:
	if !(uint32(d) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		T = Fn4493(m)
		a = m.M
		c = T
		goto a
	}
	b = Fn2589(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		U = Fn4493(m)
		a = m.M
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	C = *(*int32)(unsafe.Add(a, _consts[190]))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = C + 1
y:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	D = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V&-256 | f<<2 | k | 32
	if !(127 < uint32(e)) {
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+d))) = uint8(W)
		c = b
		goto a
	}
	o = b + 28
	if i != 0 {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(o+d))) = uint8(X)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		Y = 0
		*(*uint16)(unsafe.Add(a, uint32(o+d<<1))) = uint16(Y)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+d<<2))) = 0
	c = b
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c+28)))
	G = ab
	goto p
n:
	F = 20
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = ac
	goto t
r:
	H = 20
	goto s
}
func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ab, c, ac, l, ad, ae, af, d, ag, ah, ai, y, aj, z, h int32
	var A, B, C, D, ak, E, F, al, G, H, am, q, an, ao, r, I int32
	var i, J, K, L, N, ap, O, P, aq, Q, R, ar, s, as, at, t int32
	var au, u, av, v, aw, S, ax, T, ay, U, b, az, n, o, aA, aB int32
	var j, aC, V, p, W, X, f, aD, Y, Z, w, x, aa, k, g int32
	_, _, _ = aj, aC, aD
	e = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ac = Fn4626(m, 16781838, l2, 1, 3)
	a = m.M
	if ac == 0 {
		g = e
		goto a
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 != 0 {
		goto o
	}
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if l != 19619644 {
		goto p
	}
	y = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16781838
	aj = Fn4454(m, ag, 16823403, d)
	a = m.M
	m.G0 = d + 16
	g = e
a:
	m.G0 = c + 16
	return g
o:
	z = 2147483647
	if l2 < 2 {
		u = z
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = c + 12
	if h == 19619644 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 19610276 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(D) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak * (E - D&3)
	r = E
g:
	if r == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		u = z
		goto e
	}
	I = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	J = c + I
	if i == 19619644 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 19610276 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(N) {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ap * (O - N&3)
	t = O
i:
	if t == 0 {
		g = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = au
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn3431(m, l0, l, av, u, 1)
	a = m.M
	if v != -1 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aw, 16920491)
	a = m.M
s:
	S = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if T == S {
		U = S
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = ay
t:
	if U != 0 {
		g = e
		goto a
	}
	b = -1
u:
	if 1029 < uint32(b+5) {
		goto v
	}
	k = b<<4 + 19674560
b:
	g = k
	goto a
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	y = ai
	goto q
j:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, B, ao, 16920040)
	a = m.M
	r = an
	goto g
c:
	r = q
	goto g
f:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if al == 0 {
		goto j
	}
	G = Fn507(m, h, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if am != 0 {
		q = 0
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	q = 1
	goto c
l:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, K, at, 16920040)
	a = m.M
	t = as
	goto i
d:
	t = s
	goto i
h:
	P = *(*int32)(unsafe.Add(a, uint32(L+48)))
	if P == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if aq == 0 {
		goto l
	}
	Q = Fn507(m, i, 0)
	a = m.M
	if Q != -1 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if R == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if ar != 0 {
		s = 0
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	s = 1
	goto d
r:
	if -1 < v {
		b = v
		goto u
	}
	goto s
v:
	if 2147483646 < uint32(b+1073741823) {
		goto w
	}
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if o == az {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = aB + -1
	Fn2386(m, o)
	a = m.M
	p = o
y:
	W = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ W - W
	X = 8
	*(*int32)(unsafe.Add(a, uint32(p+X))) = int32(uint32(b)>>30)&2 | X
	k = p
	goto b
w:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto z
	}
	aD = Fn4493(m)
	a = m.M
	k = 0
	goto b
x:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aC = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = V + 1
A:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto y
z:
	Y = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Z + 1
B:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Y - Y
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	aa = int32(uint32(x) >> 30)
	if aa != 0 {
		w = w + 4
		x = aa
		goto C
	}
	k = f
	goto b
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ac, c, ad, l, ae, af, ag, d, ah, ai, aj, y, ak, z, h int32
	var A, B, C, D, al, E, F, am, G, H, an, q, ao, ap, r, I int32
	var i, J, K, L, N, aq, O, P, ar, Q, R, as, s, at, au, t int32
	var av, u, aw, S, v, ax, T, ay, U, az, V, b, aA, n, o, aB int32
	var aC, j, aD, W, p, X, Y, f, aE, Z, aa, w, x, ab, k, g int32
	_, _, _ = ak, aD, aE
	e = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ad = Fn4626(m, 16781793, l2, 1, 3)
	a = m.M
	if ad == 0 {
		g = e
		goto a
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		goto o
	}
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	if l != 19619644 {
		goto p
	}
	y = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16781793
	ak = Fn4454(m, ah, 16823403, d)
	a = m.M
	m.G0 = d + 16
	g = e
a:
	m.G0 = c + 16
	return g
o:
	z = 2147483647
	if l2 < 2 {
		u = z
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = c + 12
	if h == 19619644 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 19610276 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(D) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = al * (E - D&3)
	r = E
g:
	if r == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		u = z
		goto e
	}
	I = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	J = c + I
	if i == 19619644 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 19610276 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(N) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq * (O - N&3)
	t = O
i:
	if t == 0 {
		g = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = av
e:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = -1
	v = Fn3431(m, l0, l, aw, u, S)
	a = m.M
	if v != S {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ax, 16920491)
	a = m.M
s:
	T = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if U == T {
		V = T
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = az
t:
	if V != 0 {
		g = e
		goto a
	}
	b = -1
u:
	if 1029 < uint32(b+5) {
		goto v
	}
	k = b<<4 + 19674560
b:
	g = k
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	y = aj
	goto q
j:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, B, ap, 16920040)
	a = m.M
	r = ao
	goto g
c:
	r = q
	goto g
f:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if am == 0 {
		goto j
	}
	G = Fn507(m, h, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if an != 0 {
		q = 0
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	q = 1
	goto c
l:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, K, au, 16920040)
	a = m.M
	t = at
	goto i
d:
	t = s
	goto i
h:
	P = *(*int32)(unsafe.Add(a, uint32(L+48)))
	if P == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if ar == 0 {
		goto l
	}
	Q = Fn507(m, i, 0)
	a = m.M
	if Q != -1 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if R == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if as != 0 {
		s = 0
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	s = 1
	goto d
r:
	if -1 < v {
		b = v
		goto u
	}
	goto s
v:
	if 2147483646 < uint32(b+1073741823) {
		goto w
	}
	aA = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if o == aA {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = aC + -1
	Fn2386(m, o)
	a = m.M
	p = o
y:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(p+Y))) = int32(uint32(b)>>30)&2 | Y
	k = p
	goto b
w:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto z
	}
	aE = Fn4493(m)
	a = m.M
	k = 0
	goto b
x:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aD = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = W + 1
A:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto y
z:
	Z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	aa = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = aa + 1
B:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Z - Z
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	ab = int32(uint32(x) >> 30)
	if ab != 0 {
		w = w + 4
		x = ab
		goto C
	}
	k = f
	goto b
}
func Fn3572(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19571608
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = D
	goto f
d:
	l = 20
	goto e
a:
	return 19571624
i:
	j = b
	z = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		goto k
	}
	A = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[184]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|k&127<<(uint(A)%32))+uint32(_consts[185]))))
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
	return 19571608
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[184]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<8|d&127<<(uint(w)%32))+uint32(_consts[185]))))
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
	y = 19571624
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
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[184]))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<8|i&127<<(uint(t)%32))+uint32(_consts[185]))))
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
	return 19571608
s:
	f = b
	o = c
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		goto x
	}
	p = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[184]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<8|g&127<<(uint(p)%32))+uint32(_consts[185]))))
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
	return 19571608
n:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = J
	goto b
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = I
	goto b
q:
	y = 19571608
	goto r
}
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19571608
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 19571624
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[184]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[185]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[191]))))
	if int32(uint32(P)>>2)&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 19571608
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[184]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[185]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[191]))))
	if int32(uint32(L)>>2)&1 != 0 {
		goto o
	}
	v = 19571624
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[184]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[185]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[191]))))
	if int32(uint32(F)>>2)&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 19571608
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[184]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[185]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[191]))))
	if int32(uint32(C)>>2)&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 19571608
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 19571608
	goto p
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19571608
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 19571624
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[184]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[185]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[191]))))
	if int32(uint32(P)>>11)&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 19571608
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[184]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[185]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[191]))))
	if int32(uint32(L)>>11)&1 != 0 {
		goto o
	}
	v = 19571624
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[184]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[185]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[191]))))
	if int32(uint32(F)>>11)&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 19571608
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[184]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[185]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[191]))))
	if int32(uint32(C)>>11)&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 19571608
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 19571608
	goto p
}
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19571608
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = z
	goto f
d:
	l = 20
	goto e
a:
	return 19571624
i:
	j = b
	w = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1114111 < uint32(k) {
		x = 0
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[184]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|k&127<<1)+uint32(_consts[185]))))
	x = O
k:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[191]))))
	if P&1 == 0 {
		goto a
	}
	y = w + -1
	if y != 0 {
		j = j + 4
		w = y
		goto j
	}
	return 19571608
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[184]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<8|d&127<<1)+uint32(_consts[185]))))
	u = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[191]))))
	if L&1 != 0 {
		goto o
	}
	v = 19571624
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
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[184]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|i&127<<1)+uint32(_consts[185]))))
	s = E
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[191]))))
	if F&1 == 0 {
		goto a
	}
	t = r + -1
	if t != 0 {
		h = h + 2
		r = t
		goto r
	}
	return 19571608
q:
	f = b
	o = c
t:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 1114111 < uint32(g) {
		p = 0
		goto u
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[184]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<8|g&127<<1)+uint32(_consts[185]))))
	p = B
u:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<4)+uint32(_consts[191]))))
	if C&1 == 0 {
		goto a
	}
	q = o + -1
	if q != 0 {
		f = f + 1
		o = q
		goto t
	}
	return 19571608
m:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = H
	goto b
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = G
	goto b
o:
	v = 19571608
	goto p
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, o, B, b, p, f, h, q, i, C, D, r, E, s, j int32
	var t, k, F, G, u, H, v, I, J, K, d, L, N, w, O, x int32
	var l, y, n, P, Q, z, R, A, e int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g&32 == 0 {
		goto d
	}
	if g&64 != 0 {
		goto e
	}
	o = 28
f:
	b = l0 + o
g:
	p = int32(uint32(g)>>2) & 7
	if c == 1 {
		goto h
	}
	f = 19571608
	if c < 1 {
		e = f
		goto a
	}
	switch p + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	l = b
	y = c
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1114111 < uint32(n) {
		z = 0
		goto l
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[184]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<8|n&127<<1)+uint32(_consts[185]))))
	z = Q
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[191]))))
	if int32(uint32(R)>>10)&1 == 0 {
		goto b
	}
	A = y + -1
	if A != 0 {
		l = l + 4
		y = A
		goto k
	}
	e = f
a:
	return e
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = B
	goto g
e:
	o = 20
	goto f
b:
	e = 19571624
	goto a
h:
	switch p + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	d = K
c:
	if 1114111 < uint32(d) {
		w = 0
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[184]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<8|d&127<<1)+uint32(_consts[185]))))
	w = N
o:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[191]))))
	if int32(uint32(O)>>10)&1 != 0 {
		goto p
	}
	x = 19571624
q:
	return x
j:
	j = b
	t = c
r:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 1114111 < uint32(k) {
		u = 0
		goto s
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[184]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<8|k&127<<1)+uint32(_consts[185]))))
	u = G
s:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[191]))))
	if int32(uint32(H)>>10)&1 == 0 {
		goto b
	}
	v = t + -1
	if v != 0 {
		j = j + 2
		t = v
		goto r
	}
	e = f
	goto a
i:
	h = b
	q = c
t:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 1114111 < uint32(i) {
		r = 0
		goto u
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[184]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<8|i&127<<1)+uint32(_consts[185]))))
	r = D
u:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[191]))))
	if int32(uint32(E)>>10)&1 == 0 {
		goto b
	}
	s = q + -1
	if s != 0 {
		h = h + 1
		q = s
		goto t
	}
	e = f
	goto a
n:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	d = J
	goto c
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = I
	goto c
p:
	x = 19571608
	goto q
}
func Fn3586(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2441
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = Fn4459(m, W, X, 16855515, i)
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
	c = 19697544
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
	Q = 17018132
	u = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	o = Fn5126(m, Q, u)
	a = m.M
	if o < u {
		p = u
		goto b
	}
	if o != 0 {
		goto v
	}
	p = 19619644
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
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aa, 16782917)
	a = m.M
	c = Z
	goto a
y:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, ai, 16782867)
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
		ab = Fn4493(m)
		a = m.M
		c = ab
		goto a
	}
	b = Fn2589(m, j+g*(e+1))
	a = m.M
	if b == 0 {
		ac = Fn4493(m)
		a = m.M
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	H = *(*int32)(unsafe.Add(a, _consts[190]))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[190])) = H + 1
z:
	Fn2386(m, b)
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
		an = Fn5127(m, d+8, d+4)
		a = m.M
		p = an
		goto b
	}
	ao = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = ao
	goto b
}
func Fn3625(m *base.Module, l0 int32) {
	a := m.M
	var j, e, k, f, y, l, n, z, A, B, o, C, D, b, p, E int32
	var F, G, H, q, g, r, s, I, t, J, h, c, K, i, u, d int32
	var v, w, x, L, N int32
	j = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto c
	}
	k = -4
	f = l0 + k
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = y & k
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	n = e + 4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z&3 | l
	A = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	o = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D & 1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if -1 < E {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if F&2 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(b+180)))
	q = H + -1
	g = G + q*28
	r = g + 91548
	if 10 < uint32(q) {
		goto e
	}
	s = g + 97240
f:
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	if I == b {
		goto g
	}
	t = s
h:
	h = t + 24
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != l0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 19619644
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i+24))) = c
k:
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
l:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
d:
	u = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if d == v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+160)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(p+104)))
	h = b + J
	goto i
e:
	s = r
	goto f
g:
	t = r
	goto h
}
func Fn3714(m *base.Module, l0 int32) {
	a := m.M
	var U, b, u, V, h, W, v, l, X, Y, n, Z, w, e, aa, x int32
	var y, ab, c, i, z, A, B, ac, ad, C, ae, D, af, o, E, F int32
	var f, G, ag, H, ah, I, J, ai, K, p, q, aj, L, N, ak, r int32
	var g, s, al, O, j, P, Q, d, R, S, k, am, T, t int32
	_ = aa
	U = m.G0
	b = U - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	V = m.G0
	h = V - 16
	m.G0 = h
	W = Fn5246(m, u)
	a = m.M
	if W != 0 {
		goto h
	}
	v = Fn4799(m, 19723932)
	a = m.M
	if v != 0 {
		e = v
		goto e
	}
	l = 0
	X = *(*int32)(unsafe.Add(a, _consts[192]))
	Y = Fn4474(m, X)
	a = m.M
	if Y == l {
		c = l
		goto a
	}
	Fn4479(m)
	a = m.M
	c = l
a:
	m.G0 = h + 16
	if c == 0 {
		f = 1
		goto b
	}
	i = Fn903(m, c, l0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	if i != 0 {
		goto i
	}
	B = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if C == B {
		D = B
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ae
j:
	af = Fn4470(m, D, ac)
	a = m.M
	f = base.B2i32(af == 0)
b:
	G = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if H == G {
		I = G
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ah
k:
	if I != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
		J = b + 32
		ai = m.G0
		K = 16
		p = ai - K
		m.G0 = p
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
		Fn4472(m, 16961385, J, 0)
		a = m.M
		m.G0 = p + K
	}
	if f == 0 {
		goto l
	}
	q = 16
	aj = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = b + q
	ak = m.G0
	r = ak - q
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	g = Fn3324(m, 16925912, N)
	a = m.M
	if g != 0 {
		goto m
	}
	k = -1
c:
	m.G0 = r + 16
	if !(-1 < k) {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		am = m.G0
		T = 16
		t = am - T
		m.G0 = t
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
		Fn4472(m, 16961385, b, 0)
		a = m.M
		m.G0 = t + T
	}
l:
	m.G0 = b + 48
	return
e:
	aa = Fn2340(m, e, 19705864, h+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = ab
	goto a
h:
	n = 0
	Z = Fn4732(m, u)
	a = m.M
	if Z == n {
		c = n
		goto a
	}
	w = Fn4741(m, 19723932)
	a = m.M
	if w == 0 {
		c = n
		goto a
	}
	e = w
	goto e
i:
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = o
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		f = o
		goto b
	}
	Fn2323(m, i)
	a = m.M
	f = o
	goto b
m:
	s = 0
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	if L != 0 {
		goto n
	}
	O = al
o:
	j = Fn3700(m, g, O, 1, l0, 0)
	a = m.M
	if j != 0 {
		goto p
	}
	d = -1
d:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		k = d
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		k = d
		goto c
	}
	Fn2323(m, g)
	a = m.M
	k = d
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		d = s
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		d = s
		goto d
	}
	Fn2323(m, j)
	a = m.M
	d = s
	goto d
n:
	O = L
	goto o
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	Fn2582(m, X)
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
	am = Fn3915(m, al, l1, b+V)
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
	aj = Fn3914(m, T, l1, b+4)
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
	u = Fn3907(m, c)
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
	z = Fn3767(m, x, y, x, y+4, l1)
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
	ab = Fn3914(m, J, l1, b+t)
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
	ad = Fn3907(m, c)
	a = m.M
	if ad == 0 {
		d = L
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = 0
	o = Fn3727(m, 1, l1)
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
	O = Fn3789(m, o, af, ag, ah, ai, l1)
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
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, K, L, N, O, i, s, P, Q, R, S, T, j, t, u int32
	var U, n, v, V, W, X, Y, f, Z, k, w, x, d, e, aa, ab int32
	var y, ac, ad, ae, af, ag, ah, z, A, o, B, C, D, p, q, ai int32
	var aj, E, F, g, ak, h, al, l, G, H, r, I, c int32
	_ = T
	J = m.G0
	b = J - 16
	m.G0 = b
	if l0 == 19651392 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	K = 148
	L = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	N = *(*int32)(unsafe.Add(a, _consts[193]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Y, 16900653)
	a = m.M
	g = X
b:
	m.G0 = n + 16
	if g == 0 {
		c = t
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn591(m, ak)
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
	if P == 19611248 {
		goto j
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 16841126
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = Fn4454(m, S, 16804505, i)
	a = m.M
	j = R
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Z = Fn4626(m, 16841126, f, u, u)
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
	Fn2323(m, h)
	a = m.M
	c = 0
	goto a
}
func Fn3992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, d, A, h, B, C, D, E, F, G, H, i, e, j int32
	var I, k, J, l, g, K, L, n, N, o, O, p, P, q, f, r int32
	var s, t, u, Q, v, R, w, x, S, T, b int32
	_ = F
	y = m.G0
	c = y - 16
	m.G0 = c
	if uint32(l2+-1) < 2 {
		goto c
	}
	z = Fn4626(m, 16784119, l2, 1, 2)
	a = m.M
	if z != 0 {
		goto c
	}
	b = 0
a:
	m.G0 = c + 16
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h = *(*int32)(unsafe.Add(a, uint32(A+112)))
	if base.B2i32(h != 0)&base.B2i32(h != 51) == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d+4)))
		C = *(*int32)(unsafe.Add(a, uint32(B+12)))
		*(*int32)(unsafe.Add(a, uint32(c))) = C
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		F = Fn4454(m, E, 16837064, c)
		a = m.M
		b = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+112)))
	i = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
	if l2 < 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if k == j {
		l = j
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = J
e:
	if l == 0 {
		goto b
	}
	g = 0
	K = *(*int32)(unsafe.Add(a, _consts[194]))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if n == g {
		o = g
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = N
f:
	O = Fn4470(m, o, K)
	a = m.M
	if O == 0 {
		b = g
		goto a
	}
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	q = P + 88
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
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t <= 1073741823 {
		goto g
	}
	b = e
	goto a
d:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if v == u {
		w = u
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = R
h:
	if w == 0 {
		goto i
	}
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	b = e
	goto a
i:
	x = 0
	S = *(*int32)(unsafe.Add(a, _consts[194]))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, T, S, x)
	a = m.M
	b = x
	goto a
}
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 16924186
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	c = Fn3310(m, b)
	a = m.M
	if c == J {
		goto c
	}
	Fn4458(m, l0, K, c)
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
c:
	goto f
d:
	b = 16999449
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 <= q {
		goto i
	}
	return 0
g:
	o = 16924186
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
	D = *(*int32)(unsafe.Add(a, _consts[195]))
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn617(m, E, l1, D)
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
	H = *(*int32)(unsafe.Add(a, _consts[195]))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn617(m, I, F, H)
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
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = Fn4148(m, d, ah+1)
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
	H = 19699776
	al = m.G0
	e = al - 16
	m.G0 = e
	I = -1
	am = Fn1954(m, o, H, e+12)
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
	p = Fn1812(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		c = I
		goto a
	}
	L = -1
	an = Fn1964(m, o, H, p)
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
	as = Fn4148(m, f, ar+1)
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
	Z = *(*int32)(unsafe.Add(a, _consts[196]))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, _consts[196])) = aa
	if aa != 0 {
		goto g
	}
	Fn2323(m, 19699776)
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
	au = Fn4177(m, l0, b, l2, l3)
	a = m.M
	y = au
c:
	m.G0 = b + 48
	return y
e:
	Fn2323(m, R)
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
	ao = Fn1790(m, J)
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
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = Fn4148(m, c, aa+1)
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
	E = Fn597(m, ad, l2)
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
	e = Fn3324(m, 16852488, G)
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
	Fn4522(m, e, af, ag, ah+H, ai, aj+H)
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
	Fn2323(m, e)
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
	aq = Fn4148(m, d, ap+1)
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
	Fn4503(m, 16937432, 569)
	a = m.M
	w = -1
	goto f
n:
	aw = Fn1700(m, f, l2)
	a = m.M
	w = aw
	goto f
o:
	W = -1
	goto p
}
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, x, b, S, l, f, y, T, z, c, A, n, U, V, B, W int32
	var C, D, g, o, X, p, h, q, E, Y, d, F, r, Z, aa, G int32
	var ab, H, I, i, s, ac, t, j, J, ad, K, e, L, u, ae, af int32
	var N, ag, O, P, k, v, Q, w int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	R = m.G0
	x = 48
	b = R - x
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	l = *(*int32)(unsafe.Add(a, uint32(S+28)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	f = -1
	y = b + 32
	T = m.G0
	z = 16
	c = T - z
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	A = l + 8
	aj = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	n = l + z
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn4148(m, c, U+1)
	a = m.M
	if V == f {
		o = f
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(A))) = B
		W = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l+12))) = W
		C = *(*int32)(unsafe.Add(a, uint32(n)))
		D = C + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = D
		if D == 0 {
			o = f
		} else {
			g = B + C*44
			*(*int32)(unsafe.Add(a, uint32(g))) = 57
			*(*int32)(unsafe.Add(a, uint32(g+4))) = 3
			ak = *(*int64)(unsafe.Add(a, uint32(y)))
			*(*int64)(unsafe.Add(a, uint32(g+8))) = ak
			al = *(*int64)(unsafe.Add(a, uint32(y)+8))
			*(*int64)(unsafe.Add(a, uint32(g+16))) = al
			o = 0
		}
	}
	m.G0 = c + 16
	if o == -1 {
		w = f
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		p = *(*int32)(unsafe.Add(a, uint32(X+28)))
		am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
		h = -1
		q = 16
		E = b + q
		Y = m.G0
		d = Y - q
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
		F = p + 8
		ao = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(d))) = ao
		r = p + q
		Z = *(*int32)(unsafe.Add(a, uint32(r)))
		aa = Fn4148(m, d, Z+1)
		a = m.M
		if aa == h {
			s = h
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(F))) = G
			ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(p+12))) = ab
			H = *(*int32)(unsafe.Add(a, uint32(r)))
			I = H + 1
			*(*int32)(unsafe.Add(a, uint32(r))) = I
			if I == 0 {
				s = h
			} else {
				i = G + H*44
				*(*int32)(unsafe.Add(a, uint32(i))) = 27
				*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
				ap = *(*int64)(unsafe.Add(a, uint32(E)))
				*(*int64)(unsafe.Add(a, uint32(i+8))) = ap
				aq = *(*int64)(unsafe.Add(a, uint32(E)+8))
				*(*int64)(unsafe.Add(a, uint32(i+16))) = aq
				s = 0
			}
		}
		m.G0 = d + 16
		if s == -1 {
			w = h
		} else {
			ac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			t = *(*int32)(unsafe.Add(a, uint32(ac+28)))
			ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
			as = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b))) = as
			j = -1
			J = 1
			ad = m.G0
			K = 16
			e = ad - K
			m.G0 = e
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
			L = t + 8
			at = *(*int64)(unsafe.Add(a, uint32(L)))
			*(*int64)(unsafe.Add(a, uint32(e))) = at
			u = t + K
			ae = *(*int32)(unsafe.Add(a, uint32(u)))
			af = Fn4148(m, e, ae+J)
			a = m.M
			if af == j {
				v = j
			} else {
				N = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(L))) = N
				ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
				*(*int32)(unsafe.Add(a, uint32(t+12))) = ag
				O = *(*int32)(unsafe.Add(a, uint32(u)))
				P = O + 1
				*(*int32)(unsafe.Add(a, uint32(u))) = P
				if P == 0 {
					v = j
				} else {
					k = N + O*44
					*(*int32)(unsafe.Add(a, uint32(k))) = 104
					*(*int32)(unsafe.Add(a, uint32(k+4))) = J
					au = *(*int64)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(k+8))) = au
					av = *(*int64)(unsafe.Add(a, uint32(b)+8))
					*(*int64)(unsafe.Add(a, uint32(k+16))) = av
					v = 0
				}
			}
			m.G0 = e + 16
			if v == -1 {
				Q = j
			} else {
				Q = 0
			}
			w = Q
		}
	}
	m.G0 = b + 48
	return w
}
func Fn4289(m *base.Module) int32 {
	a := m.M
	var W, p, q, r, e, f, X, Y, s, b, t, u, v, w, x, y int32
	var z, A, k, B, Z, C, aa, g, h, D, l, ab, i, j, ac, ad int32
	var E, F, n, G, H, ae, af, I, J, d, K, ag, L, c, N, O int32
	var P, Q, R, o, S, ah, T, ai int32
	var U, V int64
	W = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if q != 0 {
		D = q
		goto d
	}
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	if f == r {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))) = Y + -1
	Fn2386(m, f)
	a = m.M
	b = f
f:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = U
	*(*int64)(unsafe.Add(a, uint32(b+8))) = U
	t = Fn4679(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	if t != 0 {
		goto g
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		g = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		g = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	h = 0
h:
	if h == 0 {
		L = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = h
	D = h
d:
	l = *(*int32)(unsafe.Add(a, uint32(D+12)))
	ab = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	if j == ab {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202]))) = ad + -1
	Fn2386(m, j)
	a = m.M
	c = j
j:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = V
	*(*int64)(unsafe.Add(a, uint32(c+8))) = V
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
k:
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = c + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	S = c + -4
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | ah&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l
	T = O + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	return c
b:
	return L
a:
	h = g
	goto h
e:
	s = Fn4588(m, 19655200)
	a = m.M
	if s == 0 {
		g = r
		goto a
	}
	b = s
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | Z&3
	C = x + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	g = b
	goto a
i:
	E = 19655200
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[198]))
	G = *(*int32)(unsafe.Add(a, _consts[199]))
	if n&4 == F {
		J = G
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[200]))
	ae = *(*int32)(unsafe.Add(a, uint32(H+16)))
	af = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = ae + af
	J = G + I<<2 + (I+3)&-4 + 4
l:
	d = Fn4589(m, J, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != F))<<3)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = E
	K = *(*int32)(unsafe.Add(a, _consts[201]))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[201])) = K + 1
m:
	Fn2386(m, d)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[198])))
	if ag&4 == 0 {
		goto c
	}
	Fn2054(m, d, E)
	a = m.M
c:
	if d != 0 {
		c = d
		goto j
	}
	L = 0
	goto b
}
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, O, b, c, P, w, Q, j, R, S, T, e, U, x, V, k int32
	var W, q, X, f, Y, Z, aa, ab, i, ac, ad, ae, af, ag, ah, ai int32
	var y, z, aj, ak, al, am, A, l, an, ao, r, B, g, ap, s, C int32
	var n, D, E, F, G, aq, t, ar, H, I, as, h, at, J, au, o int32
	var av, d, aw, p, ax, K, L, N, u int32
	var ay, az, aA, aB int64
	_, _, _, _, _ = ab, af, ah, aj, ak
	v = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == v {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if P == 0 {
		goto f
	}
	Fn4341(m, c)
	a = m.M
f:
	w = c + 16
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q & -17
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = j
	*(*int32)(unsafe.Add(a, _consts[9])) = j
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4654(m, R, c, j)
	a = m.M
e:
	Fn5240(m, b+44, b+60, l0, 3)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if base.B2i32(S != 0) == 0 {
		goto g
	}
	T = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+120)))
	if U == 0 {
		goto i
	}
	Fn4341(m, e)
	a = m.M
i:
	x = e + 16
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V & -17
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e+32))) = k
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	*(*int32)(unsafe.Add(a, _consts[1])) = k
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Fn4654(m, W, e, k)
	a = m.M
h:
	if c == 0 {
		goto j
	}
	Fn5299(m, c)
	a = m.M
j:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	q = b + 8
	X = m.G0
	f = X - 32
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y == 1 {
		goto k
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = Fn4454(m, aa, 16838194, Z)
	a = m.M
b:
	m.G0 = f + 32
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	A = am + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[203]))
	Fn4467(m, ao, 16929539)
	a = m.M
	if l == an {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	B = r + 88
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = l
c:
	u = v
d:
	m.G0 = b + 64
	return u
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if l1 != 0 {
		goto m
	}
	H = 4
n:
	*(*int32)(unsafe.Add(a, uint32(t+3664))) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	N = c
p:
	if l3 == 0 {
		u = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	u = t
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if i == 0 {
		goto q
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac != 0 {
		goto r
	}
q:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	af = Fn4454(m, ae, 16906996, ad)
	a = m.M
	goto b
r:
	ag = Fn9534(m, i, 16929571)
	a = m.M
	if ag == 0 {
		ah = Fn4493(m)
		a = m.M
		goto b
	}
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if z != ai {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
		aj = Fn4454(m, y, 16834845, f+16)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	ak = Fn4454(m, y, 16835002, f)
	a = m.M
	goto b
a:
	goto c
l:
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap == 0 {
		goto s
	}
	s = r + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = C
	Fn1187(m, g, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	if n == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(r+88))) = l
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = ar
	goto n
o:
	Fn5277(m, I)
	a = m.M
	as = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == as {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if at == 0 {
		goto u
	}
	Fn4341(m, h)
	a = m.M
u:
	J = h + 16
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = au & -17
	o = 0
	*(*int32)(unsafe.Add(a, uint32(h+32))) = o
	*(*int32)(unsafe.Add(a, _consts[9])) = o
	*(*int32)(unsafe.Add(a, _consts[1])) = o
	av = *(*int32)(unsafe.Add(a, uint32(h+8)))
	Fn4654(m, av, h, o)
	a = m.M
t:
	if c == 0 {
		goto v
	}
	Fn5299(m, c)
	a = m.M
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = m.G0
	p = aw - 16
	m.G0 = p
	if d == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == ax {
		goto x
	}
	K = 0
	Fn5280(m, d, K, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != L+114856 {
		goto y
	}
	base.MemoryCopy(m, d, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(L+3700))) = d
z:
	m.G0 = p + 16
	N = 0
	goto p
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Fn5249(m, 16890179, 16788511, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn5245(m, 16890179, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2578(m, d)
	a = m.M
	goto z
}
func Fn4502(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, i, o, S, q, v, w, T, U, x, V, f, y, r, z, s int32
	var W, g, A, X, Y, e, t, u, Z, p, aa, B, j, ab, k, C int32
	var D, l, ac, n, E, F, c, G, ad, ae, af, ag, h, H, I, b int32
	var J, K, L, N, O, P, Q, d int32
	R = m.G0
	i = R - 16
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	q = -1
	v = 16789175
	w = Fn9540(m, v)
	a = m.M
	if q < w {
		goto g
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, U, 16876201)
	a = m.M
	f = T
h:
	if f == 0 {
		d = q
		goto b
	}
	Fn4458(m, o, S, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		d = q
		goto b
	}
	r = -1
	z = y + r
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z == 0 {
		P = f
		Q = r
		goto d
	}
	d = r
b:
	m.G0 = i + 16
	return d
d:
	Fn2323(m, P)
	a = m.M
	d = Q
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	s = -1
	W = m.G0
	g = W - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	A = g + 12
	Fn3245(m, A)
	a = m.M
	X = Fn3325(m, A, 16920511, i)
	a = m.M
	if s < X {
		goto i
	}
	Fn3249(m, g+12)
	a = m.M
	e = 0
j:
	m.G0 = g + 48
	if e == 0 {
		d = s
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[204]))
	Z = m.G0
	p = Z - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	aa = *(*int32)(unsafe.Add(a, _consts[192]))
	B = Fn616(m, u, aa)
	a = m.M
	if B < t {
		b = t
		goto a
	}
	if B != 0 {
		goto k
	}
	j = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	k = Fn3310(m, 16838686)
	a = m.M
	if k == j {
		b = j
		goto a
	}
	Fn4458(m, o, ab, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		b = j
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		b = j
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = j
a:
	m.G0 = p + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if b == 0 {
		d = s
		goto b
	}
	Fn4458(m, o, u, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = 0
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = 0
	if N != 0 {
		d = O
		goto b
	}
	P = b
	Q = O
	goto d
g:
	x = 0
	V = Fn3308(m, v, w, 1, x, x)
	a = m.M
	f = V
	goto h
i:
	Y = Fn3264(m, g+12)
	a = m.M
	e = Y
	goto j
k:
	if e != 0 {
		goto l
	}
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn3310(m, 16789347)
	a = m.M
	if n == l {
		b = l
		goto a
	}
	Fn4458(m, o, ac, n)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		b = l
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		b = l
		goto a
	}
	Fn2323(m, n)
	a = m.M
	b = l
	goto a
l:
	c = Fn1927(m)
	a = m.M
	if c == 0 {
		b = t
		goto a
	}
	if l0 != 0 {
		goto m
	}
	G = 19619644
n:
	ad = Fn2031(m, c, 16898845, G)
	a = m.M
	if ad < 0 {
		h = 0
		goto c
	}
	ae = Fn2031(m, c, 16875198, 19619644)
	a = m.M
	if ae < 0 {
		h = 0
		goto c
	}
	af = Fn2031(m, c, 16866944, 19619644)
	a = m.M
	if af < 0 {
		h = 0
		goto c
	}
	ag = Fn895(m, u, p+12, 1, c)
	a = m.M
	h = ag
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = h
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		b = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = h
	goto a
m:
	G = l0
	goto n
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, h, i, j, d, k, l, g, v, c, f, w, x, y, e int32
	var n, o, z, A, B, p, q, r, s, t int32
	_ = z
	u = m.G0
	b = u - 32
	m.G0 = b
	h = Fn4520(m, l1, l2, 0)
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	i = 19619644
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < j {
		d = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = j + 1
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
	l = 17010724
	g = 0
	v = m.G0
	c = v - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	f = Fn5126(m, l, g)
	a = m.M
	if f < g {
		e = g
		goto b
	}
	if f != 0 {
		goto f
	}
	e = 19619644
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
	Fn2323(m, t)
	a = m.M
	goto a
g:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4458(m, A, B, e)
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
	Fn2323(m, d)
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
		x = Fn5127(m, c+8, c+4)
		a = m.M
		e = x
		goto b
	}
	y = Fn5128(m, c+8, c+4, 0, f)
	a = m.M
	e = y
	goto b
}
func Fn4529(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, i, k, d, b, t, u, e, l, n, f, o, v, c int32
	var p, q, w, x, y, r, s int32
	_ = u
	if l0 != 0 {
		goto a
	}
	d = 0
b:
	b = Fn2579(m, d)
	a = m.M
	if b != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn1228(m, t)
	a = m.M
	return -1
a:
	g = -1
	h = l0
d:
	j = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if g < j {
		goto e
	}
	i = g
f:
	k = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if k != 0 {
		g = i
		h = k
		goto d
	}
	d = i<<2 + 4
	goto b
e:
	i = j
	goto f
c:
	if d == 0 {
		goto g
	}
	base.MemoryFill(m, b, int32(0), d)
g:
	if l0 == 0 {
		goto h
	}
	e = l0
i:
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if l < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+l<<2))) = e
j:
	n = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if n != 0 {
		e = n
		goto i
	}
	f = l0
k:
	o = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if o < 1 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = v
	p = o
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(q+-263) < 3 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[205])))
	if w&8 == 0 {
		goto o
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = *(*int32)(unsafe.Add(a, uint32(b+x<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = y
o:
	r = p + -1
	if r != 0 {
		c = c + 32
		p = r
		goto m
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if s != 0 {
		f = s
		goto k
	}
h:
	Fn2582(m, b)
	a = m.M
	return 0
}
func Fn4539(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, h, F, t, u, G, j, H, b, d, I, e, v, k, ak, w int32
	var J, K, n, x, al, o, L, N, am, O, P, p, f, i, Q, y int32
	var R, q, z, S, an, T, U, V, W, A, X, Y, g, l, Z, ao int32
	var B, C, aa, ab, r, ap, ac, aq, ad, s, ar, ae, af, c, ag, ah int32
	var ai, aj, D int32
	var as, at, au, av, aw, ax int64
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto h
	}
	A = 0
i:
	if A == -1 {
		D = -1
		goto d
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y == X {
		ai = X
		goto j
	}
	g = 0
	l = Y
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if Z < 1 {
		c = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+12)))
	B = ao + Z<<5
	C = B + -32
	if C == 0 {
		c = g
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aa+-74) < 3 {
		goto e
	}
	switch aa + -257 {
	case 0, 3:
		goto e
	default:
		c = g
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ag != 0 {
		g = c
		l = ag
		goto k
	}
	ah = -1
	if c == ah {
		D = ah
		goto d
	}
	ai = c
j:
	aj = 0
	if aj < ai+A {
		goto g
	}
	D = aj
d:
	return D
h:
	h = E
	F = 0
l:
	t = h + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 <= u {
		goto m
	}
	R = u
	q = 0
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = q
	z = R - q
	S = z << 5
	if S == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(h+12)))
	base.MemoryFill(m, an+q<<5, int32(0), S)
o:
	T = -1
	if z == T {
		W = T
		goto p
	}
	U = z + F
	V = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if V != 0 {
		h = V
		F = U
		goto l
	}
	W = U
p:
	A = W
	goto i
m:
	G = 0
	j = G
	H = u
	b = G
	d = -1
q:
	I = *(*int32)(unsafe.Add(a, uint32(h+12)))
	e = I + j<<5
	v = e + 8
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 25 {
		goto a
	}
	if k < 0 {
		f = b
		i = d
		goto c
	}
	if d == k {
		f = b
		i = d
		goto c
	}
	if H+-1 <= j {
		goto r
	}
	w = e + 40
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if J == k {
		f = b
		i = d
		goto c
	}
	if -1 < J {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w))) = at
	f = b
	i = d
c:
	Q = j + 1
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q < y {
		j = Q
		H = y
		b = f
		d = i
		goto q
	}
	R = y
	q = f
	goto n
a:
	if b == j {
		goto s
	}
	p = I + b<<5
	au = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(p))) = ax
s:
	f = b + 1
	i = k
	goto c
r:
	K = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if K == 0 {
		goto a
	}
	n = K
t:
	x = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if x == 0 {
		goto u
	}
	if x < 1 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = al
	L = x
v:
	N = *(*int32)(unsafe.Add(a, uint32(o+8)))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 25 {
		goto f
	}
	if 0 <= N {
		goto f
	}
	O = L + -1
	if O == 0 {
		goto a
	}
	o = o + 32
	L = O
	goto v
u:
	P = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if P != 0 {
		n = P
		goto t
	}
	goto a
f:
	if k != N {
		goto a
	}
	f = b
	i = d
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, uint32(B+-8)))
	if ab == 0 {
		goto w
	}
	r = ab
x:
	ap = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if ap != 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if ac != 0 {
		r = ac
		goto x
	}
w:
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aq, 16794797)
	a = m.M
	return -1
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ad == 0 {
		c = g
		goto b
	}
	s = ad
z:
	ar = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if ar != 0 {
		af = s
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if ae != 0 {
		s = ae
		goto z
	}
	af = 0
A:
	if r != af {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 25
	*(*int32)(unsafe.Add(a, uint32(B+-28))) = 0
	c = g + 1
	goto b
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, H, f, j, e, k, I, c, J, l, n, o, p, q, h, r int32
	var s, K, L, t, u, b, v, N, w, x, y, z, A, g, O, B int32
	var C, D, E, F, P, G, Q, R, S, d int32
	i = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	j = Fn2347(m, l1)
	a = m.M
	if j == -1 {
		d = i
		goto a
	}
	e = 0
	k = l0 + 8
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	c = Fn4671(m, I, e, j, l1, l2, f+12)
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
	Fn2323(m, c)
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
	p = 19657632
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[206]))
	r = *(*int32)(unsafe.Add(a, _consts[207]))
	if h&4 == q {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[208]))
	K = *(*int32)(unsafe.Add(a, uint32(s+16)))
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = K + L
	u = r + t<<2 + (t+3)&-4 + 4
f:
	b = Fn4589(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	v = *(*int32)(unsafe.Add(a, _consts[209]))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = v + 1
g:
	Fn2386(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if N&4 == 0 {
		goto c
	}
	Fn2054(m, b, p)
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
	Fn2323(m, c)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
	B = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, H, d, j, k, I, J, g, l, n, o, p, q, h, r, s int32
	var K, L, t, u, b, v, N, i, w, x, y, z, A, f, O, B int32
	var C, D, E, F, P, G, Q, R, S, c int32
	e = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	j = Fn2347(m, l1)
	a = m.M
	if j == -1 {
		c = e
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = Fn4674(m, I, k, j, l1, d+12)
	a = m.M
	switch J {
	default:
		c = e
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
a:
	m.G0 = d + 16
	return c
e:
	p = 19657632
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[206]))
	r = *(*int32)(unsafe.Add(a, _consts[207]))
	if h&4 == q {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[208]))
	K = *(*int32)(unsafe.Add(a, uint32(s+16)))
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = K + L
	u = r + t<<2 + (t+3)&-4 + 4
f:
	b = Fn4589(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	v = *(*int32)(unsafe.Add(a, _consts[209]))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = v + 1
g:
	Fn2386(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if N&4 == 0 {
		goto b
	}
	Fn2054(m, b, p)
	a = m.M
b:
	if b != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		c = e
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = e
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 1073741823 {
		goto i
	}
	c = l0
	goto a
d:
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	l = g + 114792
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	if 1073741823 < n {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210]))) = n + 1
	c = l
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	c = l0
	goto a
h:
	y = b + 8
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	z = b + 16
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	f = b + -8
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O == A {
		goto j
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S + -1
	c = b
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	F = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | P&3
	G = B + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	goto k
}
func Fn4726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, f, e, g, b, c, h int32
	var d int64
	if l4 != 0 {
		goto c
	}
	f = 1815
	e = 1816
d:
	g = 0
	b = m.T0[e].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	if b == g {
		h = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 68719476736
	c = m.T0[e].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if c != 0 {
		goto e
	}
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	f = i
	e = j
	goto d
a:
	return h
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(b+36))) = f
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1817
	if l0 != 1777 {
		goto b
	}
	if l1 != 1778 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1818
b:
	h = b
	goto a
}
func Fn4747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, c, V, f, x, W, g, y, z, A, B, X, C, Y, Z, k int32
	var p, q, D, r, s, E, F, G, t, H, aa, I, u, v, h, J int32
	var K, d, b, w, L, N, l, ab, O, ac, ad, ae, P, Q, R, e int32
	var n, af, o, S, T, i int32
	var j int64
	_ = ae
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(V+3848)))
	if f != 0 {
		goto j
	}
	x = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn3310(m, 16820272)
	a = m.M
	if g == x {
		goto e
	}
	Fn4458(m, l0, W, g)
	a = m.M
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
	i = x
b:
	m.G0 = c + 16
	return i
j:
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if B == 19611248 {
		goto k
	}
	if B != 19614240 {
		goto l
	}
k:
	X = Fn1954(m, f, l1, A)
	a = m.M
	k = X
f:
	if k < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 19619052 {
		i = p
		goto b
	}
	D = 19619052
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto m
	}
	s = q
n:
	if s != D {
		goto o
	}
	v = 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		i = h
		goto b
	}
	if h == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	d = 0
	b = Fn2863(m, 19619052, d)
	a = m.M
	if b == d {
		e = d
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+17))) = j
	*(*int64)(unsafe.Add(a, uint32(b+12))) = j
	*(*int64)(unsafe.Add(a, uint32(b+28))) = j
	*(*int64)(unsafe.Add(a, uint32(b+36))) = j
	*(*int64)(unsafe.Add(a, uint32(b+44))) = j
	w = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	if w != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		e = d
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		R = d
		goto i
	}
	e = d
a:
	n = e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n == 0 {
		goto c
	}
	af = Fn512(m, f, l1, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af == 0 {
		i = o
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	i = 0
	goto b
l:
	C = Fn506(m, f, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	if C != 0 {
		k = 1
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	Z = Fn4474(m, Y)
	a = m.M
	if Z == 0 {
		k = -1
		goto f
	}
	Fn4479(m)
	a = m.M
	k = 0
	goto f
g:
	v = u
	goto h
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if G < 1 {
		u = F
		goto g
	}
	t = r + 16
	H = G
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == D {
		goto s
	}
	I = H + -1
	if I == 0 {
		u = F
		goto g
	}
	t = t + 4
	H = I
	goto r
t:
	u = 0
	goto g
o:
	E = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if E != 0 {
		s = E
		goto n
	}
	goto t
s:
	v = 1
	goto h
i:
	Fn2323(m, b)
	a = m.M
	e = R
	goto a
p:
	l = 0
	ab = Fn2263(m, b, w, l1, l)
	a = m.M
	if ab == 0 {
		O = b + 8
		ac = *(*int32)(unsafe.Add(a, uint32(O)))
		Fn1940(m, ac)
		a = m.M
		Fn2390(m, b)
		a = m.M
		ad = *(*int32)(unsafe.Add(a, uint32(O)))
		ae = Fn2072(m, 2, ad)
		a = m.M
		Fn4583(m, b)
		a = m.M
		n = b
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		e = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		e = l
		goto a
	}
	R = l
	goto i
}
func Fn4762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, h, i, y, z, j, k, l, b, n, o, e, p, q, A, f int32
	var r, s, B, C, g, D, t, u, v, d, c, E, w int32
	_, _, _, _, _ = x, y, C, D, E
	x = 1924
	h = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	if h != 0 {
		goto f
	}
	i = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[211])) = uint8(i)
	if h != 0 {
		y = Fn5057(m, 19667092, -1, 1)
		a = m.M
	}
	z = *(*int32)(unsafe.Add(a, _consts[212]))
	if z == 0 {
		goto a
	}
	j = 0
	k = Fn4761(m, l0, l1, j)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = 0
	Fn2578(m, b)
	a = m.M
a:
	C = 1924
	g = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	D = base.B2i32(g == 1)
	if g == 1 {
		goto i
	}
	t = g
j:
	*(*uint8)(unsafe.Add(a, _consts[211])) = uint8(t)
	if g == 1 {
		goto d
	}
	u = 19667092
	v = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	if v&1 == 0 {
		goto e
	}
	d = v
k:
	if d&2 == 0 {
		goto l
	}
	Fn5157(m, u, 1905, u)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto e
l:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
	E = base.B2i32(c == d&255)
	if c == d&255 {
		goto n
	}
	w = c
o:
	*(*uint8)(unsafe.Add(a, _consts[211])) = uint8(w)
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
func Fn4837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, F, g, e, b, o, G, H, I, J, K, p, q, j, L, N int32
	var O, P, r, s, Q, R, t, u, k, v, S, c, T, w, x, U int32
	var V, W, X, y, z, A, h, Y, Z, B, aa, C, ab, ac, ad, ae int32
	var af, f, i, D, E, l, d int32
	_, _, _, _ = K, O, R, aa
	n = 0
	F = m.G0
	g = F - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	b = Fn2348(m, l1, 16898845)
	a = m.M
	if b == n {
		d = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if G&16 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = Fn4454(m, J, 16825507, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		d = I
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	j = 0
	if q == j {
		l = j
		goto c
	}
	d = j
a:
	m.G0 = g + 16
	return d
c:
	Fn2323(m, b)
	a = m.M
	d = l
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 != 0 {
		goto e
	}
	O = Fn4492(m)
	a = m.M
	r = -1
f:
	if r != 0 {
		goto g
	}
	s = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn4454(m, Q, 16778101, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = s
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = 0
	if u == k {
		l = k
		goto c
	}
	d = k
	goto a
g:
	v = 0
	S = m.G0
	c = S - 48
	m.G0 = c
	T = Fn4854(m, c+16, b)
	a = m.M
	if T < v {
		i = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = Fn4772(m, e, c+16, c+12)
	a = m.M
	if w != 0 {
		f = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if x == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if U != 0 {
		f = 0
		goto b
	}
i:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn4762(m, W, X)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, _consts[213]))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto k
	}
	A = z
	h = y + 4
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = Fn3447(m, Y, A)
	a = m.M
	if Z != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if B != 0 {
		A = B
		h = h + 8
		goto l
	}
k:
	aa = Fn4502(m, b)
	a = m.M
	f = 0
b:
	Fn4852(m, c+16)
	a = m.M
	i = f
h:
	m.G0 = c + 48
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = i
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		d = i
		goto a
	}
	l = i
	goto c
e:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	r = P
	goto f
n:
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3848)))
	if ae == 0 {
		goto n
	}
	af = Fn4773(m, e, C, c+16, l1)
	a = m.M
	f = af
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = Fn4747(m, e, ab)
	a = m.M
	f = ac
	goto b
}
func Fn4913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, F, e, q, r, s, b, G, f, H, g, I, t, h, J, k int32
	var c, u, v, w, x, l, y, z, A, n, B, C, K, d, D, o int32
	var p, E, i int32
	j = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	q = 1
	r = Fn3396(m, l1, e+12, j, j, q, q)
	a = m.M
	if r != -2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16838304
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	i = j
c:
	m.G0 = e + 16
	return i
d:
	if !(-1 < r) {
		s = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = s
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		i = s
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b&3 == 0 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G != 0 {
		goto e
	}
	D = b - b
f:
	o = D + 1
	p = Fn9578(m, o)
	a = m.M
	if p == 0 {
		Fn2578(m, b)
		a = m.M
		E = 0
		*(*int32)(unsafe.Add(a, uint32(l0+364))) = E
		*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16980295
		*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
		i = E
		goto c
	}
	if o == 0 {
		goto g
	}
	base.MemoryCopy(m, p, b, o)
g:
	Fn2578(m, b)
	a = m.M
	i = p
	goto c
b:
	D = d - b
	goto f
a:
	u = c + -5
	v = c + -4
h:
	w = 4
	x = u + w
	l = v + w
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = l
		goto h
	}
	A = x
	n = l
i:
	B = 1
	C = A + B
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if K != 0 {
		A = C
		n = n + B
		goto i
	}
	d = C
	goto b
e:
	f = b + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		d = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I == 0 {
		d = g
		goto b
	}
	t = 3
	h = b + t
	if h&t == 0 {
		c = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		d = h
		goto b
	}
	k = b + 4
	if k&3 != 0 {
		d = k
		goto b
	}
	c = k
	goto a
}
func Fn4933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, h, e, v, i, j, k, b, w, x, l, n, y, z, o int32
	var p, f, q, g, A, B, r, s, t, c int32
	_, _ = z, A
	u = m.G0
	d = u - 16
	m.G0 = d
	h = d + 12
	e = Fn3310(m, 16869121)
	a = m.M
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	k = -1
f:
	if k < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		goto h
	}
g:
	c = -1
a:
	m.G0 = d + 16
	return c
h:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&16 != 0 {
		goto i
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
	Fn2323(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16869121
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = Fn4454(m, y, 16834950, d)
	a = m.M
	c = -1
	goto a
e:
	v = Fn1954(m, l0, e, h)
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
	k = v
	goto f
i:
	o = Fn3380(m, b, 0)
	a = m.M
	if o != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = -1
		goto a
	}
	f = -1
	q = p + f
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		t = f
		goto d
	}
	c = f
	goto a
d:
	Fn2323(m, b)
	a = m.M
	c = t
	goto a
j:
	g = 0
	A = Fn9543(m, l1, o, 19)
	a = m.M
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+19))) = uint8(B)
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = g
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = g
		goto a
	}
	t = g
	goto d
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 2)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 3)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 32
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483644, base.I32_extend8_s(g), 4)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 7)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 9)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 9)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, e, p, q, i, r, j, k, f, c, s, l, t, g, h int32
	var n, u, v, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if e < l2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	q = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == q {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))))
	g = s
g:
	h = int32(1) << (uint(g) % 32)
	n = Fn4942(m, r, i, b|4, -2147483645, base.I32_extend8_s(g), 8)
	a = m.M
	if n == 0 {
		goto c
	}
	if 0 <= n {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	t = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[214]))))
	g = t + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = u & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto c
}
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, e, p, q, r, d, s, t, u, v, w, g, x, y int32
	var f, i, j, h, z, k, A, l, B, C, D, b int32
	_, _ = u, D
	n = m.G0
	c = n - 32
	m.G0 = c
	o = m.G0
	e = o - 16
	m.G0 = e
	p = Fn1789(m, l1, e+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		d = p
	} else {
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, r, 16788227)
		a = m.M
		d = -1
	}
	m.G0 = e + 16
	if d == -1 {
		h = 0
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		k = *(*int32)(unsafe.Add(a, uint32(z+88)))
		if k == h {
			l = h
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(k+4)))
			l = A
		}
		if l != 0 {
			b = h
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = -1
			B = 0
			C = *(*int32)(unsafe.Add(a, _consts[3]))
			D = Fn4454(m, C, 17018688, c)
			a = m.M
			b = B
		}
	} else {
		if uint32(d) < 6 {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[9]))
			g = w + d<<2
			x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
			if x != 0 {
				y = Fn4955(m, d)
				a = m.M
				if y < 0 {
					b = v
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
					if f != 0 {
						*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215]))) = 0
						i = *(*int32)(unsafe.Add(a, uint32(f)))
						if i <= 1073741823 {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = j
							if j == 0 {
								Fn2323(m, f)
								a = m.M
								b = 19619644
							} else {
								b = 19619644
							}
						} else {
							b = 19619644
						}
					} else {
						b = 19619644
					}
				}
			} else {
				b = 19619644
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[3]))
			u = Fn4454(m, t, 17018688, c+16)
			a = m.M
			b = s
		}
	}
	m.G0 = c + 32
	return b
}
func Fn4994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, e, k, l, n, o, p, f, g, q, r, d, s, t int32
	var u, v, h, c int32
	_, _, _, _ = l, p, r, u
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19578504 {
		goto b
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn4454(m, k, 16798601, e)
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
		p = Fn4454(m, o, 17018688, b)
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
		r = Fn4454(m, q, 16779707, g)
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
		u = Fn4454(m, t, 16782333, b+16)
		a = m.M
		c = s
		goto a
	}
	v = Fn4953(m, l1, l0, d)
	a = m.M
	if v != 0 {
		goto f
	}
	h = 19619644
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
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	a0 = Fn9501(m, G, ao, H, I)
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
	Y = Fn816(m, k, X)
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
	Fn2323(m, t)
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
	aF = Fn9501(m, O, P, c-O, K)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = Fn9501(m, l0, P, b, aH)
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
	aL = Fn817(m, Q, S)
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
	aQ = Fn9501(m, af, ag, d-af, ac)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = Fn9501(m, l0, ag, b, aS)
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
	aW = Fn817(m, ah, aj)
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
	a4 = Fn9501(m, as, at, e-as, ap)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = Fn9501(m, l0, at, b, a6)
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
	ba = Fn817(m, au, aw)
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
func Fn5243(m *base.Module, l0 int32) {
	a := m.M
	var G, H, I, v, h, w, J, n, K, e, o, x, L, y, N, i int32
	var p, q, j, O, z, r, A, d, k, P, B, C, g, f, Q, D int32
	var s, t, R, E, S, T, l, U, F, V, W, c, X, Y, Z, aa int32
	var ab, ac, ad, b, ae, af, ag, u, ah, ai, aj, ak, al, am int32
	_, _, _, _, _ = L, O, P, Q, ad
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 != G {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != I {
		goto d
	}
	v = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(h+3676))) = w
	Fn5234(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+3724))) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	*(*int32)(unsafe.Add(a, uint32(h+3728))) = J
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(n+3720)))
	e = K + 920
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 0 {
		goto e
	}
	x = w
f:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(x)
	if o == 0 {
		goto g
	}
	L = Fn5057(m, e, -1, 0)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(n+3696)))
	if y != l0 {
		i = y
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = N
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = p
i:
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = q
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+3696))) = l0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	O = base.B2i32(j == 1)
	if j == 1 {
		goto k
	}
	z = j
l:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	if j == 1 {
		goto m
	}
	Fn5083(m, e)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	r = i
o:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = 3
	A = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if A != 0 {
		r = A
		goto o
	}
n:
	d = h + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = base.B2i32(k == 1)
	if k == 1 {
		goto p
	}
	B = k
q:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	if k == 1 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C&1 == 0 {
		goto b
	}
	g = C
r:
	if g&2 == 0 {
		goto s
	}
	Fn5157(m, d, 1905, d)
	a = m.M
a:
	Fn5316(m, i, 0)
	a = m.M
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	R = Fn5310(m, t)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(R+152)))
	S = Fn5578(m, t, 16905413, E)
	a = m.M
	if -1 < S {
		goto t
	}
	Fn4471(m, 16905376, 0)
	a = m.M
t:
	T = Fn5578(m, t, 16813124, E)
	a = m.M
	if -1 < T {
		goto u
	}
	Fn4471(m, 16813087, 0)
	a = m.M
u:
	Fn5236(m, l0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	U = Fn5310(m, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(U+152)))
	V = Fn5578(m, l, 16874983, F)
	a = m.M
	if -1 < V {
		goto v
	}
	Fn4471(m, 16874946, 0)
	a = m.M
v:
	W = Fn5578(m, l, 16820496, F)
	a = m.M
	if -1 < W {
		goto w
	}
	Fn4471(m, 16820340, 0)
	a = m.M
w:
	Fn4818(m, l)
	a = m.M
	c = l0 + 8
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = Fn5336(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn4439(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn1239(m, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn3152(m, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2933(m, ac)
	a = m.M
	Fn5278(m, l0)
	a = m.M
	if X != Y {
		goto x
	}
	Fn5585(m, l0)
	a = m.M
	Fn5467(m)
	a = m.M
	Fn4632(m)
	a = m.M
	Fn5176(m)
	a = m.M
	ad = Fn5868(m)
	a = m.M
x:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2929(m, b)
	a = m.M
	Fn3498(m, b)
	a = m.M
	Fn5614(m, b)
	a = m.M
	Fn4441(m, b)
	a = m.M
	Fn1240(m, b)
	a = m.M
	Fn1460(m, b)
	a = m.M
	Fn1868(m, b)
	a = m.M
	Fn5724(m, b)
	a = m.M
	Fn4511(m, b)
	a = m.M
	Fn2385(m, b)
	a = m.M
	Fn2847(m, b)
	a = m.M
	Fn1026(m, b)
	a = m.M
	Fn3491(m, b)
	a = m.M
	Fn3499(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn2338(m, ae+5792, 1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5815(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2588(m, ag)
	a = m.M
	Fn5311(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, _consts[216]))
	if u != ah {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+3720)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[217]))) = 0
y:
	Fn5279(m, u)
	a = m.M
	return
d:
	al = *(*int32)(unsafe.Add(a, _consts[93]))
	am = Fn9480(m, al)
	a = m.M
	Fn5228(m, am, 1, 16841975, 16897828, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	ak = Fn9480(m, aj)
	a = m.M
	Fn5228(m, ak, 1, 16841975, 16788489, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = o
	goto f
k:
	z = 0
	goto l
p:
	B = 0
	goto q
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto b
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = base.B2i32(f == g&255)
	if f == g&255 {
		goto A
	}
	D = f
B:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	if f == g&255 {
		goto a
	}
	if f&1 != 0 {
		g = f
		goto r
	}
	goto z
A:
	D = 0
	goto B
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = d | 32
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = g | 32768
c:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = i | 65536
d:
	j = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = k | 1024
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = n | 2048
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if o == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[218]))) = p | 256
g:
	q = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	if uint32(q) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16888317
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16814458
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16820385
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16814458
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
h:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn5329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, i, y, j, k, n, z, o, f, A, p, c, B, b, g, C int32
	var q, r, e, d, D, s, t, u, h, v, w, x, E int32
	_, _, _ = z, C, D
	l = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(i+3720)))
	j = y + 920
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 0 {
		goto f
	}
	n = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(n)
	if k == 0 {
		goto h
	}
	z = Fn5057(m, j, -1, 0)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(i+3696)))
	if o == 0 {
		c = l
		goto b
	}
	f = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(f+108)))
	if A != l0 {
		goto j
	}
	c = f
b:
	B = *(*int32)(unsafe.Add(a, uint32(i+3720)))
	b = B + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	q = g
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if g == 1 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r&1 == 0 {
		goto d
	}
	e = r
m:
	if e&2 == 0 {
		goto n
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	if c == 0 {
		goto o
	}
	if l1 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
e:
	u = c + 104
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	x = c + 12
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = E | 8
o:
	return base.B2i32(c != 0)
f:
	n = k
	goto g
p:
	c = l
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if p != 0 {
		f = p
		goto i
	}
	goto p
k:
	q = 0
	goto l
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto d
n:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	D = base.B2i32(d == e&255)
	if d == e&255 {
		goto r
	}
	s = d
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	if d == e&255 {
		goto c
	}
	if d&1 != 0 {
		e = d
		goto m
	}
	goto q
r:
	s = 0
	goto s
}
func Fn5358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, c, p, j, h, k, l, d, q, n, e, f, r, i int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	if l1 < (o-g)>>2 {
		i = g
		goto c
	}
b:
	b = 16384
d:
	if b < l1<<2+4000 {
		b = b << 1
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(p) < uint32(b) {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = j
	*(*int32)(unsafe.Add(a, uint32(c+8))) = j
	h = *(*int32)(unsafe.Add(a, uint32(l0+160)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	n = h
	e = c
	f = h
e:
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = (r - f + -12) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = e + b
	*(*int32)(unsafe.Add(a, uint32(l0+160))) = e
	i = e + base.B2i32(n == 0)<<2 + 12
c:
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = i + l1<<2
	return i
a:
	k = l0 + 160
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = Fn2573(m, b)
	a = m.M
	if d == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+4))) = b
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l
	e = d
	f = q
	goto e
}
func Fn5442(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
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
func Fn5447(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, h, b, w, c, x, i, j, k, l, y, z, e, A, n int32
	var o, p, q, B, r, f, s, d, g, t, u int64
	_ = z
	v = m.G0
	h = 16
	b = v - h
	m.G0 = b
	w = m.G0
	c = w - h
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[219]))
	i = Fn9195(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	z = Fn4495(m, y, l, l)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
h:
	m.G0 = b + 16
	return n
f:
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	s = f + 9223372036
	if uint64(s) < 18446744073 {
		goto i
	}
	d = f>>63 ^ r
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto k
	}
	if g^9223372036854775807 < d {
		u = r
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d + g
	if 18446744073 <= uint64(s) {
		goto c
	}
	n = 0
	goto h
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	B = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(B)
	k = j
	goto e
i:
	d = f * 1000000000
	goto j
c:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, A, 16800950)
	a = m.M
	goto g
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto c
k:
	if e == 0 {
		goto b
	}
	t = int64(-9223372036854775807 - 1)
	if t-g <= d {
		goto b
	}
	u = t
	goto a
}
func Fn5451(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, h, b, w, c, x, i, j, k, l, y, z, e, A, n int32
	var o, p, q, B, r, f, s, d, g, t, u int64
	_ = z
	v = m.G0
	h = 16
	b = v - h
	m.G0 = b
	w = m.G0
	c = w - h
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[220]))
	i = Fn9195(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	z = Fn4495(m, y, l, l)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
h:
	m.G0 = b + 16
	return n
f:
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	s = f + 9223372036
	if uint64(s) < 18446744073 {
		goto i
	}
	d = f>>63 ^ r
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto k
	}
	if g^9223372036854775807 < d {
		u = r
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d + g
	if 18446744073 <= uint64(s) {
		goto c
	}
	n = 0
	goto h
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	B = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(B)
	k = j
	goto e
i:
	d = f * 1000000000
	goto j
c:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, A, 16800950)
	a = m.M
	goto g
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto c
k:
	if e == 0 {
		goto b
	}
	t = int64(-9223372036854775807 - 1)
	if t-g <= d {
		goto b
	}
	u = t
	goto a
}
func Fn5455(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, h, b, w, c, x, i, j, k, l, y, z, e, A, n int32
	var o, p, q, B, r, f, s, d, g, t, u int64
	_ = z
	v = m.G0
	h = 16
	b = v - h
	m.G0 = b
	w = m.G0
	c = w - h
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[220]))
	i = Fn9195(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	z = Fn4495(m, y, l, l)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
h:
	m.G0 = b + 16
	return n
f:
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	s = f + 9223372036
	if uint64(s) < 18446744073 {
		goto i
	}
	d = f>>63 ^ r
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto k
	}
	if g^9223372036854775807 < d {
		u = r
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = d + g
	if 18446744073 <= uint64(s) {
		goto c
	}
	n = 0
	goto h
d:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	B = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(B)
	k = j
	goto e
i:
	d = f * 1000000000
	goto j
c:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, A, 16800950)
	a = m.M
	goto g
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto c
k:
	if e == 0 {
		goto b
	}
	t = int64(-9223372036854775807 - 1)
	if t-g <= d {
		goto b
	}
	u = t
	goto a
}
func Fn5459(m *base.Module, l0 int64) int64 {
	a := m.M
	var v, j, b, w, d, x, k, l, n, f int32
	var o, p, q, y, r, g, e, h, s, c, t, u, i int64
	v = m.G0
	j = 16
	b = v - j
	m.G0 = b
	w = m.G0
	d = w - j
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, _consts[220]))
	k = Fn9195(m, x, 1, d+8)
	a = m.M
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = k
	n = -1
f:
	m.G0 = d + 16
	if n != 0 {
		c = 0
		goto b
	}
	r = 9223372036854775807
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(g+9223372036) < 18446744073 {
		goto g
	}
	e = g>>63 ^ r
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.I64_extend_i32_s(f)
	if f < 1 {
		goto i
	}
	if e <= h^9223372036854775807 {
		goto c
	}
	c = r
b:
	if l0 < 1 {
		goto j
	}
	t = 9223372036854775807
	if c <= l0^t {
		goto a
	}
	i = t
d:
	m.G0 = b + 16
	return i
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	y = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(y)
	n = l
	goto f
g:
	e = g * 1000000000
	goto h
c:
	c = e + h
	goto b
i:
	if f == 0 {
		goto c
	}
	s = int64(-9223372036854775807 - 1)
	if e < s-h {
		c = s
		goto b
	}
	goto c
a:
	i = c + l0
	goto d
j:
	if l0 == 0 {
		goto a
	}
	u = int64(-9223372036854775807 - 1)
	if c < u-l0 {
		i = u
		goto d
	}
	goto a
	goto a
}
func Fn5475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, j, e, k, l, n, o, p, q, r, f, s, t, u int32
	var v, g, w, x, h, y, z, A, B, C, i, D, E int32
	c = l0 & -2
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if d != 19608672 {
		goto c
	}
	b = l1 & -2
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 19610276 {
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
	if y != 805 {
		goto b
	}
	z = 208
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(z)
	A = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(A)
	return
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[221]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(v)
	g = l2 + 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w&7<<1)+uint32(_consts[222]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(x)
	return
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[221]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	f = l2 + 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s&7<<1)+uint32(_consts[222]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(t)
	return
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[221]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	i = l2 + 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D&7<<1)+uint32(_consts[222]))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(E)
	return
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, h, k, ae, e, q, af, ag, ah, ai, x, y, f, aj, z, ak int32
	var A, r, B, C, al, c, D, E, b, F, s, t, am, d, u, an int32
	var ao, ap, G, H, g, aq, I, J, ar, K, as, L, N, at, O, P int32
	var Q, au, i, R, S, T, l, n, v, U, av, o, V, aw, ax, w int32
	var W, X, Y, ay, Z, az, aa, aA, j, ab, ac, p int32
	_, _ = ak, at
	ad = m.G0
	h = ad - 16
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if k == 0 {
		goto g
	}
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if q == 19634640 {
		goto b
	}
	if q == 19635216 {
		goto b
	}
	af = Fn2866(m, q, 19634640)
	a = m.M
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = Fn2866(m, ag, 19635216)
	a = m.M
	if ah != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	c = -1
a:
	m.G0 = e + 16
	if c < 0 {
		goto h
	}
	if c != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		b = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
	b = l2
i:
	F = 12
	s = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	t = h + F
	am = m.G0
	d = am - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if u == 19614240 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if an&536870912 != 0 {
		goto c
	}
	ao = Fn2866(m, u, 19614240)
	a = m.M
	if ao != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
j:
	m.G0 = d + 16
	if v < 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == 0 {
		j = 0
		goto l
	}
	av = m.G0
	o = av - 16
	m.G0 = o
	V = Fn1789(m, U, o+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aw == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ax, 16876685)
	a = m.M
p:
	m.G0 = o + 16
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, w)
	a = m.M
m:
	if -1 < V {
		j = V
		goto l
	}
	Y = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if Z == Y {
		aa = Y
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = az
q:
	if aa != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aA, 16868393)
	a = m.M
k:
	j = -1
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		p = j
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		p = j
		goto d
	}
	Fn2323(m, b)
	a = m.M
	p = j
d:
	m.G0 = h + 16
	return p
h:
	p = -1
	goto d
g:
	E = Fn5561(m, l0, l2)
	a = m.M
	if E != 0 {
		b = E
		goto i
	}
	goto h
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ai != 19646544 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		C = x
		goto n
	}
r:
	y = Fn2347(m, l2)
	a = m.M
	if y != -1 {
		C = y
		goto n
	}
	f = Fn4477(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj == z {
		goto s
	}
	Fn4456(m, f)
	a = m.M
	c = -1
	goto a
n:
	al = Fn2663(m, k, l2, C, e+12)
	a = m.M
	c = al
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ak = Fn4454(m, z, 17017394, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		c = -1
		goto a
	}
	r = -1
	B = A + r
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		c = r
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = r
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ap != 19646544 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G != -1 {
		Q = G
		goto o
	}
t:
	H = Fn2347(m, b)
	a = m.M
	if H != -1 {
		Q = H
		goto o
	}
	g = Fn4477(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq == I {
		goto u
	}
	Fn4456(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
	goto j
o:
	au = Fn1934(m, s, b, Q, d+12)
	a = m.M
	if au != -3 {
		goto v
	}
	l = 0
	n = -1
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	v = n
	goto j
u:
	J = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if J != 19614240 {
		goto w
	}
	L = 17017318
	N = I
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	at = Fn4454(m, N, L, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
	goto e
w:
	ar = Fn2866(m, J, 19614240)
	a = m.M
	if ar != 0 {
		goto y
	}
	K = 17017359
z:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	L = K
	N = as
	goto x
y:
	K = 17017318
	goto z
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		R = 0
		l = R
		n = R
		goto f
	}
	S = 1
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		l = i
		n = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	l = i
	n = S
	goto f
}
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, T, b, d, U, V, W, n, X, Y, Z, x, aa, y, ab, z int32
	var k, ac, g, q, ad, ae, af, ag, A, B, h, ah, C, ai, D, r int32
	var E, F, aj, e, l, ak, i, s, al, am, an, ao, G, H, j, ap int32
	var I, aq, J, t, K, L, ar, f, u, v, as, at, au, N, O, av int32
	var w, aw, P, ax, ay, Q, az, c, R, S, o int32
	_, _ = ai, aq
	p = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	d = Fn1784(m, 5)
	a = m.M
	if d == p {
		o = p
		goto f
	}
	U = Fn1938(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if U == 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = m.G0
	n = W - 16
	m.G0 = n
	X = Fn1789(m, V, n+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Z, 16876685)
	a = m.M
n:
	m.G0 = n + 16
	switch X + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
g:
	az = Fn1938(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if az != 0 {
		goto m
	}
l:
	c = 1
a:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		o = c
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		o = c
		goto f
	}
	Fn2323(m, d)
	a = m.M
	o = c
f:
	m.G0 = b + 16
	return o
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = m.G0
	g = ac - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 19634640 {
		goto d
	}
	if q == 19635216 {
		goto d
	}
	ad = Fn2866(m, q, 19634640)
	a = m.M
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = Fn2866(m, ae, 19635216)
	a = m.M
	if af != 0 {
		goto d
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
	if e != 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = m.G0
	i = ak - 16
	m.G0 = i
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if s == 19634640 {
		goto e
	}
	if s == 19635216 {
		goto e
	}
	al = Fn2866(m, s, 19634640)
	a = m.M
	if al != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	an = Fn2866(m, am, 19635216)
	a = m.M
	if an != 0 {
		goto e
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	f = -1
c:
	m.G0 = i + 16
	if f < 0 {
		c = 0
		goto a
	}
	if f == 0 {
		goto g
	}
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if as&32 != 0 {
		goto r
	}
	if v == 19614240 {
		goto s
	}
	at = Fn2866(m, v, 19614240)
	a = m.M
	if at == 0 {
		goto t
	}
s:
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, au, 16789825)
	a = m.M
	w = -1
h:
	if w < 0 {
		c = 0
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if P == 19634640 {
		goto i
	}
	ax = Fn2866(m, P, 19634640)
	a = m.M
	if ax != 0 {
		goto i
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	Q = -1
u:
	if Q < 0 {
		c = 0
		goto a
	}
	goto g
o:
	x = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if y == x {
		z = x
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = ab
v:
	if z == 0 {
		goto g
	}
	c = 0
	goto a
d:
	ag = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ag != 19646544 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if A != -1 {
		F = A
		goto j
	}
w:
	B = Fn2347(m, k)
	a = m.M
	if B != -1 {
		F = B
		goto j
	}
	h = Fn4477(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if ah == C {
		goto x
	}
	Fn4456(m, h)
	a = m.M
	e = -1
	goto b
j:
	aj = Fn2663(m, l1, k, F, g+12)
	a = m.M
	e = aj
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	ai = Fn4454(m, C, 17017394, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		e = -1
		goto b
	}
	r = -1
	E = D + r
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		e = r
		goto b
	}
	Fn2323(m, h)
	a = m.M
	e = r
	goto b
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ao != 19646544 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if G != -1 {
		L = G
		goto k
	}
y:
	H = Fn2347(m, l)
	a = m.M
	if H != -1 {
		L = H
		goto k
	}
	j = Fn4477(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if ap == I {
		goto z
	}
	Fn4456(m, j)
	a = m.M
	f = -1
	goto c
k:
	ar = Fn2663(m, l2, l, L, i+12)
	a = m.M
	f = ar
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	aq = Fn4454(m, I, 17017394, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		f = -1
		goto c
	}
	t = -1
	K = J + t
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		f = t
		goto c
	}
	Fn2323(m, j)
	a = m.M
	f = t
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
A:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
B:
	av = Fn1946(m, l0, u, d)
	a = m.M
	w = av
	goto h
t:
	Fn4503(m, 16937485, 2799)
	a = m.M
	w = -1
	goto h
i:
	ay = Fn2689(m, l1, aw)
	a = m.M
	Q = ay
	goto u
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, u, v, j, w, k, g, x, h, c, l, y, n, d int32
	var z, A, B, o, C, i, p, q, r, f int32
	var b int64
	_ = w
	s = m.G0
	e = s - 48
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, _consts[223]))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = 1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	if u != 0 {
		goto e
	}
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(v)
e:
	j = 19666336
	*(*int32)(unsafe.Add(a, _consts[225])) = 0
	w = Fn9332(m, j, 19551288)
	a = m.M
	k = 28
	g = *(*int32)(unsafe.Add(a, _consts[220]))
	if g < 0 {
		h = k
		goto d
	}
	if g&2147483646 == 2 {
		h = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, _consts[225])) = x&-2147483648 | g
	h = 0
d:
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = j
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
	Fn9370(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	A = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	Fn9371(m)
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
	f = Fn9578(m, 8)
	a = m.M
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l1
	Fn9581(m, f)
	a = m.M
	goto b
	goto b
}
func Fn5729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, i, C, D, E, e, j, F, G, H, k, c, I, J, K int32
	var l, n, h, o, p, L, N, q, r, b, s, O, t, u, f, P int32
	var v, w, x, y, z, Q, A, R, g int32
	_, _ = G, K
	B = m.G0
	d = B - 16
	m.G0 = d
	if l0 == 19619644 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19851308 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = Fn4454(m, D, 17026416, d)
	a = m.M
	g = E
a:
	m.G0 = d + 16
	return g
h:
	l = 19851308
	n = 0
	h = *(*int32)(unsafe.Add(a, _consts[229]))
	o = *(*int32)(unsafe.Add(a, _consts[230]))
	if h&4 == n {
		r = o
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[231]))
	L = *(*int32)(unsafe.Add(a, uint32(p+16)))
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = L + N
	r = o + q<<2 + (q+3)&-4 + 4
i:
	b = Fn4589(m, r, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[232]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[232])) = s + 1
j:
	Fn2386(m, b)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	if O&4 == 0 {
		goto d
	}
	Fn2054(m, b, l)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938136
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 86
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	K = Fn4459(m, I, J, 16855515, c)
	a = m.M
	m.G0 = c + k
	g = 0
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 19605132 {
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g = b
	goto a
m:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn5773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, i, t, u, v, w, x, f, j, k, y, z, g, A, B int32
	var C, l, n, h, D, d, E, o, p, q, c, b, F, r int32
	_, _, _, _, _, _, _ = s, t, z, C, D, E, F
	s = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	if e != 0 {
		goto e
	}
	i = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(i)
	if e == 0 {
		goto g
	}
	t = Fn5057(m, 19670912, -1, 0)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, _consts[234]))
	if u == 0 {
		goto a
	}
	if l0 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[235]))
	f = v
i:
	if f == 0 {
		goto a
	}
	j = Fn4724(m, f, l1)
	a = m.M
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if k == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[236]))
	z = Fn9343(m, y, 19571608)
	a = m.M
	g = 0
	A = Fn5774(m, k, g, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[236]))
	C = Fn9343(m, B, g)
	a = m.M
	h = A
b:
	D = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	E = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	o = d
k:
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(o)
	if d == 1 {
		goto c
	}
	p = 19670912
	q = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	if q&1 == 0 {
		goto d
	}
	c = q
l:
	if c&2 == 0 {
		goto m
	}
	Fn5157(m, p, 1905, p)
	a = m.M
c:
	return h
e:
	i = e
	goto f
a:
	l = 19619644
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < n {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = n + 1
	h = l
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[237]))
	x = Fn4724(m, w, l0)
	a = m.M
	f = x
	goto i
j:
	o = 0
	goto k
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto d
m:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[233])))
	F = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	r = b
p:
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(r)
	if b == c&255 {
		goto c
	}
	if b&1 != 0 {
		c = b
		goto l
	}
	goto n
o:
	r = 0
	goto p
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, ar, j, as, k, at, H, l, au, w, d, I, J, K, L, x int32
	var N, O, P, y, Q, R, av, g, S, aw, T, c, ax, n, ay, o int32
	var az, U, p, aA, z, e, V, W, X, Y, A, Z, aa, ab, B, ac int32
	var ad, aB, h, ae, aC, af, ag, aD, f, aE, aF, C, ah, q, D, r int32
	var ai, E, F, G, s, aj, t, u, ak, aG, i, v, al, aH, aI, am int32
	var an, aJ, aK, ao, ap, aq, aL int32
	_, _, _ = aF, aG, aL
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&3 == 0 {
		d = b
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ar != 0 {
		goto g
	}
	S = b - b
h:
	if 1 < uint32(S) {
		goto i
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -1 < aw {
		T = 1
		goto j
	}
i:
	T = 0
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c&3 == 0 {
		e = c
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ax != 0 {
		goto k
	}
	ae = c - c
l:
	if 1 < uint32(ae) {
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T&base.B2i32(-1 < aC<<24) != 0 {
		i = 0
		v = 1
		goto e
	}
m:
	af = 0
	ag = Fn9404(m, af, af)
	a = m.M
	if ag != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aD, 16905209)
	a = m.M
	return -1
c:
	S = g - b
	goto h
a:
	I = d + -5
	J = d + -4
o:
	K = 4
	L = I + K
	x = J + K
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = x
		goto o
	}
	P = L
	y = x
p:
	Q = 1
	R = P + Q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		P = R
		y = y + Q
		goto p
	}
	g = R
	goto c
g:
	j = b + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as == 0 {
		g = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if at == 0 {
		g = k
		goto c
	}
	H = 3
	l = b + H
	if l&H == 0 {
		d = l
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		g = l
		goto c
	}
	w = b + 4
	if w&3 != 0 {
		g = w
		goto c
	}
	d = w
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = Fn9540(m, al)
	a = m.M
	aI = Fn3293(m, 0)
	a = m.M
	am = Fn3371(m, al, aH, aI, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if am != 0 {
		goto q
	}
	aq = -1
r:
	if v != 0 {
		goto s
	}
	aL = Fn9404(m, 0, i)
	a = m.M
s:
	Fn2582(m, i)
	a = m.M
	return aq
d:
	ae = h - c
	goto l
b:
	V = e + -5
	W = e + -4
t:
	X = 4
	Y = V + X
	A = W + X
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = -2139062144
	if (16843008-Z|Z)&aa == aa {
		V = Y
		W = A
		goto t
	}
	ab = Y
	B = A
u:
	ac = 1
	ad = ab + ac
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aB != 0 {
		ab = ad
		B = B + ac
		goto u
	}
	h = ad
	goto d
k:
	n = c + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		h = n
		goto d
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 0 {
		h = o
		goto d
	}
	U = 3
	p = c + U
	if p&U == 0 {
		e = p
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		h = p
		goto d
	}
	z = c + 4
	if z&3 != 0 {
		h = z
		goto d
	}
	e = z
	goto b
n:
	f = Fn2585(m, ag)
	a = m.M
	if f == 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = Fn1228(m, aE)
		a = m.M
		return -1
	}
	C = 1
	ah = 0
	q = Fn9404(m, C, ah)
	a = m.M
	if q == ah {
		i = f
		v = C
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r == 0 {
		t = D
		u = r
		goto f
	}
	if r != D&255 {
		t = D
		u = r
		goto f
	}
	ai = 1
	E = q + ai
	F = f + ai
v:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if s == 0 {
		t = G
		u = s
		goto f
	}
	aj = 1
	if s == G&255 {
		E = E + aj
		F = F + aj
		goto v
	}
	t = G
	u = s
f:
	if u-t&255 == 0 {
		i = f
		v = C
		goto e
	}
	ak = 0
	aG = Fn9404(m, ak, q)
	a = m.M
	i = f
	v = ak
	goto e
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = Fn9540(m, an)
	a = m.M
	aK = Fn3293(m, 0)
	a = m.M
	ao = Fn3371(m, an, aJ, aK, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	if ao != 0 {
		goto w
	}
	ap = -1
x:
	aq = ap
	goto r
w:
	ap = 0
	goto x
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, p, R, h, q, c, t, u, v, S, T, U, i, V, W, X int32
	var j, w, Y, x, Z, y, aa, z, A, ab, ac, e, B, C, D, E int32
	var F, G, ad, H, ae, I, b, af, k, l, ag, ah, f, ai, J, n int32
	var K, L, d, aj, N, O, r, s, P, g, o int32
	_, _ = ai, aj
	Q = m.G0
	p = Q - 16
	m.G0 = p
	if l3 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = R
d:
	c = 0
	t = Fn4625(m, l1, l2, c, l3, 19852692, c, 1, c, c, p+12)
	a = m.M
	if t == c {
		o = c
		goto b
	}
	u = t
	v = q
h:
	if l2 != 0-v {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	D = S
	E = 2
j:
	F = Fn4575(m, D, E, 2)
	a = m.M
	if F != -1 {
		b = F
		goto e
	}
k:
	G = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if H == G {
		I = G
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = ae
l:
	if I == 0 {
		goto m
	}
	o = 0
b:
	m.G0 = p + 16
	return o
g:
	h = 0
	if l1 == h {
		q = h
		goto d
	}
	if uint32(l2) < 2 {
		u = l1
		v = h
		goto h
	}
	q = h
	goto d
e:
	if 1029 < uint32(b+5) {
		goto n
	}
	g = b<<4 + 19674560
a:
	o = g
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = m.G0
	i = U - 16
	m.G0 = i
	V = Fn1789(m, T, i+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == 0 {
		j = V
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, X, 16788227)
	a = m.M
	j = -1
o:
	m.G0 = i + 16
	if j != -1 {
		goto p
	}
	w = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if x == w {
		y = w
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = Z
q:
	if y == 0 {
		goto r
	}
	o = 0
	goto b
f:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Fn3310(m, 16861325)
	a = m.M
	if e == ab {
		goto c
	}
	Fn4458(m, A, ac, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	goto k
p:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j) < 3 {
		D = z
		E = j
		goto j
	}
	A = z
	goto f
r:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	A = aa
	goto f
m:
	b = -1
	goto e
n:
	if 2147483646 < uint32(b+1073741823) {
		goto s
	}
	af = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	if l == af {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35]))) = ah + -1
	Fn2386(m, l)
	a = m.M
	n = l
u:
	K = b >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = b ^ K - K
	L = 8
	*(*int32)(unsafe.Add(a, uint32(n+L))) = int32(uint32(b)>>30)&2 | L
	g = n
	goto a
s:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	aj = Fn4493(m)
	a = m.M
	g = 0
	goto a
t:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		ai = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = J + 1
w:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	n = f
	goto u
v:
	N = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = O + 1
x:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	r = d + 12
	s = b ^ N - N
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	P = int32(uint32(s) >> 30)
	if P != 0 {
		r = r + 4
		s = P
		goto y
	}
	g = d
	goto a
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn4625(m, l1, l2, g, l3, 19855636, s, s, g, g, n+4)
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
	p = Fn2345(m, v)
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
	z = Fn2345(m, Q)
	a = m.M
	if z < y {
		f = y
		goto b
	}
	A = x
	B = z
i:
	l = 16882297
	R = m.G0
	b = R - 64
	m.G0 = b
	if d != 0 {
		goto j
	}
	S = Fn5303(m)
	a = m.M
	h = S
k:
	T = Fn5287(m, h)
	a = m.M
	if T == 0 {
		goto l
	}
	if B == 0 {
		c = h
		goto a
	}
	U = Fn5288(m, h)
	a = m.M
	if U == 5 {
		c = h
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[203]))
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	V = Fn4454(m, E, 16841643, b)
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
	f = 19619644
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
	H = 16882297
	Z = m.G0
	e = Z - 64
	m.G0 = e
	if i != 0 {
		goto o
	}
	aa = Fn5303(m)
	a = m.M
	q = aa
p:
	ab = Fn5287(m, q)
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
	C = Fn5305(m, d)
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
	Y = Fn4454(m, E, 16960397, b+16)
	a = m.M
	c = D
	goto a
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[203]))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
		W = Fn4454(m, G, 17003731, b+32)
		a = m.M
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	X = Fn4454(m, G, 17003773, b+48)
	a = m.M
	c = F
	goto a
o:
	I = Fn5305(m, i)
	a = m.M
	if I != 0 {
		q = I
		goto p
	}
	j = 0
	goto d
q:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[203]))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
		ac = Fn4454(m, K, 17003731, e+32)
		a = m.M
		j = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	ad = Fn4454(m, K, 17003773, e+48)
	a = m.M
	j = J
	goto d
}
func Fn5980(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 16972970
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
	Fn4503(m, 16937622, 1748)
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
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn4454(m, R, 16959614, b+16)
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
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	Z = Fn4454(m, Y, 16831319, b)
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
	U = Fn4454(m, T, 16959330, b+48)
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
	s = Fn509(m, l0)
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
	Fn2323(m, c)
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
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, g, s, O, t, h, P, Q, R, c, S, T, U, u, V, v int32
	var n, b, W, i, X, j, Y, w, k, Z, o, e, x, y, z, A int32
	var p, B, C, D, q, E, F, aa, f, G, ab, ac, ad, ae, af, l int32
	var ag, ah, ai, r, H, aj, ak, al, I, am, J, an, K, L, ao, ap int32
	var aq, d int32
	_ = V
	N = m.G0
	g = N - 16
	m.G0 = g
	if l2 == 4 {
		goto d
	}
	s = 4
	O = Fn4626(m, 16836380, l2, s, s)
	a = m.M
	if O != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = g + 16
	return d
d:
	t = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	P = *(*int32)(unsafe.Add(a, uint32(h+t)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto e
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if h != 19619644 {
		goto f
	}
	u = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(c))) = 16836380
	V = Fn4454(m, S, 16823403, c)
	a = m.M
	m.G0 = c + 16
	d = 0
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 0
	b = Fn3380(m, h, g+12)
	a = m.M
	if b == n {
		d = n
		goto a
	}
	if b&3 == 0 {
		e = b
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W != 0 {
		goto h
	}
	G = b - b
i:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == ab {
		goto j
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16842662)
	a = m.M
	d = ac
	goto a
f:
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	u = U
	goto g
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	af = m.G0
	l = af - 16
	m.G0 = l
	ag = Fn1789(m, ae, l+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ah == 0 {
		r = ag
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ai, 16788227)
	a = m.M
	r = -1
k:
	m.G0 = l + 16
	if r == -1 {
		goto l
	}
	H = 12
	aj = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	al = Fn6004(m, aj, v, b, r, ak)
	a = m.M
	d = al
	goto a
c:
	G = f - b
	goto i
b:
	x = e + -5
	y = e + -4
m:
	z = 4
	A = x + z
	p = y + z
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = p
		goto m
	}
	D = A
	q = p
n:
	E = 1
	F = D + E
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa != 0 {
		D = F
		q = q + E
		goto n
	}
	f = F
	goto c
h:
	i = b + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if X == 0 {
		f = i
		goto c
	}
	j = b + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		f = j
		goto c
	}
	w = 3
	k = b + w
	if k&w == 0 {
		e = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		f = k
		goto c
	}
	o = b + 4
	if o&3 != 0 {
		f = o
		goto c
	}
	e = o
	goto b
l:
	I = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if J == I {
		K = I
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = an
o:
	if K != 0 {
		d = n
		goto a
	}
	L = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	aq = Fn6004(m, ao, v, b, -1, ap)
	a = m.M
	d = aq
	goto a
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, e, u, f, c, g, h, i, j, k, l, n, b, o, p int32
	var v, w, x, q, r, s, y int32
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < e {
			f = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
			u = *(*int32)(unsafe.Add(a, uint32(l1)))
			f = u
		}
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
		if f != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 17503840
		}
		*(*int64)(unsafe.Add(a, uint32(l1+16))) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(l1+36))) = 0
		c = 24
		g = l1 + c
		h = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		i = l1 + 12
		if l2&c == c {
			j = i
		} else {
			j = h
		}
		*(*int32)(unsafe.Add(a, uint32(l1+32))) = j
		k = 28
		l = 8
		n = l0 + l
		*(*int32)(unsafe.Add(a, uint32(l1+k))) = l2 << (uint(k) % 32) >> 31 & n
		b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		o = 4
		p = *(*int32)(unsafe.Add(a, uint32(b+o)))
		*(*int32)(unsafe.Add(a, uint32(i))) = p
		v = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(l1+l))) = p * v
		if l2&o == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = b
			w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if w != 117 {
				r = b
			} else {
				x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
				if x != 0 {
					q = b
				} else {
					q = 16782957
				}
				r = q
			}
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = r
		}
		s = l0 + 28
		y = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
		return 0
	}
	t = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn4467(m, t, 16890093)
	a = m.M
	return -1
}
func Fn6087(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 19619644 {
		goto m
	}
	l = 16896318
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(d))) = 16911017
	P = Fn4454(m, L, 16823403, d)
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
	Fn4467(m, aA, 17021443)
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
	H = 19619644
	goto e
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&16 != 0 {
		goto r
	}
	ai = Fn4492(m)
	a = m.M
	g = -1
s:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = g + x
	if uint32(b) < 536870912 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	al = Fn1228(m, ak)
	a = m.M
	return al
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if S != 0 {
		goto d
	}
	i = 0
	n = Fn3333(m, l1, i, i)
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
	V = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn4467(m, V, 16809213)
	a = m.M
	e = -1
a:
	if e == -1 {
		H = i
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = Fn3333(m, l1, ae+o<<2, p)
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
		Fn2582(m, Z)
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
	w = Fn2581(m, ac, v)
	a = m.M
	if w != 0 {
		goto w
	}
h:
	ad = Fn4493(m)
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
	ao = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn4467(m, ao, 16809213)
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
	Fn4503(m, 16937790, 2558)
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
		Fn2582(m, as)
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
	E = Fn2581(m, av, D)
	a = m.M
	if E != 0 {
		goto D
	}
k:
	aw = Fn4493(m)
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
	ay = Fn3322(m, l1, F, g, G)
	a = m.M
	goto A
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, R, b, t, S, T, U, k, V, l, u, W, X, Y, Z, f int32
	var aa, h, v, w, d, e, ab, ac, x, ad, ae, af, ag, ah, ai, y int32
	var z, n, A, B, C, o, p, aj, ak, D, E, g, al, am, an, ao int32
	var ap, F, G, aq, ar, H, as, at, c, I, J, q, r, au, av, aw int32
	var K, L, ax, s, N, O, P, Q, i int32
	_ = T
	j = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19619052 {
		goto c
	}
	S = Fn2866(m, t, 19619052)
	a = m.M
	if S != 0 {
		goto c
	}
	T = Fn4492(m)
	a = m.M
	k = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	V = m.G0
	l = V - 16
	m.G0 = l
	u = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&u != 0 {
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, Z, 16900653)
	a = m.M
	g = Y
a:
	m.G0 = l + 16
	if g == 0 {
		i = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(al+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 != 0 {
		goto h
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ap, 16878613)
	a = m.M
	i = ao
b:
	m.G0 = b + 32
	return i
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = U
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = Fn4626(m, 16795787, f, 1, 2)
	a = m.M
	if aa == 0 {
		g = 0
		goto a
	}
	h = 1
	if f < h {
		g = h
		goto a
	}
	v = f & 3
	if uint32(f) < 4 {
		A = 0
		B = b
		goto i
	}
	w = 0
	d = l1 + 28
	e = b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	x = 4
	ad = *(*int32)(unsafe.Add(a, uint32(e+x)))
	ae = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	y = 16
	z = e + y
	n = w + x
	if f&2147483644 != n {
		w = n
		d = d + y
		e = z
		goto j
	}
	if v == 0 {
		g = h
		goto a
	}
	A = n
	B = z
i:
	C = v
	o = A<<2 + l1 + 16
	p = B
k:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	D = 4
	E = C + -1
	if E != 0 {
		C = E
		o = o + D
		p = p + D
		goto k
	}
	g = h
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(k+8)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	if G == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = Fn890(m, aq, F, b+28, 1, l2)
	a = m.M
	c = ar
m:
	if c == 0 {
		i = j
		goto b
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(k+I)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(J+I)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if au&32 != 0 {
		goto n
	}
	if r == 19614240 {
		goto o
	}
	av = Fn2866(m, r, 19614240)
	a = m.M
	if av == 0 {
		goto p
	}
o:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aw, 16789825)
	a = m.M
	s = -1
d:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	P = 0
	if s < P {
		goto q
	}
	Q = 19619644
r:
	i = Q
	goto b
l:
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn890(m, as, F, H, H, l2)
	a = m.M
	c = at
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	ax = Fn1946(m, J, q, c)
	a = m.M
	s = ax
	goto d
p:
	Fn4503(m, 16937485, 2799)
	a = m.M
	s = -1
	goto d
q:
	Q = P
	goto r
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ar = Fn4610(m, l1+16, aq, l2, 0, 16911756, 19860784, n+12)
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
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = Fn4454(m, aw, 16823340, b)
	a = m.M
	h = av
a:
	m.G0 = b + 48
	return h
d:
	Fn4503(m, 16938006, 1435)
	a = m.M
	D = 0
	goto h
i:
	ay = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	if p == ay {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60]))) = aA + -1
	Fn2386(m, p)
	a = m.M
	f = p
k:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = w
	L = f + -4
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aB&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = G
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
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
	d = Fn6188(m, l0, j, aD, aE, b+36)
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
	Fn2323(m, j)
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
	c = e<<4 + 19674560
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
	Fn2323(m, d)
	a = m.M
	h = i
	goto a
j:
	F = Fn4588(m, 19611248)
	a = m.M
	if F != 0 {
		f = F
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	j = 0
	goto l
n:
	aK = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	if u == aK {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[25]))) = aM + -1
	Fn2386(m, u)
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
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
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
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	if r == aF {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = aH + -1
	Fn2386(m, r)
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
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto v
	}
	aJ = Fn4493(m)
	a = m.M
	c = 0
	goto b
t:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		aI = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Q + 1
w:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	s = l
	goto u
v:
	T = e >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = U + 1
x:
	Fn2386(m, k)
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
	Y = Fn4590(m, 19637168, 2)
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
	Fn2323(m, d)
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
	Fn2323(m, c)
	a = m.M
	v = z
	goto c
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, i, j, e, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if !(b <= l3^2147483647) {
		f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		Fn4467(m, f, 17013340)
		a = m.M
		return -1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if c < 0 {
		goto a
	}
	if c <= b {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Fn4467(m, g, 16897631)
	a = m.M
	return -1
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Fn4467(m, j, 16927231)
	a = m.M
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = d
	if d-b < l3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = b + l3
	h = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + b
	return l3
c:
	e = Fn6311(m, l1, l0, l3)
	a = m.M
	if !(0 <= e) {
		return -1
	}
	if !(uint32(l3) <= uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		Fn4467(m, k, 16927231)
		a = m.M
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return l3
}
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, z, c, ag, ah, t, ai, aj, n, o, ak, al, k, am, A, p int32
	var B, h, an, C, u, v, D, b, d, ao, e, ap, l, w, aq, ar int32
	var as, at, au, E, F, i, av, G, H, aw, I, ax, J, K, ay, L int32
	var N, O, az, aA, P, aB, f, x, aC, aD, aE, Q, R, q, j, aF int32
	var S, T, aG, U, aH, V, W, aI, X, Y, Z, aJ, aK, g, y, aa int32
	var ab, aL, r, ac, aM, ad, aN, ae, aO, aP, aQ, s int32
	_, _, _, _, _, _, _ = am, an, ay, az, aI, aJ, aQ
	af = m.G0
	z = 16
	c = af - z
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if uint32(ag) <= uint32(l2) {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	t = *(*int32)(unsafe.Add(a, uint32(ah+l2<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t != 0 {
		s = t
		goto d
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ai == 0 {
		goto g
	}
	if 1024 < uint32(l2) {
		goto m
	}
	b = l2<<4 + 19674560
c:
	if b == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if uint32(ao) <= uint32(l2) {
		goto n
	}
	e = c + 12
	ap = m.G0
	l = ap - 16
	m.G0 = l
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if aq&32 != 0 {
		goto o
	}
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
p:
	if w == 19614240 {
		goto q
	}
	ar = Fn2866(m, w, 19614240)
	a = m.M
	if ar == 0 {
		goto r
	}
q:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, as, 16855102)
	a = m.M
a:
	m.G0 = l + 16
	aA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aA+l2<<2))) = P
	y = P
s:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		r = y
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		r = y
		goto i
	}
	Fn2323(m, b)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = aL
i:
	if r != 0 {
		s = r
		goto d
	}
	ac = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if ad == ac {
		ae = ac
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aN
t:
	if ae == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = aO
d:
	m.G0 = c + 16
	return s
h:
	s = 0
	goto d
g:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	aQ = Fn4454(m, aP, 16913826, c)
	a = m.M
	goto h
m:
	if 1073741823 < uint32(l2) {
		goto u
	}
	aj = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	if o == aj {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = al + -1
	Fn2386(m, o)
	a = m.M
	p = o
w:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = l2
	B = 8
	*(*int32)(unsafe.Add(a, uint32(p+B))) = B
	b = p
	goto c
u:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	an = Fn4493(m)
	a = m.M
	b = 0
	goto c
v:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		am = Fn4493(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = A + 1
y:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	p = k
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = C + 1
z:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	u = l2
	v = h + 12
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = u & 1073741823
	D = int32(uint32(u) >> 30)
	if D != 0 {
		u = D
		v = v + 4
		goto A
	}
	b = h
	goto c
n:
	aB = m.G0
	f = aB - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if x == 19614240 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aC&536870912 != 0 {
		goto e
	}
	aD = Fn2866(m, x, 19614240)
	a = m.M
	if aD != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	y = g
	goto s
o:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at != 0 {
		goto B
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
r:
	Fn4503(m, 16937485, 3288)
	a = m.M
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if au != 19646544 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if E != -1 {
		O = E
		goto j
	}
C:
	F = Fn2347(m, b)
	a = m.M
	if F != -1 {
		O = F
		goto j
	}
	i = Fn4477(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	if av == G {
		goto D
	}
	Fn4456(m, i)
	a = m.M
f:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
j:
	az = Fn1978(m, d, b, O, e)
	a = m.M
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if H != 19614240 {
		goto E
	}
	J = 17017318
	K = G
F:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	ay = Fn4454(m, K, J, l)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
	goto f
E:
	aw = Fn2866(m, H, 19614240)
	a = m.M
	if aw != 0 {
		goto G
	}
	I = 17017359
H:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	J = I
	K = ax
	goto F
G:
	I = 17017318
	goto H
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aE != 19646544 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Q != -1 {
		Z = Q
		goto k
	}
I:
	R = Fn2347(m, b)
	a = m.M
	if R != -1 {
		Z = R
		goto k
	}
	q = 0
	j = Fn4477(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if aF == S {
		goto J
	}
	Fn4456(m, j)
	a = m.M
	g = q
	goto b
k:
	aJ = Fn1934(m, d, b, Z, f+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = aK
	goto b
J:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if T != 19614240 {
		goto K
	}
	V = 17017318
	W = S
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aI = Fn4454(m, W, V, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		g = q
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		g = q
		goto b
	}
	Fn2323(m, j)
	a = m.M
	g = q
	goto b
K:
	aG = Fn2866(m, T, 19614240)
	a = m.M
	if aG != 0 {
		goto M
	}
	U = 17017359
N:
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	V = U
	W = aH
	goto L
M:
	U = 17017318
	goto N
}
func Fn6384(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, H, 16901054)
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
	Fn4503(m, 16937735, 96)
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
	Fn4503(m, 16937622, 763)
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
	Fn4467(m, ae, 16883766)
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
	n = Fn1789(m, V, g+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if X == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, Y, 16876685)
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
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, O, 16928100)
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
		Q = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, Q, 16788142)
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
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, S, 16876634)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	base.MemoryCopy(m, l0+12, e, int32(2496))
	c = 19619644
	goto a
c:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ac, 16890637)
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
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, S, c, T, U, V, w, W, e, X, Y, Z, x, aa, ab, d int32
	var ac, ad, ae, l, af, y, z, A, B, ag, r, s, C, ah, n, D int32
	var E, ai, F, o, G, H, I, aj, J, ak, K, f, L, al, b, am int32
	var an, ao, ap, aq, N, h, O, ar, as, P, at, au, t, av, aw, u int32
	var Q, i, p, v, ax, ay, az, aA, R, aB, aC, g, q, aD int32
	var j int64
	_, _, _, _, _ = aa, as, aw, ay, aC
	k = 0
	S = m.G0
	c = S - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	if 1 < l2 {
		goto g
	}
	T = Fn4626(m, 16851064, l2, 2, 2147483647)
	a = m.M
	if T == 0 {
		q = k
		goto b
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = Fn524(m, U, c, 1)
	a = m.M
	if -1 < V {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if w != 19619644 {
		goto i
	}
	x = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16798012
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16851064
	aa = Fn4454(m, X, 16823403, e)
	a = m.M
	m.G0 = e + 16
	q = k
b:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		goto k
	}
	Fn519(m, c)
	a = m.M
k:
	m.G0 = c + 48
	return q
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = Fn509(m, ab)
	a = m.M
	if d == 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	F = -1
n:
	o = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if o != -1 {
		f = o
		goto o
	}
l:
	I = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	J = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if J == I {
		K = I
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ak
p:
	if K != 0 {
		q = k
		goto b
	}
	f = -1
o:
	L = l2 + -2
	al = m.G0
	b = al - 64
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = Fn2907(m, am, 19864640)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ao != 0 {
		goto q
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aq, 16923935)
	a = m.M
	g = ap
a:
	m.G0 = b + 64
	q = g
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	x = Z
	goto j
m:
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&1 == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ae, 16928100)
		a = m.M
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(l)) {
		af = *(*int32)(unsafe.Add(a, uint32(d+12)))
		o = af * (1 - l&3)
		goto e
	}
	y = 3
	z = int32(uint32(l) >> (uint(y) % 32))
	A = l & y
	B = z<<2 + d
	ag = *(*int32)(unsafe.Add(a, uint32(B+8)))
	r = ag
	s = B + 4
	C = z + -1
r:
	if 3 < uint32(r) {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	n = ah | r<<30
	D = C + -1
	if 0 < D {
		r = n
		s = s + -4
		C = D
		goto r
	}
	if n < 0 {
		goto s
	}
	o = n * (1 - A)
	goto e
c:
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ai, 16800745)
	a = m.M
	goto d
s:
	if uint32(A) < 2 {
		goto c
	}
	E = -2147483648
	if n == E {
		F = E
		goto n
	}
	goto c
q:
	N = 12
	h = *(*int32)(unsafe.Add(a, uint32(an+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if L != O {
		ar = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
		as = Fn4454(m, ar, 17013864, b+48)
		a = m.M
		g = 0
		goto a
	}
	if f < 0 {
		goto t
	}
	P = 8
	at = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	au = *(*int32)(unsafe.Add(a, uint32(c+P)))
	i = f
	p = at
	v = au
u:
	if p <= v-i {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + i
	ay = Fn4454(m, ax, 17014391, b+32)
	a = m.M
	g = 0
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aC = Fn4454(m, aB, 16846893, b+16)
	a = m.M
	g = 0
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(t+f < 1) {
		av = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		aw = Fn4454(m, av, 16914741, b)
		a = m.M
		g = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = u + f
	if Q <= -1 {
		goto w
	}
	i = Q
	p = t
	v = u
	goto u
v:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = Fn6403(m, l0, l1+8, az+i, h)
	a = m.M
	if aA != 0 {
		goto x
	}
	R = 19619644
y:
	g = R
	goto a
x:
	R = 0
	goto y
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, g, A, B, C, D, h, i, c, j, k, l, n, E, o int32
	var p, q, F, G, r, H, s, I, J, K, L, t, N, u, v, O int32
	var P, Q, e, f, w, x, y, d int32
	_, _ = N, Q
	z = m.G0
	b = z - 32
	m.G0 = b
	g = -1
	A = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 != 0 {
		goto e
	}
	C = Fn575(m, l2)
	a = m.M
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, D, 16845731)
	a = m.M
g:
	o = -1
h:
	p = o
i:
	if -1 < p {
		goto j
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == q {
		s = q
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
k:
	I = Fn4470(m, s, F)
	a = m.M
	if I == 0 {
		d = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	t = 32 - K<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(t) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(t) % 32)
	N = Fn4454(m, J, 16919480, b)
	a = m.M
	d = g
a:
	m.G0 = b + 32
	return d
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if v != 2 {
		goto c
	}
	if 4294901760 <= uint32(u+-32768) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 140737488322560
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Q = Fn4454(m, O, 16919480, b+16)
	a = m.M
	d = -1
	goto a
b:
	j = Fn1790(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	n = -1
	if j != n {
		goto l
	}
	E = Fn4469(m)
	a = m.M
	if E != 0 {
		o = n
		goto h
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	p = 0
	goto i
f:
	i = Fn509(m, l2)
	a = m.M
	if i != 0 {
		c = i
		goto b
	}
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	c = l2
	goto b
c:
	e = l1
	f = u
	w = v
m:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	x = 0
	y = w + -1
	if x < y {
		e = e + 1
		f = f >> 8
		w = y
		goto m
	}
	d = x
	goto a
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, g, z, A, B, C, h, i, c, j, k, l, n, D, o int32
	var p, q, E, F, r, G, s, H, I, J, K, t, L, u, v, e int32
	var f, w, x, N, O, P, d int32
	_, _ = L, P
	y = m.G0
	b = y - 32
	m.G0 = b
	g = -1
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 != 0 {
		goto d
	}
	B = Fn575(m, l2)
	a = m.M
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, C, 16845731)
	a = m.M
f:
	o = -1
g:
	p = o
h:
	if -1 < p {
		goto i
	}
	q = 0
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
j:
	H = Fn4470(m, s, E)
	a = m.M
	if H == 0 {
		d = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	t = 32 - J<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(t) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(t) % 32)
	L = Fn4454(m, I, 16919480, b)
	a = m.M
	d = g
a:
	m.G0 = b + 32
	return d
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if v != 2 {
		goto k
	}
	if uint32(u+-32768) < 4294901760 {
		goto l
	}
k:
	e = u
	f = v
m:
	*(*uint8)(unsafe.Add(a, uint32(l1+-1+f))) = uint8(e)
	w = 0
	x = f + -1
	if w < x {
		e = e >> 8
		f = x
		goto m
	}
	d = w
	goto a
b:
	j = Fn1790(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	n = -1
	if j != n {
		goto n
	}
	D = Fn4469(m)
	a = m.M
	if D != 0 {
		o = n
		goto g
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = j
	p = 0
	goto h
e:
	i = Fn509(m, l2)
	a = m.M
	if i != 0 {
		c = i
		goto b
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	c = l2
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 140737488322560
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	P = Fn4454(m, N, 16919480, b+16)
	a = m.M
	d = -1
	goto a
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4467(m, I, 16845731)
	a = m.M
c:
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if A == z {
		B = z
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = V
l:
	W = Fn4470(m, B, T)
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
	Fn4503(m, 16937622, 816)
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
	Fn2323(m, b)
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
	n = Fn509(m, l2)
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
		L = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, L, 16928100)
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
		O = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4467(m, O, 16800790)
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
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, P, 16800863)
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
	aa = Fn4454(m, X, 16783462, d)
	a = m.M
	i = C
	goto d
}
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4467(m, J, 16845731)
	a = m.M
c:
	z = -1
	A = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if B == A {
		C = A
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = U
m:
	V = Fn4470(m, C, S)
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
	Y = Fn4454(m, W, 16922155, d)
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
	Fn4503(m, 16937622, 1591)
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
	Fn2323(m, b)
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
	l = Fn509(m, l2)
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
	o = Fn509(m, b)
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
	Fn2323(m, c)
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
	P = Fn1805(m, c, e+q, q, g, g, g)
	a = m.M
	r = int32(uint32(P) >> 31)
	goto q
r:
	D = -1
	goto s
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, c, n, d, o, e, p, q, r, s, t, u, v int32
	var f, w, g, x, h, y, z, A, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, k, 16880272)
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
		o = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, o, 16928316)
		a = m.M
		goto b
	}
	e = -1
	p = Fn524(m, l0, l1, 0)
	a = m.M
	if p == e {
		b = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if q < 2 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn4467(m, r, 16863129)
	a = m.M
	Fn519(m, l1)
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
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, u, 16880272)
	a = m.M
a:
	Fn519(m, l1)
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
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto a
	}
	h = 0
	y = Fn524(m, l2, l3, h)
	a = m.M
	if y == -1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+20)))
	if z < 2 {
		b = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[238]))
	Fn4467(m, A, 16863129)
	a = m.M
	Fn519(m, l3)
	a = m.M
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = base.B2i32(w != 0)
	goto j
}
func Fn6926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, x, y, b, z, A, k, l, f, n, d, o, p, g, q int32
	var h, r, s, t, e, u, B, v, C, i, w, D, E int32
	_, _ = A, E
	j = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = x
	f = c
	n = y
e:
	d = n + l1
	if d <= l {
		goto b
	}
	o = 3
	if d < 9 {
		goto f
	}
	p = 6
g:
	g = d>>(uint(o)%32) + d + p
	if 536870911 < uint32(g) {
		goto c
	}
	q = 1
	if uint32(q) < uint32(g) {
		goto h
	}
	h = q
i:
	r = h << 2
	s = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if s == f+16 {
		goto j
	}
	t = Fn2581(m, s, r)
	a = m.M
	if t != 0 {
		i = t
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1228(m, D)
	a = m.M
	return -1
d:
	b = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if b == 0 {
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		A = Fn1228(m, z)
		a = m.M
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = b + 16
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	l = k
	f = b
	n = 0
	goto e
b:
	return 0
f:
	p = o
	goto g
h:
	h = g
	goto i
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = i
	*(*int32)(unsafe.Add(a, uint32(w+8))) = h
	goto b
j:
	e = Fn2579(m, r)
	a = m.M
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = B << 2
	if v == 0 {
		i = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+12)))
	base.MemoryCopy(m, e, C, v)
	i = e
	goto a
}
func Fn7010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ah, x, ai, y, z, aj, A, ak, al, am, h, an, i, ao, B int32
	var j, ap, q, b, C, D, E, F, r, G, H, I, s, J, K, aq int32
	var d, L, e, k, N, O, P, Q, ar, as, l, at, n, au, R, o int32
	var av, t, c, S, T, U, V, u, W, X, Y, v, Z, aa, aw, f int32
	var ab, g, ax, p, ac, ad, ae, af, ag int32
	w = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if x == w {
		y = w
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ai
i:
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = 60
	ak = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+A)))
	if aj != al {
		goto j
	}
	if l1&3 == 0 {
		b = l1
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if am != 0 {
		goto k
	}
	L = l1 - l1
l:
	e = Fn3308(m, l1, L, 0, 16795051, 0)
	a = m.M
	if e == 0 {
		goto a
	}
	k = Fn6947(m, z, e)
	a = m.M
	if k == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q == 0 {
		ag = e
		goto h
	}
a:
	return
h:
	Fn2323(m, ag)
	a = m.M
	goto a
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ar == 0 {
		goto a
	}
	if l1&3 == 0 {
		c = l1
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if as != 0 {
		goto m
	}
	ab = l1 - l1
n:
	g = Fn3308(m, l1, ab, 0, 16795051, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn903(m, ax, g)
	a = m.M
	if p == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto a
	}
	ag = g
	goto h
d:
	L = d - l1
	goto l
b:
	C = b + -5
	D = b + -4
o:
	E = 4
	F = C + E
	r = D + E
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = r
		goto o
	}
	I = F
	s = r
p:
	J = 1
	K = I + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		I = K
		s = s + J
		goto p
	}
	d = K
	goto d
k:
	h = l1 + 1
	if h&3 == 0 {
		b = h
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an == 0 {
		d = h
		goto d
	}
	i = l1 + 2
	if i&3 == 0 {
		b = i
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ao == 0 {
		d = i
		goto d
	}
	B = 3
	j = l1 + B
	if j&B == 0 {
		b = j
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap == 0 {
		d = j
		goto d
	}
	q = l1 + 4
	if q&3 != 0 {
		d = q
		goto d
	}
	b = q
	goto b
e:
	ab = f - l1
	goto n
c:
	S = c + -5
	T = c + -4
q:
	U = 4
	V = S + U
	u = T + U
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = u
		goto q
	}
	Y = V
	v = u
r:
	Z = 1
	aa = Y + Z
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aw != 0 {
		Y = aa
		v = v + Z
		goto r
	}
	f = aa
	goto e
m:
	l = l1 + 1
	if l&3 == 0 {
		c = l
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if at == 0 {
		f = l
		goto e
	}
	n = l1 + 2
	if n&3 == 0 {
		c = n
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if au == 0 {
		f = n
		goto e
	}
	R = 3
	o = l1 + R
	if o&R == 0 {
		c = o
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if av == 0 {
		f = o
		goto e
	}
	t = l1 + 4
	if t&3 != 0 {
		f = t
		goto e
	}
	c = t
	goto c
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, c, h, q, i, b, d, r, s, t, u, v, w, x int32
	var j, y, k, l, e, z, f, A, B, C, D, E, F, G, H, I int32
	var J, K, g, L, N, O, P int32
	_, _ = s, P
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		h = c + 72
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		i = *(*int32)(unsafe.Add(a, uint32(q+96)))
		if i != 0 {
			b = 0
			d = l0 + 8
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			s = m.T0[i].(func(*base.Module, int32, int32) int32)(m, r, b)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			u = *(*int32)(unsafe.Add(a, uint32(h)))
			v = *(*int32)(unsafe.Add(a, uint32(u+36)))
			w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, 17038680, b, b)
			a = m.M
			x = *(*int32)(unsafe.Add(a, _consts[1]))
			j = *(*int32)(unsafe.Add(a, uint32(x+88)))
			if j == b {
				k = b
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(j+4)))
				k = y
			}
			if k != 0 {
				g = b
			} else {
				if w != 0 {
					g = 19619644
				} else {
					l = 0
					e = l0 + 8
					z = *(*int32)(unsafe.Add(a, uint32(e)))
					f = c + 72
					A = *(*int32)(unsafe.Add(a, uint32(f)))
					B = *(*int32)(unsafe.Add(a, uint32(A+24)))
					C = m.T0[B].(func(*base.Module, int32) int32)(m, z)
					a = m.M
					D = *(*int32)(unsafe.Add(a, uint32(e)))
					E = *(*int32)(unsafe.Add(a, uint32(f)))
					F = *(*int32)(unsafe.Add(a, uint32(E+32)))
					G = m.T0[F].(func(*base.Module, int32) int32)(m, D)
					a = m.M
					H = *(*int32)(unsafe.Add(a, uint32(e)))
					I = *(*int32)(unsafe.Add(a, uint32(f)))
					J = *(*int32)(unsafe.Add(a, uint32(I+28)))
					K = m.T0[J].(func(*base.Module, int32) int32)(m, H)
					a = m.M
					Fn7017(m, c, C, G, K, l)
					a = m.M
					g = l
				}
			}
			L = *(*int32)(unsafe.Add(a, uint32(d)))
			N = *(*int32)(unsafe.Add(a, uint32(c+72)))
			O = *(*int32)(unsafe.Add(a, uint32(N+96)))
			P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, 1)
			a = m.M
			return g
		}
		return 19619644
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16929156)
	a = m.M
	return o
}
func Fn7047(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, e, G, r, s, c, b, t, f, H, I, j, J, g, u int32
	var K, v, k, w, x, y, l, L, n, o, N, h, O, P, i, z int32
	var Q, R, A, B, C, D, E, F, d int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = -1
	e = Fn3310(m, 16782445)
	a = m.M
	if e != 0 {
		goto i
	}
	c = 0
j:
	if c == 0 {
		d = q
		goto a
	}
	b = Fn2348(m, c, 16981204)
	a = m.M
	if b == 0 {
		goto k
	}
	t = 16850347
	f = 0
	if b == f {
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 19576388 {
		g = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j != 0 {
		goto l
	}
	u = base.B2i32(j == t)
m:
	if u != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, K, 16996348)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = q
		goto a
	}
	k = -1
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		F = k
		goto e
	}
	d = k
a:
	return d
i:
	G = Fn4799(m, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	c = G
	goto j
e:
	Fn2323(m, c)
	a = m.M
	d = F
	goto a
n:
	x = p + 20
	y = 16850347
	l = 16797582
	if b == 0 {
		h = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != 19576388 {
		h = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == 0 {
		h = l
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		goto o
	}
	N = Fn9534(m, y, o)
	a = m.M
	if N != 0 {
		goto d
	}
	i = n
g:
	z = p + 16
	if z == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
p:
	if x == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = R
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		d = 0
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	if D != 0 {
		d = E
		goto a
	}
	F = E
	goto e
b:
	u = g
	goto m
l:
	J = Fn9534(m, j, t)
	a = m.M
	g = base.B2i32(J == 0)
	goto b
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, P, h)
	a = m.M
	i = O
	goto g
d:
	h = 16898171
	goto c
o:
	if y == o {
		i = n
		goto g
	}
	goto d
	goto d
}
func Fn7297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, e, j, k, g, r, h, s, l, t, u, d, i, n, v int32
	var w, x, f, o, p, c int32
	_, _ = u, x
	q = m.G0
	b = q - 32
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 != 2 {
		goto b
	}
	if l3 == 0 {
		g = l1
		goto c
	}
b:
	e = 0
	j = 2
	k = Fn4625(m, l1, l2, e, l3, 19886924, j, j, e, e, b+24)
	a = m.M
	if k == e {
		c = e
		goto a
	}
	g = k
c:
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(h+804)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn4454(m, t, 16849550, b+16)
	a = m.M
	c = r
a:
	m.G0 = b + 32
	return c
d:
	d = *(*int32)(unsafe.Add(a, uint32(h+808)))
	i = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if d == i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if d != 0 {
		goto f
	}
	n = 19619644
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4454(m, w, 16998635, b)
	a = m.M
	c = v
	goto a
e:
	f = 19619644
	if i == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+808))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		c = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		c = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = f
	goto a
f:
	n = d
	goto g
}
func Fn7302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, ag, t, ah, ai, u, aj, ak, al, am, an, v, w, x, y int32
	var f, z, ao, A, ap, aq, g, h, i, d, B, C, D, E, j, F int32
	var ar, G, as, b, H, at, au, I, av, aw, ax, ay, az, J, K, L int32
	var N, k, O, aA, P, aB, aC, l, Q, R, S, n, o, T, aD, aE int32
	var U, aF, aG, aH, aI, aJ, V, W, X, Y, p, Z, aK, aa, aL, aM int32
	var q, ab, ac, ad, r, ae, af, aN, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if c != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = l1
n:
	e = 0
a:
	return e
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+57))))
	if ag == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t == 19634640 {
		goto p
	}
	ah = Fn2866(m, t, 19634640)
	a = m.M
	if ah == 0 {
		goto q
	}
p:
	ai = Fn2691(m, c, l1)
	a = m.M
	g = ai
e:
	return g
o:
	h = -1
	i = 0
	d = Fn2863(m, 19634640, i)
	a = m.M
	if d == i {
		b = i
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	F = d + -4
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ar&3
	G = B + 3824
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	b = d
r:
	if b == 0 {
		e = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H == 19634640 {
		goto s
	}
	at = Fn2866(m, H, 19634640)
	a = m.M
	if at == 0 {
		goto t
	}
s:
	au = Fn2691(m, b, l1)
	a = m.M
	l = au
f:
	if l == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		e = h
		goto a
	}
	R = -1
	S = Q + R
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		e = R
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
q:
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u == 19635216 {
		goto v
	}
	aj = Fn2866(m, u, 19635216)
	a = m.M
	if aj == 0 {
		goto g
	}
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 19635216 {
		goto b
	}
	am = Fn4594(m, c)
	a = m.M
	if am != 0 {
		goto b
	}
	an = Fn4594(m, l1)
	a = m.M
	if an == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = c + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	z = c + -4
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | ao&3
	A = v + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = f
b:
	aq = Fn2691(m, c, l1)
	a = m.M
	g = aq
	goto e
g:
	Fn4503(m, 16937459, 3121)
	a = m.M
	g = -1
	goto e
u:
	n = l0 + 48
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if T == 19634640 {
		goto w
	}
	aD = Fn2866(m, T, 19634640)
	a = m.M
	if aD == 0 {
		goto x
	}
w:
	aE = Fn2691(m, b, o)
	a = m.M
	q = aE
h:
	if q == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		e = h
		goto a
	}
	ac = -1
	ad = ab + ac
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		e = ac
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return -1
t:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 19635216 {
		goto z
	}
	av = Fn2866(m, I, 19635216)
	a = m.M
	if av == 0 {
		goto i
	}
z:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ax != 19635216 {
		goto c
	}
	ay = Fn4594(m, b)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = Fn4594(m, l1)
	a = m.M
	if az == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	O = b + -4
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aA&3
	P = J + 3824
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = k
c:
	aC = Fn2691(m, b, l1)
	a = m.M
	l = aC
	goto f
i:
	Fn4503(m, 16937459, 3121)
	a = m.M
	l = -1
	goto f
y:
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto j
	}
	Fn2323(m, r)
	a = m.M
j:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+57))) = uint8(aN)
	goto n
x:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U == 19635216 {
		goto A
	}
	aF = Fn2866(m, U, 19635216)
	a = m.M
	if aF == 0 {
		goto k
	}
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != 1 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aH != 19635216 {
		goto d
	}
	aI = Fn4594(m, b)
	a = m.M
	if aI != 0 {
		goto d
	}
	aJ = Fn4594(m, o)
	a = m.M
	if aJ == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = p
	Z = b + -4
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aK&3
	aa = V + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = p
d:
	aM = Fn2691(m, b, o)
	a = m.M
	q = aM
	goto h
k:
	Fn4503(m, 16937459, 3121)
	a = m.M
	q = -1
	goto h
}
func Fn7398(m *base.Module) {
	a := m.M
	var z, j, A, B, k, C, D, E, F, d, l, n, o, h, e, G int32
	var p, H, q, I, r, i, b, J, c, K, L, s, f, t, u, v int32
	var N, O, P, w, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, g, x, y int32
	_, _, _, _, _, _, _, _, _, _ = A, C, F, G, N, U, aa, ag, am, as
	z = *(*int32)(unsafe.Add(a, _consts[239]))
	if z == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[239]))
		if j == 0 {
		} else {
			Fn5714(m, j)
			a = m.M
			A = 5660
			B = *(*int32)(unsafe.Add(a, _consts[240]))
			k = 1
			C = Fn5715(m, B, k)
			a = m.M
			D = *(*int32)(unsafe.Add(a, _consts[240]))
			Fn5714(m, D)
			a = m.M
			E = *(*int32)(unsafe.Add(a, _consts[239]))
			F = Fn5715(m, E, k)
			a = m.M
			d = *(*int32)(unsafe.Add(a, _consts[241]))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[241])) = 0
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
			o = *(*int32)(unsafe.Add(a, _consts[242]))
			if o == 0 {
			} else {
				Fn2582(m, o)
				a = m.M
				*(*int32)(unsafe.Add(a, _consts[242])) = 0
			}
		}
		h = *(*int32)(unsafe.Add(a, _consts[239]))
		e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		G = base.B2i32(e == 1)
		if e == 1 {
			p = 0
		} else {
			p = e
		}
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p)
		if e == 1 {
		} else {
			Fn5083(m, h)
			a = m.M
		}
		H = *(*int32)(unsafe.Add(a, _consts[239]))
		Fn2578(m, H)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[239])) = 0
	}
	q = *(*int32)(unsafe.Add(a, _consts[240]))
	if q == 0 {
	} else {
		Fn2578(m, q)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[240])) = 0
	}
	I = *(*int32)(unsafe.Add(a, _consts[243]))
	if I == 0 {
	} else {
		r = 0
		i = r
		b = r
		for {
			J = *(*int32)(unsafe.Add(a, _consts[243]))
			c = J + i
			K = *(*int32)(unsafe.Add(a, uint32(c)))
			if K == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				L = *(*int32)(unsafe.Add(a, uint32(c+20)))
				if uint32(b) < 65 {
					switch b + -9 {
					case 0, 10:
						*(*int32)(unsafe.Add(a, _consts[32])) = 28
					default:
						*(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[244]))) = L
					}
				} else {
					*(*int32)(unsafe.Add(a, _consts[32])) = 28
				}
				s = c + 4
				f = *(*int32)(unsafe.Add(a, uint32(s)))
				if f == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(s))) = 0
					t = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = u
						if u != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
			}
			v = b + 1
			if v != 65 {
				i = i + 32
				b = v
				continue
			}
			break
			break
		}
		N = 5664
		O = *(*int32)(unsafe.Add(a, _consts[243]))
		Fn2582(m, O)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[243])) = 0
	}
	P = *(*int32)(unsafe.Add(a, _consts[245]))
	if P == 0 {
	} else {
		w = 0
		*(*int32)(unsafe.Add(a, _consts[245])) = w
		Q = *(*int32)(unsafe.Add(a, _consts[246]))
		if Q == w {
		} else {
			R = 0
			*(*int32)(unsafe.Add(a, _consts[246])) = R
			S = *(*int32)(unsafe.Add(a, _consts[247]))
			T = *(*int32)(unsafe.Add(a, _consts[248]))
			U = Fn8689(m, S, T)
			a = m.M
		}
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[249]))
		if W == V {
		} else {
			X = 0
			*(*int32)(unsafe.Add(a, _consts[249])) = X
			Y = *(*int32)(unsafe.Add(a, _consts[250]))
			Z = *(*int32)(unsafe.Add(a, _consts[251]))
			aa = Fn8689(m, Y, Z)
			a = m.M
		}
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[252]))
		if ac == ab {
		} else {
			ad = 0
			*(*int32)(unsafe.Add(a, _consts[252])) = ad
			ae = *(*int32)(unsafe.Add(a, _consts[253]))
			af = *(*int32)(unsafe.Add(a, _consts[254]))
			ag = Fn8689(m, ae, af)
			a = m.M
		}
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[255]))
		if ai == ah {
		} else {
			aj = 0
			*(*int32)(unsafe.Add(a, _consts[255])) = aj
			ak = *(*int32)(unsafe.Add(a, _consts[256]))
			al = *(*int32)(unsafe.Add(a, _consts[257]))
			am = Fn8689(m, ak, al)
			a = m.M
		}
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[258]))
		if ao == an {
		} else {
			ap = 0
			*(*int32)(unsafe.Add(a, _consts[258])) = ap
			aq = *(*int32)(unsafe.Add(a, _consts[259]))
			ar = *(*int32)(unsafe.Add(a, _consts[260]))
			as = Fn8689(m, aq, ar)
			a = m.M
		}
	}
	g = *(*int32)(unsafe.Add(a, _consts[261]))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[261])) = 0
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
	return
}
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, h, e, H, c, j, I, k, l, n, J, o, K, L, N, O int32
	var P, b, p, q, Q, R, S, T, U, V, r, s, t, W, u, v int32
	var w, X, Y, Z, aa, ab, ac, ad, x, ae, y, af, z, ag, ah, f int32
	var A, ai, aj, B, ak, C, al, D, d, E, F, g int32
	var i int64
	_, _ = P, X
	G = m.G0
	h = 16
	e = G - h
	m.G0 = e
	H = m.G0
	c = H - h
	m.G0 = c
	j = Fn540(m, l1, l0, h)
	a = m.M
	if j != 19620436 {
		b = j
		goto f
	}
	I = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = l
	if l != 0 {
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
d:
	n = 4
	J = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	o = 12
	K = *(*int32)(unsafe.Add(a, uint32(J+o)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	N = *(*int32)(unsafe.Add(a, uint32(L+o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17021101
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = Fn4454(m, O, 17025835, c)
	a = m.M
	b = I
f:
	m.G0 = c + 16
	if b != 0 {
		goto g
	}
	g = 0
a:
	m.G0 = e + 16
	return g
g:
	p = 4
	q = b + p
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&p == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if S == 2 {
		goto i
	}
h:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(V+12)))
	s = Fn9547(m, r, 46)
	a = m.M
	if s != 0 {
		goto j
	}
	t = r
k:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(W+12)))
	v = Fn9547(m, u, 46)
	a = m.M
	if v != 0 {
		goto l
	}
	w = u
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	X = Fn4454(m, U, 16826225, e)
	a = m.M
	d = T
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		g = d
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		g = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = d
	goto a
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = Fn1813(m, Y)
	a = m.M
	if i != -1 {
		goto c
	}
	Z = Fn4469(m)
	a = m.M
	if Z == 0 {
		goto c
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = Fn4474(m, ab)
	a = m.M
	if ac == aa {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, ad, 16800907)
	a = m.M
c:
	*(*int64)(unsafe.Add(a, uint32(l2))) = i
	if i != -1 {
		goto e
	}
	x = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if y == x {
		z = x
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = af
n:
	if z == 0 {
		goto e
	}
	d = 0
	goto b
j:
	t = s + 1
	goto k
l:
	w = v + 1
	goto m
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ah = m.G0
	f = ah - 16
	m.G0 = f
	A = Fn1789(m, ag, f+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aj, 16876685)
	a = m.M
o:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	if A != -1 {
		goto p
	}
	B = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if C == B {
		D = B
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = al
q:
	if D != 0 {
		d = 0
		goto b
	}
p:
	d = 1
	goto b
}
func Fn7519(m *base.Module, l0 int32) {
	a := m.M
	var b, c, g, h, d, i, j, e, k, l, f, n, o, r, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
	} else {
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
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
	}
	r = Fn2899(m, b, 74)
	a = m.M
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, u, v, k, l, w, x, d, al, am, an, f, ao, ap, aq int32
	var ar, y, as, at, au, av, aw, ax, i, z, A, e, ay, az, B, aA int32
	var C, D, n, g, aB, h, E, aC, o, F, G, H, aD, aE, aF, I int32
	var J, aG, p, K, L, aH, aI, aJ, N, O, aK, q, P, Q, aL, aM int32
	var R, r, aN, s, S, T, U, aO, aP, aQ, j, V, aR, c, aS, W int32
	var X, Y, Z, aT, aa, aU, ab, aV, ac, ad, aW, aX, aY, aZ, a0, a1 int32
	var a2, ae, a3, af, ag, ah, ai, aj, t int32
	var a4, a5, a6, a7, a8, a9, ba int64
	_ = aQ
	ak = m.G0
	b = ak - 160
	m.G0 = b
	u = 12
	v = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	k = b + u
	if v != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	g = 1
b:
	if g != 0 {
		goto l
	}
	t = 0
f:
	m.G0 = b + 160
	return t
l:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = aB + 16
	E = l1 + 40
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, o)
	a = m.M
	if aC == -2 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = b + 16
	H = l2 ^ 1
	if F == -2 {
		goto n
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aD != 47 {
		goto o
	}
n:
	aE = Fn9288(m, h, G, H)
	a = m.M
	I = aE
p:
	r = I
g:
	if o != 0 {
		goto q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = Fn7427(m, v)
	a = m.M
	if d == 0 {
		g = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&8 == 0 {
		goto r
	}
	e = d
s:
	ay = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = Fn9540(m, e+16)
	a = m.M
	if ay == az {
		goto t
	}
	B = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aA, 16888779)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		n = B
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		n = B
		goto d
	}
	Fn2323(m, e)
	a = m.M
	g = 0
	goto b
r:
	an = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	if ao == an {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
	ar = Fn3356(m, d, ap, aq)
	a = m.M
	i = ar
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if i != 0 {
		e = i
		goto s
	}
	g = 0
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	if y != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
		at = Fn3357(m, d, y, as)
		a = m.M
		i = at
		goto h
	}
	au = Fn5310(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(au+76)))
	aw = Fn3358(m, av)
	a = m.M
	ax = Fn3354(m, d, aw, 0)
	a = m.M
	i = ax
	goto h
d:
	g = n
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	n = 131072
	goto d
m:
	if l2 == 0 {
		goto v
	}
	J = 16
	aG = m.G0
	p = aG - J
	m.G0 = p
	K = Fn9258(m, h, p+12, 19949976, 19949980, 1)
	a = m.M
	L = -1
	if K != L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 44
	N = L
x:
	m.G0 = p + 16
	r = N
	goto g
o:
	aF = Fn9241(m, F, h, G, H)
	a = m.M
	I = aF
	goto p
v:
	O = 16
	aK = m.G0
	q = aK - O
	m.G0 = q
	P = Fn9258(m, h, q+12, 19949976, 19949980, 1)
	a = m.M
	Q = -1
	if P != Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 44
	R = Q
z:
	m.G0 = q + 16
	r = R
	goto g
w:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[266]))
	aJ = Fn9241(m, K, aI, b+J, aH)
	a = m.M
	N = aJ
	goto x
y:
	aL = *(*int32)(unsafe.Add(a, _consts[266]))
	aM = Fn9241(m, P, aL, b+O, 1)
	a = m.M
	R = aM
	goto z
A:
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, s)
	a = m.M
j:
	if r == 0 {
		goto B
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	aP = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aQ = Fn4495(m, aO, aP, U)
	a = m.M
	t = U
	goto f
q:
	Fn5299(m, o)
	a = m.M
	goto A
B:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = 16
	aR = *(*int32)(unsafe.Add(a, uint32(j+V)))
	c = Fn2762(m, aR)
	a = m.M
	if c == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	W = Fn1784(m, aS)
	a = m.M
	if W == 0 {
		goto a
	}
	X = 0
	Fn2763(m, c, X, W)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	Y = Fn1786(m, a4)
	a = m.M
	if Y == X {
		goto a
	}
	Fn2763(m, c, 1, Y)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b+V)))
	Z = Fn1786(m, a5)
	a = m.M
	if Z == 0 {
		goto a
	}
	Fn2763(m, c, 2, Z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aa = Fn1784(m, aT)
	a = m.M
	if aa == 0 {
		goto a
	}
	Fn2763(m, c, 3, aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ab = Fn7423(m, aU)
	a = m.M
	if ab == 0 {
		goto a
	}
	Fn2763(m, c, 4, ab)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ac = Fn7424(m, aV)
	a = m.M
	if ac == 0 {
		goto a
	}
	Fn2763(m, c, 5, ac)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	ad = Fn1811(m, a6)
	a = m.M
	if ad == 0 {
		goto a
	}
	Fn2763(m, c, 6, ad)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+112)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aZ = Fn7509(m, j, c, 7, 10, 13, a7, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	a0 = Fn7509(m, j, c, 8, 11, 14, a8, aX)
	a = m.M
	if a0 < 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	a1 = Fn7509(m, j, c, 9, 12, 15, a9, aW)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ae = Fn1784(m, a2)
	a = m.M
	if ae == 0 {
		goto a
	}
	Fn2763(m, c, 16, ae)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	af = Fn1784(m, a3)
	a = m.M
	if af == 0 {
		goto a
	}
	Fn2763(m, c, 17, af)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b+56)))
	ag = Fn1786(m, ba)
	a = m.M
	if ag == 0 {
		goto a
	}
	Fn2763(m, c, 18, ag)
	a = m.M
	aj = c
C:
	t = aj
	goto f
c:
	aj = 0
	goto C
a:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
}
func Fn7617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, B, l, n, C, D, E, o, F, ah, G, p, q, j, ai, r int32
	var c, aj, d, H, ak, I, J, K, al, L, am, an, ao, ap, aq, e int32
	var N, O, s, P, Q, R, t, u, S, T, U, v, V, ar, W, w int32
	var x, y, b, g, X, Y, z, A, Z, aa, ab, ac, ad, ae, f, h int32
	var af, ag, i int32
	_ = aq
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19897088 {
		goto m
	}
	B = 19897088
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto n
	}
	n = k
o:
	if n != B {
		goto p
	}
	q = 1
f:
	if q == 0 {
		goto g
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if ai&1 == 0 {
		goto q
	}
	r = 0
	c = Fn7609(m, l0)
	a = m.M
	if c == r {
		i = r
		goto b
	}
	aj = m.G0
	d = aj - 16
	m.G0 = d
	H = Fn540(m, c, l1, 116)
	a = m.M
	if H != 19620436 {
		e = H
		goto r
	}
	ak = 0
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, _consts[7])) = J
	if J != 0 {
		goto h
	}
	Fn2323(m, 19620436)
	a = m.M
h:
	K = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = 12
	am = *(*int32)(unsafe.Add(a, uint32(al+L)))
	an = *(*int32)(unsafe.Add(a, uint32(c+K)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984757
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = Fn4454(m, ap, 17025835, d)
	a = m.M
	e = ak
r:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if e == 0 {
		i = r
		goto b
	}
	s = Fn7606(m, e, 19897088)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		h = s
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		h = s
		goto c
	}
	Fn2323(m, e)
	a = m.M
	h = s
c:
	if h != 19620436 {
		i = h
		goto b
	}
g:
	af = 19620436
	ag = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < ag {
		i = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ag + 1
	i = af
b:
	return i
d:
	q = p
	goto f
n:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if E < 1 {
		p = D
		goto d
	}
	o = l + 16
	F = E
s:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if ah == B {
		goto t
	}
	G = F + -1
	if G == 0 {
		p = D
		goto d
	}
	o = o + 4
	F = G
	goto s
u:
	p = 0
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if C != 0 {
		n = C
		goto o
	}
	goto u
t:
	q = 1
	goto f
q:
	if j == 19897088 {
		goto v
	}
	R = 19897088
	t = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if t != 0 {
		goto w
	}
	u = j
x:
	if u != R {
		goto y
	}
	x = 1
j:
	if x == 0 {
		goto g
	}
v:
	y = 0
	b = Fn7609(m, l0)
	a = m.M
	if b == y {
		f = y
		goto a
	}
	g = Fn7609(m, l1)
	a = m.M
	if g != 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		f = y
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	z = 0
	if Y == z {
		ad = b
		ae = z
		goto k
	}
	f = z
a:
	h = f
	goto c
e:
	x = w
	goto j
w:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if U < 1 {
		w = T
		goto e
	}
	v = t + 16
	V = U
A:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if ar == R {
		goto B
	}
	W = V + -1
	if W == 0 {
		w = T
		goto e
	}
	v = v + 4
	V = W
	goto A
C:
	w = 0
	goto e
y:
	S = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if S != 0 {
		u = S
		goto x
	}
	goto C
B:
	x = 1
	goto j
k:
	Fn2323(m, ad)
	a = m.M
	f = ae
	goto a
z:
	A = Fn550(m, b, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		f = A
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		f = A
		goto a
	}
	ad = g
	ae = A
	goto k
}
func Fn7625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, e, u, v, f, g, w, x, y, h, z, U, A, i, j, B int32
	var k, C, l, n, D, E, F, o, G, V, H, p, q, I, r, J int32
	var K, c, L, s, N, b, O, P, Q, R, S, T, d int32
	t = 19897952
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == t {
		k = t
		goto f
	}
	u = 19620436
	v = 19897952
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
	if B == 19900044 {
		d = u
		goto a
	}
	k = B
f:
	C = 19900044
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
		d = 19620436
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
	Q = 19571624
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
	T = 19571624
A:
	d = T
	goto a
m:
	if b < 1 {
		goto B
	}
	S = 19571624
C:
	return S
p:
	if 0 < b {
		goto D
	}
	R = 19571624
E:
	return R
o:
	if b != 0 {
		goto F
	}
	P = 19571624
G:
	return P
n:
	if b != 0 {
		goto H
	}
	O = 19571608
I:
	return O
H:
	O = 19571624
	goto I
F:
	P = 19571608
	goto G
r:
	Q = 19571608
	goto s
D:
	R = 19571608
	goto E
B:
	S = 19571608
	goto C
z:
	T = 19571608
	goto A
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, s, H, j, I, J, K, e, L, N, O, t, P, u, k int32
	var Q, R, S, f, T, U, V, v, W, h, w, X, b, l, x, Y int32
	var Z, aa, y, ab, i, ac, z, q, n, ad, A, ae, B, r, o, af int32
	var C, p, ag, D, c, E, F, g int32
	_, _ = P, W
	G = m.G0
	d = G - 16
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	s = 2
	H = Fn4626(m, 16897044, l2, s, s)
	a = m.M
	if H != 0 {
		goto c
	}
	g = 0
b:
	m.G0 = d + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto f
	}
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto g
	}
	t = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16897044
	P = Fn4454(m, L, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto b
f:
	u = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	Q = *(*int32)(unsafe.Add(a, uint32(k+u)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 != 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	if k != 19619644 {
		goto j
	}
	v = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16897044
	W = Fn4454(m, T, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	t = O
	goto h
i:
	h = Fn4799(m, 19705620)
	a = m.M
	if h != 0 {
		goto l
	}
	g = 0
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	v = V
	goto k
l:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	X = m.G0
	b = X - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == w {
		goto m
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h | y
	ab = Fn2368(m, l, b+12, 19705652, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < ab {
		goto n
	}
	if i&1 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	q = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n&1 != 0 {
		c = q
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		c = q
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = q
a:
	m.G0 = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		g = c
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		g = c
		goto b
	}
	Fn2323(m, h)
	a = m.M
	g = c
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if x == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Y != 0 {
		c = 0
		goto a
	}
o:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, l, aa, 16896653)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn922(m, l, ae&B, i&B, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&1 != 0 {
		c = r
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D != 0 {
		c = r
		goto a
	}
	Fn2323(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, s, H, j, I, J, K, e, L, N, O, t, P, u, k int32
	var Q, R, S, f, T, U, V, v, W, h, w, X, b, l, x, Y int32
	var Z, aa, y, ab, i, ac, z, q, n, ad, A, ae, B, r, o, af int32
	var C, p, ag, D, c, E, F, g int32
	_, _ = P, W
	G = m.G0
	d = G - 16
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	s = 2
	H = Fn4626(m, 16897044, l2, s, s)
	a = m.M
	if H != 0 {
		goto c
	}
	g = 0
b:
	m.G0 = d + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto f
	}
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto g
	}
	t = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16897044
	P = Fn4454(m, L, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto b
f:
	u = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	Q = *(*int32)(unsafe.Add(a, uint32(k+u)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 != 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	if k != 19619644 {
		goto j
	}
	v = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16897044
	W = Fn4454(m, T, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	t = O
	goto h
i:
	h = Fn4799(m, 19705620)
	a = m.M
	if h != 0 {
		goto l
	}
	g = 0
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	v = V
	goto k
l:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	X = m.G0
	b = X - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == w {
		goto m
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h | y
	ab = Fn2368(m, l, b+12, 19705744, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < ab {
		goto n
	}
	if i&1 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	q = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n&1 != 0 {
		c = q
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		c = q
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = q
a:
	m.G0 = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		g = c
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		g = c
		goto b
	}
	Fn2323(m, h)
	a = m.M
	g = c
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if x == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Y != 0 {
		c = 0
		goto a
	}
o:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, l, aa, 16896653)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn922(m, l, ae&B, i&B, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&1 != 0 {
		c = r
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D != 0 {
		c = r
		goto a
	}
	Fn2323(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7702(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, x, y, z, A, B, C, D, E, F, G, g, h, H, I int32
	var e, J, K, f, i, L, d, j, b, k, N, l, O, P, n, Q int32
	var R, o, p, S, T, q, U, V, r, s, c, t, u int32
	_, _ = R, V
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if F != 0 {
		goto e
	}
	g = 19619644
f:
	h = 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = Fn7580(m, E<<(uint(h)%32)|D, C, B, A, z, y, w<<(uint(h)%32)|x<<16|v, g, base.B2i32(H == 0), I)
	a = m.M
	if e != 0 {
		goto g
	}
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = G
	goto f
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if J != 0 {
		goto h
	}
	f = 19619644
i:
	i = 16793667
	L = m.G0
	d = L - 48
	m.G0 = d
	j = 19619644
	if f == j {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	b = Fn913(m, f, i, 16963679, d+32)
	a = m.M
	if b != 19619644 {
		goto j
	}
	c = b
a:
	m.G0 = d + 48
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return c
h:
	K = *(*int32)(unsafe.Add(a, uint32(e+24)))
	f = K
	goto i
j:
	if b == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 19897088 {
		goto k
	}
	N = Fn2866(m, k, 19897088)
	a = m.M
	if N == 0 {
		goto l
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l != -1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if O == 0 {
		goto n
	}
	c = b
	goto a
c:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	q = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = Fn4454(m, U, 17024634, d+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = q
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = q
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	n = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn4454(m, Q, 16958723, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		goto c
	}
	c = n
	goto a
m:
	if uint32(l+-1) <= 4294967293 {
		goto d
	}
	c = b
	goto a
n:
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if P < 1 {
		goto d
	}
	c = b
	goto a
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, e, l, f, g, n, o, p, h, q, w, r, i, j, x int32
	var y, z, A, B, C, D, s, E, c, k, t, u, d int32
	var F int64
	_ = B
	v = m.G0
	b = v - 16
	m.G0 = b
	if l2 == 19619644 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 19896592 {
		goto b
	}
	l = 19896592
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
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = Fn4454(m, A, 17026917, b)
	a = m.M
	d = z
a:
	m.G0 = b + 16
	return d
b:
	C = Fn5430(m, l1, b+8, b+4, 1000000, 2)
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
	D = base.B2i32(l2 == 19619644)
	if l2 == 19619644 {
		goto l
	}
	s = 3520
m:
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = Fn7704(m, l0, s, F, E, l2)
	a = m.M
	if D == 0 {
		goto n
	}
	d = c
	goto a
l:
	s = 3519
	goto m
n:
	if c == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	k = Fn920(m, 19712608, b+8, -2147483646, 0)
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
	Fn2323(m, c)
	a = m.M
	d = k
	goto a
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, s, H, j, I, J, K, e, L, N, O, t, P, u, k int32
	var Q, R, S, f, T, U, V, v, W, h, w, X, b, l, x, Y int32
	var Z, aa, y, ab, i, ac, z, q, n, ad, A, ae, B, r, o, af int32
	var C, p, ag, D, c, E, F, g int32
	_, _ = P, W
	G = m.G0
	d = G - 16
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	s = 2
	H = Fn4626(m, 16897044, l2, s, s)
	a = m.M
	if H != 0 {
		goto c
	}
	g = 0
b:
	m.G0 = d + 16
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 != 0 {
		goto f
	}
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 19619644 {
		goto g
	}
	t = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16897044
	P = Fn4454(m, L, 16823403, e)
	a = m.M
	m.G0 = e + 16
	g = 0
	goto b
f:
	u = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	Q = *(*int32)(unsafe.Add(a, uint32(k+u)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 != 0 {
		goto i
	}
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	if k != 19619644 {
		goto j
	}
	v = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(f))) = 16897044
	W = Fn4454(m, T, 16823403, f)
	a = m.M
	m.G0 = f + 16
	g = 0
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	t = O
	goto h
i:
	h = Fn4799(m, 19705620)
	a = m.M
	if h != 0 {
		goto l
	}
	g = 0
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	v = V
	goto k
l:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	X = m.G0
	b = X - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == w {
		goto m
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h | y
	ab = Fn2368(m, l, b+12, 19705696, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < ab {
		goto n
	}
	if i&1 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	q = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n&1 != 0 {
		c = q
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if A != 0 {
		c = q
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = q
a:
	m.G0 = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		g = c
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		g = c
		goto b
	}
	Fn2323(m, h)
	a = m.M
	g = c
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if x == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Y != 0 {
		c = 0
		goto a
	}
o:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, l, aa, 16896653)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn922(m, l, ae&B, i&B, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&1 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&1 != 0 {
		c = r
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	if D != 0 {
		c = r
		goto a
	}
	Fn2323(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, h, d, i, r, s, t, j, k, e, u, v, f, w int32
	var l, g, x, y, z, A, B, C, c, n, D, E, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	d = q<<8 | h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	k = j << 2
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	if uint32(j) < 3 {
		f = e
	} else {
		if h&3 != 0 {
			f = e
		} else {
			u = base.I32_rem_u_s(d, int32(100))
			if u == 0 {
				v = base.I32_rem_u_s(d, int32(400))
				if v != 0 {
					f = e
				} else {
					f = e + 1
				}
			} else {
				f = e + 1
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = -1
	g = d + l
	x = base.I32_div_s(g, int32(4))
	y = base.I32_div_s(g, int32(-100))
	z = base.I32_div_s(g, int32(400))
	A = base.I32_rem_s(d*365+(i+x)+y+z+f+-359, int32(7))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	n = c + 12
	Fn3245(m, n)
	a = m.M
	D = Fn3325(m, n, 16932944, b)
	a = m.M
	if l < D {
		E = Fn3264(m, c+12)
		a = m.M
		o = E
	} else {
		Fn3249(m, c+12)
		a = m.M
		o = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return o
}
func Fn7729(m *base.Module, l0 int64) int64 {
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
	u = Fn9377(m, e+8, b+j)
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
		x = Fn4497(m, w)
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
			c = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[267])))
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
			z = Fn4454(m, y, 16933465, b)
			a = m.M
			h = q
		}
	}
	m.G0 = b + 64
	return h
}
func Fn7828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, h, i, u, v, j, k, l, n, o, p, w, c, e, x, q int32
	var f, b, g, r, s, d int32
	t = Fn7847(m, l0, 0-l1)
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
						Fn2582(m, c)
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
			v = *(*int32)(unsafe.Add(a, _consts[47]))
			Fn4467(m, v, 16885588)
			a = m.M
			b = u
		}
		g = Fn7847(m, l0, l1)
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
				Fn2323(m, b)
				a = m.M
				d = g
			}
		}
	}
	return d
}
func Fn7906(m *base.Module, l0 int32) {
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
	J = Fn2340(m, l0, 19708364, b+8)
	a = m.M
	if 0 < J {
		L = *(*int32)(unsafe.Add(a, uint32(b)+8))
		N = Fn2345(m, L)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		p = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = q
			if q != 0 {
			} else {
				Fn2323(m, h)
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
						Fn2323(m, e)
						a = m.M
					}
				}
			}
		case 1:
			P = Fn2355(m, l0, 19704848, 19571608)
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
							Fn2323(m, f)
							a = m.M
						}
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
			c = Fn920(m, 19708336, b+12, -2147483647, 0)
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
						Fn2323(m, c)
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
				Fn4472(m, 16961468, b, 0)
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
					Fn2323(m, d)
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
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn7931(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, e, f, d, x, g, h, i, j, y, k, z, l, A int32
	var B, n, o, C, p, b, q, r, c, D, s, t int32
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+13))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		Fn2330(m, l0)
		a = m.M
		e = 0
	} else {
		w = Fn2331(m, l0)
		a = m.M
		e = w
	}
	if e < 0 {
	} else {
		f = -4
		d = l0 + f
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		g = x & f
		h = l0 + -8
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(g))) = i
		j = i + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | g
		k = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = k
		z = *(*int32)(unsafe.Add(a, _consts[9]))
		l = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = B & 1
		n = l0 + 16
		o = *(*int32)(unsafe.Add(a, uint32(n)))
		if o == k {
		} else {
			Fn2582(m, o)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(n))) = 0
		}
		C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if C == 0 {
		} else {
			Fn3649(m, l0)
			a = m.M
		}
		p = l0 + 24
		b = *(*int32)(unsafe.Add(a, uint32(p)))
		if b == 0 {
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
		c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		D = *(*int32)(unsafe.Add(a, uint32(c+160)))
		m.T0[D].(func(*base.Module, int32))(m, l0)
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
	return
}
func Fn7975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, C, b, D, E, d, F, G, H, r, I, s, J, K, t, L int32
	var u, n, c, N, v, O, P, i, j, Q, R, f, S, w, k, x int32
	var y, e, T, z, A, o, p, B, g, l, U int32
	var h int64
	_, _, _ = I, S, T
	q = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	D = Fn524(m, l1, b, 1)
	a = m.M
	if -1 < D {
		goto d
	}
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 19619644 {
		goto e
	}
	r = 16896318
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16798012
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(d))) = 16851006
	I = Fn4454(m, F, 16823403, d)
	a = m.M
	m.G0 = d + 16
	l = q
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto g
	}
	Fn519(m, b)
	a = m.M
g:
	m.G0 = b + 48
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s != 0 {
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, K, 16996673)
	a = m.M
	l = J
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	r = H
	goto f
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = L - u
	if t <= n {
		c = t
		goto c
	}
	if -1 < n {
		c = n
		goto c
	}
	l = 19674560
	goto b
c:
	if c == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, N, s+u+16, c)
i:
	v = l0 + 12
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O + c
	if 1029 < uint32(c+5) {
		goto j
	}
	g = c<<4 + 19674560
a:
	l = g
	goto b
j:
	if 2147483646 < uint32(c+1073741823) {
		goto k
	}
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if j == P {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = R + -1
	Fn2386(m, j)
	a = m.M
	k = j
m:
	x = c >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = c ^ x - x
	y = 8
	*(*int32)(unsafe.Add(a, uint32(k+y))) = int32(uint32(c)>>30)&2 | y
	g = k
	goto a
k:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	T = Fn4493(m)
	a = m.M
	g = 0
	goto a
l:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		S = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = w + 1
o:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto m
n:
	z = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = A + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(c)>>30)&2 | 16
	o = e + 12
	p = c ^ z - z
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = p & 1073741823
	B = int32(uint32(p) >> 30)
	if B != 0 {
		o = o + 4
		p = B
		goto q
	}
	g = e
	goto a
}
func Fn8071(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, w, h, i, j, k, l, x, y, n, z, A, b, o int32
	var c, p, q, r, d, s, t, B, u, v int32
	f = 0
	g = -4
	e = l0 + g
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = 4
	l = j + k
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	n = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	o = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == f {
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
	B = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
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
func Fn8169(m *base.Module, l0 int32) {
	a := m.M
	var b, i, g, j, h, y, k, l, z, A, B, n, C, D, c, o int32
	var p, d, q, r, e, s, t, f, u, v, E, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g == 0 {
	} else {
		j = -4
		h = l0 + j
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		k = y & j
		*(*int32)(unsafe.Add(a, uint32(k))) = g
		l = g + 4
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z&3 | k
		A = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = A
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		n = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = D & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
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
	return
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, j, f, k, g, c, l, n, h, u, v, d, b, o, w, e int32
	var p, q, r, s, i int32
	t = m.G0
	j = 16
	f = t - j
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = l1 + j
	if g == 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if k == 2 {
		h = g
		goto f
	}
b:
	c = 0
	l = 2
	n = Fn4625(m, g, k, l2, c, 19913288, l, l, c, c, f+8)
	a = m.M
	if n == c {
		i = c
		goto c
	}
	h = n
f:
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn591(m, v)
	a = m.M
	if d == 0 {
		goto a
	}
	b = Fn591(m, u)
	a = m.M
	if b == 0 {
		goto d
	}
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	e = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	if e == o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	i = e
c:
	m.G0 = f + 16
	return i
a:
	i = 0
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	if b == 0 {
		goto a
	}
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
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, d, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, e, u, O, P, Q, R int32
	var S, f, v, w, T, k, U, b, V, c, x, y, z int32
	_, _ = I, S
	l = 19911964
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16899538, d)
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
	T = Fn4626(m, 16901756, v, w, w)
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
	if O == 19611248 {
		goto k
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16901756
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4454(m, R, 16804505, e)
	a = m.M
	f = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn591(m, U)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, c, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, d, u, O, P, Q, R int32
	var S, e, v, w, T, k, U, b, V, f, x, y, z int32
	_, _ = I, S
	l = 19911964
	A = m.G0
	c = A - 16
	m.G0 = c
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16899538, c)
	a = m.M
	j = G
d:
	m.G0 = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = *(*int32)(unsafe.Add(a, uint32(J+36)))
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
	T = Fn4626(m, 16891589, v, w, w)
	a = m.M
	if T != 0 {
		goto g
	}
	return 0
f:
	N = m.G0
	d = N - 16
	m.G0 = d
	u = 1
	if l2 == 0 {
		e = u
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if O == 19611248 {
		goto k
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
	goto f
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if P == 0 {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16891589
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4454(m, R, 16804505, d)
	a = m.M
	e = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn591(m, U)
	a = m.M
	if b == 0 {
		return 0
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if f != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(f+12))) = b
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	return f
m:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn8248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, c, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, d, u, O, P, Q, R int32
	var S, e, v, w, T, k, U, b, V, f, x, y, z int32
	_, _ = I, S
	l = 19911964
	A = m.G0
	c = A - 16
	m.G0 = c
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
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16899538, c)
	a = m.M
	j = G
d:
	m.G0 = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = *(*int32)(unsafe.Add(a, uint32(J+68)))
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
	T = Fn4626(m, 16850289, v, w, w)
	a = m.M
	if T != 0 {
		goto g
	}
	return 0
f:
	N = m.G0
	d = N - 16
	m.G0 = d
	u = 1
	if l2 == 0 {
		e = u
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if O == 19611248 {
		goto k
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
	goto f
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if P == 0 {
		e = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16850289
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4454(m, R, 16804505, d)
	a = m.M
	e = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn591(m, U)
	a = m.M
	if b == 0 {
		return 0
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if f != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(f+12))) = b
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	return f
m:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, d, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, e, u, O, P, Q, R int32
	var S, f, v, w, T, k, U, b, V, c, x, y, z int32
	_, _ = I, S
	l = 19911964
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	I = Fn4454(m, H, 16899538, d)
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
	T = Fn4626(m, 16901776, v, w, w)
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
	if O == 19611248 {
		goto k
	}
	Fn4503(m, 16938006, 2949)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16901776
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	S = Fn4454(m, R, 16804505, e)
	a = m.M
	f = Q
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	b = Fn591(m, U)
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
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn8281(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, y, j, k, z, A, B, l, C, D, E, n int32
	var c, o, p, q, d, r, s, t, e, u, v, F, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		j = y & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | j
		A = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = A
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		l = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if E == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	n = l0 + 16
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
	q = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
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
	t = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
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
	F = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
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
	return
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, t, Z, n, u, g, z, A, B, i, aa, j, C, ab, d, ac int32
	var ad, o, p, ae, af, D, E, v, k, F, G, H, I, J, w, K int32
	var ag, L, ah, c, ai, x, y, aj, b, N, O, P, ak, Q, R, S int32
	var q, r, T, l, e, al, am, an, U, ao, ap, s, aq, f, V, W int32
	var X, ar, h int32
	Y = m.G0
	t = Y - 16
	m.G0 = t
	if l3 == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	u = Z
e:
	g = 0
	z = Fn4625(m, l1, l2, g, l3, 19917324, g, 1, g, g, t+12)
	a = m.M
	if z == g {
		h = g
		goto a
	}
	A = z
	B = u
k:
	i = 0
	if l2 == i-B {
		j = 19619644
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	j = aa
l:
	C = l0 + 36
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	d = ab + -1
	if d != 0 {
		goto m
	}
	c = 19731580
c:
	if c == 0 {
		h = i
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if ai < 2 {
		goto f
	}
	x = c + 16
	y = 1
n:
	aj = m.G0
	b = aj - 64
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N == 19619644 {
		goto o
	}
	O = l0 + y<<3
	P = O + 40
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < ak {
		goto p
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	f = j
b:
	m.G0 = b + 64
	if f != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		h = i
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		h = i
		goto a
	}
	Fn2323(m, c)
	a = m.M
	h = i
a:
	m.G0 = t + 16
	return h
j:
	n = 0
	if l1 == n {
		u = n
		goto e
	}
	if uint32(l2) < 2 {
		A = l1
		B = n
		goto k
	}
	u = n
	goto e
m:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto c
	}
	if 20 < uint32(d) {
		goto r
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	o = ad + d<<3
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	if p == ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35]))) = af + -1
	Fn2386(m, p)
	a = m.M
	v = p
s:
	*(*int32)(unsafe.Add(a, uint32(v+12))) = -1
	k = v
t:
	F = d << 2
	if F == 0 {
		goto u
	}
	base.MemoryFill(m, k+16, int32(0), F)
u:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	w = k + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = w
	K = k + -4
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ag&3
	L = G + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	c = k
	goto c
h:
	c = 0
	goto c
v:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		k = E
		goto t
	}
	goto h
g:
	D = Fn4590(m, 19637168, d)
	a = m.M
	if D != 0 {
		v = D
		goto s
	}
	goto h
r:
	if 536870907 < uint32(d) {
		goto v
	}
	goto g
f:
	h = c
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	X = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if X < ar {
		x = x + 4
		y = X
		goto n
	}
	goto f
p:
	R = Fn8271(m, N, b+60, b+56, b+52, b+8)
	a = m.M
	if R == 0 {
		f = 0
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(O+44)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < q {
		goto w
	}
	r = q
x:
	T = *(*int32)(unsafe.Add(a, uint32(P)))
	if T < q {
		goto y
	}
	l = q
z:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if al == 0 {
		goto A
	}
	if l != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if am != 19575216 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if r != an {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		s = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	s = e
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq == 0 {
		f = s
		goto b
	}
	Fn519(m, b+8)
	a = m.M
	f = s
	goto b
w:
	r = S
	goto x
y:
	l = T
	goto z
d:
	ap = Fn770(m, R+l, r-l)
	a = m.M
	s = ap
	goto i
A:
	ao = Fn3456(m, e, l, r)
	a = m.M
	f = ao
	goto b
}
func Fn8357(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, g, C, h, n, D, E, o, F, e, G, p, q, r, d int32
	var c, H, s, I, i, t, u, J, j, v, K, k, w, x, y, z int32
	var L, f, N, A, O, P, Q, R, S, T, U, V int32
	var B int64
	_, _, _, _, _, _, _, _, _, _, _, _ = C, D, E, F, G, H, J, K, L, N, T, V
	b = Fn2576(m, 1, 48)
	a = m.M
	if b == 0 {
		goto e
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+38))) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(b+36))) = uint16(l)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = B
	*(*int64)(unsafe.Add(a, uint32(b+24))) = B
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = g
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	C = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	if h != 0 {
		goto f
	}
	n = g
g:
	*(*uint8)(unsafe.Add(a, _consts[270])) = uint8(n)
	if h == 0 {
		goto h
	}
	D = Fn5057(m, 19666088, -1, 0)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 19666340
	E = 1176
	o = *(*int32)(unsafe.Add(a, _consts[271]))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, _consts[271])) = b
	F = 920
	e = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	G = base.B2i32(e == 1)
	if e == 1 {
		goto i
	}
	p = e
j:
	*(*uint8)(unsafe.Add(a, _consts[270])) = uint8(p)
	if e == 1 {
		goto a
	}
	q = 19666088
	r = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	if r&1 == 0 {
		goto b
	}
	d = r
k:
	if d&2 == 0 {
		goto l
	}
	Fn5157(m, q, 1905, q)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	i = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if i != 0 {
		goto m
	}
	t = b + 40
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	if 1 < u {
		goto n
	}
	J = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	if j != 0 {
		goto o
	}
	v = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[270])) = uint8(v)
	if j == 0 {
		goto q
	}
	K = Fn5057(m, 19666088, -1, 0)
	a = m.M
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto r
	}
	w = 4
	x = b + w
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(k+w))) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(x))) = z
r:
	L = 920
	f = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto s
	}
	A = f
t:
	*(*uint8)(unsafe.Add(a, _consts[270])) = uint8(A)
	if f == 1 {
		goto u
	}
	Fn5083(m, 19666088)
	a = m.M
u:
	O = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if O != 3 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	R = Fn5696(m, Q)
	a = m.M
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[93]))
	T = Fn9501(m, 17035191, 39, 1, S)
	a = m.M
c:
	Fn2578(m, b)
	a = m.M
n:
	return 0
e:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = Fn1228(m, U)
	a = m.M
	return 0
f:
	n = h
	goto g
i:
	p = 0
	goto j
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto b
l:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[270])))
	H = base.B2i32(c == d&255)
	if c == d&255 {
		goto w
	}
	s = c
x:
	*(*uint8)(unsafe.Add(a, _consts[270])) = uint8(s)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto k
	}
	goto v
w:
	s = 0
	goto x
m:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	return i
o:
	v = j
	goto p
s:
	A = 0
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto c
}
func Fn8468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, af, b, ag, ah, ai, aj, F, G, w, l, n, ak, e, H, al int32
	var I, J, K, c, f, am, L, x, y, t, q, z, N, O, o, P int32
	var Q, R, A, an, g, S, ao, T, U, V, d, h, ap, W, B, C int32
	var u, r, D, X, Y, p, Z, aa, ab, E, ac, ad, ae, v, i int32
	var aq, ar, as, at, au, av, aw, ax, j, ay, az, aA, aB, aC, aD, aE int64
	var aF, k int64
	s = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2349(m, l1, 19704332)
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
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aj, 16893789)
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
	Fn2323(m, b)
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
	if H == 19634640 {
		goto f
	}
	al = Fn2866(m, H, 19634640)
	a = m.M
	if al != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3052)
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
	if S == 19634640 {
		goto h
	}
	ao = Fn2866(m, S, 19634640)
	a = m.M
	if ao != 0 {
		goto h
	}
	Fn4503(m, 16937459, 3052)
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
	if q == 19635428 {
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
	Fn2323(m, q)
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
	Fn2582(m, x)
	a = m.M
p:
	P = 0
	goto j
g:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		i = 19619644
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = 19619644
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
	if r == 19635428 {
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
	Fn2323(m, r)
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
	Fn2582(m, B)
	a = m.M
u:
	Z = 0
	goto k
}
func Fn8469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, g, ap, e, aq, ar, as, at, w, x, o, y, p, b, z, au int32
	var A, B, C, D, E, F, G, q, H, av, I, aw, j, J, K, r int32
	var c, L, ax, N, O, P, Q, R, S, T, s, U, ay, V, az, k int32
	var W, X, t, d, Y, aA, Z, aa, ab, ac, ad, ae, af, u, ag, aB int32
	var ah, aC, l, ai, aj, ak, v, aD, f, n, aE, aF, aG, h, al, am int32
	var an, i int32
	var aH int64
	ao = m.G0
	g = ao - 32
	m.G0 = g
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2349(m, l1, 19704332)
	a = m.M
	if e != 0 {
		goto j
	}
	i = 0
a:
	m.G0 = g + 32
	return i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == ar {
		goto k
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, at, 16893789)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		i = as
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	o = 0
	if x == o {
		an = o
		goto f
	}
	i = o
	goto a
f:
	Fn2323(m, e)
	a = m.M
	i = an
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = 0
	b = Fn2863(m, 19634640, p)
	a = m.M
	if b == p {
		j = p
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = z
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if y == z {
		goto g
	}
	au = Fn2673(m, b, y)
	a = m.M
	if au == 0 {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		j = A
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		j = A
		goto b
	}
	Fn2323(m, b)
	a = m.M
	J = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	r = 0
	c = Fn2863(m, 19634640, r)
	a = m.M
	if c == r {
		k = r
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c+96))) = L
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	if K == L {
		goto h
	}
	ax = Fn2673(m, c, K)
	a = m.M
	if ax == 0 {
		goto h
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		k = N
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		k = N
		goto c
	}
	Fn2323(m, c)
	a = m.M
	W = 0
m:
	X = *(*int32)(unsafe.Add(a, uint32(e+16)))
	t = 0
	d = Fn2863(m, 19634640, t)
	a = m.M
	if d == t {
		l = t
		goto d
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d+96))) = Y
	*(*int64)(unsafe.Add(a, uint32(d+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	if X == Y {
		goto i
	}
	aA = Fn2673(m, d, X)
	a = m.M
	if aA == 0 {
		goto i
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		l = Z
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		l = Z
		goto d
	}
	Fn2323(m, d)
	a = m.M
	ai = 0
n:
	aj = 16
	aH = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(g+aj))) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	ak = 16966570
	v = 0
	aD = m.G0
	f = aD - aj
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	n = Fn5126(m, ak, v)
	a = m.M
	if n < v {
		h = v
		goto e
	}
	if n != 0 {
		goto o
	}
	h = 19619644
e:
	m.G0 = f + 16
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		i = h
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		i = h
		goto a
	}
	an = h
	goto f
b:
	J = j
	goto l
g:
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	H = b + -4
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | av&3
	I = D + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	j = b
	goto b
c:
	W = k
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	U = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | ay&3
	V = Q + 3824
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = s
	k = c
	goto c
d:
	ai = l
	goto n
i:
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = u
	ag = d + -4
	aB = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aB&3
	ah = ac + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	l = d
	goto d
o:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aE
	if n == 1 {
		aF = Fn5127(m, f+8, f+4)
		a = m.M
		h = aF
		goto e
	}
	aG = Fn5128(m, f+8, f+4, 0, n)
	a = m.M
	h = aG
	goto e
}
func Fn8553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, c, f, g, e, h, q, r, d, s, t, u, i, j, v int32
	var w, x, y, z, A, k, B, l, C, n, o, D, E, F, G, H int32
	var I int32
	_, _, _, _ = x, A, F, I
	p = m.G0
	b = p - 32
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 != 2 {
		goto b
	}
	if l3 == 0 {
		e = l1
		goto c
	}
b:
	c = 0
	f = 2
	g = Fn4625(m, l1, l2, c, l3, 19923568, f, f, c, c, b+24)
	a = m.M
	if g == c {
		goto a
	}
	e = g
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = m.G0
	d = r - 16
	m.G0 = d
	s = Fn1789(m, q, d+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		i = s
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, u, 16788227)
	a = m.M
	i = -1
d:
	m.G0 = d + 16
	if i == -1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if j == 19578504 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = Fn4454(m, w, 17025356, b+16)
	a = m.M
a:
	m.G0 = b + 32
	return 0
e:
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if l == k {
		n = k
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = C
g:
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if o == 19578504 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = Fn4454(m, E, 17025356, b)
	a = m.M
	goto a
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	A = Fn4454(m, z, 16922279, y)
	a = m.M
	goto a
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	I = Fn4454(m, H, 16922279, G)
	a = m.M
	goto a
}
func Fn8632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, aq, j, B, ar, as, at, au, av, k, C, D, aw, t, E int32
	var ax, ay, az, aA, h, aB, l, F, G, e, f, aC, aD, H, aE, aF int32
	var aG, aH, aI, aJ, I, J, u, K, L, N, v, w, aK, aL, O, P int32
	var i, aM, aN, d, Q, x, R, S, aO, aP, T, U, b, V, aQ, y int32
	var W, g, aR, aS, aT, aU, n, aV, X, Y, Z, aa, aW, z, A, ab int32
	var aX, o, ac, ad, aY, ae, p, af, aZ, ag, q, ah, ai, r, a0, aj int32
	var ak, al, am, an, a1, ao, a2, s int32
	_ = av
	ap = m.G0
	c = ap - 16
	m.G0 = c
	if l2 == 0 {
		goto f
	}
	aq = m.G0
	j = aq - 16
	m.G0 = j
	B = 1
	if l2 == 0 {
		k = B
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ar == 19611248 {
		goto k
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	k = 0
c:
	m.G0 = j + 16
	if k != 0 {
		goto f
	}
	s = 0
d:
	m.G0 = c + 16
	return s
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	D = 1
	aw = m.G0
	t = aw - 16
	m.G0 = t
	E = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&E != 0 {
		goto m
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aA, 16900653)
	a = m.M
	i = az
b:
	m.G0 = t + 16
	if i != 0 {
		goto g
	}
	s = 0
	goto d
k:
	as = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if as == 0 {
		k = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16840751
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	av = Fn4454(m, au, 16804505, j)
	a = m.M
	k = at
	goto c
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	Q = 0
	x = *(*int32)(unsafe.Add(a, uint32(d+84)))
	R = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if x&4 == Q {
		U = R
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+444)))
	aO = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(S+12)))
	T = aO + aP
	U = R + T<<2 + (T+3)&-4 + 4
n:
	b = Fn4589(m, U, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != Q))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
o:
	Fn2386(m, b)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if aQ&4 == 0 {
		goto h
	}
	Fn2054(m, b, d)
	a = m.M
h:
	if b != 0 {
		goto p
	}
	s = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4626(m, 16840751, h, D, D)
	a = m.M
	if aB == 0 {
		i = 0
		goto b
	}
	l = 1
	if h < l {
		i = l
		goto b
	}
	F = h & 3
	if uint32(h) < 4 {
		K = 0
		L = c
		goto q
	}
	G = 0
	e = l1 + 28
	f = c
r:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	H = 4
	aE = *(*int32)(unsafe.Add(a, uint32(f+H)))
	aF = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	I = 16
	J = f + I
	u = G + H
	if h&2147483644 != u {
		G = u
		e = e + I
		f = J
		goto r
	}
	if F == 0 {
		i = l
		goto b
	}
	K = u
	L = J
q:
	N = F
	v = K<<2 + l1 + 16
	w = L
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	O = 4
	P = N + -1
	if P != 0 {
		N = P
		v = v + O
		w = w + O
		goto s
	}
	i = l
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	*(*int32)(unsafe.Add(a, uint32(b+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 19610276 {
		goto a
	}
	if g != 0 {
		goto u
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	ae = -1
v:
	p = ae
j:
	if -1 < p {
		goto w
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = aZ + 88
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	if q == af {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto a
	}
	Fn2323(m, q)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 4333
	r = b + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 0 {
		goto x
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	goto a
u:
	aS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&1 == 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, aU, 16928100)
		a = m.M
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(15 < uint32(n)) {
		aV = *(*int32)(unsafe.Add(a, uint32(g+12)))
		p = aV * (1 - n&3)
		goto j
	}
	X = 3
	Y = int32(uint32(n) >> (uint(X) % 32))
	Z = n & X
	aa = Y<<2 + g
	aW = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	z = aW
	A = aa + 4
	ab = Y + -1
y:
	if 3 < uint32(z) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aX | z<<30
	ac = ab + -1
	if 0 < ac {
		z = o
		A = A + -4
		ab = ac
		goto y
	}
	if o < 0 {
		goto z
	}
	p = o * (1 - Z)
	goto j
e:
	aY = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4467(m, aY, 16800745)
	a = m.M
	goto i
z:
	if uint32(Z) < 2 {
		goto e
	}
	ad = -2147483648
	if o == ad {
		ae = ad
		goto v
	}
	goto e
A:
	s = b
	goto d
x:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	an = b + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | a1&3
	ao = aj + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	goto A
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, f, v, w, x, g, h, n, y, o, c, p, z, q, i int32
	var d, e, A, B, j, C, r, s, t, u, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != 0 {
		h = l
		goto b
	}
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, f<<(uint(w)%32), f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if g == 0 {
		k = f
		goto a
	}
	h = g
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n != 0 {
		c = n
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = int32(1) << (uint(y) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	c = o
c:
	if uint32(l2) < uint32(c) {
		goto d
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l1-c, c)
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	return p
a:
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = c - q
	if uint32(i) < uint32(l2) {
		goto f
	}
	d = l2
g:
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, h+q, l1-l2, d)
h:
	if uint32(l2) <= uint32(i) {
		goto i
	}
	e = l2 - d
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, A, l1-e, e)
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	return 0
f:
	d = i
	goto g
i:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r = C + d
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == s {
		goto k
	}
	t = r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(s) <= uint32(u) {
		k = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + d
	k = j
	goto a
k:
	t = j
	goto l
}
func Fn8753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, aF, b, aG, W, u, aH, j, X, aI, Y, aJ, Z, aK, aa, aL int32
	var aM, v, w, x, y, z, A, ab, ac, B, d, C, D, ad, aN, aO int32
	var aP, aQ, ae, af, ag, e, E, ah, F, o, G, f, H, I, J, p int32
	var K, g, L, aR, N, ai, aj, ak, O, P, al, am, an, ao, ap, aq int32
	var ar, as, at, au, Q, av, q, aw, aS, ax, h, r, ay, aT, az, k int32
	var l, aA, aB, s, aC, aD, R, i, n, c, S, T, U, V int32
	var aU, aV, aE int64
	t = 0
	aF = m.G0
	b = aF - 32
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, _consts[272]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aU = *(*int64)(unsafe.Add(a, _consts[273]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[274]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	W = int32(uint32(l2) >> 6)
	u = W - base.B2i32(l2&63 == t)&base.B2i32(W != t)
	aH = m.G0
	j = aH - 320
	m.G0 = j
	if u == t {
		goto c
	}
	X = b + 16
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = b + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = b + 8
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = b + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	v = l1
	w = aI
	x = aJ
	y = aK
	z = aL
	A = aM
	ab = 0
d:
	ac = 0
	base.MemoryFill(m, j, ac, int32(320))
	B = v
	d = j + -64
	C = ac
e:
	if 15 < uint32(C) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = 8
	ae = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(D, ad)
g:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = ae
	af = 4
	ag = C + 1
	if ag != 80 {
		B = B + af
		d = d + af
		C = ag
		goto e
	}
	E = x
	F = w
	G = -40
	H = y
	J = j
	K = A
	L = z
	e = E
	ah = F
	o = G
	f = H
	I = J
	p = K
	g = L
h:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	N = o + 40
	if uint32(N) < 20 {
		goto i
	}
	if 19 < uint32(o) {
		goto j
	}
	aj = (f^g)&e ^ f&g
k:
	if uint32(N) < 60 {
		goto l
	}
	ak = -899497514
m:
	O = ak
	P = aj
a:
	al = base.I32_rotl(g, int32(30))
	am = ah + base.I32_rotl(p, int32(5)) + aR + P + O
	an = o + 1
	if an != 40 {
		E = f
		F = e
		G = an
		H = al
		J = I + 4
		K = am
		L = p
		e = E
		ah = F
		o = G
		f = H
		I = J
		p = K
		g = L
		goto h
	}
	ao = e + w
	*(*int32)(unsafe.Add(a, uint32(X))) = ao
	ap = f + x
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap
	aq = al + y
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq
	ar = p + z
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar
	as = am + A
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = ab + 1
	if at != u {
		v = v + 64
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		ab = at
		goto d
	}
c:
	m.G0 = j + 320
	au = 6
	Q = u << (uint(au) % 32)
	av = l1 + Q
	q = l2 - Q
	aw = 0
	aS = m.G0
	ax = 128
	h = aS - ax
	m.G0 = h
	Fn8751(m, b, av, int32(uint32(q)>>(uint(au)%32)))
	a = m.M
	base.MemoryFill(m, h, aw, ax)
	r = q & 63
	if r == aw {
		goto n
	}
	base.MemoryCopy(m, h, av+q&-64, r)
n:
	ay = h + r
	aT = 128
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aT)
	az = ay + 1
	aE = base.I64_extend_i32_u(Q) + base.I64_extend_i32_u(q)
	k = base.I32_wrap_i64(aE)
	l = (55 - k) & 63
	if l == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, az, int32(0), l)
b:
	aA = 65280
	aB = 16711680
	s = base.I32_wrap_i64(int64(uint64(aE) >> 29))
	aC = 24
	aD = 8
	*(*int64)(unsafe.Add(a, uint32(az+l))) = base.I64_extend_i32_u(k<<27|int32(uint32(k)>>21)&255|int32(uint32(k)>>5)&aA|k<<11&aB)<<32 | base.I64_extend_i32_u(s<<(uint(aC)%32)|int32(uint32(s)>>(uint(aC)%32))|int32(uint32(s)>>(uint(aD)%32))&aA|s<<(uint(aD)%32)&aB)
	Fn8751(m, b, h, int32(uint32(r+l+9)>>6))
	a = m.M
	m.G0 = h + 128
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	i = 16
	n = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((R^base.I32_rotr(R, i))&n)>>(uint(c)%32)) ^ base.I32_rotr(R, c)
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = int32(uint32((S^base.I32_rotr(S, i))&n)>>(uint(c)%32)) ^ base.I32_rotr(S, c)
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+c))) = int32(uint32((T^base.I32_rotr(T, i))&n)>>(uint(c)%32)) ^ base.I32_rotr(T, c)
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = int32(uint32((U^base.I32_rotr(U, i))&n)>>(uint(c)%32)) ^ base.I32_rotr(U, c)
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = int32(uint32((V^base.I32_rotr(V, i))&n)>>(uint(c)%32)) ^ base.I32_rotr(V, c)
	m.G0 = b + 32
	return
f:
	aN = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+52)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = base.I32_rotl(aN^aO^aP^aQ, int32(1))
	goto g
j:
	ai = f ^ g ^ e
	if uint32(N) < 40 {
		O = 1859775393
		P = ai
		goto a
	}
	aj = ai
	goto k
i:
	O = 1518500249
	P = (f^e)&g ^ e
	goto a
l:
	ak = -1894007588
	goto m
}
func Fn8756(m *base.Module, l0 int32, l1 int32) {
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
	Fn8751(m, b, y, int32(uint32(d)>>6))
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
	Fn8751(m, b, e, int32(uint32(j+h+9)>>6))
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
func Fn8801(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, e, g, v, w, l, n, h, o, p, q, f, b, x, r, i int32
	var c, y, d, j, z, A, s, k, B int32
	var C, t int64
	_ = B
	u = m.G0
	e = u - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 6 <= uint32((g+-8)&255) {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 0
	n = g + 248
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[275]))))
	o = 1
	if h != 0 {
		goto g
	}
	f = 0
d:
	b = Fn9578(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if x&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	if b == 0 {
		j = l
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[275]))))
	if r == 0 {
		goto h
	}
	base.MemoryCopy(m, b, v, r)
h:
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	c = Fn9578(m, i)
	a = m.M
	if c == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if y&3 == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), i)
b:
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, c, w, int32(200))
	d = Fn9578(m, 24)
	a = m.M
	if d == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = g & 255
	j = d
e:
	m.G0 = e + 16
	return j
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	z = *(*int32)(unsafe.Add(a, _consts[93]))
	A = m.G0
	s = 16
	k = A - s
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	B = Fn9572(m, z, 17035231, e)
	a = m.M
	m.G0 = k + s
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(o)
	p = base.I32_wrap_i64(t)
	if uint32(o|h) < 65536 {
		f = p
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(t)>>32)) != 0 {
		goto j
	}
	q = p
k:
	f = q
	goto d
j:
	q = -1
	goto k
c:
	Fn9581(m, b)
	a = m.M
	j = l
	goto e
i:
	Fn9581(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, c, i, v, d, N, j, O, P, Q, p, w, q, x int32
	var R, S, y, T, e, k, z, f, U, l, V, W, X, r, A, s int32
	var B, Y, Z, C, aa, g, n, D, h, ab, o, ac, ad, ae, t, E int32
	var u, F, af, ag, G int32
	var H, I, J, ah, ai, aj, ak int64
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1541459225
	H = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = H
	I = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = I
	J = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5<<8&65280 | l1&255 ^ 1795745383
	Fn8827(m, b, b+64, l5, l4, l3, l2)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	if l1 == 0 {
		goto d
	}
	base.MemoryCopy(m, l0, b+128, l1)
d:
	L = m.G0
	c = L - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 128
	i = base.I32_wrap_i64(int64(32))
	if i == 0 {
		goto a
	}
	v = i & 3
	if uint32(i) < 4 {
		w = 0
		goto e
	}
	d = 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(N+d))) = uint8(j)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+d+1))) = uint8(j)
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+d+2))) = uint8(j)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(Q+d+3))) = uint8(j)
	p = d + 4
	if i&-4 != p {
		d = p
		goto f
	}
	if v == 0 {
		goto a
	}
	w = p
e:
	q = w
	x = v
g:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R+q))) = uint8(S)
	y = x + -1
	if y != 0 {
		q = q + 1
		x = y
		goto g
	}
a:
	T = m.G0
	e = T - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = base.I32_wrap_i64(int64(64))
	if k == 0 {
		goto b
	}
	z = k & 3
	if uint32(k) < 4 {
		A = 0
		goto h
	}
	f = 0
i:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(U+f))) = uint8(l)
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(V+f+1))) = uint8(l)
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(W+f+2))) = uint8(l)
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+f+3))) = uint8(l)
	r = f + 4
	if k&-4 != r {
		f = r
		goto i
	}
	if z == 0 {
		goto b
	}
	A = r
h:
	s = A
	B = z
j:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(Z)
	C = B + -1
	if C != 0 {
		s = s + 1
		B = C
		goto j
	}
b:
	aa = m.G0
	g = aa - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + 64
	n = base.I32_wrap_i64(int64(64))
	if n == 0 {
		goto c
	}
	D = n & 3
	if uint32(n) < 4 {
		E = 0
		goto k
	}
	h = 0
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+h))) = uint8(o)
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+h+1))) = uint8(o)
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(ad+h+2))) = uint8(o)
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(ae+h+3))) = uint8(o)
	t = h + 4
	if n&-4 != t {
		h = t
		goto l
	}
	if D == 0 {
		goto c
	}
	E = t
k:
	u = E
	F = D
m:
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+u))) = uint8(ag)
	G = F + -1
	if G != 0 {
		u = u + 1
		F = G
		goto m
	}
c:
	m.G0 = b + 160
	return
}
func Fn8926(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, r, E, i, F, e, G, H, g, s, h, j, I, J, k int32
	var t, l, n, K, u, L, v, f, d, o, w, N, c, O, P, Q int32
	var R, x, S, T, p, U, V, q, W, X, Y, Z, y int32
	var z, A, B, aa, C, ab int64
	_, _ = G, W
	D = m.G0
	b = D - 48
	m.G0 = b
	r = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+552))))
	if E == r {
		goto d
	}
	i = b + 32
	F = m.G0
	e = F - 16
	m.G0 = e
	if i == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	G = Fn9195(m, 0, 1000, e+8)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	H = base.I32_div_u_s(base.I32_wrap_i64(z-B*A), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(H)
e:
	m.G0 = e + 16
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	C = aa * 2147483647
	g = 16967737
	Fn9261(m)
	a = m.M
	s = Fn9533(m, g, 61)
	a = m.M
	if s != g {
		goto f
	}
	d = 0
g:
	if d == 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	w = b + 32
	N = m.G0
	c = N - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn9520(m, c, 0)
	a = m.M
	ab = Fn9522(m, c, 10, 1, 4294967295)
	a = m.M
	if w == o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(w))) = d + (O - P) + Q
h:
	m.G0 = c + 128
	R = *(*int32)(unsafe.Add(a, _consts[32]))
	if R != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x == d {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if S == 0 {
		goto i
	}
c:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = T
a:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+552))) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(l0+544))) = C
	*(*int64)(unsafe.Add(a, uint32(l0+536))) = 0
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if Y == 0 {
		y = r
		goto j
	}
	Z = Fn8881(m, l0, 19543520)
	a = m.M
	y = Z
j:
	m.G0 = b + 48
	return y
f:
	h = 0
	j = s - g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[276]))))
	if I != 0 {
		f = h
		goto b
	}
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[277]))
	if k == J {
		f = h
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		f = h
		goto b
	}
	l = t
	n = k + 4
k:
	K = Fn9542(m, g, l, j)
	a = m.M
	if K != 0 {
		goto l
	}
	u = l + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L == 61 {
		goto m
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != 0 {
		l = v
		n = n + 4
		goto k
	}
	f = h
b:
	d = f
	goto g
m:
	f = u + 1
	goto b
i:
	if base.I32_wrap_i64(ab) == 0 {
		goto a
	}
	p = 16
	*(*int64)(unsafe.Add(a, uint32(b+p))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 17018742
	U = *(*int32)(unsafe.Add(a, _consts[93]))
	V = m.G0
	q = V - p
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	W = Fn9572(m, U, 17037585, b)
	a = m.M
	m.G0 = q + p
	goto a
	goto a
}
func Fn8988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, C, D, o, p, b, e, q, f, g, r, h, s, t, u, i int32
	var j, v, E, c, w, F, x, y, z, G, H, k, l, A, B, d int32
	n = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	o = Fn8976(m, l0, n, C, l1, l2, l3, base.B2i32(D == 0), n)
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
	c = Fn8965(m, l0, g, j, 3418)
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
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9588(m, c, q, e, f, e)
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
	H = Fn9224(m, b+64, b+24, 1, b+60)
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
	Fn9591(m, c+16, -1, 9223372036854775807, q, e)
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
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, E, e, F, G, t, H, f, I, u, b, v, g, J, K, L int32
	var N, k, l, O, P, ah, Q, ai, n, aj, c, h, R, S, o, T int32
	var w, ak, al, U, x, am, V, W, X, i, y, Y, z, Z, A, p int32
	var B, aa, q, r, an, d, j, ab, ac, s, ad, C, ao, ap, ae, D int32
	var aq, af int32
	_, _ = am, aq
	ag = *(*int32)(unsafe.Add(a, _consts[277]))
	if ag != -1 {
		goto l
	}
	Fn9262(m)
	a = m.M
l:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[277]))
	if e == E {
		i = E
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G == F {
		i = F
		goto a
	}
	t = e
	H = 0
	f = G
m:
	if l1+1 != 0 {
		goto n
	}
	Q = 0
o:
	if Q != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	ai = 0
	n = *(*int32)(unsafe.Add(a, _consts[278]))
	if n == ai {
		w = l2
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[279]))
	c = l2
	h = aj
	R = n
q:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S != f {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn9580(m, f)
	a = m.M
s:
	return 0
a:
	y = i << 2
	Y = y + 8
	z = *(*int32)(unsafe.Add(a, _consts[280]))
	if e != z {
		goto t
	}
	Z = Fn9583(m, z, Y)
	a = m.M
	if Z != 0 {
		p = Z
		goto d
	}
u:
	Fn9581(m, l2)
	a = m.M
	return -1
v:
	i = V
	goto a
p:
	V = H + 1
	W = t + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		t = W
		H = V
		f = X
		goto m
	}
	goto v
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 0 {
		goto w
	}
	O = f
	P = 0
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = P - ah
	goto o
w:
	u = l0 + 1
	b = f
	v = l1 + 0
	g = I
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g&255 != J {
		k = b
		l = g
		goto b
	}
	if J == 0 {
		k = b
		l = g
		goto b
	}
	if v == 0 {
		k = b
		l = g
		goto b
	}
	K = 1
	L = b + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N != 0 {
		u = u + K
		b = L
		v = v + -1
		g = N
		goto y
	}
	k = L
	l = 0
b:
	O = k
	P = l & 255
	goto x
c:
	if w == 0 {
		goto e
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[279]))
	U = n << 2
	x = Fn9583(m, al, U+4)
	a = m.M
	if x == ak {
		goto e
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[279])) = x
	*(*int32)(unsafe.Add(a, _consts[278])) = n + 1
	*(*int32)(unsafe.Add(a, uint32(x+U))) = w
e:
	goto s
z:
	w = o
	goto c
r:
	if S != 0 {
		o = c
		goto f
	}
	if c == 0 {
		o = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	o = 0
f:
	T = R + -1
	if T != 0 {
		c = o
		h = h + 4
		R = T
		goto q
	}
	goto z
d:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[280])) = p
	*(*int32)(unsafe.Add(a, _consts[277])) = p
	aa = p + i<<2
	*(*int32)(unsafe.Add(a, uint32(aa))) = l0
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = B
	if l2 == B {
		af = B
		goto A
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[278]))
	if r == q {
		C = l2
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[279]))
	d = l2
	j = an
	ab = r
B:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	Fn9580(m, q)
	a = m.M
D:
	af = q
A:
	return af
t:
	A = Fn9578(m, Y)
	a = m.M
	if A == 0 {
		goto u
	}
	if i == 0 {
		goto h
	}
	if y == 0 {
		goto h
	}
	base.MemoryCopy(m, A, e, y)
h:
	Fn9581(m, z)
	a = m.M
	p = A
	goto d
g:
	if C == 0 {
		goto i
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[279]))
	ae = r << 2
	D = Fn9583(m, ap, ae+4)
	a = m.M
	if D == ao {
		goto i
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[279])) = D
	*(*int32)(unsafe.Add(a, _consts[278])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(D+ae))) = C
i:
	goto D
j:
	C = s
	goto g
C:
	if ac != 0 {
		s = d
		goto k
	}
	if d == 0 {
		s = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	s = 0
k:
	ad = ab + -1
	if ad != 0 {
		d = s
		j = j + 4
		ab = ad
		goto B
	}
	goto j
	goto j
}
func Fn9364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, e, k, N, s, t, l, u, O, P, v, Q, R, w, f int32
	var n, S, x, y, o, z, A, b, B, C, D, T, g, U, V, E int32
	var p, F, G, H, h, W, X, c, I, i, q, Y, J, K, r, j int32
	_, _ = U, X
	L = m.G0
	d = L - 16
	m.G0 = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e&2147483647 + -2147483646 {
	case 0:
		t = 6
		goto d
	case 1:
		goto h
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = base.B2i32(k == e)
	if k == e {
		goto i
	}
	s = k
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if N == 0 {
		goto g
	}
	l = 0
k:
	if l != 10 {
		j = l
		goto b
	}
	u = -100
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == v {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	w = u + 2
	if w != 0 {
		u = w
		goto l
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch f&2147483647 + -2147483646 {
	case 0:
		y = 6
		goto e
	case 1:
		goto m
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = base.B2i32(n == f)
	if n == f {
		goto n
	}
	x = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if S == 0 {
		goto a
	}
	o = 0
p:
	if o != 10 {
		j = o
		goto b
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 2147483647
	if z&A != A {
		goto c
	}
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto s
	}
	B = b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	if b != b {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == z {
		goto u
	}
	D = C
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	T = m.G0
	g = T - 16
	m.G0 = g
	U = Fn9352(m, 1, g+12)
	a = m.M
	if l1 == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(V) {
		h = 28
		goto x
	}
w:
	E = 0
	p = Fn9566(m, l0, -1, 19551288, l1, 2)
	a = m.M
	F = E - p
	if p&-17 != -27 {
		goto y
	}
	G = F
z:
	if p != -73 {
		goto A
	}
	H = F
B:
	h = H
x:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = Fn9352(m, W, 0)
	a = m.M
	m.G0 = g + 16
C:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto D
	}
	I = c
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	if c != c {
		goto C
	}
	if h == 0 {
		goto c
	}
	if h != 27 {
		j = h
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i&2147483647 + -2147483646 {
	case 0:
		K = 6
		goto f
	case 1:
		goto F
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = base.B2i32(q == i)
	if q == i {
		goto G
	}
	J = q
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if Y == 0 {
		goto c
	}
	r = 0
I:
	if r == 10 {
		goto q
	}
	j = r
b:
	m.G0 = d + 16
	return j
d:
	l = t
	goto k
h:
	t = 10
	goto d
i:
	s = e + 1
	goto j
e:
	o = y
	goto p
m:
	y = 10
	goto e
n:
	x = f + 1
	goto o
s:
	B = b + 1
	goto t
u:
	D = -1
	goto v
y:
	G = E
	goto z
A:
	H = G
	goto B
D:
	I = c + -1
	goto E
f:
	r = K
	goto I
F:
	K = 10
	goto f
G:
	J = i + 1
	goto H
}
func Fn9368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, h, q, i, r, G, H, s, I, J, t, j, u, k, l int32
	var b, v, w, x, y, K, e, L, N, z, n, A, B, C, f, O int32
	var P, c, D, o, E, p, g int32
	_, _ = L, P
	F = m.G0
	d = F - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto d
	}
	q = 2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if h != 0 {
		goto f
	}
	i = 0
g:
	if i != 10 {
		g = i
		goto b
	}
	r = -100
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == s {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = r + 2
	if t != 0 {
		r = t
		goto h
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto i
	}
	u = 2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if j != 0 {
		goto k
	}
	k = 0
l:
	if k != 10 {
		g = k
		goto b
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto c
	}
n:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == b {
		goto o
	}
	v = b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if b != b {
		goto n
	}
	w = l | -2147483648
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == l {
		goto q
	}
	y = x
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	K = m.G0
	e = K - 16
	m.G0 = e
	L = Fn9352(m, 1, e+12)
	a = m.M
	if l1 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 999999999 < uint32(N) {
		f = 28
		goto t
	}
s:
	z = 0
	n = Fn9566(m, l0, w, 19551288, l1, 2)
	a = m.M
	A = z - n
	if n&-17 != -27 {
		goto u
	}
	B = A
v:
	if n != -73 {
		goto w
	}
	C = A
x:
	f = C
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = Fn9352(m, O, 0)
	a = m.M
	m.G0 = e + 16
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == c {
		goto z
	}
	D = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	if c != c {
		goto y
	}
	if f == 0 {
		goto c
	}
	if f != 27 {
		g = f
		goto b
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto B
	}
	E = 2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	if o != 0 {
		goto D
	}
	p = 0
E:
	if p == 10 {
		goto m
	}
	g = p
b:
	m.G0 = d + 16
	return g
d:
	q = h
	goto e
f:
	i = 10
	goto g
i:
	u = j
	goto j
k:
	k = 10
	goto l
o:
	v = b + 1
	goto p
q:
	y = w
	goto r
u:
	B = z
	goto v
w:
	C = B
	goto x
z:
	D = c + -1
	goto A
B:
	E = o
	goto C
D:
	p = 10
	goto E
}
