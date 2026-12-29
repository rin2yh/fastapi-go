//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105"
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
	Fn4734(m, 16797950, 17037819)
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
	V = Fn4805(m)
	a = m.M
	W = Fn3721(m, V, 1)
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
	Fn4116(m, T, 16915269)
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
	Fn3722(m, e)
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
	j = Fn3511(m, af, 1, ad, ac, ai, aj, ak)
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
	am = Fn4117(m)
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
	Fn4734(m, 16797950, 17037819)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16916792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 16867267
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac == C {
		goto m
	}
	ad = Fn4117(m)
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
	Fn4116(m, T, 16915269)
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
	Fn3722(m, c)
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
	Fn4734(m, 16797950, 17037819)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16916792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 13
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = 16867267
	ab = m.G0
	f = ab - 16
	m.G0 = f
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ac == C {
		goto m
	}
	ad = Fn4117(m)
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
	Fn4116(m, T, 16915269)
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
	Fn3722(m, c)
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
func Fn381(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, P, o, p, q, r, Q, R, s, t, e int32
	var u, S, T, U, f, V, v, W, w, x, y, z, X, Y, Z, g int32
	var aa, A, ab, B, C, ac, D, ad, E, ae, F, af, h, G, ag, ah int32
	var ai, i, aj, H, ak, I, J, al, am, K, an, L, ao, N, c, O int32
	var ap int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = Fn385(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != S {
		f = u
		goto h
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+f<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 17 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
j:
	x = w
k:
	if x == 0 {
		goto c
	}
	y = 12
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != X {
		g = z
		goto l
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab != y {
		B = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	B = A
n:
	C = B
o:
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
	D = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if E == D {
		F = D
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ae
p:
	if F == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto f
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if P != 0 {
		p = 1
		q = l
		goto r
	}
	Fn3722(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto f
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		goto a
	}
	h = Fn385(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != ag {
		i = G
		goto s
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 17 {
		I = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	I = H
u:
	J = I
v:
	if J == 0 {
		goto d
	}
	al = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = h
		goto b
	}
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
w:
	if N == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto v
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
	Fn2994(m, p)
	a = m.M
	L = Fn3065(m, p, 17009029, o)
	a = m.M
	if -1 < L {
		goto g
	}
	Fn2998(m, e+12)
	a = m.M
	c = 0
h:
	m.G0 = e + 48
	if c == 0 {
		d = -1
		goto a
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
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
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, R, 16865825)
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
	Fn2144(m, c)
	a = m.M
d:
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if z == y {
		A = y
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = X
l:
	Y = Fn4118(m, A, V)
	a = m.M
	if Y != 0 {
		goto m
	}
	d = -1
	goto a
g:
	N = Fn3011(m, e+12)
	a = m.M
	c = N
	goto h
j:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4606(m, s+5576)
	a = m.M
	if q != 0 {
		goto n
	}
	t = S
o:
	u = 0
	h = Fn3420(m, k, t, c, O, P, Q, f, u, u)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = Fn4609(m, T+5576)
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
	Fn2144(m, h)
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
	Fn2144(m, c)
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
	Fn2144(m, j)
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
	Fn485(m, l0, 17009163, G, G, b)
	a = m.M
	m.G0 = n + F
	d = 67
	goto a
}
func Fn501(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, g, h, q, r, s, c, i, j, d, e, k, t, l int32
	var n, u, v, w, x, y, z, A, B, f int32
	_, _ = y, B
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == p {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if q != 0 {
		f = -1
		goto b
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	c = Fn3052(m, 16920368)
	a = m.M
	if c == r {
		goto a
	}
	Fn4107(m, g, s, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	f = -1
b:
	m.G0 = b + 32
	return f
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		t = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		f = t
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		u = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		f = u
		goto b
	}
f:
	if e == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		y = Fn4103(m, x, 16903505, b+16)
		a = m.M
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn4103(m, A, 17039462, b)
	a = m.M
	goto a
}
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if f != 20199428 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, 20199428)
	a = m.M
a:
	i = Fn524(m, l0, l1, l3)
	a = m.M
	if i != 20199428 {
		c = i
		goto b
	}
	q = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, 20199428)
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn4103(m, v, 17045799, b)
	a = m.M
	c = q
b:
	m.G0 = b + 16
	return c
}
func Fn571(m *base.Module, l0 int32) int32 {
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
	z = Fn564(m, l0)
	a = m.M
	if z != 0 {
		goto e
	}
	Fn4147(m, 16960717, 23)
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
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4103(m, E, 16927284, b)
	a = m.M
	d = D
	goto a
e:
	e = Fn4220(m, 20186320)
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
	if t != 50 {
		d = c
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16974310, b+16)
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
	Fn2144(m, c)
	a = m.M
	d = i
	goto a
}
func Fn768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, j, C, k, g, h, D, l, E, n, o, b, p, F, G, H int32
	var I, c, q, i, r, s, t, u, v, J, d, K, L, N, O, P int32
	var e, w, Q, x, y, z, f, A int32
	if !(-1 < l1) {
		B = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, B, 17003519)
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
	F = Fn644(m, h, b)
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
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, I, 16907705)
	a = m.M
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	if d != 0 {
		goto m
	}
	return -1
j:
	G = Fn779(m, g, b)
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
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, N, 16907759)
	a = m.M
	f = L
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if f != 0 {
		goto o
	}
	return -1
l:
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	i = Fn740(m, q, b)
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
	Fn2144(m, c)
	a = m.M
	d = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	A = K
	goto d
n:
	if b == 0 {
		f = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, P, 16928966)
		a = m.M
		f = O
		goto c
	}
	e = Fn2372(m, b+17)
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = w + 1
s:
	Fn2197(m, e)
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
	x = Fn4137(m)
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
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2144(m, g)
	a = m.M
b:
	d = Fn3064(m, 16878702, r)
	a = m.M
	if d == 0 {
		goto c
	}
	Fn4107(m, l0, p, d)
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
	Fn2144(m, d)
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
	Fn2144(m, l2)
	a = m.M
f:
	l = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn4134(m, l0, G, 16797469, H)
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
	Fn2144(m, h)
	a = m.M
d:
	e = Fn3064(m, 16878656, b)
	a = m.M
	if e == 0 {
		goto e
	}
	Fn4107(m, l0, p, e)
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
	Fn2144(m, e)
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
	Fn4134(m, l0, G, 16797426, J)
	a = m.M
	m.G0 = o + K
	c = l
	goto a
}
func Fn849(m *base.Module, l0 int32) int32 {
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
	D = Fn850(m, e, l0, i, i, i)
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
	F = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2144(m, h)
	a = m.M
b:
	f = Fn3064(m, 16878702, b)
	a = m.M
	if f == 0 {
		goto c
	}
	Fn4107(m, e, F, f)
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
	Fn2144(m, f)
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
	Fn2144(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	n = 16
	y = b + n
	K = m.G0
	o = K - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	Fn4134(m, e, J, 16797469, y)
	a = m.M
	m.G0 = o + n
	d = I
	goto a
}
func Fn865(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn850(m, l0, l1, h, h, h)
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
	D = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn2144(m, g)
	a = m.M
b:
	e = Fn3064(m, 16878702, b)
	a = m.M
	if e == 0 {
		goto c
	}
	Fn4107(m, l0, D, e)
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
	Fn2144(m, e)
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
	Fn2144(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	l = 16
	x = b + l
	I = m.G0
	n = I - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	Fn4134(m, l0, H, 16797469, x)
	a = m.M
	m.G0 = n + l
	d = G
	goto a
}
func Fn899(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, B, i, j, k, l, C, D, n, E, F, G, e, o int32
	var p, b, q, r, c, s, H, I, t, u, f, v, J, w, K, x int32
	var L, N, y, O, P, z, A int32
	g = 0
	h = -4
	d = l0 + h
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	i = B & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	n = D + 3824
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + -1
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F & 1
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if G == g {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		if p != 0 {
		} else {
			Fn2144(m, e)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			if r != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if 19 < uint32(s) {
		I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		t = *(*int32)(unsafe.Add(a, uint32(I+84)))
		u = l0 + -8
		f = *(*int32)(unsafe.Add(a, uint32(u)))
		if f == 0 {
		} else {
			v = -4
			J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
			w = J & v
			*(*int32)(unsafe.Add(a, uint32(w))) = f
			K = 0
			*(*int32)(unsafe.Add(a, uint32(u))) = K
			x = f + 4
			L = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = L&3 | w
			N = *(*int32)(unsafe.Add(a, _consts[9]))
			y = N + 3824
			O = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
		}
		P = *(*int32)(unsafe.Add(a, _consts[9]))
		z = P + 3752
		A = *(*int32)(unsafe.Add(a, uint32(z)))
		if A < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
		}
		Fn2375(m, l0+(t<<17>>31-base.B2i32(t&24 != 0))<<3)
		a = m.M
		return
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = l0
	return
}
func Fn900(m *base.Module, l0 int32) int32 {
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
	v = Fn2158(m, j, 20280564, b+i)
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
	w = Fn2158(m, j, 20280032, b+12)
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
	Fn2144(m, e)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	A = m.G0
	c = A - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	q = c + 12
	Fn2994(m, q)
	a = m.M
	B = Fn3065(m, q, 16998944, b)
	a = m.M
	if -1 < B {
		goto d
	}
	Fn2998(m, c+12)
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
	Fn2144(m, g)
	a = m.M
	d = f
a:
	m.G0 = b + 16
	return d
d:
	C = Fn3011(m, c+12)
	a = m.M
	f = C
	goto e
}
func Fn1202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, s, t, b, i, c, u, d, j, v, e, k, l, f, n int32
	var w, o, g, p, q int32
	h = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	t = Fn2591(m, l0, l3+s+h)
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
func Fn1308(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if h == w {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = R + -1
	Fn2197(m, h)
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
	f = Fn862(m, b, l0)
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
	Fn2144(m, b)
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
	Fn2144(m, f)
	a = m.M
	goto a
h:
	x = 20181296
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if j&4 == y {
		C = z
		goto o
	}
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	S = *(*int32)(unsafe.Add(a, uint32(A+16)))
	T = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = S + T
	C = z + B<<2 + (B+3)&-4 + 4
o:
	d = Fn4221(m, C, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != y))<<3)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = x
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = D + 1
p:
	Fn2197(m, d)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if U&4 == 0 {
		goto f
	}
	Fn1893(m, d, x)
	a = m.M
f:
	if d == 0 {
		l = w
		goto c
	}
	c = d
	goto i
}
func Fn1320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, f, b, s, t, d, h, i, j, e, k, l, n, o, g, p int32
	var q, c int32
	if l1 == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, r, 16925952)
		a = m.M
		return -1
	}
	f = -1
	b = Fn2167(m, l1, 20302124)
	a = m.M
	if b == 0 {
		c = f
		goto a
	}
	if l2&1 == 0 {
		goto d
	}
	s = Fn2152(m, l0)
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
	Fn2144(m, b)
	a = m.M
	return -1
a:
	return c
d:
	t = Fn2153(m, l0)
	a = m.M
	d = t
	goto e
f:
	e = Fn862(m, b, d)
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
	Fn2144(m, d)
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
	Fn2144(m, b)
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
	Fn2144(m, e)
	a = m.M
	c = g
	goto a
}
func Fn1395(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if i == L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22]))) = O + -1
	Fn2197(m, i)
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
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 16937461, b+16)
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
	Fn2144(m, c)
	a = m.M
	k = e
	goto a
k:
	c = 0
	goto c
d:
	s = Fn4222(m, 20216096, r)
	a = m.M
	if s != 0 {
		d = s
		goto e
	}
	goto k
j:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W != 20184124 {
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[6]))
		Z = Fn4103(m, Y, 16975995, b)
		a = m.M
		e = X
		goto b
	}
	p = 0
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	q = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, 20183584, p)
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
func Fn1418(m *base.Module, l0 int32) int32 {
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
	if H != 20155656 {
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
	if j == 20193232 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if B&536870912 != 0 {
		goto b
	}
	C = Fn2627(m, j, 20193232)
	a = m.M
	if C != 0 {
		goto b
	}
k:
	Fn4147(m, 16960634, 4611)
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
	Fn2144(m, f)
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
func Fn1530(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, e, r, b, h, s, t, u, d, g, i, j, v, k, l int32
	var w, x, n, o, p, c int32
	_ = x
	f = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn1259(m, r)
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
	Fn2144(m, p)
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
	Fn2144(m, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = *(*int32)(unsafe.Add(a, uint32(v+112)))
	if base.B2i32(k != 0)&base.B2i32(k != 50) != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	l = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4103(m, w, 16976301, e)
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
func Fn1625(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	D = m.G0
	g = D - 16
	m.G0 = g
	c = Fn507(m, l1)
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
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, X, W, 20275600)
	a = m.M
	d = V
a:
	m.G0 = f + 16
	return d
d:
	if i != 20214992 {
		goto l
	}
	Q = Fn1599(m, l0, l1)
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
	o = Fn1656(m, c)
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
	H = Fn4118(m, q, G)
	a = m.M
	if H == F {
		goto b
	}
	Fn4109(m, j)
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
	Fn2144(m, c)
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
	L = Fn4108(m, j, n, 16871016, g)
	a = m.M
	goto b
n:
	r = -2147483648
	goto o
l:
	R = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4103(m, T, 16849677, f)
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
func Fn1650(m *base.Module, l0 int64) int32 {
	a := m.M
	var t, f, g, u, v, c, w, x, o, h, p, b, y, z, A, B int32
	var i, j, C, D, q, d, E, r, k, e, l int32
	var n, s int64
	_, _, _ = x, A, E
	if !(1024 < uint64(l0)) {
		return base.I32_wrap_i64(l0)<<4 + 20252432
	}
	if 1073741823 < uint64(l0) {
		goto c
	}
	t = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	if g == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = u
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = v + -1
	Fn2197(m, g)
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
	Fn4116(m, z, 16870112)
	a = m.M
	e = y
a:
	if e != 0 {
		goto i
	}
	return 0
d:
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		x = Fn1132(m, w)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = o + 1
j:
	Fn2197(m, c)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = D + -1
	Fn2197(m, j)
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
	d = Fn2372(m, q<<2+12)
	a = m.M
	if d == 0 {
		E = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = r + 1
o:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	k = d
	goto l
m:
	q = b
	goto n
}
func Fn1698(m *base.Module, l0 int32, l1 int32) int32 {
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
		return base.I32_wrap_i64(b)<<4 + 20252433
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = x + -1
	Fn2197(m, f)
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
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l + 1
h:
	Fn2197(m, c)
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
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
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
		return base.I32_wrap_i64(b)<<4 + 20252433
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = x + -1
	Fn2197(m, f)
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
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l + 1
h:
	Fn2197(m, c)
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
func Fn1700(m *base.Module, l0 int32, l1 int32) int32 {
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
		return base.I32_wrap_i64(b)<<4 + 20252433
	}
	if uint64(b+-1073741824) < 18446744071562067969 {
		h = d
		goto a
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if f == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = x + -1
	Fn2197(m, f)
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
	c = Fn2372(m, 16)
	a = m.M
	if c == 0 {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l + 1
h:
	Fn2197(m, c)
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
func Fn1705(m *base.Module, l0 int32) int32 {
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
	i = base.I32_wrap_i64(e)<<4 + 20252432
a:
	return i
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if af != 20189268 {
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
	Fn4116(m, Z, 16870112)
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	if n == U {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = W + -1
	Fn2197(m, n)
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
	p = Fn1646(m, v)
	a = m.M
	if p != 0 {
		goto s
	}
	i = 0
	goto a
o:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		X = Fn4137(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = B + 1
t:
	Fn2197(m, h)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	if r == ab {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = ad + -1
	Fn2197(m, r)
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
	j = Fn2372(m, E<<2+12)
	a = m.M
	if j == 0 {
		ae = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = F + 1
z:
	Fn2197(m, j)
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
	return K<<4 + 20252432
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
	Fn4116(m, ai, 16870112)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	if t == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = am + -1
	Fn2197(m, t)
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
	k = Fn2372(m, L<<2+12)
	a = m.M
	if k == 0 {
		an = Fn4137(m)
		a = m.M
		g = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = N + 1
F:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	y = k
	goto C
D:
	L = d
	goto E
}
func Fn1750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, e, s, t, u, v, w, x, y, z, f, g, h, A, i int32
	var B, C, j, D, k, E, l, F, n, d, o, p, G, q, H, b int32
	var I int64
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 20199428
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&1 == 0 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if w&3 != 2 {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, y, 16790844)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z&3 == 1 {
		b = 20252432
		goto a
	}
	f = 0
	g = 8
	h = Fn1665(m, l1, c+g, g, 19)
	a = m.M
	if h < f {
		goto d
	}
	if uint32(h) < 9 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, A, 16803627)
	a = m.M
d:
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if j == i {
		k = i
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = D
f:
	E = Fn4118(m, k, B)
	a = m.M
	if E == 0 {
		b = f
		goto a
	}
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	n = F + 88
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
	Fn2144(m, d)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G&3 == 2 {
		goto g
	}
	q = 9392
h:
	b = 20243040 + q
	goto a
e:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = Fn1701(m, l0, I)
	a = m.M
	b = H
	goto a
g:
	q = 9376
	goto h
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, H, n, o, I, J, p, b, K, q, L, N, r, e, s int32
	var t, f, u, g, h, v, w, x, i, y, O, z, j, k, A, P int32
	var B, C, Q, D, l, E, F, R, d int32
	_ = Q
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H != 20225472 {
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
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	p = J + 88
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	q = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = c + 16
	return d
d:
	R = Fn1781(m, l0, l1, F, l2)
	a = m.M
	d = R
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20193232 {
		goto h
	}
	B = 17036955
	C = q
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Q = Fn4103(m, C, B, c)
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
	Fn2144(m, b)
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
	P = *(*int32)(unsafe.Add(a, _consts[6]))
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
	A = 17036955
	goto n
}
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, s, t, Q, R, u, b, S, v, T, U, w, f, x int32
	var y, h, z, i, j, A, B, C, k, D, V, E, l, n, F, W int32
	var G, H, X, I, o, J, p, Y, g, q, Z, aa, ab, r, K, L int32
	var N, d, e int32
	_ = X
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if P != 20225472 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		p = s
		goto e
	}
g:
	t = Fn2165(m, l1)
	a = m.M
	if t != -1 {
		p = t
		goto e
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	u = R + 88
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if S == v {
		goto h
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = U + 88
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	if f == T {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	e = -1
a:
	m.G0 = c + 16
	return e
e:
	Y = m.G0
	g = Y - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if Z&32 != 0 {
		goto i
	}
	if q == 20193232 {
		goto j
	}
	aa = Fn2627(m, q, 20193232)
	a = m.M
	if aa == 0 {
		goto k
	}
j:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ab, 16879578)
	a = m.M
	d = -1
b:
	m.G0 = g + 16
	e = d
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 20193232 {
		goto l
	}
	G = 17036955
	H = v
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	X = Fn4103(m, H, G, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		e = -1
		goto a
	}
	o = -1
	J = I + o
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		e = o
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = o
	goto a
l:
	z = 20193232
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto n
	}
	j = h
o:
	if j != z {
		goto p
	}
	n = 1
f:
	if n != 0 {
		goto q
	}
	F = 17036996
r:
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	G = F
	H = W
	goto m
d:
	n = l
	goto f
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if C < 1 {
		l = B
		goto d
	}
	k = i + 16
	D = C
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == z {
		goto t
	}
	E = D + -1
	if E == 0 {
		l = B
		goto d
	}
	k = k + 4
	D = E
	goto s
u:
	l = 0
	goto d
p:
	A = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if A != 0 {
		j = A
		goto o
	}
	goto u
t:
	n = 1
	goto f
q:
	F = 17036955
	goto r
i:
	r = Fn1781(m, l0, l1, p, g+12)
	a = m.M
	if r == -3 {
		d = -1
		goto b
	}
	K = -1
	if r == K {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto w
	}
v:
	Fn4112(m, l1)
	a = m.M
	d = K
	goto b
k:
	Fn4147(m, 16960634, 2946)
	a = m.M
	d = -1
	goto b
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if N == 0 {
		goto x
	}
	Fn1789(m, N, 2, l0, l1, 0)
	a = m.M
x:
	Fn1815(m, l0, p, r, L)
	a = m.M
	d = 0
	goto b
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn12685(m, l1)
	a = m.M
	if -1 < u {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Y, 16900328)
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
	Z = Fn3050(m, l1, u, 1, v, v)
	a = m.M
	k = Z
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	w = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = Fn3053(m, aa, ab, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = ac
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if ad&32 != 0 {
		goto l
	}
	if i == 20193232 {
		goto m
	}
	x = 20193232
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
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, af, 16792923)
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
	Fn2144(m, t)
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
	if am != 20225472 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G != -1 {
		s = G
		goto g
	}
t:
	H = Fn2165(m, b)
	a = m.M
	if H != -1 {
		s = H
		goto g
	}
	d = Fn4125(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if an == I {
		goto u
	}
	Fn4105(m, d)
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
	Fn2144(m, b)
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
	Fn2144(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2799
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = Fn4108(m, ai, aj, 16879944, e)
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
	if ar != 20193444 {
		goto y
	}
	as = Fn1805(m, l0, b, s, l2)
	a = m.M
	g = as
	goto a
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J != 20193232 {
		goto z
	}
	L = 17036955
	N = I
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	aq = Fn4103(m, N, L, f)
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
	Fn2144(m, d)
	a = m.M
	goto c
z:
	ao = Fn2627(m, J, 20193232)
	a = m.M
	if ao != 0 {
		goto B
	}
	K = 17036996
C:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	L = K
	N = ap
	goto A
B:
	K = 17036955
	goto C
y:
	at = Fn1806(m, l0, b, s, l2)
	a = m.M
	g = at
	goto a
}
func Fn1890(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, j, s, t, U, V, u, v, b, w, W, x, y, e int32
	var z, f, g, h, X, Y, A, B, C, k, D, E, c, Z, aa, ab int32
	var ac, F, G, H, I, l, J, ad, K, ae, i, n, L, N, O, P int32
	var Q, R, o, S, af, T, ag, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		return 20198636
	}
	q = 20190936
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if j&4 == r {
		v = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	U = *(*int32)(unsafe.Add(a, uint32(t+16)))
	V = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = U + V
	v = s + u<<2 + (u+3)&-4 + 4
e:
	b = Fn4221(m, v, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != r))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = w + 1
f:
	Fn2197(m, b)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if W&4 == 0 {
		goto c
	}
	Fn1893(m, b, q)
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
	f = 20198636
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if h == e {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = Y + -1
	Fn2197(m, h)
	a = m.M
	c = h
i:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aa&64 != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	n = i
	goto k
h:
	A = Fn4222(m, 20216096, 2)
	a = m.M
	if A != 0 {
		c = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, _consts[35])) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < D {
		i = k
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[35])) = E
	if E != 0 {
		i = k
		goto a
	}
	Fn2144(m, f)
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
func Fn1894(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if k == aP {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = aR + -1
	Fn2197(m, k)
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if n == aU {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42]))) = aW + -1
	Fn2197(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20193444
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
	V = Fn4220(m, 20190240)
	a = m.M
	if V != 0 {
		b = V
		goto q
	}
	Fn1777(m, d)
	a = m.M
	ac = 0
	goto r
s:
	ad = 20190240
	ae = 0
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if C&4 == ae {
		ai = af
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	aX = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	ah = aX + aY
	ai = af + ah<<2 + (ah+3)&-4 + 4
u:
	f = Fn4221(m, ai, (int32(uint32(C)>>14)&1+base.B2i32(C&24 != ae))<<3)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ad
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	if 1073741823 < aj {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aj + 1
v:
	Fn2197(m, f)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aZ&4 == 0 {
		goto j
	}
	Fn1893(m, f, ad)
	a = m.M
j:
	if f != 0 {
		c = f
		goto t
	}
	ak = 20193444
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	if D < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = D + -1
	if D != 1 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	al = int32(1) << (uint(a0) % 32)
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a1 == 0 {
		goto w
	}
	if o < 1 {
		goto b
	}
	p = int32(int64(al) + int64(int32(20193468)))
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
	Fn2144(m, q)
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
	Fn2144(m, r)
	a = m.M
d:
	ar = am + -1
	if ar != 0 {
		p = p + 8
		am = ar
		goto x
	}
b:
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if a2 != 3 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a3 != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	if 79 < uint32(ay) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, _consts[41])) = a4
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))) = ay + 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48]))) = ak
y:
	w = 0
	goto i
a:
	goto y
w:
	if o < 1 {
		goto b
	}
	s = int32(int64(al) + int64(int32(20193472)))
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
	Fn2144(m, t)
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
	Fn2144(m, u)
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
	Fn2365(m, ak)
	a = m.M
	goto a
}
func Fn1957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn4103(m, q, 17029631, e)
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
	c = Fn1837(m, l2)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	u = Fn1971(m, l0, c)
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
	Fn2144(m, c)
	a = m.M
d:
	if u == -1 {
		d = g
		goto b
	}
c:
	d = 20198636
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
	s = Fn1969(m, l0, b)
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
	Fn2144(m, b)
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
func Fn2032(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, L, 16798968)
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
	X = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4116(m, X, 16948926)
	a = m.M
	g = W
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	U = Fn4103(m, T, 16858485, h)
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
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	n = Fn505(m, Z, aa)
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
	ad = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = Fn4103(m, ad, 16957047, b+32)
	a = m.M
	e = ac
a:
	m.G0 = b + 48
	if e == 0 {
		g = 0
		goto c
	}
	at = Fn2009(m, l0, e, f)
	a = m.M
	g = at
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = Fn4103(m, ar, 16923772, b)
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
	ai = Fn4117(m)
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
		al = *(*int32)(unsafe.Add(a, _consts[24]))
		am = Fn4103(m, al, 16957047, b+16)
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
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn2157(m, l0)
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
	u = 16799795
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
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	N = Fn4108(m, c, L, 16857192, b+16)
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
	E = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn2144(m, i)
	a = m.M
c:
	h = Fn3064(m, 16806899, d)
	a = m.M
	if h == 0 {
		goto d
	}
	Fn4107(m, c, E, h)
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
	Fn2144(m, h)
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
	Fn2144(m, f)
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
	R = Fn12657(m, x, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, x)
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
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn12692(m, w, 46)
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
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aa, 16924280)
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
	if am != 20190240 {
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
	Fn4147(m, 16961155, 1642)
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
	Fn2144(m, c)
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
	ab = Fn4245(m, y, h, 0, 1)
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
	L = Fn862(m, 20190240, d)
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
	if r == 20193232 {
		goto x
	}
	at = Fn2627(m, r, 20193232)
	a = m.M
	if at == 0 {
		goto e
	}
x:
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16792923)
	a = m.M
	s = -1
f:
	P = base.B2i32(-1 < s)
	goto q
n:
	ap = Fn1784(m, c)
	a = m.M
	if ap != 0 {
		N = 1
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ar, 16839262)
	a = m.M
	N = aq
y:
	O = N
	goto o
w:
	av = Fn1825(m, q, c, 1, 0)
	a = m.M
	s = av
	goto f
e:
	Fn4147(m, 16960634, 4369)
	a = m.M
	s = -1
	goto f
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&32 != 0 {
		goto z
	}
	Fn4147(m, 16961155, 1642)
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
	if u == 20193232 {
		goto D
	}
	aC = Fn2627(m, u, 20193232)
	a = m.M
	if aC == 0 {
		goto g
	}
D:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aD, 16792923)
	a = m.M
	v = -1
h:
	g = v
	goto a
z:
	ay = Fn1784(m, l2)
	a = m.M
	if ay != 0 {
		S = 1
		goto E
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aA, 16839262)
	a = m.M
	S = az
E:
	T = S
	goto A
C:
	aE = Fn1825(m, t, l2, 1, 0)
	a = m.M
	v = aE
	goto h
g:
	Fn4147(m, 16960634, 4369)
	a = m.M
	v = -1
	goto h
}
func Fn2172(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, e, h, b, i, f, j, k, l, n, o, p, g, q, r, s int32
	var c, t, u, d int32
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 != 0 {
		goto d
	}
	d = 0
b:
	m.G0 = e + 16
	return d
d:
	h = Fn2158(m, l0, 20279308, e+12)
	a = m.M
	if h < 1 {
		d = h
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 20150616 {
		goto e
	}
	c = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = c
		goto b
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto b
e:
	i = 0
	if b == 20150632 {
		c = i
		goto a
	}
	if b == 20198636 {
		c = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if k != 0 {
		g = k
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = n
		goto c
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if o != 0 {
		goto h
	}
	c = 1
	goto a
c:
	q = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = 1
	if q < r {
		goto i
	}
	s = r
j:
	c = s
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		c = 1
		goto a
	}
	g = p
	goto c
i:
	s = q
	goto j
}
func Fn2293(m *base.Module, l0 int32, l1 int32) {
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
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
	if bI != 0 {
		goto b
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = 1
	*(*int32)(unsafe.Add(a, _consts[52])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	I = bK
c:
	if 0 < I {
		V = I
		goto d
	}
	Fn2236(m, 20203740)
	a = m.M
	U = 16
	*(*int32)(unsafe.Add(a, _consts[53])) = U
	V = U
d:
	W = (16 - V) << 2
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54]))) = Y
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
	J = bL + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = J
	if X == Y {
		I = J
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = X
	K = J
e:
	if 0 < K {
		aa = K
		goto f
	}
	Fn2236(m, 20203740)
	a = m.M
	Z = 16
	*(*int32)(unsafe.Add(a, _consts[53])) = Z
	aa = Z
f:
	ab = (16 - aa) << 2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54]))) = ad
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	L = bM + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = L
	if ac == ad {
		K = L
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = ac
	N = L
g:
	if 0 < N {
		af = N
		goto h
	}
	Fn2236(m, 20203740)
	a = m.M
	ae = 16
	*(*int32)(unsafe.Add(a, _consts[53])) = ae
	af = ae
h:
	ag = (16 - af) << 2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54]))) = ai
	bN = *(*int32)(unsafe.Add(a, _consts[53]))
	aj = bN + -1
	*(*int32)(unsafe.Add(a, _consts[53])) = aj
	if ah == ai {
		N = aj
		goto g
	}
	bO = 0
	*(*int64)(unsafe.Add(a, _consts[56])) = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = ah
b:
	ak = *(*int32)(unsafe.Add(a, _consts[58]))
	if ak == 1 {
		goto a
	}
	if ak == 20203648 {
		goto a
	}
	bP = 20517112
	al = 10000
	O = 0
i:
	P = *(*int32)(unsafe.Add(a, _consts[59]))
	if P != 0 {
		goto j
	}
	am = 1
k:
	*(*int32)(unsafe.Add(a, _consts[59])) = am
	if P == 0 {
		goto l
	}
	an = O + -1
	if uint32(O) < 2 {
		goto m
	}
	bQ = Fn12314(m)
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
	Fn2215(m, 21, 17058115, 0)
	a = m.M
l:
	bS = 0
	Q = *(*int32)(unsafe.Add(a, _consts[58]))
	if Q != 0 {
		goto q
	}
	aq = 20203648
r:
	*(*int32)(unsafe.Add(a, _consts[58])) = aq
	if Q != 0 {
		goto s
	}
	Fn2281(m)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(bT) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
s:
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bU
a:
	bV = Fn2282(m)
	a = m.M
	if bV != 0 {
		goto t
	}
	bW = 0
	cY = *(*int64)(unsafe.Add(a, _consts[60]))
	T = cY + 1
	*(*int64)(unsafe.Add(a, _consts[60])) = T
	cZ = *(*int64)(unsafe.Add(a, _consts[61]))
	d = cZ
u:
	if T <= d {
		goto v
	}
	bX = 0
	e = *(*int64)(unsafe.Add(a, _consts[61]))
	if e == d {
		goto w
	}
	at = e
x:
	*(*int64)(unsafe.Add(a, _consts[61])) = at
	if e != d {
		d = e
		goto u
	}
v:
	bY = 0
	c0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[62])) = c0 + 1
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = bZ + 1
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
	b = *(*int32)(unsafe.Add(a, uint32(b0)))
	ar = b + 480
	if ar == 20199488 {
		goto y
	}
	au = *(*int64)(unsafe.Add(a, uint32(b+488)))
	if au == 0 {
		goto z
	}
	b1 = 0
	c1 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = c1 + au
z:
	b2 = 0
	av = *(*int64)(unsafe.Add(a, _consts[66]))
	c2 = *(*int64)(unsafe.Add(a, uint32(b+504)))
	*(*int64)(unsafe.Add(a, _consts[66])) = av + c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b+496)))
	aw = av + c3
	c4 = *(*int64)(unsafe.Add(a, _consts[67]))
	f = c4
A:
	if aw <= f {
		goto B
	}
	b3 = 0
	g = *(*int64)(unsafe.Add(a, _consts[67]))
	if g == f {
		goto C
	}
	ax = g
D:
	*(*int64)(unsafe.Add(a, _consts[67])) = ax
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
	c5 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, _consts[68])) = c5 + ay
E:
	b5 = 0
	az = *(*int64)(unsafe.Add(a, _consts[69]))
	c6 = *(*int64)(unsafe.Add(a, uint32(b+528)))
	*(*int64)(unsafe.Add(a, _consts[69])) = az + c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b+520)))
	aA = az + c7
	c8 = *(*int64)(unsafe.Add(a, _consts[70]))
	h = c8
F:
	if aA <= h {
		goto G
	}
	b6 = 0
	i = *(*int64)(unsafe.Add(a, _consts[70]))
	if i == h {
		goto H
	}
	aB = i
I:
	*(*int64)(unsafe.Add(a, _consts[70])) = aB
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
	c9 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = c9 + aC
J:
	b8 = 0
	aD = *(*int64)(unsafe.Add(a, _consts[72]))
	da = *(*int64)(unsafe.Add(a, uint32(b+552)))
	*(*int64)(unsafe.Add(a, _consts[72])) = aD + da
	db = *(*int64)(unsafe.Add(a, uint32(b+544)))
	aE = aD + db
	dc = *(*int64)(unsafe.Add(a, _consts[73]))
	j = dc
K:
	if aE <= j {
		goto L
	}
	b9 = 0
	k = *(*int64)(unsafe.Add(a, _consts[73]))
	if k == j {
		goto M
	}
	aF = k
N:
	*(*int64)(unsafe.Add(a, _consts[73])) = aF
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
	dd = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[74])) = dd + aG
O:
	aH = *(*int64)(unsafe.Add(a, uint32(b+568)))
	if aH == 0 {
		goto P
	}
	cb = 0
	de = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, _consts[75])) = de + aH
P:
	aI = *(*int64)(unsafe.Add(a, uint32(b+576)))
	if aI == 0 {
		goto Q
	}
	cc = 0
	df = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, _consts[76])) = df + aI
Q:
	cd = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[77]))
	dg = *(*int64)(unsafe.Add(a, uint32(b+592)))
	*(*int64)(unsafe.Add(a, _consts[77])) = aJ + dg
	dh = *(*int64)(unsafe.Add(a, uint32(b+584)))
	aK = aJ + dh
	di = *(*int64)(unsafe.Add(a, _consts[78]))
	l = di
R:
	if aK <= l {
		goto S
	}
	ce = 0
	n = *(*int64)(unsafe.Add(a, _consts[78]))
	if n == l {
		goto T
	}
	aL = n
U:
	*(*int64)(unsafe.Add(a, _consts[78])) = aL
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
	dj = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, _consts[79])) = dj + aM
V:
	cg = 0
	aN = *(*int64)(unsafe.Add(a, _consts[80]))
	dk = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, _consts[80])) = aN + dk
	dl = *(*int64)(unsafe.Add(a, uint32(b+608)))
	aO = aN + dl
	dm = *(*int64)(unsafe.Add(a, _consts[81]))
	o = dm
W:
	if aO <= o {
		goto X
	}
	ch = 0
	p = *(*int64)(unsafe.Add(a, _consts[81]))
	if p == o {
		goto Y
	}
	aP = p
Z:
	*(*int64)(unsafe.Add(a, _consts[81])) = aP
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
	dn = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[62])) = dn + aQ
aa:
	cj = 0
	aR = *(*int64)(unsafe.Add(a, _consts[60]))
	do = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, _consts[60])) = aR + do
	dp = *(*int64)(unsafe.Add(a, uint32(b+632)))
	aS = aR + dp
	dq = *(*int64)(unsafe.Add(a, _consts[61]))
	q = dq
ab:
	if aS <= q {
		goto ac
	}
	ck = 0
	r = *(*int64)(unsafe.Add(a, _consts[61]))
	if r == q {
		goto ad
	}
	aT = r
ae:
	*(*int64)(unsafe.Add(a, _consts[61])) = aT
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
	dr = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = dr + aU
af:
	cm = 0
	aV = *(*int64)(unsafe.Add(a, _consts[83]))
	ds = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, _consts[83])) = aV + ds
	dt = *(*int64)(unsafe.Add(a, uint32(b+656)))
	aW = aV + dt
	du = *(*int64)(unsafe.Add(a, _consts[84]))
	s = du
ag:
	if aW <= s {
		goto ah
	}
	cn = 0
	t = *(*int64)(unsafe.Add(a, _consts[84]))
	if t == s {
		goto ai
	}
	aX = t
aj:
	*(*int64)(unsafe.Add(a, _consts[84])) = aX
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
	dv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, _consts[85])) = dv + aY
ak:
	cp = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[86]))
	dw = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, _consts[86])) = aZ + dw
	dx = *(*int64)(unsafe.Add(a, uint32(b+680)))
	a0 = aZ + dx
	dy = *(*int64)(unsafe.Add(a, _consts[87]))
	u = dy
al:
	if a0 <= u {
		goto am
	}
	cq = 0
	v = *(*int64)(unsafe.Add(a, _consts[87]))
	if v == u {
		goto an
	}
	a1 = v
ao:
	*(*int64)(unsafe.Add(a, _consts[87])) = a1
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
	dz = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, _consts[88])) = dz + a2
ap:
	cs = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[89]))
	dA = *(*int64)(unsafe.Add(a, uint32(b+712)))
	*(*int64)(unsafe.Add(a, _consts[89])) = a3 + dA
	dB = *(*int64)(unsafe.Add(a, uint32(b+704)))
	a4 = a3 + dB
	dC = *(*int64)(unsafe.Add(a, _consts[90]))
	w = dC
aq:
	if a4 <= w {
		goto ar
	}
	ct = 0
	x = *(*int64)(unsafe.Add(a, _consts[90]))
	if x == w {
		goto as
	}
	a5 = x
at:
	*(*int64)(unsafe.Add(a, _consts[90])) = a5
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
	dD = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, _consts[91])) = dD + a6
au:
	a7 = *(*int64)(unsafe.Add(a, uint32(b+728)))
	if a7 == 0 {
		goto av
	}
	cv = 0
	dE = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, _consts[92])) = dE + a7
av:
	a8 = *(*int64)(unsafe.Add(a, uint32(b+736)))
	if a8 == 0 {
		goto aw
	}
	cw = 0
	dF = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[93])) = dF + a8
aw:
	a9 = *(*int64)(unsafe.Add(a, uint32(b+744)))
	if a9 == 0 {
		goto ax
	}
	cx = 0
	dG = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, _consts[94])) = dG + a9
ax:
	ba = *(*int64)(unsafe.Add(a, uint32(b+752)))
	if ba == 0 {
		goto ay
	}
	cy = 0
	dH = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, _consts[95])) = dH + ba
ay:
	bb = *(*int64)(unsafe.Add(a, uint32(b+760)))
	if bb == 0 {
		goto az
	}
	cz = 0
	dI = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, _consts[96])) = dI + bb
az:
	bc = *(*int64)(unsafe.Add(a, uint32(b+768)))
	if bc == 0 {
		goto aA
	}
	cA = 0
	dJ = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, _consts[97])) = dJ + bc
aA:
	bd = *(*int64)(unsafe.Add(a, uint32(b+776)))
	if bd == 0 {
		goto aB
	}
	cB = 0
	dK = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, _consts[98])) = dK + bd
aB:
	be = *(*int64)(unsafe.Add(a, uint32(b+784)))
	if be == 0 {
		goto aC
	}
	cC = 0
	dL = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, _consts[99])) = dL + be
aC:
	bf = *(*int64)(unsafe.Add(a, uint32(b+792)))
	if bf == 0 {
		goto aD
	}
	cD = 0
	dM = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, _consts[100])) = dM + bf
aD:
	bg = *(*int64)(unsafe.Add(a, uint32(b+800)))
	if bg == 0 {
		goto aE
	}
	cE = 0
	dN = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, _consts[101])) = dN + bg
aE:
	bh = *(*int64)(unsafe.Add(a, uint32(b+808)))
	if bh == 0 {
		goto aF
	}
	cF = 0
	dO = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, _consts[102])) = dO + bh
aF:
	bi = *(*int64)(unsafe.Add(a, uint32(b+816)))
	if bi == 0 {
		goto aG
	}
	cG = 0
	dP = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, _consts[103])) = dP + bi
aG:
	bj = *(*int64)(unsafe.Add(a, uint32(b+824)))
	if bj == 0 {
		goto aH
	}
	cH = 0
	dQ = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, _consts[104])) = dQ + bj
aH:
	bk = *(*int64)(unsafe.Add(a, uint32(b+832)))
	if bk == 0 {
		goto aI
	}
	cI = 0
	dR = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, _consts[105])) = dR + bk
aI:
	cJ = 0
	bl = *(*int64)(unsafe.Add(a, _consts[106]))
	dS = *(*int64)(unsafe.Add(a, uint32(b+848)))
	*(*int64)(unsafe.Add(a, _consts[106])) = bl + dS
	dT = *(*int64)(unsafe.Add(a, uint32(b+840)))
	bm = bl + dT
	dU = *(*int64)(unsafe.Add(a, _consts[107]))
	y = dU
aJ:
	if bm <= y {
		goto aK
	}
	cK = 0
	z = *(*int64)(unsafe.Add(a, _consts[107]))
	if z == y {
		goto aL
	}
	bn = z
aM:
	*(*int64)(unsafe.Add(a, _consts[107])) = bn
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
	dV = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, _consts[108])) = dV + bo
aN:
	cM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[109]))
	dW = *(*int64)(unsafe.Add(a, uint32(b+872)))
	*(*int64)(unsafe.Add(a, _consts[109])) = bp + dW
	dX = *(*int64)(unsafe.Add(a, uint32(b+864)))
	bq = bp + dX
	dY = *(*int64)(unsafe.Add(a, _consts[110]))
	A = dY
aO:
	if bq <= A {
		goto aP
	}
	cN = 0
	B = *(*int64)(unsafe.Add(a, _consts[110]))
	if B == A {
		goto aQ
	}
	br = B
aR:
	*(*int64)(unsafe.Add(a, _consts[110])) = br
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
	dZ = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, _consts[111])) = dZ + bs
aS:
	cP = 0
	bt = *(*int64)(unsafe.Add(a, _consts[112]))
	d0 = *(*int64)(unsafe.Add(a, uint32(b+896)))
	*(*int64)(unsafe.Add(a, _consts[112])) = bt + d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b+888)))
	bu = bt + d1
	d2 = *(*int64)(unsafe.Add(a, _consts[113]))
	C = d2
aT:
	if bu <= C {
		goto aU
	}
	cQ = 0
	D = *(*int64)(unsafe.Add(a, _consts[113]))
	if D == C {
		goto aV
	}
	bv = D
aW:
	*(*int64)(unsafe.Add(a, _consts[113])) = bv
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
	d3 = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = d3 + bw
aX:
	cS = 0
	bx = *(*int64)(unsafe.Add(a, _consts[115]))
	d4 = *(*int64)(unsafe.Add(a, uint32(b+920)))
	*(*int64)(unsafe.Add(a, _consts[115])) = bx + d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b+912)))
	by = bx + d5
	d6 = *(*int64)(unsafe.Add(a, _consts[116]))
	E = d6
aY:
	if by <= E {
		goto aZ
	}
	cT = 0
	F = *(*int64)(unsafe.Add(a, _consts[116]))
	if F == E {
		goto a0
	}
	bz = F
a1:
	*(*int64)(unsafe.Add(a, _consts[116])) = bz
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
	d7 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, _consts[117])) = d7 + bA
a2:
	bB = *(*int64)(unsafe.Add(a, uint32(b+936)))
	if bB == 0 {
		goto a3
	}
	cV = 0
	d8 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, _consts[118])) = d8 + bB
a3:
	bC = *(*int64)(unsafe.Add(a, uint32(b+944)))
	if bC == 0 {
		goto a4
	}
	cW = 0
	d9 = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = d9 + bC
a4:
	bD = *(*int64)(unsafe.Add(a, uint32(b+952)))
	if bD == 0 {
		goto a5
	}
	cX = 0
	ea = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, _consts[120])) = ea + bD
a5:
	R = 0
a6:
	c = R * 24
	S = b + 2864 + c
	bE = *(*int64)(unsafe.Add(a, uint32(S)))
	if bE == 0 {
		goto a7
	}
	eb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = eb + bE
a7:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	ec = *(*int64)(unsafe.Add(a, uint32(S+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = bF + ec
	ed = *(*int64)(unsafe.Add(a, uint32(S+8)))
	bG = bF + ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	G = ee
a8:
	if bG <= G {
		goto a9
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	if H == G {
		goto ba
	}
	bH = H
bb:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = bH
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
	Fn2316(m, 20199488, l0, l1)
	a = m.M
	return
j:
	am = P
	goto k
m:
	bR = Fn12334(m, 0)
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
func Fn2440(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, u, v, w, x, l, n, d, o, y, e, f, c, g int32
	var p, h, q, r, s, t, z, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		return 0
	}
	j = 12
	k = l0 + j
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if u != v {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, x, 16881542)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = -1
		return w
	}
	l = 16
	n = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if o < d {
		p = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = y + d<<3
	f = d
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto d
	}
	if c != 20214372 {
		goto e
	}
d:
	g = f + 1
	if g <= o {
		e = e + 8
		f = g
		goto c
	}
	p = g
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		i = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		i = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return i
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f + 1
	t = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z + -1
	i = c
	goto a
}
func Fn2488(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, j, k, u, v, w, l, x, R, y, n, o, z, c, f int32
	var p, A, B, C, D, S, T, E, F, U, V, G, q, r, W, d int32
	var X, H, g, Y, Z, b, s, aa, I, J, K, L, N, O, t, P int32
	var ab, Q, ac, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20213584 {
		c = e
		goto c
	}
	if e == 20214160 {
		c = e
		goto c
	}
	i = 20213584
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
	z = 20214160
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
	r = Fn2372(m, q+D)
	a = m.M
	if r != 0 {
		goto k
	}
	W = Fn4137(m)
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
	aa = Fn2476(m, b, l0)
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
	Fn2144(m, b)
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
	Fn4218(m, d)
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
	Fn2197(m, d)
	a = m.M
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if Z&4 == 0 {
		goto w
	}
	Fn1893(m, d, c)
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
	Fn2197(m, d)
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
func Fn2500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, u, v, w, l, x, V, y, n, o, z, c, e, p int32
	var A, B, C, D, W, X, E, F, Y, Z, G, q, r, aa, d, ab int32
	var H, f, ac, ad, b, I, s, ae, J, af, ag, ah, K, ai, aj, ak int32
	var g, L, N, O, P, Q, R, S, t, T, al, U, am, h int32
	if l0 == 20213584 {
		c = l0
		goto e
	}
	if l0 == 20214160 {
		c = l0
		goto e
	}
	i = 20213584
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
	z = 20214160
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
	r = Fn2372(m, q+D)
	a = m.M
	if r != 0 {
		goto n
	}
	aa = Fn4137(m)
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
	if s == 20213584 {
		goto b
	}
	if s == 20214160 {
		goto b
	}
	ae = Fn2627(m, s, 20213584)
	a = m.M
	if ae != 0 {
		goto b
	}
	J = l1 + 4
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	ag = Fn2627(m, af, 20214160)
	a = m.M
	if ag == 0 {
		goto p
	}
b:
	ah = Fn2476(m, b, l1)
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
	Fn2144(m, b)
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
	Fn4218(m, d)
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
	Fn2197(m, d)
	a = m.M
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if ad&4 == 0 {
		goto z
	}
	Fn1893(m, d, c)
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
	Fn2197(m, d)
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
	if K == 20190240 {
		ai = Fn2477(m, b, l1)
		a = m.M
		g = ai
		goto c
	}
	if K == 20193232 {
		aj = Fn2477(m, b, l1)
		a = m.M
		g = aj
		goto c
	}
	ak = Fn2478(m, b, l1)
	a = m.M
	g = ak
	goto c
}
func Fn2535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, b, ag, k, A, ah, ai, aj, ak, al, l, am, r, B, an int32
	var ao, ap, aq, i, ar, n, C, D, g, h, as, at, E, au, av, aw int32
	var ax, ay, az, F, G, s, H, I, J, t, u, aA, aB, K, L, j int32
	var v, N, O, w, x, c, P, d, Q, R, o, aC, p, q, aD, aE int32
	var S, e, T, U, V, W, X, y, Y, aF, Z, aG, aa, ab, ac, ad int32
	var ae, z int32
	_ = al
	f = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l2 == f {
		goto f
	}
	ag = m.G0
	k = ag - 16
	m.G0 = k
	A = 1
	if l2 == 0 {
		l = A
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ah == 20190240 {
		goto g
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	l = 0
b:
	m.G0 = k + 16
	if l == 0 {
		z = f
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	am = m.G0
	r = am - 16
	m.G0 = r
	B = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&B != 0 {
		goto h
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aq, 16924280)
	a = m.M
	j = ap
a:
	m.G0 = r + 16
	if j == 0 {
		z = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto i
	}
	w = N
	x = v
j:
	if w != 0 {
		goto k
	}
	c = 20198636
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x != 0 {
		goto m
	}
	d = 20198636
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
p:
	if P != 0 {
		goto q
	}
	o = 20198636
r:
	aC = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	if q == aC {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125]))) = aE + -1
	Fn2197(m, q)
	a = m.M
	e = q
t:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
u:
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	Y = e + -4
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aF&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	Z = U + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	ae = e
v:
	z = ae
c:
	m.G0 = b + 32
	return z
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ai == 0 {
		l = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16936584
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = Fn4103(m, ak, 16806929, k)
	a = m.M
	l = aj
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn4245(m, 16936584, i, 1, 3)
	a = m.M
	if ar == 0 {
		j = 0
		goto a
	}
	n = 1
	if i < n {
		j = n
		goto a
	}
	C = i & 3
	if uint32(i) < 4 {
		H = 0
		I = b
		goto w
	}
	D = 0
	g = l1 + 28
	h = b
x:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	E = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+E)))
	av = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h+12)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	F = 16
	G = h + F
	s = D + E
	if i&2147483644 != s {
		D = s
		g = g + F
		h = G
		goto x
	}
	if C == 0 {
		j = n
		goto a
	}
	H = s
	I = G
w:
	J = C
	t = H<<2 + l1 + 16
	u = I
y:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	K = 4
	L = J + -1
	if L != 0 {
		J = L
		t = t + K
		u = u + K
		goto y
	}
	j = n
	goto a
i:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = v
	x = O
	goto j
k:
	c = w
	goto l
m:
	d = x
	goto n
q:
	o = P
	goto r
z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	ae = 0
	goto v
s:
	S = Fn4220(m, 20214992)
	a = m.M
	if S == 0 {
		goto z
	}
	e = S
	goto t
}
func Fn2567(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, k, b, A, B, C, D, E, e, f, F, G, H, g, I int32
	var J, l, n, c, o, p, h, K, q, i, d, r, s, t, u, v int32
	var j, w, L, x, N int32
	_, _ = y, C
	if l0 == 0 {
		return 20309452
	}
	if !(-1 < l0) {
		y = 0
		z = m.G0
		k = 16
		b = z - k
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960884
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		B = *(*int32)(unsafe.Add(a, _consts[7]))
		C = Fn4108(m, A, B, 16879944, b)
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
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	if f == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = G + -1
	Fn2197(m, f)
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
	q = Fn1132(m, K)
	a = m.M
	if q != 0 {
		d = q
		goto e
	}
	goto b
a:
	H = 20216096
	if -1 < l0 {
		goto h
	}
	Fn4147(m, 16961392, 2056)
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
	I = *(*int32)(unsafe.Add(a, _consts[126]))
	J = *(*int32)(unsafe.Add(a, _consts[127]))
	l = 3
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	c = Fn4221(m, (I+J*l0+l)&-4, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != g))<<(uint(l)%32))
	a = m.M
	if c == g {
		p = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = o + 1
k:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
	p = c
j:
	h = p
	goto i
}
func Fn2582(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ag, ah, aS, aT, ai, aU, aj, J, ak, K, aV, al, L, aW, u int32
	var N, aX, O, am, aY, an, aZ, j, P, ao, ap, a0, a1, aq, a2, ar int32
	var v, a3, a4, a5, w, Q, a6, a7, as, a8, c, at, a9, x, au, av int32
	var y, ba, bb, bc, b, k, bd, be, aw, bf, bg, e, R, bh, bi, S int32
	var ax, z, bj, bk, bl, l, bm, ay, az, A, aA, T, n, bn, bo, aB int32
	var bp, bq, f, U, br, bs, V, aC, o, bt, bu, aD, bv, bw, g, W int32
	var bx, by, X, aE, B, bz, bA, bB, p, bC, aF, aG, C, aH, q, bD int32
	var bE, aI, bF, bG, h, Y, bH, bI, Z, aJ, r, bJ, bK, aK, bL, bM int32
	var i, aa, bN, bO, ab, aL, bP, aM, s, bQ, bR, ac, bS, ad, D, bT int32
	var aN, bU, bV, E, bW, bX, F, aO, aP, G, bY, bZ, b0, aQ, t, b1 int32
	var b2, ae, b3, af, H, b4, aR, b5 int32
	var I int64
	_, _ = bU, b5
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto z
	}
	ag = 17040221
	ah = Fn12685(m, ag)
	a = m.M
	if -1 < ah {
		goto A
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aT, 16900328)
	a = m.M
	aj = aS
B:
	return aj
z:
	J = Fn4796(m)
	a = m.M
	if J != 0 {
		goto C
	}
	P = 0
D:
	if P == 0 {
		goto E
	}
	if P < 1 {
		goto k
	}
	ao = 17038880
	ap = Fn12685(m, ao)
	a = m.M
	if -1 < ap {
		goto F
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, a1, 16900328)
	a = m.M
	ar = a0
G:
	return ar
A:
	ai = 0
	aU = Fn3050(m, ag, ah, 1, ai, ai)
	a = m.M
	aj = aU
	goto B
k:
	return 0
E:
	if 1 < d {
		goto H
	}
	v = 4
I:
	if -1 < v {
		goto J
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, a4, 16908126)
	a = m.M
	b = a3
d:
	if b == 0 {
		goto a
	}
	k = 40
	bd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bd) < uint32(k) {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < be-aw {
		e = aw
		goto l
	}
K:
	bf = Fn2996(m, b, 1, k)
	a = m.M
	if 0 <= bf {
		goto L
	}
	ax = -1
M:
	if ax < 0 {
		goto a
	}
	if d < 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z != 0 {
		goto N
	}
	bj = Fn3006(m, b, 16998968, 6)
	a = m.M
	A = bj
g:
	if A < 0 {
		goto a
	}
	if d == 1 {
		goto O
	}
	aA = d + -1
	T = l0 + 20
P:
	n = 44
	bn = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bn) < uint32(n) {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bo-aB {
		f = aB
		goto m
	}
Q:
	bp = Fn2996(m, b, 1, n)
	a = m.M
	if 0 <= bp {
		goto R
	}
	aC = -1
S:
	if aC < 0 {
		goto a
	}
	o = 32
	bt = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bt) < uint32(o) {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bu-aD {
		g = aD
		goto n
	}
T:
	bv = Fn2996(m, b, 1, o)
	a = m.M
	if 0 <= bv {
		goto U
	}
	aE = -1
V:
	if aE < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	if B != 0 {
		goto W
	}
	bz = Fn3006(m, b, 16998968, 6)
	a = m.M
	C = bz
h:
	if C < 0 {
		goto a
	}
	aH = aA + -1
	if aH == 0 {
		goto f
	}
	aA = aH
	T = T + 4
	goto P
C:
	ak = Fn1801(m, J, 20276392)
	a = m.M
	if ak != 0 {
		u = ak
		goto X
	}
	K = -1
	aV = Fn4117(m)
	a = m.M
	if aV != 0 {
		j = K
		goto e
	}
	al = 0
	L = Fn1558(m, al)
	a = m.M
	if L == al {
		j = K
		goto e
	}
	aW = Fn1804(m, J, 20276392, L)
	a = m.M
	if aW < 0 {
		j = K
		goto e
	}
	u = L
X:
	N = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if N+-1 < 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	O = N<<2 + aX + -4
	am = N
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if aY == l0 {
		j = 1
		goto e
	}
	an = am + -1
	if 1 <= an {
		O = O + -4
		am = an
		goto Z
	}
Y:
	aZ = Fn1567(m, u, l0)
	a = m.M
	j = aZ >> 31
e:
	P = j
	goto D
F:
	aq = 0
	a2 = Fn3050(m, ao, ap, 1, aq, aq)
	a = m.M
	ar = a2
	goto G
a:
	if b == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto i
	}
	Fn2144(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130])))
	if bY != 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130]))) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131]))) = b
ab:
	b0 = Fn4125(m)
	a = m.M
	aQ = Fn4796(m)
	a = m.M
	if aQ == 0 {
		goto b
	}
	t = Fn1801(m, aQ, 20276392)
	a = m.M
	if t == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&2 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ae+-1 < 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	af = ae<<2 + b3 + -4
	H = ae
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b4 == l0 {
		goto ad
	}
	aR = H + -1
	if aR < 1 {
		goto b
	}
	af = af + -4
	H = aR
	goto ac
H:
	v = d * 3
	goto I
J:
	a5 = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	if Q == a5 {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130]))) = a7 + -1
	c = Q
af:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if v == at {
		goto p
	}
	a9 = Fn2996(m, c, v, 127)
	a = m.M
	if -1 < a9 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	Fn2144(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
	if ba != 0 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131]))) = c
	b = 0
	goto d
ae:
	as = Fn2362(m, 36)
	a = m.M
	if as != 0 {
		c = as
		goto af
	}
	a8 = Fn4137(m)
	a = m.M
	b = a8
	goto d
p:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bc)
	b = c
	goto d
ag:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto d
l:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bh + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(R+e<<2))) = k
	S = e
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = S + 1
	ax = 0
	goto M
L:
	bg = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = bg
	goto l
ai:
	*(*uint16)(unsafe.Add(a, uint32(R+e<<1))) = uint16(k)
	S = e
	goto q
ah:
	*(*uint8)(unsafe.Add(a, uint32(R+e))) = uint8(k)
	bi = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = bi
	goto q
f:
	r = 41
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bJ) < uint32(r) {
		goto aj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bK-aK {
		i = aK
		goto r
	}
aj:
	bL = Fn2996(m, b, 1, r)
	a = m.M
	if 0 <= bL {
		goto ak
	}
	aL = -1
al:
	if aL < 0 {
		goto a
	}
	bP = Fn4125(m)
	a = m.M
	aM = Fn4796(m)
	a = m.M
	if aM == 0 {
		goto c
	}
	s = Fn1801(m, aM, 20276392)
	a = m.M
	if s == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&2 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ac+-1 < 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ad = ac<<2 + bS + -4
	D = ac
am:
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bT == l0 {
		goto an
	}
	aN = D + -1
	if aN < 1 {
		goto c
	}
	ad = ad + -4
	D = aN
	goto am
N:
	bk = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bk == 20189268 {
		bl = Fn1684(m, b, z, 10, 0)
		a = m.M
		A = bl
		goto g
	}
	l = Fn2153(m, z)
	a = m.M
	if l == 0 {
		A = -1
		goto g
	}
	bm = Fn3003(m, b, l)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto s
	}
	Fn2144(m, l)
	a = m.M
s:
	A = bm
	goto g
O:
	q = 44
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bD) < uint32(q) {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bE-aI {
		h = aI
		goto t
	}
ao:
	bF = Fn2996(m, b, 1, q)
	a = m.M
	if 0 <= bF {
		goto ap
	}
	aJ = -1
aq:
	if aJ < 0 {
		goto a
	}
	goto f
m:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	br = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch br + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+f<<2))) = n
	V = f
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + 1
	aC = 0
	goto S
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = bq
	goto m
as:
	*(*uint16)(unsafe.Add(a, uint32(U+f<<1))) = uint16(n)
	V = f
	goto u
ar:
	*(*uint8)(unsafe.Add(a, uint32(U+f))) = uint8(n)
	bs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = bs
	goto u
n:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bx + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+g<<2))) = o
	X = g
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X + 1
	aE = 0
	goto V
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = bw
	goto n
au:
	*(*uint16)(unsafe.Add(a, uint32(W+g<<1))) = uint16(o)
	X = g
	goto v
at:
	*(*uint8)(unsafe.Add(a, uint32(W+g))) = uint8(o)
	by = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = by
	goto v
W:
	bA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bA == 20189268 {
		bB = Fn1684(m, b, B, 10, 0)
		a = m.M
		C = bB
		goto h
	}
	p = Fn2153(m, B)
	a = m.M
	if p == 0 {
		C = -1
		goto h
	}
	bC = Fn3003(m, b, p)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto w
	}
	Fn2144(m, p)
	a = m.M
w:
	C = bC
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bH + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+h<<2))) = q
	Z = h
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z + 1
	aJ = 0
	goto aq
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bG
	goto t
aw:
	*(*uint16)(unsafe.Add(a, uint32(Y+h<<1))) = uint16(q)
	Z = h
	goto x
av:
	*(*uint8)(unsafe.Add(a, uint32(Y+h))) = uint8(q)
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Z = bI
	goto x
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bN + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+i<<2))) = r
	ab = i
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab + 1
	aL = 0
	goto al
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = bM
	goto r
ay:
	*(*uint16)(unsafe.Add(a, uint32(aa+i<<1))) = uint16(r)
	ab = i
	goto y
ax:
	*(*uint8)(unsafe.Add(a, uint32(aa+i))) = uint8(r)
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ab = bO
	goto y
az:
	bV = Fn3011(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	if bW != 0 {
		goto aA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131]))) = b
aB:
	return bV
c:
	Fn4105(m, bP)
	a = m.M
	goto az
an:
	bU = Fn1573(m, s, D+-1, D, 0)
	a = m.M
	goto c
aA:
	Fn2365(m, b)
	a = m.M
	goto aB
o:
	goto ab
aa:
	Fn2365(m, b)
	a = m.M
	goto o
b:
	Fn4105(m, b0)
	a = m.M
	goto k
ad:
	b5 = Fn1573(m, t, H+-1, H, 0)
	a = m.M
	goto b
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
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
	s = Fn2163(m, l1)
	a = m.M
	if s < 0 {
		k = r
		goto c
	}
	L = 20276660
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if N&32 != 0 {
		goto n
	}
	if h == 20193232 {
		goto o
	}
	O = Fn2627(m, h, 20193232)
	a = m.M
	if O == 0 {
		goto p
	}
o:
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, P, 16792923)
	a = m.M
	i = -1
d:
	if i < 0 {
		k = r
		goto c
	}
	Fn2618(m, l0)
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
	f = 20276660
	S = m.G0
	e = S - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if T&32 != 0 {
		goto r
	}
	if j == 20193232 {
		goto s
	}
	U = Fn2627(m, j, 20193232)
	a = m.M
	if U == 0 {
		goto t
	}
s:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, V, 16879578)
	a = m.M
	d = -1
a:
	m.G0 = e + 16
	if d != 0 {
		goto u
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[135]))
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, af, ae, f)
	a = m.M
	return -1
n:
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = t + 1
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
w:
	Q = Fn1792(m, b, L, l1)
	a = m.M
	i = Q
	goto d
p:
	Fn4147(m, 16960634, 2799)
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
	Fn4147(m, 16960634, 3288)
	a = m.M
	d = -1
	goto a
y:
	X = *(*int32)(unsafe.Add(a, _consts[133]))
	if X != 20225472 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	if w != -1 {
		F = w
		goto f
	}
z:
	x = Fn2165(m, f)
	a = m.M
	if x != -1 {
		F = x
		goto f
	}
	c = Fn4125(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if Y == y {
		goto A
	}
	Fn4105(m, c)
	a = m.M
b:
	d = -1
	goto a
f:
	ac = Fn1821(m, b, f, F, 0)
	a = m.M
	d = ac
	goto a
A:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z != 20193232 {
		goto B
	}
	B = 17036955
	C = y
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	ab = Fn4103(m, C, B, e)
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
	Fn2144(m, c)
	a = m.M
	goto b
B:
	Z = Fn2627(m, z, 20193232)
	a = m.M
	if Z != 0 {
		goto D
	}
	A = 17036996
E:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	B = A
	C = aa
	goto C
D:
	A = 17036955
	goto E
x:
	Fn2618(m, l0)
	a = m.M
	goto e
}
func Fn2794(m *base.Module, l0 int32) int32 {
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
	b = Fn2634(m, l0, 20278720, d+12)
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
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 17045220, e)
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
	Fn2144(m, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Y, 16870265)
	a = m.M
	c = -1
	goto a
k:
	if b != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, i)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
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
	Fn2144(m, b)
	a = m.M
	c = k
	goto a
l:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ab, 16951298)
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
	Fn4116(m, af, 16803312)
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
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, c, d, g, h, z, A, i, j, b, k, B, l, n, o int32
	var p, q, C, r, s, t, u, e, v, D, w, x, E int32
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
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
	b = Fn4221(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2197(m, b)
		a = m.M
		B = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if B&4 == 0 {
		} else {
			Fn1893(m, b, c)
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
func Fn2898(m *base.Module, l0 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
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
	c = 20309452
c:
	if c == 0 {
		return 0
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[139])))
	F = b
	k = 16
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ah != ag {
		goto n
	}
	q = 0
	d = Fn4395(m, 16903456)
	a = m.M
	if d == q {
		e = q
		goto a
	}
	h = Fn2166(m, d, 16897010)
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
	Fn2144(m, c)
	a = m.M
	return 0
l:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == Z {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = ac + -1
	Fn2197(m, j)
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
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		g = x
		goto r
	}
	goto h
g:
	w = Fn4222(m, 20216096, b)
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
	Fn2144(m, O)
	a = m.M
	e = N
	goto a
o:
	s = Fn504(m, h, f)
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
	Fn2144(m, d)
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
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var av, w, o, aw, G, p, H, I, ax, q, ay, r, az, J, s, aA int32
	var x, f, K, L, N, O, y, P, Q, R, z, S, T, aB, h, U int32
	var c, e, V, W, X, aC, aD, aE, aF, Y, aG, A, aH, aI, B, aJ int32
	var Z, aa, aK, C, t, ab, b, d, aL, ac, ad, ae, af, ag, ah, i int32
	var D, E, ai, aM, aN, aj, ak, aO, j, u, aP, k, al, aQ, am, aR int32
	var F, aS, aT, aU, an, ao, l, aV, aW, ap, aX, aq, ar, aY, aZ, as int32
	var a0, g, v, at, au, n int32
	_, _ = aP, aW
	av = m.G0
	w = av - 16
	m.G0 = w
	if l3 == -1 {
		goto l
	}
	if l3 < 1 {
		p = 0
		goto h
	}
	o = 0
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if aw == 0 {
		p = o
		goto h
	}
	G = o + 1
	if l3 != G {
		o = G
		goto m
	}
	p = l3
h:
	if p == l3 {
		goto n
	}
	H = 0
o:
	c = p
	e = H
p:
	V = -1
	if V < l2 {
		goto q
	}
	if c != 0 {
		goto r
	}
	W = 0
	if e == W {
		C = W
		goto e
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	t = X
f:
	n = t
d:
	m.G0 = w + 16
	return n
l:
	I = 0
	if l1&3 == I {
		f = l1
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ax != 0 {
		goto s
	}
	U = l1 - l1
t:
	c = U
	e = I
	goto p
n:
	H = w + 12
	goto o
b:
	U = h - l1
	goto t
a:
	K = f + -5
	L = f + -4
u:
	N = 4
	O = K + N
	y = L + N
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = y
		goto u
	}
	R = O
	z = y
v:
	S = 1
	T = R + S
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB != 0 {
		R = T
		z = z + S
		goto v
	}
	h = T
	goto b
s:
	q = l1 + 1
	if q&3 == 0 {
		f = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		h = q
		goto b
	}
	r = l1 + 2
	if r&3 == 0 {
		f = r
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		h = r
		goto b
	}
	J = 3
	s = l1 + J
	if s&J == 0 {
		f = s
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		h = s
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		h = x
		goto b
	}
	f = x
	goto a
q:
	ab = 0
	b = Fn3050(m, l1, c, ab, 16936858, e)
	a = m.M
	if b == ab {
		n = V
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 0&base.B2i32(-1 < d) != 0 {
		goto i
	}
	if d < l2 {
		goto i
	}
	aL = Fn3003(m, l0, b)
	a = m.M
	v = aL
w:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		n = v
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		n = v
		goto d
	}
	Fn2144(m, b)
	a = m.M
	n = v
	goto d
e:
	t = C
	goto f
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aC) < 127 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= aD-aE {
		goto y
	}
x:
	aF = Fn2996(m, l0, c, 127)
	a = m.M
	if !(0 <= aF) {
		t = -1
		goto f
	}
y:
	Y = l1 + c
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aG != 1 {
		aa = l1
		goto j
	}
	A = l0 + 20
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Fn3086(m, l1, Y, aH+aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + aJ
	if B != c {
		goto z
	}
	Z = 0
	if e == Z {
		C = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = 0
	goto f
j:
	aK = Fn3109(m, l0, l1, aa, Y, 3, 16936858, e)
	a = m.M
	C = aK
	goto e
z:
	aa = l1 + B
	goto j
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ac&64 != 0 {
		ah = 127
		goto A
	}
	ad = 2
	ae = int32(uint32(ac)>>(uint(ad)%32)) & 7
	if ae == ad {
		goto B
	}
	af = 1114111
C:
	if ae == 1 {
		goto D
	}
	ag = af
E:
	ah = ag
A:
	if l2 < d {
		goto F
	}
	i = l2
G:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(D) < uint32(ah) {
		goto H
	}
	ai = D
I:
	if i == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aM-aN < i {
		aj = ai
		goto k
	}
g:
	j = l2 - d
	u = 0
	aP = base.B2i32(u < j)
	if u < j {
		goto J
	}
	k = u
K:
	al = l4 & 1
	if al != 0 {
		goto L
	}
	if u < j {
		goto M
	}
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = aQ
N:
	l = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = Fn3043(m, aV, ao, b, l, d, l)
	a = m.M
	ap = l0 + 20
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aX + d
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if al == l {
		g = l
		goto c
	}
	if j < 1 {
		g = l
		goto c
	}
	ar = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = Fn3069(m, aY, aq, k, 32)
	a = m.M
	if aZ == ar {
		g = ar
		goto c
	}
	as = l0 + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + k
	g = 0
c:
	v = g
	goto w
B:
	af = 65535
	goto C
D:
	ag = 255
	goto E
F:
	i = d
	goto G
k:
	ak = -1
	aO = Fn2996(m, l0, i, aj)
	a = m.M
	if aO == ak {
		g = ak
		goto c
	}
	goto g
O:
	if i == 0 {
		goto g
	}
	aj = E
	goto k
H:
	E = Fn3059(m, b, 0, d)
	a = m.M
	if uint32(D) < uint32(E) {
		goto O
	}
	ai = E
	goto I
J:
	k = j
	goto K
M:
	am = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l0 + 20
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = Fn3069(m, aR, aS, k, 32)
	a = m.M
	if aT == am {
		g = am
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	an = aU + k
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	ao = an
	goto N
}
func Fn3088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, l, f, v, g, w, G, n, H, d, x, o, y, z int32
	var A, p, h, i, j, k, e, I, J, K, b, L, B, C, N, O int32
	var q, P, Q, R, S, c, D, E, T, F, r int32
	switch l1 {
	case 0:
		r = 20275416
		goto b
	case 1:
		goto e
	default:
	}
	l = l0 + l1
	f = l0
f:
	v = 127
	if uint32(l) <= uint32(f) {
		d = v
		goto d
	}
	if f&3 == 0 {
		goto g
	}
	n = f
h:
	H = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < H {
		f = n + 1
		goto f
	}
i:
	d = 255
d:
	if l1 != 0 {
		goto j
	}
	c = 20275416
a:
	if c != 0 {
		goto k
	}
	return 0
b:
	return r
e:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	t = s & 255
	if s < 0 {
		goto l
	}
	u = t*24 + 20302276
m:
	return u
l:
	u = t<<5 + 20301252
	goto m
g:
	g = f
n:
	w = g + 4
	if uint32(l) < uint32(w) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G&-2139062144 == 0 {
		g = w
		goto n
	}
	goto i
o:
	if g == l {
		d = v
		goto d
	}
	n = g
	goto h
k:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if D&32 == 0 {
		goto p
	}
	if D&64 != 0 {
		goto q
	}
	E = 28
r:
	F = c + E
s:
	if l1 == 0 {
		r = c
		goto b
	}
	base.MemoryCopy(m, F, l0, l1)
	r = c
	goto b
j:
	if 128 <= uint32(d) {
		goto t
	}
	x = 1
	h = 20
	i = x
	j = 0
	k = 64
	e = x
c:
	if -1 < l1 {
		goto u
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, J, 16786371)
	a = m.M
	c = I
	goto a
v:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16786321)
	a = m.M
	c = R
	goto a
t:
	o = 28
	if !(256 <= uint32(d)) {
		y = 1
		z = 0
		h = o
		i = y
		j = z
		k = z
		e = y
		goto c
	}
	if !(65536 <= uint32(d)) {
		A = 0
		h = o
		i = A
		j = 1
		k = A
		e = 2
		goto c
	}
	if 1114112 <= uint32(d) {
		goto v
	}
	p = 0
	h = o
	i = p
	j = p
	k = p
	e = 4
	goto c
u:
	if !(uint32(l1) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(e))%32)))) {
		K = Fn4137(m)
		a = m.M
		c = K
		goto a
	}
	b = Fn2372(m, h+e*(l1+1))
	a = m.M
	if b == 0 {
		L = Fn4137(m)
		a = m.M
		c = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = B + 1
w:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	C = b + 16
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N&-256 | e<<2 | k | 32
	if !(127 < uint32(d)) {
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+l1))) = uint8(O)
		c = b
		goto a
	}
	q = b + 28
	if i != 0 {
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(P)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		Q = 0
		*(*uint16)(unsafe.Add(a, uint32(q+l1<<1))) = uint16(Q)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+l1<<2))) = 0
	c = b
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+28)))
	F = T
	goto s
q:
	E = 20
	goto r
}
func Fn3182(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, K, L, N, s, g, O, P, Q, d, t, u, v, w, x int32
	var e, y, l, z, A, B, n, h, i, j, k, f, R, S, T, b int32
	var U, C, D, V, W, o, X, Y, Z, aa, c, E, F, ab, G, p int32
	var H, ac, I, J int32
	_, _ = L, Q
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 20225472 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16960939
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2441
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	Q = Fn4108(m, O, P, 16879944, g)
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
	c = 20275416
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
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, S, 16786371)
	a = m.M
	c = R
	goto a
x:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aa, 16786321)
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
		T = Fn4137(m)
		a = m.M
		c = T
		goto a
	}
	b = Fn2372(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		U = Fn4137(m)
		a = m.M
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = C + 1
y:
	Fn2197(m, b)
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
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn4245(m, 16785308, l2, 1, 3)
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
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	if l != 20198636 {
		goto p
	}
	y = 16920033
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16785308
	aj = Fn4103(m, ag, 16847981, d)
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
	if h == 20198636 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 20189268 {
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
	if i == 20198636 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 20189268 {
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
	v = Fn3157(m, l0, l, av, u, 1)
	a = m.M
	if v != -1 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aw, 16943783)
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
	k = b<<4 + 20252432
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
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, B, ao, 16943332)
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
	G = Fn505(m, h, 0)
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
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, K, at, 16943332)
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
	Q = Fn505(m, i, 0)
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	if o == az {
		goto x
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = aB + -1
	Fn2197(m, o)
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
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto z
	}
	aD = Fn4137(m)
	a = m.M
	k = 0
	goto b
x:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aC = Fn4137(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = V + 1
A:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto y
z:
	Y = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = Z + 1
B:
	Fn2197(m, f)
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
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ad = Fn4245(m, 16785284, l2, 1, 3)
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
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if l != 20198636 {
		goto p
	}
	y = 16920033
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16785284
	ak = Fn4103(m, ah, 16847981, d)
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
	if h == 20198636 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 20189268 {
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
	if i == 20198636 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 20189268 {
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
	v = Fn3157(m, l0, l, aw, u, S)
	a = m.M
	if v != S {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ax, 16943783)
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
	k = b<<4 + 20252432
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
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, B, ap, 16943332)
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
	G = Fn505(m, h, 0)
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
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, K, au, 16943332)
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
	Q = Fn505(m, i, 0)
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	if o == aA {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = aC + -1
	Fn2197(m, o)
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
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto z
	}
	aE = Fn4137(m)
	a = m.M
	k = 0
	goto b
x:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aD = Fn4137(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	W = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = W + 1
A:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto y
z:
	Z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aa + 1
B:
	Fn2197(m, f)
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
func Fn3298(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = 20150616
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
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[141]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<8|n&127<<1)+uint32(_consts[142]))))
	z = Q
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[143]))))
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
	e = 20150632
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&67108862)+uint32(_consts[141]))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L<<8|d&127<<1)+uint32(_consts[142]))))
	w = N
o:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[143]))))
	if int32(uint32(O)>>10)&1 != 0 {
		goto p
	}
	x = 20150632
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
	F = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[141]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<8|k&127<<1)+uint32(_consts[142]))))
	u = G
s:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[143]))))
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
	C = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[141]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<8|i&127<<1)+uint32(_consts[142]))))
	r = D
u:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(r<<4)+uint32(_consts[143]))))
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
	x = 20150616
	goto q
}
func Fn3345(m *base.Module, l0 int32) {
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
	if b == 20198636 {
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
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 20198636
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
	Fn2144(m, d)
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
func Fn3429(m *base.Module, l0 int32) {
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
	W = Fn4735(m, u)
	a = m.M
	if W != 0 {
		goto h
	}
	v = Fn4396(m, 20301804)
	a = m.M
	if v != 0 {
		e = v
		goto e
	}
	l = 0
	X = *(*int32)(unsafe.Add(a, _consts[144]))
	Y = Fn4122(m, X)
	a = m.M
	if Y == l {
		c = l
		goto a
	}
	Fn4127(m)
	a = m.M
	c = l
a:
	m.G0 = h + 16
	if c == 0 {
		f = 1
		goto b
	}
	i = Fn862(m, c, l0)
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
	Fn2144(m, c)
	a = m.M
f:
	if i != 0 {
		goto i
	}
	B = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if C == B {
		D = B
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ae
j:
	af = Fn4118(m, D, ac)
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
		Fn4120(m, 16982927, J, 0)
		a = m.M
		m.G0 = p + K
	}
	if f == 0 {
		goto l
	}
	q = 16
	aj = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = b + q
	ak = m.G0
	r = ak - q
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = N
	g = Fn3064(m, 16949110, N)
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
		Fn4120(m, 16982927, b, 0)
		a = m.M
		m.G0 = t + T
	}
l:
	m.G0 = b + 48
	return
e:
	aa = Fn2158(m, e, 20283736, h+12)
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
	Fn2144(m, e)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = ab
	goto a
h:
	n = 0
	Z = Fn4345(m, u)
	a = m.M
	if Z == n {
		c = n
		goto a
	}
	w = Fn4353(m, 20301804)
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
	Fn2144(m, i)
	a = m.M
	f = o
	goto b
m:
	s = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if L != 0 {
		goto n
	}
	O = al
o:
	j = Fn3416(m, g, O, 1, l0, 0)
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
	Fn2144(m, g)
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
	Fn2144(m, j)
	a = m.M
	d = s
	goto d
n:
	O = L
	goto o
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn4245(m, 16787500, l2, 1, 2)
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
	if base.B2i32(h != 0)&base.B2i32(h != 50) == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(d+4)))
		C = *(*int32)(unsafe.Add(a, uint32(B+12)))
		*(*int32)(unsafe.Add(a, uint32(c))) = C
		D = 0
		E = *(*int32)(unsafe.Add(a, _consts[6]))
		F = Fn4103(m, E, 16861426, c)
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
	K = *(*int32)(unsafe.Add(a, _consts[145]))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if n == g {
		o = g
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = N
f:
	O = Fn4118(m, o, K)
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
	Fn2144(m, f)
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
	S = *(*int32)(unsafe.Add(a, _consts[145]))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, T, S, x)
	a = m.M
	b = x
	goto a
}
func Fn3921(m *base.Module, l0 int32) {
	a := m.M
	var J, K, s, L, N, O, c, t, b, g, P, u, v, Q, h, R int32
	var d, w, i, S, j, k, T, e, U, V, l, W, X, n, Y, x int32
	var o, Z, aa, y, z, p, A, ab, B, q, ac, C, r, D, E, F int32
	var ad, ae, G, f, H, I int32
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	s = K + 88
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if N != 1 {
		b = 0
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(O+28)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	b = c
d:
	g = l0 + 48
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn3919(m, P)
	a = m.M
	u = l0 + 52
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v+8)))
	h = Q + -1
	if h < 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(v+12)))
	d = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	w = 16795467
	i = 16800297
	if d == 0 {
		e = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if S != 20155396 {
		e = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if j == 0 {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if k == 0 {
		goto i
	}
	T = Fn12679(m, w, k)
	a = m.M
	if T != 0 {
		goto e
	}
	l = j
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = Fn513(m, W, h)
	a = m.M
	if !(-1 < X) {
		n = 0
		Y = m.G0
		x = 16
		o = Y - x
		m.G0 = o
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
		Fn4120(m, 16891908, n, n)
		a = m.M
		m.G0 = o + x
	}
	if b == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	y = aa + 32
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		A = z
		goto g
	}
	p = Fn1558(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	if p != 0 {
		A = p
		goto g
	}
	B = -1
j:
	if !(-1 < B) {
		q = 0
		ac = m.G0
		C = 16
		r = ac - C
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
		Fn4120(m, 16935205, q, q)
		a = m.M
		m.G0 = r + C
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ae + 88
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	if f == ad {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	return
h:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if b == D {
		goto b
	}
	goto k
a:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, V, e)
	a = m.M
	l = U
	goto f
e:
	e = 16921896
	goto a
i:
	if w == k {
		l = j
		goto f
	}
	goto e
g:
	ab = Fn1567(m, A, b)
	a = m.M
	B = ab >> 31
	goto j
}
func Fn3963(m *base.Module) int32 {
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
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	if f == r {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = Y + -1
	Fn2197(m, f)
	a = m.M
	b = f
f:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = U
	*(*int64)(unsafe.Add(a, uint32(b+8))) = U
	t = Fn4292(m)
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
	Fn2144(m, b)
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
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	if j == ab {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151]))) = ad + -1
	Fn2197(m, j)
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
	s = Fn4220(m, 20233072)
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
	E = 20233072
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	if n&4 == F {
		J = G
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	ae = *(*int32)(unsafe.Add(a, uint32(H+16)))
	af = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = ae + af
	J = G + I<<2 + (I+3)&-4 + 4
l:
	d = Fn4221(m, J, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != F))<<3)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = E
	K = *(*int32)(unsafe.Add(a, _consts[150]))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = K + 1
m:
	Fn2197(m, d)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if ag&4 == 0 {
		goto c
	}
	Fn1893(m, d, E)
	a = m.M
c:
	if d != 0 {
		c = d
		goto j
	}
	L = 0
	goto b
}
func Fn4048(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, A, B, c, d, r, i, s, t, u, j, C, k, l, v int32
	var n, w, x, y, o, D, p, q, E, F, W, e, G, X, Y, H int32
	var I, Z, f, J, aa, ab, K, L, ac, g, N, ad, ae, O, P, af int32
	var ag, Q, ah, R, z, S, ai, aj, T, ak, U, h int32
	V = m.G0
	b = V - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != 0 {
		goto f
	}
	c = A
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i == 0 {
		k = r
		l = i
		goto b
	}
	if i != r&255 {
		k = r
		l = i
		goto b
	}
	s = d + 1
	t = 16835802
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j == 0 {
		k = u
		l = j
		goto b
	}
	C = 1
	if j == u&255 {
		s = s + C
		t = t + C
		goto h
	}
	k = u
	l = j
b:
	if l-k&255 == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		p = v
		q = n
		goto c
	}
	if n != v&255 {
		p = v
		q = n
		goto c
	}
	w = d + 1
	x = 16965735
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if o == 0 {
		p = y
		q = o
		goto c
	}
	D = 1
	if o == y&255 {
		w = w + D
		x = x + D
		goto i
	}
	p = y
	q = o
c:
	if q-p&255 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	F = b + 32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	G = e + 12
	Fn2994(m, G)
	a = m.M
	X = Fn3065(m, G, 16859248, F)
	a = m.M
	if -1 < X {
		goto k
	}
	Fn2998(m, e+12)
	a = m.M
	H = 0
l:
	m.G0 = e + 48
	h = H
a:
	m.G0 = b + 48
	return h
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z != 0 {
		goto m
	}
	h = 20198636
	goto a
f:
	c = B
	goto g
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ac = m.G0
	g = ac - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	N = g + 12
	Fn2994(m, N)
	a = m.M
	ad = Fn3065(m, N, 16859251, b)
	a = m.M
	if -1 < ad {
		goto o
	}
	Fn2998(m, g+12)
	a = m.M
	O = 0
p:
	m.G0 = g + 48
	h = O
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = b + 16
	Z = m.G0
	f = Z - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	J = f + 12
	Fn2994(m, J)
	a = m.M
	aa = Fn3065(m, J, 16857136, I)
	a = m.M
	if -1 < aa {
		goto q
	}
	Fn2998(m, f+12)
	a = m.M
	K = 0
r:
	m.G0 = f + 48
	h = K
	goto a
k:
	Y = Fn3011(m, e+12)
	a = m.M
	H = Y
	goto l
q:
	ab = Fn3011(m, f+12)
	a = m.M
	K = ab
	goto r
n:
	P = Fn12685(m, c)
	a = m.M
	if -1 < P {
		goto s
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ag, 16900328)
	a = m.M
	R = af
t:
	h = R
	goto a
o:
	ae = Fn3011(m, g+12)
	a = m.M
	O = ae
	goto p
s:
	Q = 0
	ah = Fn3050(m, c, P, 1, Q, Q)
	a = m.M
	R = ah
	goto t
m:
	S = Fn12685(m, z)
	a = m.M
	if -1 < S {
		goto u
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aj, 16900328)
	a = m.M
	U = ai
v:
	h = U
	goto a
u:
	T = 0
	ak = Fn3050(m, z, S, 1, T, T)
	a = m.M
	U = ak
	goto v
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4009(m, c)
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
	Fn4269(m, R, c, j)
	a = m.M
e:
	Fn4730(m, b+44, b+60, l0, 3)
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
	Fn4009(m, e)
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
	Fn4269(m, W, e, k)
	a = m.M
h:
	if c == 0 {
		goto j
	}
	Fn4781(m, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = Fn4103(m, aa, 16862535, Z)
	a = m.M
b:
	m.G0 = f + 32
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	A = am + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[154]))
	Fn4116(m, ao, 16952790)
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
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = Fn4103(m, ae, 16930169, ad)
	a = m.M
	goto b
r:
	ag = Fn12679(m, i, 16952822)
	a = m.M
	if ag == 0 {
		ah = Fn4137(m)
		a = m.M
		goto b
	}
	ai = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if z != ai {
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
		aj = Fn4103(m, y, 16859251, f+16)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	ak = Fn4103(m, y, 16859377, f)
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
	Fn1104(m, g, l)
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
	Fn2144(m, n)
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
	Fn2144(m, g)
	a = m.M
	goto a
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = ar
	goto n
o:
	Fn4760(m, I)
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
	Fn4009(m, h)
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
	Fn4269(m, av, h, o)
	a = m.M
t:
	if c == 0 {
		goto v
	}
	Fn4781(m, c)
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
	Fn4763(m, d, K, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if d != L+114856 {
		goto y
	}
	base.MemoryCopy(m, d, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(L+3700))) = d
z:
	m.G0 = p + 16
	N = 0
	goto p
x:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Fn4738(m, 16913949, 16791537, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn4734(m, 16913949, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2361(m, d)
	a = m.M
	goto z
}
func Fn4146(m *base.Module, l0 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	q = -1
	v = 16792253
	w = Fn12685(m, v)
	a = m.M
	if q < w {
		goto g
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, U, 16900328)
	a = m.M
	f = T
h:
	if f == 0 {
		d = q
		goto b
	}
	Fn4107(m, o, S, f)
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
	Fn2144(m, P)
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
	Fn2994(m, A)
	a = m.M
	X = Fn3065(m, A, 16943803, i)
	a = m.M
	if s < X {
		goto i
	}
	Fn2998(m, g+12)
	a = m.M
	e = 0
j:
	m.G0 = g + 48
	if e == 0 {
		d = s
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	Z = m.G0
	p = Z - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	aa = *(*int32)(unsafe.Add(a, _consts[144]))
	B = Fn588(m, u, aa)
	a = m.M
	if B < t {
		b = t
		goto a
	}
	if B != 0 {
		goto k
	}
	j = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	k = Fn3052(m, 16863027)
	a = m.M
	if k == j {
		b = j
		goto a
	}
	Fn4107(m, o, ab, k)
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
	Fn2144(m, k)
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
	Fn2144(m, e)
	a = m.M
e:
	if b == 0 {
		d = s
		goto b
	}
	Fn4107(m, o, u, b)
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
	V = Fn3050(m, v, w, 1, x, x)
	a = m.M
	f = V
	goto h
i:
	Y = Fn3011(m, g+12)
	a = m.M
	e = Y
	goto j
k:
	if e != 0 {
		goto l
	}
	l = 0
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	n = Fn3052(m, 16792425)
	a = m.M
	if n == l {
		b = l
		goto a
	}
	Fn4107(m, o, ac, n)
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
	Fn2144(m, n)
	a = m.M
	b = l
	goto a
l:
	c = Fn1776(m)
	a = m.M
	if c == 0 {
		b = t
		goto a
	}
	if l0 != 0 {
		goto m
	}
	G = 20198636
n:
	ad = Fn1870(m, c, 16922543, G)
	a = m.M
	if ad < 0 {
		h = 0
		goto c
	}
	ae = Fn1870(m, c, 16899350, 20198636)
	a = m.M
	if ae < 0 {
		h = 0
		goto c
	}
	af = Fn1870(m, c, 16891357, 20198636)
	a = m.M
	if af < 0 {
		h = 0
		goto c
	}
	ag = Fn855(m, u, p+12, 1, c)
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
	Fn2144(m, c)
	a = m.M
	b = h
	goto a
m:
	G = l0
	goto n
}
func Fn4166(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, j, i, k, d, b, t, u, e, l, n, f, o, v, c int32
	var p, q, w, x, y, r, s int32
	_ = u
	if l0 != 0 {
		goto a
	}
	d = 0
b:
	b = Fn2362(m, d)
	a = m.M
	if b != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = Fn1132(m, t)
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
	w = *(*int32)(unsafe.Add(a, uint32(q<<3)+uint32(_consts[156])))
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
	Fn2365(m, b)
	a = m.M
	return 0
}
func Fn4176(m *base.Module, l0 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aq, 16797867)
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
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, H, d, j, k, I, J, g, l, n, o, p, q, h, r, s int32
	var K, L, t, u, b, v, N, i, w, x, y, z, A, f, O, B int32
	var C, D, E, F, P, G, Q, R, S, c int32
	e = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	j = Fn2165(m, l1)
	a = m.M
	if j == -1 {
		c = e
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = Fn4287(m, I, k, j, l1, d+12)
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
	p = 20235504
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if h&4 == q {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[159]))
	K = *(*int32)(unsafe.Add(a, uint32(s+16)))
	L = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = K + L
	u = r + t<<2 + (t+3)&-4 + 4
f:
	b = Fn4221(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = v + 1
g:
	Fn2197(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if N&4 == 0 {
		goto b
	}
	Fn1893(m, b, p)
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
	Fn2144(m, i)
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
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	if 1073741823 < n {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))) = n + 1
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
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, f, e, g, b, c, h int32
	var d int64
	if l4 != 0 {
		goto c
	}
	f = 1814
	e = 1815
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
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1816
	if l0 != 1776 {
		goto b
	}
	if l1 != 1777 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1817
b:
	h = b
	goto a
}
func Fn4359(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn3052(m, 16844668)
	a = m.M
	if g == x {
		goto e
	}
	Fn4107(m, l0, W, g)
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
	Fn2144(m, g)
	a = m.M
e:
	i = x
b:
	m.G0 = c + 16
	return i
j:
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if B == 20190240 {
		goto k
	}
	if B != 20193232 {
		goto l
	}
k:
	X = Fn1799(m, f, l1, A)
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
	if q == 20198044 {
		i = p
		goto b
	}
	D = 20198044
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
	Fn2144(m, h)
	a = m.M
d:
	d = 0
	b = Fn2624(m, 20198044, d)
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
	w = Fn1776(m)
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
	af = Fn510(m, f, l1, n)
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
	Fn2144(m, o)
	a = m.M
c:
	i = 0
	goto b
l:
	C = Fn504(m, f, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	if C != 0 {
		k = 1
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[162]))
	Z = Fn4122(m, Y)
	a = m.M
	if Z == 0 {
		k = -1
		goto f
	}
	Fn4127(m)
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
	Fn2144(m, b)
	a = m.M
	e = R
	goto a
p:
	l = 0
	ab = Fn2092(m, b, w, l1, l)
	a = m.M
	if ab == 0 {
		O = b + 8
		ac = *(*int32)(unsafe.Add(a, uint32(O)))
		Fn1787(m, ac)
		a = m.M
		Fn2201(m, b)
		a = m.M
		ad = *(*int32)(unsafe.Add(a, uint32(O)))
		ae = Fn1911(m, 2, ad)
		a = m.M
		Fn4215(m, b)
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
func Fn4431(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn2166(m, l1, 16922543)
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
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = Fn4103(m, J, 16850017, g)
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
	Fn2144(m, b)
	a = m.M
	d = l
	goto a
d:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 != 0 {
		goto e
	}
	O = Fn4136(m)
	a = m.M
	r = -1
f:
	if r != 0 {
		goto g
	}
	s = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = Fn4103(m, Q, 16781671, s)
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
	T = Fn4448(m, c+16, b)
	a = m.M
	if T < v {
		i = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = Fn4377(m, e, c+16, c+12)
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
	Fn4368(m, W, X)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, _consts[163]))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto k
	}
	A = z
	h = y + 4
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = Fn3172(m, Y, A)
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
	aa = Fn4146(m, b)
	a = m.M
	f = 0
b:
	Fn4446(m, c+16)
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
	Fn4734(m, 16798323, 16782772)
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
	af = Fn4378(m, e, C, c+16, l1)
	a = m.M
	f = af
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = Fn4359(m, e, ab)
	a = m.M
	f = ac
	goto b
}
func Fn4441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, X, u, i, v, j, k, w, x, y, l, z, Y, A, n, o int32
	var p, Z, aa, c, ab, ac, ad, B, ae, f, C, b, af, ag, ah, d int32
	var ai, aj, ak, D, al, E, q, am, F, g, G, H, I, an, ao, ap int32
	var J, aq, ar, as, at, r, e, K, L, au, av, h, N, O, P, Q int32
	var R, s, S, T, aw, U, V, W int32
	_, _, _ = ae, al, at
	if l2 == 2 {
		goto i
	}
	t = 2
	X = Fn4245(m, 16921677, l2, t, t)
	a = m.M
	if X == 0 {
		return 0
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if i == 20157512 {
		f = u
		goto d
	}
	v = 20157512
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto j
	}
	k = i
k:
	if k != v {
		goto l
	}
	o = 1
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 0 {
		f = p
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[164]))
	aa = m.G0
	c = aa - 16
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if p != 20198636 {
		goto m
	}
	B = 16920033
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(c))) = 16921677
	ae = Fn4103(m, ab, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
d:
	C = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	af = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&16 != 0 {
		goto o
	}
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	if b != 20198636 {
		goto p
	}
	D = 16920033
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(d))) = 16921677
	al = Fn4103(m, ai, 16847981, d)
	a = m.M
	m.G0 = d + 16
	return 0
a:
	o = n
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if y < 1 {
		n = x
		goto a
	}
	l = j + 16
	z = y
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y == v {
		goto s
	}
	A = z + -1
	if A == 0 {
		n = x
		goto a
	}
	l = l + 4
	z = A
	goto r
t:
	n = 0
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if w != 0 {
		k = w
		goto k
	}
	goto t
s:
	o = 1
	goto e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	B = ad
	goto n
o:
	E = f + 80
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	am = m.G0
	F = 16
	g = am - F
	m.G0 = g
	G = 4
	H = *(*int32)(unsafe.Add(a, uint32(b+G)))
	I = *(*int32)(unsafe.Add(a, uint32(q+G)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if an&F == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if ao&16 == 0 {
		goto f
	}
	if q != b {
		goto u
	}
	r = 0
g:
	m.G0 = g + 16
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
v:
	L = f + 80
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	av = Fn3167(m, au, e)
	a = m.M
	if av != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = b
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R < 1 {
		goto h
	}
	s = Q + 16
	S = R
x:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aw != 20157512 {
		goto y
	}
	Fn4442(m, T, e, b)
	a = m.M
y:
	U = S + -1
	if U != 0 {
		s = s + 4
		S = U
		goto x
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	return 20198636
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	D = ak
	goto q
f:
	J = 12
	aq = *(*int32)(unsafe.Add(a, uint32(H+J)))
	ar = *(*int32)(unsafe.Add(a, uint32(I+J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = Fn4103(m, as, 16856136, g)
	a = m.M
	r = -1
	goto g
u:
	ap = Fn3168(m, q, b)
	a = m.M
	r = ap
	goto g
}
func Fn4451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, i, d, u, v, w, c, x, y, j, e, k, l, z, A int32
	var n, B, o, g, C, p, D, E, F, G, q, f, r, s int32
	var h int64
	_, _, _ = w, z, E
	t = m.G0
	b = t - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	switch u {
	case 0:
		goto f
	case 1:
		c = 16878748
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	w = Fn4103(m, v, 16879828, b)
	a = m.M
b:
	m.G0 = b + 48
	return
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = G + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if f == F {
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
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	E = Fn4103(m, D, p, b+16)
	a = m.M
	goto b
f:
	if d != 0 {
		goto l
	}
	p = 0
	goto e
a:
	if d == 0 {
		p = c
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = y + 88
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	if e == x {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	n = b + 32
	B = m.G0
	o = 16
	g = B - o
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	Fn4134(m, C, A, c, n)
	a = m.M
	m.G0 = g + o
	goto b
g:
	c = 16878867
	goto a
k:
	c = 16923138
	goto a
j:
	c = 16923082
	goto a
i:
	c = 16906611
	goto a
h:
	c = 16801287
	goto a
}
func Fn4486(m *base.Module, l0 int32) {
	a := m.M
	var A, b, n, B, o, e, C, c, d, D, p, f, E, g, q, F int32
	var h, G, r, H, s, i, I, t, J, u, j, K, v, L, w, k int32
	var N, x, y, O, z, l, P int32
	A = m.G0
	b = A - 64
	m.G0 = b
	if l0 != 0 {
		n = 0
		B = m.G0
		o = 16
		e = B - o
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
		C = *(*int32)(unsafe.Add(a, _consts[165]))
		Fn5016(m, 20299796, C, 17051445, n)
		a = m.M
		m.G0 = e + o
		c = l0
		for {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d == 39 {
				v = 0
				L = m.G0
				w = 16
				k = L - w
				m.G0 = k
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
				N = *(*int32)(unsafe.Add(a, _consts[165]))
				Fn5016(m, 20299796, N, 17049338, v)
				a = m.M
				m.G0 = k + w
				c = c + 4
				continue
			}
			if d == 0 {
				break
			}
			if 94 < uint32(d+-32) {
				if 255 < uint32(d) {
					if uint32(d) < 65536 {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
						t = b + 48
						J = m.G0
						u = 16
						j = J - u
						m.G0 = j
						*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
						K = *(*int32)(unsafe.Add(a, _consts[165]))
						Fn5016(m, 20299796, K, 16785510, t)
						a = m.M
						m.G0 = j + u
						c = c + 4
						continue
					}
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
					r = b + 32
					H = m.G0
					s = 16
					i = H - s
					m.G0 = i
					*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
					I = *(*int32)(unsafe.Add(a, _consts[165]))
					Fn5016(m, 20299796, I, 16785503, r)
					a = m.M
					m.G0 = i + s
					c = c + 4
					continue
					continue
				}
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
				g = 16
				q = b + g
				F = m.G0
				h = F - g
				m.G0 = h
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
				G = *(*int32)(unsafe.Add(a, _consts[165]))
				Fn5016(m, 20299796, G, 16785517, q)
				a = m.M
				m.G0 = h + g
				c = c + 4
				continue
				continue
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			D = m.G0
			p = 16
			f = D - p
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
			E = *(*int32)(unsafe.Add(a, _consts[165]))
			Fn5016(m, 20299796, E, 16961546, b)
			a = m.M
			m.G0 = f + p
			c = c + 4
			continue
			break
		}
		x = 17051445
	} else {
		x = 17024695
	}
	y = 0
	O = m.G0
	z = 16
	l = O - z
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	P = *(*int32)(unsafe.Add(a, _consts[165]))
	Fn5016(m, 20299796, P, x, y)
	a = m.M
	m.G0 = l + z
	m.G0 = b + 64
	return
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, h, e, v, i, j, k, b, w, x, l, n, y, z, o int32
	var p, f, q, g, A, B, r, s, t, c int32
	_, _ = z, A
	u = m.G0
	d = u - 16
	m.G0 = d
	h = d + 12
	e = Fn3052(m, 16893534)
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
	Fn2144(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16893534
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4103(m, y, 16859356, d)
	a = m.M
	c = -1
	goto a
e:
	v = Fn1799(m, l0, e, h)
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
	Fn2144(m, e)
	a = m.M
c:
	k = v
	goto f
i:
	o = Fn3114(m, b, 0)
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
	Fn2144(m, b)
	a = m.M
	c = t
	goto a
j:
	g = 0
	A = Fn12688(m, l1, o, 19)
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
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn1653(m, l1, e+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q == 0 {
		d = p
	} else {
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, r, 16791302)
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
			C = *(*int32)(unsafe.Add(a, _consts[10]))
			D = Fn4103(m, C, 17038325, c)
			a = m.M
			b = B
		}
	} else {
		if uint32(d) < 6 {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[9]))
			g = w + d<<2
			x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
			if x != 0 {
				y = Fn4514(m, d)
				a = m.M
				if y < 0 {
					b = v
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
					if f != 0 {
						*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))) = 0
						i = *(*int32)(unsafe.Add(a, uint32(f)))
						if i <= 1073741823 {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = j
							if j == 0 {
								Fn2144(m, f)
								a = m.M
								b = 20198636
							} else {
								b = 20198636
							}
						} else {
							b = 20198636
						}
					} else {
						b = 20198636
					}
				}
			} else {
				b = 20198636
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[10]))
			u = Fn4103(m, t, 17038325, c+16)
			a = m.M
			b = s
		}
	}
	m.G0 = c + 32
	return b
}
func Fn4733(m *base.Module, l0 int32) {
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
	Fn4725(m, l0, 0)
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
	L = Fn4595(m, e, -1, 0)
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
	Fn4611(m, e)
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
	Fn4674(m, d, 1904, d)
	a = m.M
a:
	Fn4794(m, i, 0)
	a = m.M
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	R = Fn4789(m, t)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(R+152)))
	S = Fn5014(m, t, 16928761, E)
	a = m.M
	if -1 < S {
		goto t
	}
	Fn4119(m, 16928724, 0)
	a = m.M
t:
	T = Fn5014(m, t, 16837738, E)
	a = m.M
	if -1 < T {
		goto u
	}
	Fn4119(m, 16837701, 0)
	a = m.M
u:
	Fn4727(m, l0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	U = Fn4789(m, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(U+152)))
	V = Fn5014(m, l, 16899253, F)
	a = m.M
	if -1 < V {
		goto v
	}
	Fn4119(m, 16899216, 0)
	a = m.M
v:
	W = Fn5014(m, l, 16844892, F)
	a = m.M
	if -1 < W {
		goto w
	}
	Fn4119(m, 16844736, 0)
	a = m.M
w:
	Fn4412(m, l)
	a = m.M
	c = l0 + 8
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = Fn4809(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn4088(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn1143(m, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2901(m, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2683(m, ac)
	a = m.M
	Fn4761(m, l0)
	a = m.M
	if X != Y {
		goto x
	}
	Fn5020(m, l0)
	a = m.M
	Fn4904(m)
	a = m.M
	Fn4251(m)
	a = m.M
	Fn4680(m)
	a = m.M
	ad = Fn5263(m)
	a = m.M
x:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2679(m, b)
	a = m.M
	Fn3219(m, b)
	a = m.M
	Fn5037(m, b)
	a = m.M
	Fn4090(m, b)
	a = m.M
	Fn1144(m, b)
	a = m.M
	Fn1351(m, b)
	a = m.M
	Fn1723(m, b)
	a = m.M
	Fn5129(m, b)
	a = m.M
	Fn4152(m, b)
	a = m.M
	Fn2196(m, b)
	a = m.M
	Fn2616(m, b)
	a = m.M
	Fn952(m, b)
	a = m.M
	Fn3212(m, b)
	a = m.M
	Fn3220(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn2156(m, ae+5792, 1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5217(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn2371(m, ag)
	a = m.M
	Fn4790(m, l0)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, _consts[167]))
	if u != ah {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+3720)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[168]))) = 0
y:
	Fn4762(m, u)
	a = m.M
	return
d:
	al = *(*int32)(unsafe.Add(a, _consts[165]))
	am = Fn12625(m, al)
	a = m.M
	Fn4723(m, am, 1, 16866278, 16921533, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = *(*int32)(unsafe.Add(a, _consts[165]))
	ak = Fn12625(m, aj)
	a = m.M
	Fn4723(m, ak, 1, 16866278, 16791515, -1)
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
	Fn4734(m, 16895877, 16953874)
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
func Fn4825(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2356(m, b)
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
func Fn4884(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	i = Fn12342(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[171]))
	z = Fn4139(m, y, l, l)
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
	Fn4116(m, A, 16803517)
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
func Fn4888(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	i = Fn12342(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[171]))
	z = Fn4139(m, y, l, l)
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
	Fn4116(m, A, 16803517)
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
func Fn4892(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	i = Fn12342(m, x, 1, c+8)
	a = m.M
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = i
	k = -1
e:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[171]))
	z = Fn4139(m, y, l, l)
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
	Fn4116(m, A, 16803517)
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
func Fn4896(m *base.Module, l0 int64) int64 {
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
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	k = Fn12342(m, x, 1, d+8)
	a = m.M
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = k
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
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, h, i, d, j, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w, x, y, f, z, A int32
	b = l0 & -2
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c != 20216096 {
		if c != 20187664 {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[173]))))
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(y)
			f = l1 + 2
			z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
			A = int32(*(*uint16)(unsafe.Add(a, uint32(z&7<<1)+uint32(_consts[174]))))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
			return
		}
		q = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if q == l2 {
			v = 216
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
			w = 416
			*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(w)
			return
		}
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[173]))))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
		e = l1 + 2
		t = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
		u = int32(*(*uint16)(unsafe.Add(a, uint32(t&7<<1)+uint32(_consts[174]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g == l2 {
		if l2 != 2 {
			o = 217
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
			p = 416
			*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(p)
			return
		}
		l = 218
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
		n = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(n)
		return
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	d = l1 + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j&7<<1)+uint32(_consts[174]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	return
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if q == 20213584 {
		goto b
	}
	if q == 20214160 {
		goto b
	}
	af = Fn2627(m, q, 20213584)
	a = m.M
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = Fn2627(m, ag, 20214160)
	a = m.M
	if ah != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3069)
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
	if u == 20193232 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if an&536870912 != 0 {
		goto c
	}
	ao = Fn2627(m, u, 20193232)
	a = m.M
	if ao != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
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
	V = Fn1653(m, U, o+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aw == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ax, 16900847)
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
	Fn2144(m, w)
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
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16892806)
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
	Fn2144(m, b)
	a = m.M
	p = j
d:
	m.G0 = h + 16
	return p
h:
	p = -1
	goto d
g:
	E = Fn4998(m, l0, l2)
	a = m.M
	if E != 0 {
		b = E
		goto i
	}
	goto h
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ai != 20225472 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if x != -1 {
		C = x
		goto n
	}
r:
	y = Fn2165(m, l2)
	a = m.M
	if y != -1 {
		C = y
		goto n
	}
	f = Fn4125(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if aj == z {
		goto s
	}
	Fn4105(m, f)
	a = m.M
	c = -1
	goto a
n:
	al = Fn2442(m, k, l2, C, e+12)
	a = m.M
	c = al
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ak = Fn4103(m, z, 17037031, e)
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
	Fn2144(m, f)
	a = m.M
	c = r
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ap != 20225472 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G != -1 {
		Q = G
		goto o
	}
t:
	H = Fn2165(m, b)
	a = m.M
	if H != -1 {
		Q = H
		goto o
	}
	g = Fn4125(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if aq == I {
		goto u
	}
	Fn4105(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
	goto j
o:
	au = Fn1781(m, s, b, Q, d+12)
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
	if J != 20193232 {
		goto w
	}
	L = 17036955
	N = I
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	at = Fn4103(m, N, L, d)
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
	Fn2144(m, g)
	a = m.M
	goto e
w:
	ar = Fn2627(m, J, 20193232)
	a = m.M
	if ar != 0 {
		goto y
	}
	K = 17036996
z:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	L = K
	N = as
	goto x
y:
	K = 17036955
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
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn1648(m, 5)
	a = m.M
	if d == p {
		o = p
		goto f
	}
	U = Fn1785(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if U == 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = m.G0
	n = W - 16
	m.G0 = n
	X = Fn1653(m, V, n+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Z, 16900847)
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
	az = Fn1785(m, l0, b+4, b+12, b+8, 0)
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
	Fn2144(m, d)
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
	if q == 20213584 {
		goto d
	}
	if q == 20214160 {
		goto d
	}
	ad = Fn2627(m, q, 20213584)
	a = m.M
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = Fn2627(m, ae, 20214160)
	a = m.M
	if af != 0 {
		goto d
	}
	Fn4147(m, 16960608, 3069)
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
	if s == 20213584 {
		goto e
	}
	if s == 20214160 {
		goto e
	}
	al = Fn2627(m, s, 20213584)
	a = m.M
	if al != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	an = Fn2627(m, am, 20214160)
	a = m.M
	if an != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3069)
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
	if v == 20193232 {
		goto s
	}
	at = Fn2627(m, v, 20193232)
	a = m.M
	if at == 0 {
		goto t
	}
s:
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16792923)
	a = m.M
	w = -1
h:
	if w < 0 {
		c = 0
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if P == 20213584 {
		goto i
	}
	ax = Fn2627(m, P, 20213584)
	a = m.M
	if ax != 0 {
		goto i
	}
	Fn4147(m, 16960608, 3086)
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
	if ag != 20225472 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if A != -1 {
		F = A
		goto j
	}
w:
	B = Fn2165(m, k)
	a = m.M
	if B != -1 {
		F = B
		goto j
	}
	h = Fn4125(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah == C {
		goto x
	}
	Fn4105(m, h)
	a = m.M
	e = -1
	goto b
j:
	aj = Fn2442(m, l1, k, F, g+12)
	a = m.M
	e = aj
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	ai = Fn4103(m, C, 17037031, g)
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
	Fn2144(m, h)
	a = m.M
	e = r
	goto b
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ao != 20225472 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if G != -1 {
		L = G
		goto k
	}
y:
	H = Fn2165(m, l)
	a = m.M
	if H != -1 {
		L = H
		goto k
	}
	j = Fn4125(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if ap == I {
		goto z
	}
	Fn4105(m, j)
	a = m.M
	f = -1
	goto c
k:
	ar = Fn2442(m, l2, l, L, i+12)
	a = m.M
	f = ar
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	aq = Fn4103(m, I, 17037031, i)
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
	Fn2144(m, j)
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
	av = Fn1792(m, l0, u, d)
	a = m.M
	w = av
	goto h
t:
	Fn4147(m, 16960634, 2799)
	a = m.M
	w = -1
	goto h
i:
	ay = Fn2468(m, l1, aw)
	a = m.M
	Q = ay
	goto u
}
func Fn5176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, i, t, u, v, w, x, f, j, k, y, z, g, A, B int32
	var C, l, n, h, D, d, E, o, p, q, c, b, F, r int32
	_, _, _, _, _, _, _ = s, t, z, C, D, E, F
	s = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if e != 0 {
		goto e
	}
	i = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(i)
	if e == 0 {
		goto g
	}
	t = Fn4595(m, 20248784, -1, 0)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, _consts[176]))
	if u == 0 {
		goto a
	}
	if l0 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[177]))
	f = v
i:
	if f == 0 {
		goto a
	}
	j = Fn4337(m, f, l1)
	a = m.M
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if k == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[178]))
	z = Fn12489(m, y, 20150616)
	a = m.M
	g = 0
	A = Fn5177(m, k, g, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[178]))
	C = Fn12489(m, B, g)
	a = m.M
	h = A
b:
	D = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	E = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	o = d
k:
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(o)
	if d == 1 {
		goto c
	}
	p = 20248784
	q = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if q&1 == 0 {
		goto d
	}
	c = q
l:
	if c&2 == 0 {
		goto m
	}
	Fn4674(m, p, 1904, p)
	a = m.M
c:
	return h
e:
	i = e
	goto f
a:
	l = 20198636
	n = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < n {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = n + 1
	h = l
	goto b
h:
	w = *(*int32)(unsafe.Add(a, _consts[179]))
	x = Fn4337(m, w, l0)
	a = m.M
	f = x
	goto i
j:
	o = 0
	goto k
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto d
m:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	F = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	r = b
p:
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(r)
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
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn12550(m, af, af)
	a = m.M
	if ag != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aD, 16928557)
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
	aH = Fn12685(m, al)
	a = m.M
	aI = Fn3039(m, 0)
	a = m.M
	am = Fn3105(m, al, aH, aI, 1)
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
	aL = Fn12550(m, 0, i)
	a = m.M
s:
	Fn2365(m, i)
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
	f = Fn2368(m, ag)
	a = m.M
	if f == 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = Fn1132(m, aE)
		a = m.M
		return -1
	}
	C = 1
	ah = 0
	q = Fn12550(m, C, ah)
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
	aG = Fn12550(m, ak, q)
	a = m.M
	i = f
	v = ak
	goto e
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = Fn12685(m, an)
	a = m.M
	aK = Fn3039(m, 0)
	a = m.M
	ao = Fn3105(m, an, aJ, aK, 1)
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
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4244(m, l1, l2, c, l3, 20430564, c, 1, c, c, p+12)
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
	F = Fn4207(m, D, E, 2)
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
	g = b<<4 + 20252432
a:
	o = g
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = m.G0
	i = U - 16
	m.G0 = i
	V = Fn1653(m, T, i+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == 0 {
		j = V
		goto o
	}
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, X, 16791302)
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn3052(m, 16885780)
	a = m.M
	if e == ab {
		goto c
	}
	Fn4107(m, A, ac, e)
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
	Fn2144(m, e)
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	if l == af {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = ah + -1
	Fn2197(m, l)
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
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	aj = Fn4137(m)
	a = m.M
	g = 0
	goto a
t:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		ai = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = J + 1
w:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	n = f
	goto u
v:
	N = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = O + 1
x:
	Fn2197(m, d)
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
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn4245(m, 16860742, l2, s, s)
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
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 20198636 {
		goto f
	}
	u = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(c))) = 16860742
	V = Fn4103(m, S, 16847981, c)
	a = m.M
	m.G0 = c + 16
	d = 0
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 0
	b = Fn3114(m, h, g+12)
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
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, ad, 16867040)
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
	ag = Fn1653(m, ae, l+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ah == 0 {
		r = ag
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ai, 16791302)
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
	al = Fn5386(m, aj, v, b, r, ak)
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
	aq = Fn5386(m, ao, v, b, -1, ap)
	a = m.M
	d = aq
	goto a
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			*(*int32)(unsafe.Add(a, uint32(l1))) = 17528032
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
					q = 16786411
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
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	Fn4116(m, t, 16913863)
	a = m.M
	return -1
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if t == 20198044 {
		goto c
	}
	S = Fn2627(m, t, 20198044)
	a = m.M
	if S != 0 {
		goto c
	}
	T = Fn4136(m)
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
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, Z, 16924280)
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
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ap, 16902736)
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
	aa = Fn4245(m, 16798798, f, 1, 2)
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
	ar = Fn851(m, aq, F, b+28, 1, l2)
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
	if r == 20193232 {
		goto o
	}
	av = Fn2627(m, r, 20193232)
	a = m.M
	if av == 0 {
		goto p
	}
o:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aw, 16792923)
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
	Fn2144(m, c)
	a = m.M
e:
	P = 0
	if s < P {
		goto q
	}
	Q = 20198636
r:
	i = Q
	goto b
l:
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = Fn851(m, as, F, H, H, l2)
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
	ax = Fn1792(m, J, q, c)
	a = m.M
	s = ax
	goto d
p:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto d
q:
	Q = P
	goto r
}
func Fn5678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, d, h, i, j, e, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if !(b <= l3^2147483647) {
		f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		Fn4116(m, f, 17032977)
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
	Fn4116(m, g, 16921336)
	a = m.M
	return -1
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Fn4116(m, j, 16950429)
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
	e = Fn5693(m, l1, l0, l3)
	a = m.M
	if !(0 <= e) {
		return -1
	}
	if !(uint32(l3) <= uint32(e)) {
		k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		Fn4116(m, k, 16950429)
		a = m.M
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return l3
}
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = l2<<4 + 20252432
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
	if w == 20193232 {
		goto q
	}
	ar = Fn2627(m, w, 20193232)
	a = m.M
	if ar == 0 {
		goto r
	}
q:
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, as, 16879578)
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
	Fn2144(m, b)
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
	aQ = Fn4103(m, aP, 16937109, c)
	a = m.M
	goto h
m:
	if 1073741823 < uint32(l2) {
		goto u
	}
	aj = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	if o == aj {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = al + -1
	Fn2197(m, o)
	a = m.M
	p = o
w:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = l2
	B = 8
	*(*int32)(unsafe.Add(a, uint32(p+B))) = B
	b = p
	goto c
u:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto x
	}
	an = Fn4137(m)
	a = m.M
	b = 0
	goto c
v:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		am = Fn4137(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = A + 1
y:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 1
	p = k
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = C + 1
z:
	Fn2197(m, h)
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
	if x == 20193232 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if aC&536870912 != 0 {
		goto e
	}
	aD = Fn2627(m, x, 20193232)
	a = m.M
	if aD != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2624)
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
	Fn4147(m, 16960634, 3288)
	a = m.M
	goto a
B:
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if au != 20225472 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if E != -1 {
		O = E
		goto j
	}
C:
	F = Fn2165(m, b)
	a = m.M
	if F != -1 {
		O = F
		goto j
	}
	i = Fn4125(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if av == G {
		goto D
	}
	Fn4105(m, i)
	a = m.M
f:
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
j:
	az = Fn1821(m, d, b, O, e)
	a = m.M
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if H != 20193232 {
		goto E
	}
	J = 17036955
	K = G
F:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	ay = Fn4103(m, K, J, l)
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
	Fn2144(m, i)
	a = m.M
	goto f
E:
	aw = Fn2627(m, H, 20193232)
	a = m.M
	if aw != 0 {
		goto G
	}
	I = 17036996
H:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	J = I
	K = ax
	goto F
G:
	I = 17036955
	goto H
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aE != 20225472 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Q != -1 {
		Z = Q
		goto k
	}
I:
	R = Fn2165(m, b)
	a = m.M
	if R != -1 {
		Z = R
		goto k
	}
	q = 0
	j = Fn4125(m)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(j+4)))
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF == S {
		goto J
	}
	Fn4105(m, j)
	a = m.M
	g = q
	goto b
k:
	aJ = Fn1781(m, d, b, Z, f+12)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = aK
	goto b
J:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if T != 20193232 {
		goto K
	}
	V = 17036955
	W = S
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aI = Fn4103(m, W, V, f)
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
	Fn2144(m, j)
	a = m.M
	g = q
	goto b
K:
	aG = Fn2627(m, T, 20193232)
	a = m.M
	if aG != 0 {
		goto M
	}
	U = 17036996
N:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	V = U
	W = aH
	goto L
M:
	U = 17036955
	goto N
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = Fn4245(m, 16875563, l2, 2, 2147483647)
	a = m.M
	if T == 0 {
		q = k
		goto b
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = Fn516(m, U, c, 1)
	a = m.M
	if -1 < V {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 20198636 {
		goto i
	}
	x = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16800617
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16875563
	aa = Fn4103(m, X, 16847981, e)
	a = m.M
	m.G0 = e + 16
	q = k
b:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD == 0 {
		goto k
	}
	Fn515(m, c)
	a = m.M
k:
	m.G0 = c + 48
	return q
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = Fn507(m, ab)
	a = m.M
	if d == 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, d)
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
	an = Fn2663(m, am, 20442512)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ao != 0 {
		goto q
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aq, 16947183)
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
		ae = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ae, 16951298)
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
	Fn4116(m, ai, 16803312)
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
		as = Fn4103(m, ar, 17033501, b+48)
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
	ay = Fn4103(m, ax, 17034028, b+32)
	a = m.M
	g = 0
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aC = Fn4103(m, aB, 16871433, b+16)
	a = m.M
	g = 0
	goto a
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(t+f < 1) {
		av = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		aw = Fn4103(m, av, 16938024, b)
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
	aA = Fn5785(m, l0, l1+8, az+i, h)
	a = m.M
	if aA != 0 {
		goto x
	}
	R = 20198636
y:
	g = R
	goto a
x:
	R = 0
	goto y
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn559(m, l2)
	a = m.M
	if C != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, D, 16870139)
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
	I = Fn4118(m, s, F)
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
	N = Fn4103(m, J, 16942763, b)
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
	Q = Fn4103(m, O, 16942763, b+16)
	a = m.M
	d = -1
	goto a
b:
	j = Fn1654(m, c)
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
	Fn2144(m, c)
	a = m.M
d:
	n = -1
	if j != n {
		goto l
	}
	E = Fn4117(m)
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
	i = Fn507(m, l2)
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
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn559(m, l2)
	a = m.M
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, C, 16870139)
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
	H = Fn4118(m, s, E)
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
	L = Fn4103(m, I, 16942763, b)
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
	j = Fn1654(m, c)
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
	Fn2144(m, c)
	a = m.M
c:
	n = -1
	if j != n {
		goto n
	}
	D = Fn4117(m)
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
	i = Fn507(m, l2)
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
	P = Fn4103(m, N, 16942763, b+16)
	a = m.M
	d = -1
	goto a
}
func Fn6308(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn2364(m, s, r)
	a = m.M
	if t != 0 {
		i = t
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1132(m, D)
	a = m.M
	return -1
d:
	b = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if b == 0 {
		z = *(*int32)(unsafe.Add(a, _consts[1]))
		A = Fn1132(m, z)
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
	e = Fn2362(m, r)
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
func Fn6392(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn3050(m, l1, L, 0, 16798100, 0)
	a = m.M
	if e == 0 {
		goto a
	}
	k = Fn6329(m, z, e)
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
	Fn2144(m, k)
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
	Fn2144(m, ag)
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
	g = Fn3050(m, l1, ab, 0, 16798100, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn862(m, ax, g)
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
	Fn2144(m, p)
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
func Fn6400(m *base.Module, l0 int32, l1 int32) int32 {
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
			w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, 17063712, b, b)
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
					g = 20198636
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
					Fn6399(m, c, C, G, K, l)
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
		return 20198636
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, p, 16952407)
	a = m.M
	return o
}
func Fn6429(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, e, G, r, s, c, b, t, f, H, I, j, J, g, u int32
	var K, v, k, w, x, y, l, L, n, o, N, h, O, P, i, z int32
	var Q, R, A, B, C, D, E, F, d int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = -1
	e = Fn3052(m, 16785899)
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
	b = Fn2166(m, c, 17000311)
	a = m.M
	if b == 0 {
		goto k
	}
	t = 16874846
	f = 0
	if b == f {
		g = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 20155396 {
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, K, 17015073)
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
	G = Fn4396(m, e)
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
	Fn2144(m, e)
	a = m.M
f:
	c = G
	goto j
e:
	Fn2144(m, c)
	a = m.M
	d = F
	goto a
n:
	x = p + 20
	y = 16874846
	l = 16800297
	if b == 0 {
		h = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != 20155396 {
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
	N = Fn12679(m, y, o)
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
	Fn2144(m, b)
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
	J = Fn12679(m, j, t)
	a = m.M
	g = base.B2i32(J == 0)
	goto b
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, P, h)
	a = m.M
	i = O
	goto g
d:
	h = 16921896
	goto c
o:
	if y == o {
		i = n
		goto g
	}
	goto d
	goto d
}
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, E, b, F, t, G, H, u, I, J, h, K, L, N, n, o int32
	var O, v, P, w, p, Q, R, S, c, T, i, j, U, V, e, W int32
	var x, k, y, z, d, X, A, B, q, r, C, f, D, l, Y int32
	var g, Z int64
	_, _ = W, X
	s = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if uint32(l2+-1) < 2 {
		goto d
	}
	F = Fn4245(m, 16944851, l2, 1, 2)
	a = m.M
	if F == 0 {
		l = s
		goto b
	}
d:
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn516(m, G, b, t)
	a = m.M
	if H != 0 {
		l = t
		goto b
	}
	u = 0
	if l2 < 2 {
		p = u
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = m.G0
	h = J - 16
	m.G0 = h
	K = Fn1653(m, I, h+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == 0 {
		n = K
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, N, 16791302)
	a = m.M
	n = -1
e:
	m.G0 = h + 16
	if n != -1 {
		p = n
		goto c
	}
	o = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if v == o {
		w = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = P
f:
	if w != 0 {
		l = o
		goto b
	}
	p = -1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Z = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	S = Fn6647(m, l0, 1, 3253, b+48, Z)
	a = m.M
	if S < 0 {
		D = u
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 1029 < uint32(c+5) {
		goto h
	}
	f = c<<4 + 20252432
a:
	D = f
g:
	l = D
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto i
	}
	Fn515(m, b)
	a = m.M
i:
	m.G0 = b + 64
	return l
h:
	if 2147483646 < uint32(c+1073741823) {
		goto j
	}
	T = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = V + -1
	Fn2197(m, j)
	a = m.M
	k = j
l:
	y = c >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = c ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(k+z))) = int32(uint32(c)>>30)&2 | z
	f = k
	goto a
j:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto m
	}
	X = Fn4137(m)
	a = m.M
	f = 0
	goto a
k:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		W = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = x + 1
n:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	k = e
	goto l
m:
	A = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = B + 1
o:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	q = d + 12
	r = c ^ A - A
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	C = int32(uint32(r) >> 30)
	if C != 0 {
		q = q + 4
		r = C
		goto p
	}
	f = d
	goto a
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn4244(m, l1, l2, e, l3, 20464796, j, j, e, e, b+24)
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
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = Fn4103(m, t, 16874056, b+16)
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
	n = 20198636
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = Fn4103(m, w, 17017283, b)
	a = m.M
	c = v
	goto a
e:
	f = 20198636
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
	Fn2144(m, d)
	a = m.M
	c = f
	goto a
f:
	n = d
	goto g
}
func Fn6684(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t == 20213584 {
		goto p
	}
	ah = Fn2627(m, t, 20213584)
	a = m.M
	if ah == 0 {
		goto q
	}
p:
	ai = Fn2470(m, c, l1)
	a = m.M
	g = ai
e:
	return g
o:
	h = -1
	i = 0
	d = Fn2624(m, 20213584, i)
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
	if H == 20213584 {
		goto s
	}
	at = Fn2627(m, H, 20213584)
	a = m.M
	if at == 0 {
		goto t
	}
s:
	au = Fn2470(m, b, l1)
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
	Fn2144(m, b)
	a = m.M
	return -1
q:
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u == 20214160 {
		goto v
	}
	aj = Fn2627(m, u, 20214160)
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
	if al != 20214160 {
		goto b
	}
	am = Fn4225(m, c)
	a = m.M
	if am != 0 {
		goto b
	}
	an = Fn4225(m, l1)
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
	aq = Fn2470(m, c, l1)
	a = m.M
	g = aq
	goto e
g:
	Fn4147(m, 16960608, 3121)
	a = m.M
	g = -1
	goto e
u:
	n = l0 + 48
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if T == 20213584 {
		goto w
	}
	aD = Fn2627(m, T, 20213584)
	a = m.M
	if aD == 0 {
		goto x
	}
w:
	aE = Fn2470(m, b, o)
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
	Fn2144(m, b)
	a = m.M
	return -1
t:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I == 20214160 {
		goto z
	}
	av = Fn2627(m, I, 20214160)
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
	if ax != 20214160 {
		goto c
	}
	ay = Fn4225(m, b)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = Fn4225(m, l1)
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
	aC = Fn2470(m, b, l1)
	a = m.M
	l = aC
	goto f
i:
	Fn4147(m, 16960608, 3121)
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
	Fn2144(m, r)
	a = m.M
j:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+57))) = uint8(aN)
	goto n
x:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if U == 20214160 {
		goto A
	}
	aF = Fn2627(m, U, 20214160)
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
	if aH != 20214160 {
		goto d
	}
	aI = Fn4225(m, b)
	a = m.M
	if aI != 0 {
		goto d
	}
	aJ = Fn4225(m, o)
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
	aM = Fn2470(m, b, o)
	a = m.M
	q = aM
	goto h
k:
	Fn4147(m, 16960608, 3121)
	a = m.M
	q = -1
	goto h
}
func Fn6780(m *base.Module) {
	a := m.M
	var z, j, A, B, k, C, D, E, F, d, l, n, o, h, e, G int32
	var p, H, q, I, r, i, b, J, c, K, L, s, f, t, u, v int32
	var N, O, P, w, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, g, x, y int32
	_, _, _, _, _, _, _, _, _, _ = A, C, F, G, N, U, aa, ag, am, as
	z = *(*int32)(unsafe.Add(a, _consts[181]))
	if z == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[181]))
		if j == 0 {
		} else {
			Fn5124(m, j)
			a = m.M
			A = 5660
			B = *(*int32)(unsafe.Add(a, _consts[182]))
			k = 1
			C = Fn5125(m, B, k)
			a = m.M
			D = *(*int32)(unsafe.Add(a, _consts[182]))
			Fn5124(m, D)
			a = m.M
			E = *(*int32)(unsafe.Add(a, _consts[181]))
			F = Fn5125(m, E, k)
			a = m.M
			d = *(*int32)(unsafe.Add(a, _consts[183]))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[183])) = 0
				l = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = n
					if n != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			}
			o = *(*int32)(unsafe.Add(a, _consts[184]))
			if o == 0 {
			} else {
				Fn2365(m, o)
				a = m.M
				*(*int32)(unsafe.Add(a, _consts[184])) = 0
			}
		}
		h = *(*int32)(unsafe.Add(a, _consts[181]))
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
			Fn4611(m, h)
			a = m.M
		}
		H = *(*int32)(unsafe.Add(a, _consts[181]))
		Fn2361(m, H)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[181])) = 0
	}
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	if q == 0 {
	} else {
		Fn2361(m, q)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[182])) = 0
	}
	I = *(*int32)(unsafe.Add(a, _consts[185]))
	if I == 0 {
	} else {
		r = 0
		i = r
		b = r
		for {
			J = *(*int32)(unsafe.Add(a, _consts[185]))
			c = J + i
			K = *(*int32)(unsafe.Add(a, uint32(c)))
			if K == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				L = *(*int32)(unsafe.Add(a, uint32(c+20)))
				if uint32(b) < 65 {
					switch b + -9 {
					case 0, 10:
						*(*int32)(unsafe.Add(a, _consts[170])) = 28
					default:
						*(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[186]))) = L
					}
				} else {
					*(*int32)(unsafe.Add(a, _consts[170])) = 28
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
							Fn2144(m, f)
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
		O = *(*int32)(unsafe.Add(a, _consts[185]))
		Fn2365(m, O)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[185])) = 0
	}
	P = *(*int32)(unsafe.Add(a, _consts[187]))
	if P == 0 {
	} else {
		w = 0
		*(*int32)(unsafe.Add(a, _consts[187])) = w
		Q = *(*int32)(unsafe.Add(a, _consts[188]))
		if Q == w {
		} else {
			R = 0
			*(*int32)(unsafe.Add(a, _consts[188])) = R
			S = *(*int32)(unsafe.Add(a, _consts[189]))
			T = *(*int32)(unsafe.Add(a, _consts[190]))
			U = Fn8062(m, S, T)
			a = m.M
		}
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[191]))
		if W == V {
		} else {
			X = 0
			*(*int32)(unsafe.Add(a, _consts[191])) = X
			Y = *(*int32)(unsafe.Add(a, _consts[192]))
			Z = *(*int32)(unsafe.Add(a, _consts[193]))
			aa = Fn8062(m, Y, Z)
			a = m.M
		}
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[194]))
		if ac == ab {
		} else {
			ad = 0
			*(*int32)(unsafe.Add(a, _consts[194])) = ad
			ae = *(*int32)(unsafe.Add(a, _consts[195]))
			af = *(*int32)(unsafe.Add(a, _consts[196]))
			ag = Fn8062(m, ae, af)
			a = m.M
		}
		ah = 0
		ai = *(*int32)(unsafe.Add(a, _consts[197]))
		if ai == ah {
		} else {
			aj = 0
			*(*int32)(unsafe.Add(a, _consts[197])) = aj
			ak = *(*int32)(unsafe.Add(a, _consts[198]))
			al = *(*int32)(unsafe.Add(a, _consts[199]))
			am = Fn8062(m, ak, al)
			a = m.M
		}
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[200]))
		if ao == an {
		} else {
			ap = 0
			*(*int32)(unsafe.Add(a, _consts[200])) = ap
			aq = *(*int32)(unsafe.Add(a, _consts[201]))
			ar = *(*int32)(unsafe.Add(a, _consts[202]))
			as = Fn8062(m, aq, ar)
			a = m.M
		}
	}
	g = *(*int32)(unsafe.Add(a, _consts[203]))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[203])) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	return
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn524(m, l1, l0, h)
	a = m.M
	if j != 20199428 {
		b = j
		goto f
	}
	I = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = l
	if l != 0 {
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
d:
	n = 4
	J = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	o = 12
	K = *(*int32)(unsafe.Add(a, uint32(J+o)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	N = *(*int32)(unsafe.Add(a, uint32(L+o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17039941
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn4103(m, O, 17045799, c)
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
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = *(*int32)(unsafe.Add(a, uint32(V+12)))
	s = Fn12692(m, r, 46)
	a = m.M
	if s != 0 {
		goto j
	}
	t = r
k:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int32)(unsafe.Add(a, uint32(W+12)))
	v = Fn12692(m, u, 46)
	a = m.M
	if v != 0 {
		goto l
	}
	w = u
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	X = Fn4103(m, U, 16850735, e)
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
	Fn2144(m, b)
	a = m.M
	g = d
	goto a
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = Fn1671(m, Y)
	a = m.M
	if i != -1 {
		goto c
	}
	Z = Fn4117(m)
	a = m.M
	if Z == 0 {
		goto c
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = Fn4122(m, ab)
	a = m.M
	if ac == aa {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, ad, 16803474)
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
	A = Fn1653(m, ag, f+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, aj, 16900847)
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
func Fn6898(m *base.Module, l0 int32) {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	r = Fn2659(m, b, 74)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, l)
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
	Fn4764(m, o)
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
	aE = Fn12435(m, h, G, H)
	a = m.M
	I = aE
p:
	r = I
g:
	if o != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = Fn6806(m, v)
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
	az = Fn12685(m, e+16)
	a = m.M
	if ay == az {
		goto t
	}
	B = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, aA, 16912549)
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
	Fn2144(m, e)
	a = m.M
	g = 0
	goto b
r:
	an = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	if ao == an {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	ar = Fn3092(m, d, ap, aq)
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
	Fn2144(m, d)
	a = m.M
i:
	if i != 0 {
		e = i
		goto s
	}
	g = 0
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	if y != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
		at = Fn3093(m, d, y, as)
		a = m.M
		i = at
		goto h
	}
	au = Fn4789(m, f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(au+76)))
	aw = Fn3094(m, av)
	a = m.M
	ax = Fn3090(m, d, aw, 0)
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
	K = Fn12405(m, h, p+12, 20539868, 20539872, 1)
	a = m.M
	L = -1
	if K != L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = 44
	N = L
x:
	m.G0 = p + 16
	r = N
	goto g
o:
	aF = Fn12388(m, F, h, G, H)
	a = m.M
	I = aF
	goto p
v:
	O = 16
	aK = m.G0
	q = aK - O
	m.G0 = q
	P = Fn12405(m, h, q+12, 20539868, 20539872, 1)
	a = m.M
	Q = -1
	if P != Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = 44
	R = Q
z:
	m.G0 = q + 16
	r = R
	goto g
w:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[208]))
	aJ = Fn12388(m, K, aI, b+J, aH)
	a = m.M
	N = aJ
	goto x
y:
	aL = *(*int32)(unsafe.Add(a, _consts[208]))
	aM = Fn12388(m, P, aL, b+O, 1)
	a = m.M
	R = aM
	goto z
A:
	aN = *(*int32)(unsafe.Add(a, _consts[170]))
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
	Fn2144(m, s)
	a = m.M
j:
	if r == 0 {
		goto B
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[171]))
	aP = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aQ = Fn4139(m, aO, aP, U)
	a = m.M
	t = U
	goto f
q:
	Fn4781(m, o)
	a = m.M
	goto A
B:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = 16
	aR = *(*int32)(unsafe.Add(a, uint32(j+V)))
	c = Fn2539(m, aR)
	a = m.M
	if c == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+40)))
	W = Fn1648(m, aS)
	a = m.M
	if W == 0 {
		goto a
	}
	X = 0
	Fn2540(m, c, X, W)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	Y = Fn1650(m, a4)
	a = m.M
	if Y == X {
		goto a
	}
	Fn2540(m, c, 1, Y)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b+V)))
	Z = Fn1650(m, a5)
	a = m.M
	if Z == 0 {
		goto a
	}
	Fn2540(m, c, 2, Z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aa = Fn1648(m, aT)
	a = m.M
	if aa == 0 {
		goto a
	}
	Fn2540(m, c, 3, aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ab = Fn6804(m, aU)
	a = m.M
	if ab == 0 {
		goto a
	}
	Fn2540(m, c, 4, ab)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b+48)))
	ac = Fn6805(m, aV)
	a = m.M
	if ac == 0 {
		goto a
	}
	Fn2540(m, c, 5, ac)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(b+64)))
	ad = Fn1669(m, a6)
	a = m.M
	if ad == 0 {
		goto a
	}
	Fn2540(m, c, 6, ad)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b+128)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+112)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+88)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aZ = Fn6888(m, j, c, 7, 10, 13, a7, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	a0 = Fn6888(m, j, c, 8, 11, 14, a8, aX)
	a = m.M
	if a0 < 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b+120)))
	a1 = Fn6888(m, j, c, 9, 12, 15, a9, aW)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ae = Fn1648(m, a2)
	a = m.M
	if ae == 0 {
		goto a
	}
	Fn2540(m, c, 16, ae)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	af = Fn1648(m, a3)
	a = m.M
	if af == 0 {
		goto a
	}
	Fn2540(m, c, 17, af)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b+56)))
	ag = Fn1650(m, ba)
	a = m.M
	if ag == 0 {
		goto a
	}
	Fn2540(m, c, 18, ag)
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
	Fn2144(m, c)
	a = m.M
	goto c
}
func Fn6991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, B, l, n, C, D, E, o, F, ah, G, p, q, j, ai, r int32
	var c, aj, d, H, ak, I, J, K, al, L, am, an, ao, ap, aq, e int32
	var N, O, s, P, Q, R, t, u, S, T, U, v, V, ar, W, w int32
	var x, y, b, g, X, Y, z, A, Z, aa, ab, ac, ad, ae, f, h int32
	var af, ag, i int32
	_ = aq
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20474960 {
		goto m
	}
	B = 20474960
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
	c = Fn6983(m, l0)
	a = m.M
	if c == r {
		i = r
		goto b
	}
	aj = m.G0
	d = aj - 16
	m.G0 = d
	H = Fn524(m, c, l1, 116)
	a = m.M
	if H != 20199428 {
		e = H
		goto r
	}
	ak = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, _consts[8])) = J
	if J != 0 {
		goto h
	}
	Fn2144(m, 20199428)
	a = m.M
h:
	K = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = 12
	am = *(*int32)(unsafe.Add(a, uint32(al+L)))
	an = *(*int32)(unsafe.Add(a, uint32(c+K)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+L)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = Fn4103(m, ap, 17045799, d)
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
	Fn2144(m, c)
	a = m.M
i:
	if e == 0 {
		i = r
		goto b
	}
	s = Fn6980(m, e, 20474960)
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
	Fn2144(m, e)
	a = m.M
	h = s
c:
	if h != 20199428 {
		i = h
		goto b
	}
g:
	af = 20199428
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < ag {
		i = af
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ag + 1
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
	if j == 20474960 {
		goto v
	}
	R = 20474960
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
	b = Fn6983(m, l0)
	a = m.M
	if b == y {
		f = y
		goto a
	}
	g = Fn6983(m, l1)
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
	Fn2144(m, ad)
	a = m.M
	f = ae
	goto a
z:
	A = Fn534(m, b, g)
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
	Fn2144(m, b)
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
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn4245(m, 16920742, l2, s, s)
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 20198636 {
		goto g
	}
	t = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16920742
	P = Fn4103(m, L, 16847981, e)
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
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 20198636 {
		goto j
	}
	v = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16920742
	W = Fn4103(m, T, 16847981, f)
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
	h = Fn4396(m, 20283492)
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
	ab = Fn2179(m, l, b+12, 20283524, b+8)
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
	Fn2144(m, i)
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
	Fn2144(m, n)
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
	Fn2144(m, h)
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
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, l, aa, 16920368)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn875(m, l, ae&B, i&B, d)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn4245(m, 16920742, l2, s, s)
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 20198636 {
		goto g
	}
	t = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16920742
	P = Fn4103(m, L, 16847981, e)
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
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 20198636 {
		goto j
	}
	v = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16920742
	W = Fn4103(m, T, 16847981, f)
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
	h = Fn4396(m, 20283492)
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
	ab = Fn2179(m, l, b+12, 20283616, b+8)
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
	Fn2144(m, i)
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
	Fn2144(m, n)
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
	Fn2144(m, h)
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
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, l, aa, 16920368)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn875(m, l, ae&B, i&B, d)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7076(m *base.Module, l0 int32) int32 {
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
	g = 20198636
f:
	h = 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = Fn6954(m, E<<(uint(h)%32)|D, C, B, A, z, y, w<<(uint(h)%32)|x<<16|v, g, base.B2i32(H == 0), I)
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
	f = 20198636
i:
	i = 16796775
	L = m.G0
	d = L - 48
	m.G0 = d
	j = 20198636
	if f == j {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	b = Fn869(m, f, i, 16985065, d+32)
	a = m.M
	if b != 20198636 {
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
	Fn2144(m, e)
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
	if k == 20474960 {
		goto k
	}
	N = Fn2627(m, k, 20474960)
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
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	q = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = Fn4103(m, U, 17044639, d+16)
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
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = Fn4103(m, Q, 16980265, d)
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
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = Fn4245(m, 16920742, l2, s, s)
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 20198636 {
		goto g
	}
	t = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16920742
	P = Fn4103(m, L, 16847981, e)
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
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 20198636 {
		goto j
	}
	v = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(f))) = 16920742
	W = Fn4103(m, T, 16847981, f)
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
	h = Fn4396(m, 20283492)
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
	ab = Fn2179(m, l, b+12, 20283568, b+8)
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
	Fn2144(m, i)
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
	Fn2144(m, n)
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
	Fn2144(m, h)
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
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, l, aa, 16920368)
	a = m.M
	c = Z
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	B = -2
	r = Fn875(m, l, ae&B, i&B, d)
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
	Fn2144(m, o)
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
	Fn2144(m, p)
	a = m.M
	c = r
	goto a
}
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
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
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = -1
	g = d + l
	x = base.I32_div_s(g, int32(4))
	y = base.I32_div_s(g, int32(-100))
	z = base.I32_div_s(g, int32(400))
	A = base.I32_rem_s(d*365+(i+x)+y+z+f+-359, int32(7))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	n = c + 12
	Fn2994(m, n)
	a = m.M
	D = Fn3065(m, n, 16956327, b)
	a = m.M
	if l < D {
		E = Fn3011(m, c+12)
		a = m.M
		o = E
	} else {
		Fn2998(m, c+12)
		a = m.M
		o = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return o
}
func Fn7305(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, e, f, d, x, g, h, i, j, y, k, z, l, A int32
	var B, n, o, C, p, b, q, r, c, D, s, t int32
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+13))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		Fn2149(m, l0)
		a = m.M
		e = 0
	} else {
		w = Fn2150(m, l0)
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
			Fn2365(m, o)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(n))) = 0
		}
		C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if C == 0 {
		} else {
			Fn3367(m, l0)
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
					Fn2144(m, b)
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
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn516(m, l1, b, 1)
	a = m.M
	if -1 < D {
		goto d
	}
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 20198636 {
		goto e
	}
	r = 16920033
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16800617
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16875505
	I = Fn4103(m, F, 16847981, d)
	a = m.M
	m.G0 = d + 16
	l = q
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto g
	}
	Fn515(m, b)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, K, 17015398)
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
	l = 20252432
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
	g = c<<4 + 20252432
a:
	l = g
	goto b
j:
	if 2147483646 < uint32(c+1073741823) {
		goto k
	}
	P = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if j == P {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = R + -1
	Fn2197(m, j)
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
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	T = Fn4137(m)
	a = m.M
	g = 0
	goto a
l:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		S = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = w + 1
o:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto m
n:
	z = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = A + 1
p:
	Fn2197(m, e)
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
func Fn7445(m *base.Module, l0 int32) {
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7543(m *base.Module, l0 int32) {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = Fn4244(m, g, k, l2, c, 20491160, l, l, c, c, f+8)
	a = m.M
	if n == c {
		i = c
		goto c
	}
	h = n
f:
	u = *(*int32)(unsafe.Add(a, uint32(h+4)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn571(m, v)
	a = m.M
	if d == 0 {
		goto a
	}
	b = Fn571(m, u)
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
	Fn2144(m, d)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, c, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, d, u, O, P, Q, R int32
	var S, e, v, w, T, k, U, b, V, f, x, y, z int32
	_, _ = I, S
	l = 20489836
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
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16923199, c)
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
	T = Fn4245(m, 16915376, v, w, w)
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
	if O == 20190240 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16915376
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4103(m, R, 16806929, d)
	a = m.M
	e = Q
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
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn7622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, c, B, g, C, n, o, h, p, q, D, i, E, r, F int32
	var G, H, I, j, J, s, t, K, L, N, d, u, O, P, Q, R int32
	var S, e, v, w, T, k, U, b, V, f, x, y, z int32
	_, _ = I, S
	l = 20489836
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
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16923199, c)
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
	T = Fn4245(m, 16874806, v, w, w)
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
	if O == 20190240 {
		goto k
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16874806
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	S = Fn4103(m, R, 16806929, d)
	a = m.M
	e = Q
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
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn7655(m *base.Module, l0 int32) {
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
		Fn3367(m, l0)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, i, I, j, c, q, d, r, J, K, L, b, N, O, P, e int32
	var Q, s, t, u, v, R, k, l, w, S, f, x, y, T, z, g int32
	var A, B, n, U, C, V, D, o, W, h, X, E, F, Y, Z, aa int32
	var ab, G, ac, ad, p int32
	_ = ab
	H = m.G0
	i = H - 16
	m.G0 = i
	if l4 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j = I + l3
b:
	c = 0
	q = Fn4244(m, l2, l3, c, l4, 20494348, 2, 3, c, c, i+4)
	a = m.M
	if q == c {
		p = c
		goto c
	}
	d = q
	r = j
i:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 2 {
		goto j
	}
	o = 0
d:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if X&2 != 0 {
		goto k
	}
	F = 16917258
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4103(m, aa, F, h)
	a = m.M
	G = Z
m:
	m.G0 = h + 16
	ac = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = Fn7672(m, ac, l0, K, J, o, 1)
	a = m.M
	p = ad
c:
	m.G0 = i + 16
	return p
h:
	if l2 == 0 {
		j = l3
		goto b
	}
	if l3&-2 != 2 {
		j = l3
		goto b
	}
	d = l2
	r = l3
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = Fn507(m, L)
	a = m.M
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	z = -1
p:
	g = z
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if g != -1 {
		o = g
		goto d
	}
n:
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if C == n {
		D = n
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = V
q:
	if D != 0 {
		p = n
		goto c
	}
	o = -1
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, P, 16951298)
		a = m.M
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = Q * (1 - e&3)
		goto f
	}
	s = 3
	t = int32(uint32(e) >> (uint(s) % 32))
	u = e & s
	v = t<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(v+8)))
	k = R
	l = v + 4
	w = t + -1
r:
	if 3 < uint32(k) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	f = S | k<<30
	x = w + -1
	if 0 < x {
		k = f
		l = l + -4
		w = x
		goto r
	}
	if f < 0 {
		goto s
	}
	g = f * (1 - u)
	goto f
a:
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, T, 16803312)
	a = m.M
	goto e
s:
	if uint32(u) < 2 {
		goto a
	}
	y = -2147483648
	if f == y {
		z = y
		goto p
	}
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if E != 0 {
		G = E
		goto m
	}
	F = 16923433
	goto l
}
func Fn7705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = Fn4244(m, l1, l2, g, l3, 20495196, g, 1, g, g, t+12)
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
		j = 20198636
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
	c = 20309452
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
	if N == 20198636 {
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
	Fn2144(m, c)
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
		Fn4147(m, 16960884, 40)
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
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if p == ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27]))) = af + -1
	Fn2197(m, p)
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
	E = Fn4137(m)
	a = m.M
	if E != 0 {
		k = E
		goto t
	}
	goto h
g:
	D = Fn4222(m, 20216096, d)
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
	R = Fn7645(m, N, b+60, b+56, b+52, b+8)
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
	if am != 20154224 {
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
	Fn515(m, b+8)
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
	ap = Fn740(m, R+l, r-l)
	a = m.M
	s = ap
	goto i
A:
	ao = Fn3181(m, e, l, r)
	a = m.M
	f = ao
	goto b
}
func Fn7731(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, g, C, h, n, D, E, o, F, e, G, p, q, r, d int32
	var c, H, s, I, i, t, u, J, j, v, K, k, w, x, y, z int32
	var L, f, N, A, O, P, Q, R, S, T, U, V int32
	var B int64
	_, _, _, _, _, _, _, _, _, _, _, _ = C, D, E, F, G, H, J, K, L, N, T, V
	b = Fn2359(m, 1, 48)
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
	h = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if h != 0 {
		goto f
	}
	n = g
g:
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(n)
	if h == 0 {
		goto h
	}
	D = Fn4595(m, 20243960, -1, 0)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 20244212
	E = 1176
	o = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	F = 920
	e = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	G = base.B2i32(e == 1)
	if e == 1 {
		goto i
	}
	p = e
j:
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(p)
	if e == 1 {
		goto a
	}
	q = 20243960
	r = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if r&1 == 0 {
		goto b
	}
	d = r
k:
	if d&2 == 0 {
		goto l
	}
	Fn4674(m, q, 1904, q)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if j != 0 {
		goto o
	}
	v = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(v)
	if j == 0 {
		goto q
	}
	K = Fn4595(m, 20243960, -1, 0)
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
	f = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	N = base.B2i32(f == 1)
	if f == 1 {
		goto s
	}
	A = f
t:
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(A)
	if f == 1 {
		goto u
	}
	Fn4611(m, 20243960)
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
	R = Fn5113(m, Q)
	a = m.M
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[165]))
	T = Fn12646(m, 17055761, 39, 1, S)
	a = m.M
c:
	Fn2361(m, b)
	a = m.M
n:
	return 0
e:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = Fn1132(m, U)
	a = m.M
	return 0
f:
	n = h
	goto g
i:
	p = 0
	goto j
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto b
l:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	H = base.B2i32(c == d&255)
	if c == d&255 {
		goto w
	}
	s = c
x:
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(s)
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
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, C, i, b, p, j, k, q, r, l, s, t, D, n, u int32
	var f, v, E, F, G, H, I, g, w, x, o, J, y, K, z, A int32
	var c int32
	var h, e, L, N, O int64
	B = m.G0
	d = B - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = C + l2
c:
	b = 0
	p = Fn4244(m, l1, l2, b, l3, 20496672, b, 2, b, b, d)
	a = m.M
	if p == b {
		c = b
		goto a
	}
	j = p
	k = i
h:
	if k != 0 {
		goto i
	}
	s = 1
j:
	n = 0
	u = s
k:
	f = d + 8
	v = -1
	h = Fn4869(m, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	E = Fn4872(m, f, n, 3)
	a = m.M
	if E < 0 {
		g = v
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, F, 16893194)
	a = m.M
d:
	g = -1
b:
	w = g
o:
	if 0 <= w {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = D
	u = t
	goto k
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		t = 1
		goto e
	}
	r = 0
	l = Fn2163(m, q)
	a = m.M
	if l < r {
		c = r
		goto a
	}
	if k != 1 {
		t = l
		goto e
	}
	s = l
	goto j
p:
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = Fn4595(m, l0+8, O, 11)
	a = m.M
	switch x {
	case 0:
		goto q
	default:
	case 2:
		c = 0
		goto a
	}
r:
	if x == 1 {
		goto s
	}
	A = 20150632
t:
	c = A
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	H = 0
	L = Fn4876(m, e, 3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, _consts[214]))
	if L <= N {
		g = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, I, 16928991)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, G, 16872256)
	a = m.M
	goto d
q:
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if y == o {
		z = o
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = K
u:
	if z != 0 {
		c = o
		goto a
	}
	goto r
s:
	A = 20150616
	goto t
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, C, i, b, p, j, k, q, r, l, s, t, D, n, u int32
	var f, v, E, F, G, H, I, g, w, x, o, J, y, K, z, A int32
	var c int32
	var h, e, L, N, O int64
	B = m.G0
	d = B - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = C + l2
c:
	b = 0
	p = Fn4244(m, l1, l2, b, l3, 20496748, b, 2, b, b, d)
	a = m.M
	if p == b {
		c = b
		goto a
	}
	j = p
	k = i
h:
	if k != 0 {
		goto i
	}
	s = 1
j:
	n = 0
	u = s
k:
	f = d + 8
	v = -1
	h = Fn4869(m, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	E = Fn4872(m, f, n, 3)
	a = m.M
	if E < 0 {
		g = v
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, F, 16893194)
	a = m.M
d:
	g = -1
b:
	w = g
o:
	if 0 <= w {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = D
	u = t
	goto k
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		t = 1
		goto e
	}
	r = 0
	l = Fn2163(m, q)
	a = m.M
	if l < r {
		c = r
		goto a
	}
	if k != 1 {
		t = l
		goto e
	}
	s = l
	goto j
p:
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = Fn4595(m, l0+8, O, 11)
	a = m.M
	switch x {
	case 0:
		goto q
	default:
	case 2:
		c = 0
		goto a
	}
r:
	if x == 1 {
		goto s
	}
	A = 20150632
t:
	c = A
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	H = 0
	L = Fn4876(m, e, 3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, _consts[214]))
	if L <= N {
		g = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, I, 16928991)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, G, 16872256)
	a = m.M
	goto d
q:
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if y == o {
		z = o
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = K
u:
	if z != 0 {
		c = o
		goto a
	}
	goto r
s:
	A = 20150616
	goto t
}
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, H, i, b, q, j, k, r, s, l, t, u, I, n, v int32
	var f, w, J, K, L, N, O, g, x, y, P, z, A, B, o, p int32
	var Q, C, R, D, E, c int32
	var h, e, S, T, U, F, V int64
	G = m.G0
	d = G - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = H + l2
c:
	b = 0
	q = Fn4244(m, l1, l2, b, l3, 20497056, b, 2, b, b, d)
	a = m.M
	if q == b {
		c = b
		goto a
	}
	j = q
	k = i
h:
	if k != 0 {
		goto i
	}
	t = 1
j:
	n = 0
	v = t
k:
	f = d + 8
	w = -1
	h = Fn4869(m, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	J = Fn4872(m, f, n, 3)
	a = m.M
	if J < 0 {
		g = w
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, K, 16893194)
	a = m.M
d:
	g = -1
b:
	x = g
o:
	if 0 <= x {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = I
	v = u
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		u = 1
		goto e
	}
	s = 0
	l = Fn2163(m, r)
	a = m.M
	if l < s {
		c = s
		goto a
	}
	if k != 1 {
		u = l
		goto e
	}
	t = l
	goto j
p:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = Fn5114(m)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if F != V {
		goto q
	}
	y = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = P + z
	o = z
r:
	switch o {
	case 0:
		goto s
	default:
	case 2:
		c = 0
		goto a
	}
t:
	if o == 1 {
		goto u
	}
	E = 20150632
v:
	c = E
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	N = 0
	S = Fn4876(m, e, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, _consts[214]))
	if S <= T {
		g = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, O, 16928991)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	x = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, L, 16872256)
	a = m.M
	goto d
s:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if C == p {
		D = p
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = R
w:
	if D != 0 {
		c = p
		goto a
	}
	goto t
q:
	A = Fn4595(m, l0+8, U, 11)
	a = m.M
	if A != 1 {
		B = A
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = F
	B = 1
x:
	o = B
	goto r
u:
	E = 20150616
	goto v
}
func Fn7843(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn2167(m, l1, 20282204)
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
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, at, 16917519)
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
	Fn2144(m, e)
	a = m.M
	i = an
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = 0
	b = Fn2624(m, 20213584, p)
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
	au = Fn2452(m, b, y)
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
	Fn2144(m, b)
	a = m.M
	J = 0
l:
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	r = 0
	c = Fn2624(m, 20213584, r)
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
	ax = Fn2452(m, c, K)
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
	Fn2144(m, c)
	a = m.M
	W = 0
m:
	X = *(*int32)(unsafe.Add(a, uint32(e+16)))
	t = 0
	d = Fn2624(m, 20213584, t)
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
	aA = Fn2452(m, d, X)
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
	Fn2144(m, d)
	a = m.M
	ai = 0
n:
	aj = 16
	aH = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(g+aj))) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	ak = 16987192
	v = 0
	aD = m.G0
	f = aD - aj
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	n = Fn4648(m, ak, v)
	a = m.M
	if n < v {
		h = v
		goto e
	}
	if n != 0 {
		goto o
	}
	h = 20198636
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
		aF = Fn4649(m, f+8, f+4)
		a = m.M
		h = aF
		goto e
	}
	aG = Fn4650(m, f+8, f+4, 0, n)
	a = m.M
	h = aG
	goto e
}
func Fn7927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4244(m, l1, l2, c, l3, 20501440, f, f, c, c, b+24)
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
	s = Fn1653(m, q, d+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == 0 {
		i = s
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, u, 16791302)
	a = m.M
	i = -1
d:
	m.G0 = d + 16
	if i == -1 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if j == 20157512 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4103(m, w, 17045361, b+16)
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
	if o == 20157512 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4103(m, E, 17045361, b)
	a = m.M
	goto a
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = Fn4103(m, z, 16945527, y)
	a = m.M
	goto a
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn4103(m, H, 16945527, G)
	a = m.M
	goto a
}
func Fn8006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if ar == 20190240 {
		goto k
	}
	Fn4147(m, 16961155, 2949)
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
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aA, 16924280)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 16865100
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4103(m, au, 16806929, j)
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
	b = Fn4221(m, U, (int32(uint32(x)>>14)&1+base.B2i32(x&24 != Q))<<3)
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
	Fn2197(m, b)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if aQ&4 == 0 {
		goto h
	}
	Fn1893(m, b, d)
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
	aB = Fn4245(m, 16865100, h, D, D)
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
	if aR != 20189268 {
		goto a
	}
	if g != 0 {
		goto u
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, q)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 4331
	r = b + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0 == 0 {
		goto x
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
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
		aU = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aU, 16951298)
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
	Fn4116(m, aY, 16803312)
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
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8126(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aU = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[217]))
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
	Fn8124(m, b, av, int32(uint32(q)>>(uint(au)%32)))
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
	Fn8124(m, b, h, int32(uint32(r+l+9)>>6))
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
func Fn8136(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, c, h, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = 8
	f = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	g = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	c = 16
	h = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	k = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = -16711936
	*(*int32)(unsafe.Add(b, uint32(l1))) = int32(uint32((l^base.I32_rotr(l, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(l, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = int32(uint32((k^base.I32_rotr(k, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(k, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = int32(uint32((j^base.I32_rotr(j, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(j, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = int32(uint32((i^base.I32_rotr(i, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(i, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = int32(uint32((h^base.I32_rotr(h, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(h, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = int32(uint32((g^base.I32_rotr(g, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(g, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = int32(uint32((f^base.I32_rotr(f, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(f, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = int32(uint32((e^base.I32_rotr(e, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(e, a)
	return
}
func Fn8174(m *base.Module, l0 int32) int32 {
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[218]))))
	o = 1
	if h != 0 {
		goto g
	}
	f = 0
d:
	b = Fn12723(m, f)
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[218]))))
	if r == 0 {
		goto h
	}
	base.MemoryCopy(m, b, v, r)
h:
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	c = Fn12723(m, i)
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
	d = Fn12723(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961452
	z = *(*int32)(unsafe.Add(a, _consts[165]))
	A = m.G0
	s = 16
	k = A - s
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	B = Fn12717(m, z, 17055801, e)
	a = m.M
	m.G0 = k + s
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 253)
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
	Fn12726(m, b)
	a = m.M
	j = l
	goto e
i:
	Fn12726(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn8200(m, b, b+64, l5, l4, l3, l2)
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
func Fn8299(m *base.Module, l0 int32) int32 {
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
	G = Fn12342(m, 0, 1000, e+8)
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
	g = 16988212
	Fn12408(m)
	a = m.M
	s = Fn12678(m, g, 61)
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
	*(*int32)(unsafe.Add(a, _consts[170])) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	w = b + 32
	N = m.G0
	c = N - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn12665(m, c, 0)
	a = m.M
	ab = Fn12667(m, c, 10, 1, 4294967295)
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
	R = *(*int32)(unsafe.Add(a, _consts[170]))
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
	*(*int32)(unsafe.Add(a, _consts[170])) = T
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
	Z = Fn8254(m, l0, 19567712)
	a = m.M
	y = Z
j:
	m.G0 = b + 48
	return y
f:
	h = 0
	j = s - g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[219]))))
	if I != 0 {
		f = h
		goto b
	}
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[220]))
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
	K = Fn12687(m, g, l, j)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038379
	U = *(*int32)(unsafe.Add(a, _consts[165]))
	V = m.G0
	q = V - p
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	W = Fn12717(m, U, 17058339, b)
	a = m.M
	m.G0 = q + p
	goto a
	goto a
}
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, l, n, o, h, i, j, e, p, q, k, d, f, c int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(1 <= l2-l1) {
		return -1
	}
	g = l0 + 72
	a = l1
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g+l))))
	switch n + -3 {
	case 0:
		goto d
	default:
	case 2:
		d = 2
		goto b
	case 3:
		goto e
	case 4:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 27:
		goto i
	}
	d = 1
b:
	f = a + d
	if 0 < l2-f {
		a = f
		goto c
	}
	c = f
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	return 6
g:
	if a != l1 {
		c = a
		goto a
	}
	j = 1
	e = l1 + j
	if j <= l2-e {
		goto j
	}
	return -3
h:
	if a != l1 {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l1 + 1
	return 7
i:
	if a != l1 {
		c = a
		goto a
	}
	h = Fn8447(m, l0, l1+1, l2, l3)
	b = m.M
	if h == 22 {
		goto k
	}
	i = h
l:
	return i
d:
	if a != l1 {
		c = a
		goto a
	}
	o = Fn8452(m, l0, l1+1, l2, l3)
	b = m.M
	return o
f:
	d = 4
	goto b
e:
	d = 3
	goto b
k:
	i = 0
	goto l
j:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+p))))
	if q == 10 {
		goto m
	}
	k = e
n:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	return 7
m:
	k = l1 + 2
	goto n
}
func Fn8506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, p, e, q, r, f, s, t, g, u, v, h, w, x, i int32
	var y, j, z, k, l, b, c, n int32
	_ = z
	if l1-l0 < 12 {
		n = -1
	} else {
		d = 0
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
		if o != 0 {
			b = l0
			c = d
		} else {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if p != 67 {
				b = l0
				c = d
			} else {
				e = l0 + 2
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
				if q == 0 {
					r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					if r == 68 {
						f = l0 + 4
						s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
						if s == 0 {
							t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
							if t == 65 {
								g = l0 + 6
								u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
								if u == 0 {
									v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
									if v == 84 {
										h = l0 + 8
										w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
										if w == 0 {
											x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
											if x == 65 {
												i = l0 + 10
												y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
												if y == 0 {
													j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
													z = base.B2i32(j == 91)
													if j == 91 {
														k = 8
													} else {
														k = 0
													}
													if j == 91 {
														l = l0 + 12
													} else {
														l = i
													}
													b = l
													c = k
												} else {
													b = i
													c = d
												}
											} else {
												b = h
												c = d
											}
										} else {
											b = h
											c = d
										}
									} else {
										b = g
										c = d
									}
								} else {
									b = g
									c = d
								}
							} else {
								b = f
								c = d
							}
						} else {
							b = f
							c = d
						}
					} else {
						b = e
						c = d
					}
				} else {
					b = e
					c = d
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		n = c
	}
	return n
}
func Fn8604(m *base.Module, l0 int32) {
	a := m.M
	var l, e, n, f, H, o, p, I, J, K, q, L, N, g, O, P int32
	var Q, R, d, h, r, S, s, t, u, v, w, x, T, i, j, y int32
	var z, A, U, B, c, C, D, E, F, G, V, W, X, k, Y, b int32
	_, _ = S, V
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
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	q = K + 3824
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + -1
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N & 1
e:
	g = *(*int32)(unsafe.Add(a, _consts[221]))
	if g <= -1 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = g + 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if P == O {
		goto g
	}
	Q = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if h == 1 {
		goto h
	}
	r = h
i:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(r)
	if h != 1 {
		goto a
	}
	S = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(s)
	if s == t {
		goto j
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[225]))
	if v == u {
		goto k
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[226]))
	T = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = w
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(w)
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
	B = *(*int32)(unsafe.Add(a, _consts[223]))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = B + 1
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
	F = *(*int32)(unsafe.Add(a, _consts[223]))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[223])) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, 20217688)
	a = m.M
d:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = W + -1
	return
o:
	Y = m.G0
	b = Y - 16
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
	X = m.G0
	k = X - 16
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
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(U)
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
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, c, r, Q, d, s, R, S, T, t, u, e, U, v, w, V int32
	var x, W, y, z, X, A, B, C, Y, h, D, E, F, i, j, k int32
	var l, G, H, Z, aa, I, n, ab, ac, ad, ae, f, J, K, af, ag int32
	var ah, ai, o, L, aj, N, b, ak, g, p, O, q int32
	var al, am, an, ao, ap, aq, ar, as int64
	_ = X
	P = m.G0
	c = P - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	r = c + 12
	Q = m.G0
	d = Q - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if s == 20193232 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if R&536870912 != 0 {
		goto b
	}
	S = Fn2627(m, s, 20193232)
	a = m.M
	if S != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	k = -1
e:
	m.G0 = d + 16
	if k < 0 {
		goto h
	}
	if k == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8657(m, l0, l1, l)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
a:
	m.G0 = c + 64
	return
j:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aa + 88
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = Z
	if n == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[228]))
	if ac == 2 {
		goto l
	}
	ad = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ad
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	af = *(*int32)(unsafe.Add(a, _consts[228]))
	if af != 2 {
		goto m
	}
	Fn4273(m, K)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = J
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if ah == ag {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = f + 16
l:
	ai = *(*int32)(unsafe.Add(a, _consts[229]))
	if ab == ai {
		goto j
	}
	o = c + 24
	L = 0
	aj = m.G0
	N = 48
	b = aj - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(L)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ak)
	Fn11411(m, b+36, b+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ao
	m.G0 = b + N
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	q = c + 24
	ap = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	goto a
b:
	T = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if T != 20225472 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if t != -1 {
		C = t
		goto g
	}
o:
	u = Fn2165(m, l3)
	a = m.M
	if u != -1 {
		C = u
		goto g
	}
	e = Fn4125(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if U == v {
		goto p
	}
	Fn4105(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	k = -1
	goto e
g:
	Y = Fn1781(m, l2, l3, C, d+12)
	a = m.M
	if Y != -3 {
		goto q
	}
	i = 0
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	k = j
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if w != 20193232 {
		goto r
	}
	y = 17036955
	z = v
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	X = Fn4103(m, z, y, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
r:
	V = Fn2627(m, w, 20193232)
	a = m.M
	if V != 0 {
		goto t
	}
	x = 17036996
u:
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	y = x
	z = W
	goto s
t:
	x = 17036955
	goto u
q:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		D = 0
		i = D
		j = D
		goto d
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = h
		j = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	i = h
	j = E
	goto d
k:
	g = c + 24
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto v
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11406(m, f+4)
	a = m.M
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(O)
	goto n
}
func Fn8673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, s, b, k, t, u, l, f, v, w, x, y, d, n, o, z int32
	var A, B, C, D, g, p, E, q, c, F, e, h, r, i, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	j = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = Fn597(m, l1, b+8)
	a = m.M
	if k < j {
		goto d
	}
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
a:
	m.G0 = b + 96
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = b + 56
	L = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = T
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	goto a
f:
	e = b + 56
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto g
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = b + 56
	p = 0
	E = m.G0
	q = 48
	c = E - q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(p)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(F)
	Fn11411(m, c+36, c+47)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	m.G0 = c + q
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	l = u + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, _consts[228]))
	if w == 2 {
		goto i
	}
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = x
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 95
	z = *(*int32)(unsafe.Add(a, _consts[228]))
	if z != 2 {
		goto j
	}
	Fn4273(m, o)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = n
	B = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if B == A {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
i:
	C = *(*int32)(unsafe.Add(a, _consts[229]))
	if v != C {
		goto h
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, d+4)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto b
}
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, e, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l1)))
		B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		C = *(*int32)(unsafe.Add(a, uint32(B)+12))
		D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19761160, 16)
		a = m.M
		d = D
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = 8
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19761176, e)
		a = m.M
		p = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		q = Fn8678(m, b+e, 19761184, 6, b+4, 4636)
		a = m.M
		f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		h = f | g
		if f != 1 {
			d = h
		} else {
			if g&1 != 0 {
				d = h
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(q)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
				if r&128 != 0 {
					w = *(*int32)(unsafe.Add(a, uint32(c)))
					x = *(*int32)(unsafe.Add(a, uint32(c)+4))
					y = *(*int32)(unsafe.Add(a, uint32(x)+12))
					z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19774971, 1)
					a = m.M
					d = z
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(c)))
					t = *(*int32)(unsafe.Add(a, uint32(c)+4))
					u = *(*int32)(unsafe.Add(a, uint32(t)+12))
					v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19630533, 2)
					a = m.M
					d = v
				}
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn8746(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, k, l, x, y, n, g, z, A, B, C, e, o, p, D int32
	var E, F, G, h, q, H, r, b, I, f, i, s, j, J, d, t int32
	var u int32
	var K, L, N, O, P, Q, R, S, v int64
	w = m.G0
	c = w - 80
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
c:
	l = Fn571(m, l0)
	a = m.M
	if l != 0 {
		goto d
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = y + 88
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	if g == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, _consts[228]))
	if A == 2 {
		goto f
	}
	B = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = B
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 79
	D = *(*int32)(unsafe.Add(a, _consts[228]))
	if D != 2 {
		goto g
	}
	Fn4273(m, p)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = o
	F = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if F == E {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = e + 16
f:
	G = *(*int32)(unsafe.Add(a, _consts[229]))
	if z == G {
		goto h
	}
	h = c + 40
	q = 0
	H = m.G0
	r = 48
	b = H - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(I)
	Fn11411(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = O
	m.G0 = b + r
i:
	j = c + 40
	P = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	J = m.G0
	d = J - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764736
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	v = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(v)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(v)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19764772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, l0)
	a = m.M
b:
	m.G0 = c + 80
	return l
e:
	f = c + 40
	i = Fn12722(m, 8)
	a = m.M
	if i != 0 {
		goto j
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, e+4)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	goto i
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, c, K, k, b, L, N, h, i, O, P, t, u, l, f, v int32
	var w, x, y, z, n, A, Q, B, R, e, C, o, p, j, q, S int32
	var D, r, s, E, T, F, U, V, d, W, G, H, X, g, I int32
	J = m.G0
	c = J - 48
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	if b != 0 {
		goto e
	}
	e = 20309452
a:
	if e == 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	C = b << 2
	o = C
	p = e + 16
	j = 0
	q = k
h:
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	G = j
j:
	if b != G {
		goto k
	}
g:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if K != H {
		Fn12726(m, k)
		a = m.M
	}
	m.G0 = c + 48
	return
k:
	X = m.G0
	g = X - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	I = 20102848
	Fn9160(m, 0, g+8, I, g+12, I, 19579554, 223, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto a
	}
	if 20 < uint32(b) {
		goto l
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	h = N + b<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if i == L {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = P + -1
	Fn2197(m, i)
	a = m.M
	l = i
m:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	f = l
n:
	v = b << 2
	if v == 0 {
		goto o
	}
	base.MemoryFill(m, f+16, int32(0), v)
o:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	n = f + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	A = f + -4
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | Q&3
	B = w + 3824
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	e = f
	goto a
c:
	e = 0
	goto a
p:
	u = Fn4137(m)
	a = m.M
	if u != 0 {
		f = u
		goto n
	}
	goto c
b:
	t = Fn4222(m, 20216096, b)
	a = m.M
	if t != 0 {
		l = t
		goto m
	}
	goto c
l:
	if 536870907 < uint32(b) {
		goto p
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if s == k+C {
		G = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	F = c + 8
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if U == 2 {
		goto q
	}
	Fn8816(m, F)
	a = m.M
q:
	V = m.G0
	d = V - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 221
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19579444
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	D = 4
	r = j + 1
	s = q + D
	E = o + -4
	if E != 0 {
		o = E
		p = p + D
		j = r
		q = s
		goto h
	}
	goto d
	goto d
}
func Fn8813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, e, d, g, f, h, i, o, j, c, p int32
	var q, r, s, t, u, v, w, x int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if n&64 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[230]))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if d != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = g + 1
d:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 32
	return
e:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 0
	o = m.G0
	j = 48
	c = o - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(i)
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(p)
	Fn11411(m, c+36, c+47)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	m.G0 = c + j
	goto b
	goto b
}
func Fn8826(m *base.Module, l0 int32) {
	a := m.M
	var w, R, e, x, S, j, T, d, U, r, k, V, c, f, s, W int32
	var y, z, X, Y, Z, aa, A, B, t, ab, C, D, ac, ad, ae, af int32
	var l, E, F, ag, ah, ai, g, u, aj, G, H, ak, I, al, am, J int32
	var n, an, ao, ap, aq, h, K, L, ar, as, at, au, o, N, av, O int32
	var b, aw, P, i, p, Q, q, v int32
	var ax, ay, az, aA, aB, aC, aD, aE int64
	_, _, _, _ = Z, af, ai, aj
	w = 0
	R = m.G0
	e = R - 48
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, _consts[231]))
	if x == w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	v = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = e + 48
	return
h:
	S = *(*int32)(unsafe.Add(a, _consts[231]))
	if S != 0 {
		goto d
	}
	j = 16987679
	T = m.G0
	d = T - 48
	m.G0 = d
	U = Fn12685(m, j)
	a = m.M
	r = U + 1
	k = Fn2362(m, r)
	a = m.M
	if k != 0 {
		goto i
	}
	V = Fn4137(m)
	a = m.M
	u = V
j:
	m.G0 = d + 48
	if u == 0 {
		goto d
	}
	aj = 0
	G = *(*int32)(unsafe.Add(a, _consts[231]))
	if G != 0 {
		goto k
	}
	H = u
l:
	*(*int32)(unsafe.Add(a, _consts[231])) = H
d:
	ak = 0
	I = *(*int32)(unsafe.Add(a, _consts[231]))
	if I == ak {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	v = 0
	goto c
i:
	if r == 0 {
		goto n
	}
	base.MemoryCopy(m, k, j, r)
n:
	c = 0
	f = k
o:
	if f == 0 {
		goto p
	}
	s = Fn12677(m, f, 46)
	a = m.M
	if s != 0 {
		goto q
	}
	y = 0
r:
	if c != 0 {
		goto s
	}
	z = Fn4395(m, f)
	a = m.M
	if z != 0 {
		t = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[144]))
	Z = Fn4103(m, Y, 17051649, d+32)
	a = m.M
	g = X
a:
	Fn2365(m, k)
	a = m.M
	u = g
	goto j
p:
	if c == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ab != 20155396 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D == 0 {
		goto b
	}
	ac = Fn12679(m, D, j)
	a = m.M
	if ac == 0 {
		l = C
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[135]))
	af = Fn4103(m, ae, 16946389, d+16)
	a = m.M
	l = ad
u:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		g = l
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		g = l
		goto a
	}
	Fn2144(m, c)
	a = m.M
	g = l
	goto a
v:
	g = 0
	goto a
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(W)
	y = s + 1
	goto r
e:
	if t != 0 {
		c = t
		f = y
		goto o
	}
	goto v
s:
	aa = Fn2166(m, c, f)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	t = aa
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[135]))
	ai = Fn4103(m, ah, 16946389, d)
	a = m.M
	g = ag
	goto a
k:
	H = G
	goto l
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	J = am + 88
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	if n == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[228]))
	if ao == 2 {
		goto x
	}
	ap = 0
	aq = m.G0
	h = aq - 16
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ap
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e + 47
	ar = *(*int32)(unsafe.Add(a, _consts[228]))
	if ar != 2 {
		goto y
	}
	Fn4273(m, L)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = K
	at = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if at == as {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
x:
	au = *(*int32)(unsafe.Add(a, _consts[229]))
	if an == au {
		goto z
	}
	o = e + 8
	N = 0
	av = m.G0
	O = 48
	b = av - O
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(N)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aw)
	Fn11411(m, b+36, b+47)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	m.G0 = b + O
A:
	q = e + 8
	aB = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	v = 1
	goto c
z:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	P = 8
	i = e + P
	p = Fn12722(m, P)
	a = m.M
	if p != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, h+4)
	a = m.M
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Q)
	goto A
}
func Fn8863(m *base.Module, l0 int32) {
	a := m.M
	var v, e, w, j, k, l, n, b, o, f, g, h, p, x, i, q int32
	var y, c, z, A, r, s, d, B, C, t, u int32
	v = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	w = *(*int32)(unsafe.Add(a, _consts[221]))
	if v < w {
		goto g
	}
	Fn8601(m, e)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + -1
	if n != 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	Fn8868(m, b+8)
	a = m.M
	if b == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + -1
	if o != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	Fn8866(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if h == 0 {
		goto e
	}
	p = h << 2 & -8
	if p+h == -17 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn12725(m, x-p+-8)
	a = m.M
e:
	Fn12725(m, f)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if i == 0 {
		goto f
	}
	q = i << 2 & -8
	if q+i == -17 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn12725(m, y-q+-8)
	a = m.M
f:
	Fn12725(m, g)
	a = m.M
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if c == 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[221]))
	if z < A {
		goto j
	}
	Fn8601(m, c)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if d == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[221]))
	if B < C {
		goto k
	}
	Fn8601(m, d)
	a = m.M
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	return
k:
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
}
func Fn8871(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, b, x, y, r int32
	var s, t, u, z int32
	var A, j, B, v, w, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			A = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (A ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -128
						B = *(*int64)(unsafe.Add(a, uint32(h)))
						v = -9187201950435737472
						w = B & v
						if w == v {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = w ^ -9187201950435737472
				}
				b = *(*int32)(unsafe.Add(a, uint32(i-base.I32_wrap_i64(base.I64_ctz(c))<<1&240+-16)))
				x = 0
				y = *(*int32)(unsafe.Add(a, _consts[221]))
				if x < y {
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
				} else {
					Fn8601(m, b)
					a = m.M
				}
				t = l + -1
				if t != 0 {
					l = t
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		u = d << 4
		if u+d == -25 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, z-u+-16)
			a = m.M
		}
	}
	return
}
func Fn8915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, y, ag, g, z, ah, i, A, ai, B, aj, C, D, ak, E int32
	var p, al, am, an, q, v, ao, ap, r, l, aq, ar, c, F, G, j int32
	var k, as, e, H, I, at, au, J, s, K, av, h, aw, w, L, t int32
	var ax, ay, N, az, f, aA, O, d, P, aB, aC, Q, R, x, S, u int32
	var aD, aE, T, U, V, aF, W, n, aG, aH, X, Y, aI, aJ, o, aK int32
	var aL, Z, aa int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, ab, ac, ad, ae, aU, aV int64
	_ = aj
	af = m.G0
	b = af - 80
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn8715(m, y)
	a = m.M
	if ag != 0 {
		goto k
	}
	g = b + 8
	z = 0
	ah = m.G0
	i = ah - 48
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, _consts[231]))
	if A == z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	v = z
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	m.G0 = i + 48
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 1 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(ap)))
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = l + 1
	if l == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
a:
	F = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	G = 8
	j = l0 + G
	k = b + G
	as = m.G0
	e = as - 32
	m.G0 = e
	H = Fn8818(m)
	a = m.M
	Fn8799(m, e+4, k)
	a = m.M
	if H == F {
		goto n
	}
	Fn4821(m, H)
	a = m.M
n:
	I = -1
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[221]))
	J = au + I
	*(*int32)(unsafe.Add(a, _consts[221])) = J
	s = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if s == at {
		goto d
	}
	if 0 < J {
		goto o
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 80
	return
m:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	ar = m.G0
	c = ar - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aq = Fn8714(m, y)
	a = m.M
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto i
l:
	ai = *(*int32)(unsafe.Add(a, _consts[231]))
	if ai != 0 {
		goto j
	}
	B = Fn882(m, 16987679, 1)
	a = m.M
	if B == 0 {
		goto j
	}
	aj = 0
	C = *(*int32)(unsafe.Add(a, _consts[231]))
	if C != 0 {
		goto p
	}
	D = B
q:
	*(*int32)(unsafe.Add(a, _consts[231])) = D
j:
	ak = 0
	E = *(*int32)(unsafe.Add(a, _consts[231]))
	if E == ak {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	v = 0
	goto h
p:
	D = C
	goto q
r:
	p = Fn4125(m)
	a = m.M
	if p == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, _consts[228]))
	if am == 2 {
		goto t
	}
	Fn8564(m, i+47)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, _consts[229]))
	if al == an {
		goto u
	}
	Fn8565(m, i+8, p)
	a = m.M
v:
	q = i + 8
	aM = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aP
	v = 1
	goto h
u:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8566(m, i+8)
	a = m.M
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = b + 8
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 2 {
		goto e
	}
	if P != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = aC
y:
	Fn12725(m, W)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if n == 0 {
		goto b
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[221]))
	if aG < aH {
		goto z
	}
	Fn8601(m, n)
	a = m.M
b:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aI < 1 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, aJ)
	a = m.M
A:
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o == 0 {
		goto c
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[221]))
	if aK < aL {
		goto B
	}
	Fn8601(m, o)
	a = m.M
C:
	goto i
d:
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if av != -1 {
		goto D
	}
	L = I
	ae = ac
E:
	t = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if t == 0 {
		goto f
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[221]))
	if ax < ay {
		goto F
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto d
f:
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = az
	aU = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	f = Fn12722(m, 32)
	a = m.M
	if f == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA
	aV = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
	m.G0 = e + 32
	goto w
H:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	h = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if h != 0 {
		goto I
	}
	ad = 1
J:
	L = h
	ae = base.I64_extend_i32_u(h)<<32 | ad
	goto E
I:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	w = Fn12722(m, h)
	a = m.M
	if w == 0 {
		goto H
	}
	if h == 0 {
		goto K
	}
	base.MemoryCopy(m, w, aw, h)
K:
	ad = base.I64_extend_i32_u(w)
	goto J
F:
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	goto f
G:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto L
	}
	x = Q
	S = R
M:
	u = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[221]))
	if aD < aE {
		goto N
	}
	Fn8601(m, u)
	a = m.M
g:
	V = S + -1
	if V != 0 {
		x = x + 4
		S = V
		goto M
	}
L:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF == 0 {
		goto e
	}
	W = Q
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
	goto g
z:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
c:
	goto C
B:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
}
func Fn8923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, j, B, C, D, l, n, E, k, F, G, o, f, H, I int32
	var J, K, d, p, q, L, N, O, P, g, r, Q, s, b, R, t int32
	var e, h, u, i, v, w, x, y int32
	var S, T, U, V, W, X, Y, Z, z int64
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if B&32 != 0 {
		goto e
	}
	if j == 20193232 {
		goto f
	}
	C = Fn2627(m, j, 20193232)
	a = m.M
	if C == 0 {
		goto g
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, D, 16792923)
	a = m.M
	k = -1
a:
	if -1 < k {
		z = 0
		goto h
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	o = G + 88
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if f == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, _consts[228]))
	if I == 2 {
		goto j
	}
	J = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = J
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	L = *(*int32)(unsafe.Add(a, _consts[228]))
	if L != 2 {
		goto k
	}
	Fn4273(m, q)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = p
	O = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if O == N {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
j:
	P = *(*int32)(unsafe.Add(a, _consts[229]))
	if H == P {
		goto l
	}
	g = c + 8
	r = 0
	Q = m.G0
	s = 48
	b = Q - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11411(m, b+36, b+47)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	m.G0 = b + s
m:
	i = c + 8
	W = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	z = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, l2)
	a = m.M
d:
	m.G0 = c + 48
	return
l:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
n:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < n {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 1
o:
	E = Fn1792(m, l1, l2, l3)
	a = m.M
	k = E
	goto a
g:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto a
i:
	t = 8
	e = c + t
	h = Fn12722(m, t)
	a = m.M
	if h != 0 {
		goto p
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, d+4)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto m
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, B, C, b, D, E, h, e, F, c, i, s, t, G, u, v int32
	var j, k, H, I, J, K, L, l, N, O, P, Q, R, n, f, S int32
	var d, o, w, x, T, y, z, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad, ae, af, ag, g int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if D == 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != h {
		l = h
		goto b
	}
	e = 1
	F = m.G0
	c = F - 16
	m.G0 = c
	i = e + h
	if uint32(e) <= uint32(i) {
		goto f
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G0
	g = ag - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(P)
	Fn9023(m, l0, b, C, B)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != -1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != n {
		r = n
		goto d
	}
	f = 1
	S = m.G0
	d = S - 16
	m.G0 = d
	o = f + n
	if uint32(f) <= uint32(o) {
		goto h
	}
	w = 0
	Fn8633(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 44
	*(*uint8)(unsafe.Add(a, uint32(N+l))) = uint8(O)
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = L
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 8
	v = t << 1
	if uint32(i) < uint32(v) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(u) {
		goto l
	}
	k = j
m:
	Fn8635(m, c+4, t, G, k, e, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 1 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, I, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = v
	goto k
l:
	k = u
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	m.G0 = c + 16
	goto i
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = 58
	*(*uint8)(unsafe.Add(a, uint32(Z+r))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn8994(m, l0, ac, ad, b, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af + 1
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = Y
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 8
	z = x << 1
	if uint32(o) < uint32(z) {
		goto p
	}
	p = o
q:
	if uint32(p) < uint32(y) {
		goto r
	}
	q = p
s:
	Fn8635(m, d+4, x, T, q, f, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != 1 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = z
	goto q
r:
	q = y
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	m.G0 = d + 16
	goto o
}
func Fn9021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, h, i, d, j, k, l, f, n, g, o, p, c, v, b int32
	var q, e, w, r int32
	var s, x int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u&4 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if l != 2 {
			p = 8
			c = l0 + p
			v = m.G0
			b = v - 48
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
			s = base.I64_extend_i32_u(int32(4630)) << 32
			q = 12
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+q)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+p)
			Fn8591(m, b+36, 16778685, b+16)
			a = m.M
			e = Fn12722(m, q)
			a = m.M
			if e != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(b)+44))
				*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
				x = *(*int64)(unsafe.Add(a, uint32(b)+36))
				*(*int64)(unsafe.Add(a, uint32(e))) = x
				r = 0
				*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(r)
				*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19765564
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
				m.G0 = b + 48
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1
				return
			}
			Fn8571(m, 4, 12)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			n = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
			}
			g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			o = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			return
		}
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[129]))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, _consts[129])) = h + 1
		}
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
		}
		d = Fn12723(m, 8)
		a = m.M
		if d == 0 {
			Fn11121(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20216096
			*(*int32)(unsafe.Add(a, uint32(d))) = l1
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
			k = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = k
			return
		}
	}
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, B, C, b, D, E, h, e, F, c, i, s, t, G, u, v int32
	var j, k, H, I, J, K, L, l, N, O, P, Q, R, n, f, S int32
	var d, o, w, x, T, y, z, p, q, U, V, W, X, Y, r, Z int32
	var aa, ab, ac, ad, ae, af, ag, g int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if D == 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != h {
		l = h
		goto b
	}
	e = 1
	F = m.G0
	c = F - 16
	m.G0 = c
	i = e + h
	if uint32(e) <= uint32(i) {
		goto f
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G0
	g = ag - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(g+15)
	Fn8594(m, 16780778, g, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(P)
	Fn9052(m, l0, b, C, B)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != -1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != n {
		r = n
		goto d
	}
	f = 1
	S = m.G0
	d = S - 16
	m.G0 = d
	o = f + n
	if uint32(f) <= uint32(o) {
		goto h
	}
	w = 0
	Fn8633(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 44
	*(*uint8)(unsafe.Add(a, uint32(N+l))) = uint8(O)
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = L
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 8
	v = t << 1
	if uint32(i) < uint32(v) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(u) {
		goto l
	}
	k = j
m:
	Fn8635(m, c+4, t, G, k, e, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 1 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, I, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = v
	goto k
l:
	k = u
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	m.G0 = c + 16
	goto i
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = 58
	*(*uint8)(unsafe.Add(a, uint32(Z+r))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn8996(m, l0, ac, ad, b, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af + 1
	goto c
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = Y
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 8
	z = x << 1
	if uint32(o) < uint32(z) {
		goto p
	}
	p = o
q:
	if uint32(p) < uint32(y) {
		goto r
	}
	q = p
s:
	Fn8635(m, d+4, x, T, q, f, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != 1 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = z
	goto q
r:
	q = y
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	m.G0 = d + 16
	goto o
}
func Fn9079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, c, g, G, j, H, I, J, k, l, K, n, h int32
	var v, L, e, N, O, o, w, i, x, y, P, Q, R, z, p, q int32
	var r, A, f, S, s, T, t, U, V, W, X, Y, Z, B, aa, ab int32
	var ac, d int32
	var u, ad, ae, C int64
	D = m.G0
	b = D - 64
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = G + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = I
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != f {
		t = f
		goto e
	}
	s = 1
	Fn8631(m, c, f, s, s, s)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = T
e:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(V+t))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	if u&255 != 3 {
		goto g
	}
	B = base.I32_wrap_i64(int64(uint64(u) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[aa].(func(*base.Module, int32))(m, B)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	C = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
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
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != k {
		n = k
		goto i
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = K
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O
	w = j
	i = h
	x = v
j:
	if uint32(e) <= uint32(o-i) {
		z = o
		p = i
		q = x
		goto k
	}
	y = 1
	Fn8631(m, c, i, e, y, y)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = Q
	p = R
	q = P
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, N, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = w + -1
	if A != 0 {
		o = z
		w = A
		i = r
		x = q
		goto j
	}
	f = r
	goto a
}
func Fn9081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, c, g, G, j, H, I, J, k, l, K, n, h int32
	var v, L, e, N, O, o, w, i, x, y, P, Q, R, z, p, q int32
	var r, A, f, S, s, T, t, U, V, W, X, Y, Z, B, aa, ab int32
	var ac, d int32
	var u, ad, ae, C int64
	D = m.G0
	b = D - 64
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = G + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = I
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != f {
		t = f
		goto e
	}
	s = 1
	Fn8631(m, c, f, s, s, s)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = T
e:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 125
	*(*uint8)(unsafe.Add(a, uint32(V+t))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	if u&255 != 3 {
		goto g
	}
	B = base.I32_wrap_i64(int64(uint64(u) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[aa].(func(*base.Module, int32))(m, B)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	C = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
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
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != k {
		n = k
		goto i
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = K
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O
	w = j
	i = h
	x = v
j:
	if uint32(e) <= uint32(o-i) {
		z = o
		p = i
		q = x
		goto k
	}
	y = 1
	Fn8631(m, c, i, e, y, y)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = Q
	p = R
	q = P
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, N, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = w + -1
	if A != 0 {
		o = z
		w = A
		i = r
		x = q
		goto j
	}
	f = r
	goto a
}
func Fn9107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, c, g, G, j, H, I, J, k, l, K, n, h int32
	var v, L, e, N, O, o, w, i, x, y, P, Q, R, z, p, q int32
	var r, A, f, S, s, T, t, U, V, W, X, Y, Z, B, aa, ab int32
	var ac, d int32
	var u, ad, ae, C int64
	D = m.G0
	b = D - 64
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = G + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = I
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != f {
		t = f
		goto e
	}
	s = 1
	Fn8631(m, c, f, s, s, s)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = T
e:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(V+t))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	if u&255 != 3 {
		goto g
	}
	B = base.I32_wrap_i64(int64(uint64(u) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[aa].(func(*base.Module, int32))(m, B)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	C = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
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
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != k {
		n = k
		goto i
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = K
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O
	w = j
	i = h
	x = v
j:
	if uint32(e) <= uint32(o-i) {
		z = o
		p = i
		q = x
		goto k
	}
	y = 1
	Fn8631(m, c, i, e, y, y)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = Q
	p = R
	q = P
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, N, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = w + -1
	if A != 0 {
		o = z
		w = A
		i = r
		x = q
		goto j
	}
	f = r
	goto a
}
func Fn9109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, c, g, G, j, H, I, J, k, l, K, n, h int32
	var v, L, e, N, O, o, w, i, x, y, P, Q, R, z, p, q int32
	var r, A, f, S, s, T, t, U, V, W, X, Y, Z, B, aa, ab int32
	var ac, d int32
	var u, ad, ae, C int64
	D = m.G0
	b = D - 64
	m.G0 = b
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if F == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = G + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = I
a:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != f {
		t = f
		goto e
	}
	s = 1
	Fn8631(m, c, f, s, s, s)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = T
e:
	U = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = 125
	*(*uint8)(unsafe.Add(a, uint32(V+t))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X == 255 {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	Y = Fn9132(m, b+24, b+44)
	a = m.M
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	if u&255 != 3 {
		goto g
	}
	B = base.I32_wrap_i64(int64(uint64(u) >> 32))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[aa].(func(*base.Module, int32))(m, B)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	C = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(C)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(C)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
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
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != k {
		n = k
		goto i
	}
	l = 1
	Fn8631(m, c, k, l, l, l)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = K
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O
	w = j
	i = h
	x = v
j:
	if uint32(e) <= uint32(o-i) {
		z = o
		p = i
		q = x
		goto k
	}
	y = 1
	Fn8631(m, c, i, e, y, y)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = Q
	p = R
	q = P
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, N, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	A = w + -1
	if A != 0 {
		o = z
		w = A
		i = r
		x = q
		goto j
	}
	f = r
	goto a
}
func Fn9131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, k, W, X, Y, l, g, Z, b, n, C, D, aa, E, F, o int32
	var p, ab, ac, ad, ae, af, q, h, G, ag, c, ah, ai, r, H, i int32
	var I, J, aj, d, s, K, L, ak, N, O, t, u, al, am, an, ao int32
	var ap, aq, ar, P, v, w, x, Q, f, as, j, at, e, y, R, S int32
	var au, T, U, z, A, av, aw, ax, ay, az, B, aA, aB, aC int32
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = X
a:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != f {
		B = f
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	y = j + f
	if uint32(j) <= uint32(y) {
		goto f
	}
	R = 0
	Fn8633(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y != l {
		q = l
		goto c
	}
	g = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	n = g + l
	if uint32(g) <= uint32(n) {
		goto g
	}
	C = 0
	Fn8633(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(G+q))) = uint8(ag)
	if k == 0 {
		f = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = ai
	H = k
	i = h
	I = G
h:
	if uint32(c) <= uint32(r-i) {
		P = r
		v = i
		w = I
		goto d
	}
	J = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = c + i
	if uint32(c) <= uint32(s) {
		goto i
	}
	K = 0
	Fn8633(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = af
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = 8
	F = D << 1
	if uint32(n) < uint32(F) {
		goto k
	}
	o = n
l:
	if uint32(o) < uint32(E) {
		goto m
	}
	p = o
n:
	Fn8635(m, b+4, D, aa, p, g, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = F
	goto l
m:
	p = E
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto j
p:
	f = x
	goto a
d:
	if c == 0 {
		goto q
	}
	base.MemoryCopy(m, w+v, ah, c)
q:
	x = v + c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	Q = H + -1
	if Q != 0 {
		r = P
		H = Q
		i = x
		I = w
		goto h
	}
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = aq
	v = ar
	w = ap
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = 8
	O = L << 1
	if uint32(s) < uint32(O) {
		goto s
	}
	t = s
t:
	if uint32(t) < uint32(N) {
		goto u
	}
	u = t
v:
	Fn8635(m, d+4, L, ak, u, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = O
	goto t
u:
	u = N
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao
	m.G0 = d + 16
	goto r
b:
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = 125
	*(*uint8)(unsafe.Add(a, uint32(aB+B))) = uint8(aC)
	return
x:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = az
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(y) < uint32(U) {
		goto y
	}
	z = y
z:
	if uint32(z) < uint32(T) {
		goto A
	}
	A = z
B:
	Fn8635(m, e+4, S, au, A, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	z = U
	goto z
A:
	A = T
	goto B
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ay
	m.G0 = e + 16
	goto x
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, j, x, k, y, z, l, f, A, B, C, D, d, n, o int32
	var E, F, G, H, g, p, I, q, b, J, r, e, h, s, i, t int32
	var u, v int32
	var K, L, N, O, P, Q, R, S int64
	w = m.G0
	c = w - 48
	m.G0 = c
	j = 20309452
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn860(m, x, l1, j, l2)
	a = m.M
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	t = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int32)(unsafe.Add(a, _consts[232]))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, _consts[232])) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
a:
	m.G0 = c + 48
	return
e:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	l = z + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, _consts[228]))
	if B == 2 {
		goto g
	}
	C = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = C
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	E = *(*int32)(unsafe.Add(a, _consts[228]))
	if E != 2 {
		goto h
	}
	Fn4273(m, o)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = n
	G = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if G == F {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
g:
	H = *(*int32)(unsafe.Add(a, _consts[229]))
	if A == H {
		goto e
	}
	g = c + 8
	p = 0
	I = m.G0
	q = 48
	b = I - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(J)
	Fn11411(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	m.G0 = b + q
i:
	i = c + 8
	P = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	t = 1
	goto d
f:
	r = 8
	e = c + r
	h = Fn12722(m, r)
	a = m.M
	if h != 0 {
		goto j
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
j:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	goto i
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, I, b, h, k, v, J, c, l, w, x, K, y, z, n, o int32
	var L, N, O, P, f, p, A, Q, R, B, e, C, g, S, i, j int32
	var D, T, d, q, E, F, U, G, H, r, s, V, W, X, Y, Z int32
	var t, aa, ab, ac int32
	var ad int64
	u = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	if l2 == u {
		goto a
	}
	h = b + 4
	k = 1
	v = l2 << (uint(k) % 32)
	J = m.G0
	c = J - 16
	m.G0 = c
	l = v + 0
	if uint32(v) <= uint32(l) {
		goto c
	}
	w = 0
	Fn8633(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = l1
	p = -1
d:
	if p == -1 {
		goto e
	}
	B = f
	e = p
	C = -1
f:
	if uint32(e) < 128 {
		goto g
	}
	g = 2
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) <= uint32(S-i) {
		goto b
	}
	j = b + 4
	D = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	q = g + i
	if uint32(g) <= uint32(q) {
		goto i
	}
	E = 0
	Fn8633(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = 8
	z = x << 1
	if uint32(l) < uint32(z) {
		goto k
	}
	n = l
l:
	if uint32(n) < uint32(y) {
		goto m
	}
	o = n
n:
	Fn8635(m, c+4, x, K, o, k, k)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = z
	goto l
m:
	o = y
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = P
	m.G0 = c + 16
	goto j
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	m.G0 = b + 16
	return
e:
	if f == l1+l2 {
		goto p
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[233]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>4))+uint32(_consts[233]))))
	B = f + 1
	e = R
	C = Q
	goto f
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = Z + i
	if 127 < uint32(e) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + i
	f = B
	p = C
	goto d
g:
	g = 1
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = 8
	H = F << 1
	if uint32(q) < uint32(H) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(G) {
		goto u
	}
	s = r
v:
	Fn8635(m, d+4, F, U, s, D, D)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = H
	goto t
u:
	s = G
	goto v
w:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	m.G0 = d + 16
	goto b
q:
	aa = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(aa)
	ab = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ab)
	goto r
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, k, W, X, Y, l, g, Z, b, n, C, D, aa, E, F, o int32
	var p, ab, ac, ad, ae, af, q, h, G, ag, c, ah, ai, r, H, i int32
	var I, J, aj, d, s, K, L, ak, N, O, t, u, al, am, an, ao int32
	var ap, aq, ar, P, v, w, x, Q, f, as, j, at, e, y, R, S int32
	var au, T, U, z, A, av, aw, ax, ay, az, B, aA, aB, aC int32
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = X
a:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != f {
		B = f
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	y = j + f
	if uint32(j) <= uint32(y) {
		goto f
	}
	R = 0
	Fn8633(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y != l {
		q = l
		goto c
	}
	g = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	n = g + l
	if uint32(g) <= uint32(n) {
		goto g
	}
	C = 0
	Fn8633(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(G+q))) = uint8(ag)
	if k == 0 {
		f = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = ai
	H = k
	i = h
	I = G
h:
	if uint32(c) <= uint32(r-i) {
		P = r
		v = i
		w = I
		goto d
	}
	J = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = c + i
	if uint32(c) <= uint32(s) {
		goto i
	}
	K = 0
	Fn8633(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = af
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = 8
	F = D << 1
	if uint32(n) < uint32(F) {
		goto k
	}
	o = n
l:
	if uint32(o) < uint32(E) {
		goto m
	}
	p = o
n:
	Fn8635(m, b+4, D, aa, p, g, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = F
	goto l
m:
	p = E
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto j
p:
	f = x
	goto a
d:
	if c == 0 {
		goto q
	}
	base.MemoryCopy(m, w+v, ah, c)
q:
	x = v + c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	Q = H + -1
	if Q != 0 {
		r = P
		H = Q
		i = x
		I = w
		goto h
	}
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = aq
	v = ar
	w = ap
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = 8
	O = L << 1
	if uint32(s) < uint32(O) {
		goto s
	}
	t = s
t:
	if uint32(t) < uint32(N) {
		goto u
	}
	u = t
v:
	Fn8635(m, d+4, L, ak, u, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = O
	goto t
u:
	u = N
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao
	m.G0 = d + 16
	goto r
b:
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = 93
	*(*uint8)(unsafe.Add(a, uint32(aB+B))) = uint8(aC)
	return
x:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = az
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(y) < uint32(U) {
		goto y
	}
	z = y
z:
	if uint32(z) < uint32(T) {
		goto A
	}
	A = z
B:
	Fn8635(m, e+4, S, au, A, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	z = U
	goto z
A:
	A = T
	goto B
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ay
	m.G0 = e + 16
	goto x
}
func Fn9167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, v, b, g, n, w, o, p, x, y, z, c, d, A, h, q int32
	var B, f, i, r, s, C, t, u, j, k, D, E, F, G, H, l int32
	var I int32
	e = l1
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(e) < 128 {
		goto c
	}
	g = e&63 | -128
	n = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	w = n | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	c = 2
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c) <= uint32(A-h) {
		l = h
		goto b
	}
	q = 1
	B = m.G0
	f = B - 16
	m.G0 = f
	i = c + h
	if uint32(c) <= uint32(i) {
		goto e
	}
	r = 0
	Fn8633(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	c = 1
	goto a
d:
	o = int32(uint32(e) >> 12)
	p = n&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
		x = o | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
		c = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	y = o&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
	z = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	c = 4
	goto a
b:
	if c == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, I+l, b+12, c)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l + c
	m.G0 = b + 16
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = H
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 8
	u = s << 1
	if uint32(i) < uint32(u) {
		goto h
	}
	j = i
i:
	if uint32(j) < uint32(t) {
		goto j
	}
	k = j
k:
	Fn8635(m, f+4, s, C, k, q, q)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != 1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = u
	goto i
j:
	k = t
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.G0 = f + 16
	goto g
}
func Fn9169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, k, s, f, e, t, u, v, c, l, n, o, g, h int32
	var i, j, p, q int32
	var w, x, y, z int64
	r = m.G0
	b = r - 64
	m.G0 = b
	d = Fn2152(m, l1)
	a = m.M
	if d != 0 {
		goto c
	}
	k = b + 32
	s = m.G0
	f = s - 16
	m.G0 = f
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, _consts[228]))
	if u == 2 {
		goto e
	}
	Fn8564(m, f+15)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, _consts[229]))
	if t == v {
		goto f
	}
	Fn8565(m, k, e)
	a = m.M
g:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
a:
	m.G0 = b + 64
	return
h:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8802(m, b+12, d)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == -1 {
		goto i
	}
	h = c
	i = n
	j = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
f:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8566(m, k)
	a = m.M
	goto g
i:
	if c == 0 {
		o = 0
		h = o
		i = o
		j = 1
		goto b
	}
	g = Fn12723(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, g, l, c)
j:
	h = c
	i = c
	j = g
	goto b
}
func Fn9239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, q, f, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19611640, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8678(m, b+e, 19591489, 5, l0, 4687)
	a = m.M
	f = 4
	r = Fn8678(m, q, 19611662, 10, l0+f, 4681)
	a = m.M
	s = Fn8678(m, r, 19611672, 19, b+f, 4688)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19774971, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19630533, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, b, f, o, p, q, r, g, s, h, t, u, i, j int32
	var k, c, v, w, x, y, z, A, B, C, D, d int32
	l = 0
	n = m.G0
	e = 16
	b = n - e
	m.G0 = b
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, 19618034, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 4687
	s = Fn8678(m, b+f, 19618050, 11, l0, g)
	a = m.M
	h = 4
	t = Fn8678(m, s, 19602340, 17, l0+h, g)
	a = m.M
	u = Fn8678(m, t, 19599954, 9, b+h, 4695)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19774971, 1)
				a = m.M
				d = D
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19630533, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, b, f, n, o, p, q, r, g, s, t, h, i, j int32
	var c, u, v, w, x, y, z, A, B, C, d int32
	k = 0
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 19615973, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = Fn8678(m, b+f, 19613264, 3, l0+12, 4687)
	a = m.M
	g = 4
	s = Fn8678(m, r, 19761488, g, l0, 4710)
	a = m.M
	t = Fn8678(m, s, 19763844, 5, b+g, 4711)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19774971, 1)
				a = m.M
				d = C
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19630533, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, a, d, e, f, j, k, g, l, h, n, c int32
	i = m.G0
	a = i - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d < 0 {
		e = d ^ -2147483648
	} else {
		e = 1
	}
	switch e {
	default:
		f = 8
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4727))<<32 | base.I64_extend_i32_u(a+4)
		j = Fn8682(m, l1, 19618064, 16780778, a+f)
		b = m.M
		c = j
	case 1:
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4728))<<32 | base.I64_extend_i32_u(a+4)
		k = Fn8682(m, l1, 19618064, 16780778, a+8)
		b = m.M
		c = k
	case 2:
		g = 8
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + g
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4729))<<32 | base.I64_extend_i32_u(a+4)
		l = Fn8682(m, l1, 19618064, 16780778, a+g)
		b = m.M
		c = l
	case 3:
		h = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + h
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(a+h)
		n = Fn8682(m, l1, 19618064, 16780778, a+8)
		b = m.M
		c = n
	}
	m.G0 = a + 16
	return c
}
func Fn9567(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, l, n, A, B, C, D, E, c, o, p, F, G, H, I int32
	var g, h, q, J, K, L, N, O, d, r, s, P, Q, R, S, i int32
	var j, t, u, v, w, T, x, k, U, V, y, W, X, Y, e, f int32
	var Z, aa, ab, ac int64
	_, _ = A, J
	z = m.G0
	b = z - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l < 0 {
		goto f
	}
	n = 2
g:
	switch n {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	A = 0
	Z = *(*int64)(unsafe.Add(a, _consts[234]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = Z
	B = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if B == 2 {
		g = 20513364
		goto j
	}
	C = 20513360
	D = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = D
	p = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	G = *(*int32)(unsafe.Add(a, _consts[235]))
	if G != 2 {
		goto k
	}
	Fn4273(m, p)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = o
	I = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if I == H {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = c + 32
	g = 20513364
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q < 1073741824 {
		u = h
		v = g
		w = q
		goto d
	}
	f = h
a:
	m.G0 = b + 16
	return f
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if -1 < k {
		goto l
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, V, 16907809)
	a = m.M
	e = U
b:
	if e != 0 {
		f = e
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 1
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	f = T
	goto a
h:
	J = 0
	ab = *(*int64)(unsafe.Add(a, _consts[236]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ab
	K = *(*int32)(unsafe.Add(a, _consts[237]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if K == 2 {
		i = 20513380
		goto m
	}
	L = 20513376
	N = 0
	O = m.G0
	d = O - 32
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = N
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	ac = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	Q = *(*int32)(unsafe.Add(a, _consts[237]))
	if Q != 2 {
		goto n
	}
	Fn4273(m, s)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = r
	S = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if S == R {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 32
	i = 20513380
m:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= t {
		f = j
		goto a
	}
	u = j
	v = i
	w = t
	goto d
f:
	n = l ^ -2147483648
	goto g
k:
	Fn8670(m, C, c+8)
	a = m.M
	goto c
n:
	Fn8670(m, L, d+8)
	a = m.M
	goto e
l:
	if x != 0 {
		y = 0
		W = Fn3050(m, x, k, 1, y, y)
		a = m.M
		e = W
		goto b
	}
	if k == 0 {
		e = 20275416
		goto b
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, Y, 16907861)
	a = m.M
	e = X
	goto b
}
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, d, C, D, o, E, F, G, c, g, l, H, I, J, p, q int32
	var K, n, L, N, r, h, O, P, Q, R, e, s, t, S, T, U int32
	var V, i, u, W, v, b, X, w, f, j, x, k, y, z int32
	var Y, Z, aa, ab, ac, ad, ae, af, A int64
	B = m.G0
	d = B - 48
	m.G0 = d
	if -1 < l3 {
		goto e
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, D, 16907809)
	a = m.M
	c = C
a:
	if c == 0 {
		goto f
	}
	if l4 != 0 {
		goto g
	}
	g = 20150632
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if H&32 != 0 {
		goto i
	}
	if l == 20193232 {
		goto j
	}
	I = Fn2627(m, l, 20193232)
	a = m.M
	if I == 0 {
		goto k
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, J, 16792923)
	a = m.M
	n = -1
b:
	if -1 < n {
		A = 0
		goto l
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	r = N + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if h == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, _consts[228]))
	if P == 2 {
		goto n
	}
	Q = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = Q
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	S = *(*int32)(unsafe.Add(a, _consts[228]))
	if S != 2 {
		goto o
	}
	Fn4273(m, t)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = s
	U = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if U == T {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
n:
	V = *(*int32)(unsafe.Add(a, _consts[229]))
	if O == V {
		goto p
	}
	i = d + 8
	u = 0
	W = m.G0
	v = 48
	b = W - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(X)
	Fn11411(m, b+36, b+47)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = ab
	m.G0 = b + v
q:
	k = d + 8
	ac = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	A = 1
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	m.G0 = d + 48
	return
p:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 != 0 {
		o = 0
		E = Fn3050(m, l2, l3, 1, o, o)
		a = m.M
		c = E
		goto a
	}
	if l3 == 0 {
		c = 20275416
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, G, 16907861)
	a = m.M
	c = F
	goto a
g:
	g = 20150616
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
s:
	K = Fn1792(m, l1, c, g)
	a = m.M
	n = K
	goto b
k:
	Fn4147(m, 16960634, 2799)
	a = m.M
	n = -1
	goto b
m:
	w = 8
	f = d + w
	j = Fn12722(m, w)
	a = m.M
	if j != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, e+4)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	goto q
}
func Fn9926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, f, l, e, n, o, p, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	f = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19612362, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8678(m, b+8, 19600842, e, l0, 4868)
	a = m.M
	r = Fn8678(m, q, 19600849, 5, l0+2, 4869)
	a = m.M
	s = Fn8678(m, r, 19600846, f, b+e, 4870)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19774971, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19630533, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, f, l, e, n, o, p, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	f = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19612362, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8678(m, b+8, 19600842, e, l0, 4868)
	a = m.M
	r = Fn8678(m, q, 19600849, 5, l0+2, 4869)
	a = m.M
	s = Fn8678(m, r, 19600846, f, b+e, 4870)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19774971, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19630533, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, f, o, p, q, g, r, s, t, h, i, j int32
	var c, u, v, w, x, y, z, A, B, C, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 48
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 12
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 19619633, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 5
	r = Fn8678(m, b+8, 19615930, g, e, 4880)
	a = m.M
	s = Fn8678(m, r, 19619645, g, e+52, 4881)
	a = m.M
	t = Fn8678(m, s, 19619650, f, b+4, 4711)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19774971, 1)
				a = m.M
				d = C
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19630533, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn10065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, p, c, F, G, q, h, g, i, j, r, s, t int32
	var k, u, H, v, l, n, I, J, w, d, K, L, x, o, y, z int32
	var A, N, e, B, O, f int32
	C = m.G0
	b = C - 48
	m.G0 = b
	D = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
	if D == 3 {
		q = 20514512
		goto d
	}
	E = m.G0
	p = 16
	c = E - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605848
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19605124
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514472, 4623, 19579665, 15, c+4)
	a = m.M
	m.G0 = c + p
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = G
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto f
	}
	j = h
g:
	if j != g {
		goto h
	}
	n = 1
c:
	if n != 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[238])))
	if I == 3 {
		x = 20514512
		goto i
	}
	J = m.G0
	w = 16
	d = J - w
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19605848
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19605124
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b+8, 20514472, 4623, 19579665, 15, d+4)
	a = m.M
	m.G0 = d + w
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = L
i:
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
l:
	m.G0 = b + 48
	return
j:
	B = 16
	O = m.G0
	f = O - B
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579665
	Fn11408(m, b+B)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = 16
	N = m.G0
	e = N - A
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579665
	Fn11408(m, b+A)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16963262, e+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto l
a:
	n = l
	goto c
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto a
	}
	k = i + 16
	u = t
n:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == g {
		goto o
	}
	v = u + -1
	if v == 0 {
		l = s
		goto a
	}
	k = k + 4
	u = v
	goto n
p:
	l = base.B2i32(g == 20217688)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto g
	}
	goto p
o:
	n = 1
	goto c
}
func Fn10127(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, r, b, y, s int32
	var t, u, v, z int32
	var A, j, B, w, x, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			A = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (A ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -96
						B = *(*int64)(unsafe.Add(a, uint32(h)))
						w = -9187201950435737472
						x = B & w
						if x == w {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = x ^ -9187201950435737472
				}
				r = 0
				b = *(*int32)(unsafe.Add(a, uint32(i+(r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12+-12)))
				y = *(*int32)(unsafe.Add(a, _consts[221]))
				if r < y {
					s = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = t
						if t != 0 {
						} else {
							Fn2144(m, b)
							a = m.M
						}
					}
				} else {
					Fn8601(m, b)
					a = m.M
				}
				u = l + -1
				if u != 0 {
					l = u
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		v = d * 12 & -8
		if v+d == -25 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12726(m, z-v+-16)
			a = m.M
		}
	}
	return
}
func Fn10172(m *base.Module, l0 int32, l1 int64, l2 int32) {
	d := m.M
	var ad, f, s, t, u, ae, v, w, h, g, af, x, i, y, ag, ah int32
	var z, A, B, C, j, D, ai, aj, k, E, l, ak, al, am, an, F int32
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, b, c, ao int32
	var T, ap, aq, ar, as, at, n int32
	var U, V, W, o, p, au, e, X, Y, av, Z, q, aw, ax, aa, ab int64
	var r, ac int64
	ad = m.G0
	f = ad - 16
	m.G0 = f
	s = l2 & 255
	switch s {
	default:
		e = l1
		h = s
	case 1:
		goto g
	case 2:
		goto h
	}
b:
	g = f + 4
	if e < -62167219200 {
		goto i
	}
	if 253402300799 < e {
		goto j
	}
	X = e + 62167219200
	Y = base.I64_div_u_s(X, int64(31536000))
	av = base.I64_div_u_s(X, int64(86400))
	if e < -62135683200 {
		aa = 0
		goto k
	}
	Z = -1
	q = Y + Z
	aw = base.I64_div_u_s(q, int64(100))
	ax = base.I64_div_u_s(q, int64(400))
	aa = int64(uint64(q)>>2) - aw + ax ^ Z
k:
	af = base.I32_rem_u_s(base.I32_wrap_i64(av), int32(365))
	x = base.I32_wrap_i64(aa + base.I64_extend_i32_u(af))
	i = base.I32_wrap_i64(Y)
	y = i & 65535
	ag = base.I32_rem_u_s(y, int32(100))
	if ag == 0 {
		goto l
	}
	z = i & 3
m:
	A = x + 1
	if 32767 <= uint32(x&65535) {
		goto n
	}
	F = base.B2i32(z == 0)
	G = i
	a = A
o:
	if F != 0 {
		goto p
	}
	H = a & 65535
	if uint32(H) < 32 {
		goto q
	}
	if uint32(H) < 60 {
		goto r
	}
	I = a & 65535
	if uint32(I) < 91 {
		goto s
	}
	if uint32(I) < 121 {
		goto t
	}
	J = a & 65535
	if uint32(J) < 152 {
		goto u
	}
	if uint32(J) < 182 {
		goto v
	}
	K = a & 65535
	if uint32(K) < 213 {
		goto w
	}
	if uint32(K) < 244 {
		goto x
	}
	L = a & 65535
	if uint32(L) < 274 {
		goto y
	}
	if uint32(L) < 305 {
		goto z
	}
	if uint32(a&65535) < 335 {
		goto A
	}
	b = 786432
	c = a + -78
a:
	ab = 86400
	r = base.I64_rem_s(e, ab)
	if r < 0 {
		goto B
	}
	ac = r
C:
	*(*uint32)(unsafe.Add(d, uint32(g)+8)) = uint32(ac)
	*(*int32)(unsafe.Add(d, uint32(g)+4)) = c<<24 | b | G&65535
	ao = 0
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(ao)
c:
	T = 1
	ap = int32(*(*uint8)(unsafe.Add(d, uint32(f)+4)))
	if ap != T {
		goto D
	}
	aq = int32(*(*uint8)(unsafe.Add(d, uint32(f)+5)))
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(aq)
	n = T
d:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(n)
	m.G0 = f + 16
	return
e:
	n = 1
	goto d
g:
	p = base.I64_rem_s(l1, int64(1000))
	v = base.I32_wrap_i64(p) * 1000
	if p < 0 {
		goto E
	}
	w = v
F:
	au = base.I64_div_s(l1, int64(1000))
	e = p>>63 + au
	h = w
	goto b
h:
	if -1 < l1 {
		U = l1
		goto G
	}
	if l1 == int64(-9223372036854775807-1) {
		goto H
	}
	U = 0 - l1
G:
	if uint64(U) < 20000000001 {
		e = l1
		h = 0
		goto b
	}
	V = 1000
	W = base.I64_div_s(l1, V)
	o = l1 - W*V
	t = base.I32_wrap_i64(o) * 1000
	if o < 0 {
		goto I
	}
	u = t
J:
	e = o>>63 + W
	h = u
	goto b
H:
	ae = 37
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(ae)
	goto e
I:
	u = t + 1000000
	goto J
E:
	w = v + 1000000
	goto F
j:
	am = 38
	*(*uint8)(unsafe.Add(d, uint32(g)+1)) = uint8(am)
	an = 1
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(an)
	goto c
i:
	ak = 37
	*(*uint8)(unsafe.Add(d, uint32(g)+1)) = uint8(ak)
	al = 1
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(al)
	goto c
l:
	ah = base.I32_rem_u_s(y, int32(400))
	z = ah
	goto m
n:
	B = i
	C = A
K:
	j = B + -1
	D = j & 65535
	ai = base.I32_rem_u_s(D, int32(100))
	if ai == 0 {
		goto L
	}
	k = j & 3
M:
	if k != 0 {
		goto N
	}
	E = 366
O:
	l = base.I32_extend16_s(E + C)
	if l < 1 {
		B = j
		C = l
		goto K
	}
	F = base.B2i32(k == 0)
	G = j
	a = l
	goto o
L:
	aj = base.I32_rem_u_s(D, int32(400))
	k = aj
	goto M
N:
	E = 365
	goto O
P:
	b = 655360
	c = a + -18
	goto a
Q:
	b = 589824
	c = a + 12
	goto a
R:
	b = 524288
	c = a + 43
	goto a
S:
	b = 458752
	c = a + 74
	goto a
T:
	b = 393216
	c = a + 104
	goto a
U:
	b = 327680
	c = a + -121
	goto a
V:
	b = 262144
	c = a + -91
	goto a
W:
	b = 196608
	c = a + -60
	goto a
X:
	b = 131072
	c = a + -31
	goto a
Y:
	b = 65536
	c = a
	goto a
z:
	b = 655360
	c = a + -17
	goto a
y:
	b = 589824
	c = a + 13
	goto a
x:
	b = 524288
	c = a + 44
	goto a
w:
	b = 458752
	c = a + 75
	goto a
v:
	b = 393216
	c = a + 105
	goto a
u:
	b = 327680
	c = a + -120
	goto a
t:
	b = 262144
	c = a + -90
	goto a
s:
	b = 196608
	c = a + -59
	goto a
r:
	b = 131072
	c = a + -31
	goto a
q:
	b = 65536
	c = a
	goto a
f:
	b = 720896
	c = S
	goto a
p:
	N = a & 65535
	if uint32(N) < 32 {
		goto Y
	}
	if uint32(N) < 61 {
		goto X
	}
	O = a & 65535
	if uint32(O) < 92 {
		goto W
	}
	if uint32(O) < 122 {
		goto V
	}
	P = a & 65535
	if uint32(P) < 153 {
		goto U
	}
	if uint32(P) < 183 {
		goto T
	}
	Q = a & 65535
	if uint32(Q) < 214 {
		goto S
	}
	if uint32(Q) < 245 {
		goto R
	}
	R = a & 65535
	if uint32(R) < 275 {
		goto Q
	}
	if uint32(R) < 306 {
		goto P
	}
	if uint32(a&65535) < 336 {
		goto Z
	}
	b = 786432
	c = a + -79
	goto a
A:
	S = a + -48
	goto f
Z:
	S = a + -49
	goto f
B:
	ac = r + ab
	goto C
D:
	ar = *(*int32)(unsafe.Add(d, uint32(f)+12))
	if ar|h == 0 {
		as = *(*int32)(unsafe.Add(d, uint32(f)+8))
		*(*int32)(unsafe.Add(d, uint32(l0)+2)) = as
		n = 0
		goto d
	}
	at = 4
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(at)
	goto e
}
func Fn10184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, af, ag, ah, k, l, ai, aj, y, f, z, A, B, C, q, D int32
	var ak, E, al, b, am, an, c, ao, F, ap, aq, ar, G, H, as, at int32
	var r, au, s, I, g, J, K, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var L, aE, d, N, t, aF, O, u, v, aG, n, aH, P, aI, h, Q int32
	var R, i, o, S, T, U, w, V, aJ, aK, W, X, aL, j, aM, aN int32
	var aO, aP, aQ, e, p, Y, Z, aa, ab, ac int32
	var x, ad int64
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239])))
	if l == ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[239]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240]))) = aj + -1
	Fn2197(m, l)
	a = m.M
	f = l
l:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(12))
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	q = f + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	D = f + -4
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ak&3
	E = z + 3824
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	b = f
m:
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if am == 3 {
		goto o
	}
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	if ao != F {
		goto e
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ap
	ar = Fn4272(m)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(G)
	if G == H {
		goto p
	}
	Fn4273(m, ar)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = aq
	at = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if at == as {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	r = *(*int32)(unsafe.Add(a, _consts[241]))
	if 2 < uint32(r) {
		goto r
	}
	au = Fn11390(m, r)
	a = m.M
	g = au
s:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + -1
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if J != 1 {
		goto t
	}
	Fn11391(m, g)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	if x == ad {
		goto u
	}
q:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(K)
	av = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = K
	aw = Fn4272(m)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ax == 3 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Fn11404(m, l1+28, c+8)
	a = m.M
v:
	Fn4273(m, aw)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = av
	az = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if az == ay {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aA != 1 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aB != 0 {
		goto f
	}
	m.G0 = c + 16
	L = l1 + 24
x:
	aE = *(*int32)(unsafe.Add(a, uint32(L)))
	d = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
y:
	t = 0
	if d == t {
		e = t
		goto a
	}
	if b == 0 {
		e = t
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if O&67108864 == 0 {
		goto z
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = Fn3721(m, v, 2)
	a = m.M
	if aG == u {
		goto A
	}
	n = v + 88
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	aI = *(*int32)(unsafe.Add(a, _consts[50]))
	h = Fn3052(m, 16924155)
	a = m.M
	if h == P {
		goto c
	}
	Fn4107(m, v, aI, h)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	i = 0
	Fn4119(m, 16924106, i)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if o == i {
		e = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		e = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		e = i
		goto a
	}
	Fn2144(m, o)
	a = m.M
	p = 0
d:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(p != aa))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	return
i:
	Fn8594(m, 19779544, 81, 19764356)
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
B:
	b = 0
	goto m
k:
	y = Fn4222(m, 20216096, 3)
	a = m.M
	if y != 0 {
		f = y
		goto l
	}
	goto B
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aC != 1 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aD != 0 {
		goto i
	}
	L = l1 + 24
	goto x
f:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11405(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10203(m, c+8, 17063712, 20103702, 20103736)
	a = m.M
	goto j
r:
	s = r + -8
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	if I <= -1 {
		goto j
	}
	g = s
	goto s
a:
	p = e
	goto d
z:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if aL&64 != 0 {
		goto C
	}
	j = d
D:
	aM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+84)))
	if -1 < aN {
		goto b
	}
	if -1 < O {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aO&1073741824 == 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if aP&64 == 0 {
		goto b
	}
	aQ = Fn2627(m, j, b)
	a = m.M
	p = aQ
	goto d
A:
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if U < 1 {
		e = u
		goto a
	}
	w = b + 16
	V = U
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aK = Fn4118(m, d, aJ)
	a = m.M
	if aK != 0 {
		goto F
	}
	W = V + -1
	if W == 0 {
		e = u
		goto a
	}
	w = w + 4
	V = W
	goto E
F:
	p = 1
	goto d
b:
	e = base.B2i32(j == b)
	goto a
C:
	j = X
	goto D
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var s, i, t, e, b, j, k, l, f, u, c, g, n, v, o, h int32
	var w, x, y, z, p, A, q, d, r int32
	var B, C, D, E, F int64
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto a
	}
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
	u = m.G0
	c = u - 16
	m.G0 = c
	g = 4
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	Fn8635(m, c+g, n, v, h, 8, 16)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 1 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, x, y)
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
	B = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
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
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 1
	p = 4
	A = *(*int32)(unsafe.Add(a, uint32(b+p)))
	q = A + f<<(uint(p)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto c
g:
	h = o
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.G0 = c + 16
	goto b
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, p, B, C, D, E, F, G, i, H, I, q, j, J, K int32
	var L, N, e, r, s, O, P, Q, R, k, t, S, u, b, T, v int32
	var f, l, w, n, U, g, o, x, V, h, W, y, z, d int32
	var X, Y, Z, aa int64
	A = m.G0
	c = A - 48
	m.G0 = c
	p = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&p != 0 {
		goto d
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	i = 0
b:
	if i != 0 {
		d = i
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	q = I + 88
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if j == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = *(*int32)(unsafe.Add(a, _consts[228]))
	if K == 2 {
		goto f
	}
	L = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = L
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	O = *(*int32)(unsafe.Add(a, _consts[228]))
	if O != 2 {
		goto g
	}
	Fn4273(m, s)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = r
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if Q == P {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
f:
	R = *(*int32)(unsafe.Add(a, _consts[229]))
	if J == R {
		goto h
	}
	k = c + 8
	t = 0
	S = m.G0
	u = 48
	b = S - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(T)
	Fn11411(m, b+36, b+47)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aa
	m.G0 = b + u
i:
	n = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if U == n {
		d = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto k
	}
	m.T0[x].(func(*base.Module, int32))(m, o)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V == 0 {
		d = n
		goto a
	}
	Fn12726(m, o)
	a = m.M
	d = n
a:
	m.G0 = c + 48
	return d
h:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 < 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < D {
		goto m
	}
l:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, F, 16929500)
	a = m.M
	i = E
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+16)))
	i = G
	goto b
e:
	v = 8
	f = c + v
	l = Fn12722(m, v)
	a = m.M
	if l != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, e+4)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	goto i
j:
	h = 0
	W = *(*int32)(unsafe.Add(a, _consts[221]))
	if !(h < W) {
		Fn8601(m, g)
		a = m.M
		d = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		d = h
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		d = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = h
	goto a
}
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, e, f, c, j, g, h int32
	var k, l, n, o, p, q, r int64
	_ = j
	i = m.G0
	b = i - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	}
	Fn9690(m, b, l2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
	} else {
		f = e + -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		if f != 0 {
		} else {
			Fn2144(m, l2)
			a = m.M
		}
	}
	c = Fn12723(m, 48)
	a = m.M
	if c == 0 {
		Fn8571(m, 8, 48)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		j = 0
		n = *(*int64)(unsafe.Add(a, _consts[242]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
		o = *(*int64)(unsafe.Add(a, _consts[243]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = o
		p = *(*int64)(unsafe.Add(a, _consts[244]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int64)(unsafe.Add(a, _consts[245]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, _consts[246]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = h
			if h != 0 {
			} else {
				Fn2144(m, l1)
				a = m.M
			}
		}
		m.G0 = b + 16
		return
	}
}
func Fn10387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, d, D, E, o, h, F, G, H, I, e, p, q, J, K int32
	var L, N, i, r, O, s, b, P, t, f, j, u, v, w, Q, k int32
	var R, g, x, l, S, T, U, n, y, z, A, B int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	C = m.G0
	c = C - 48
	m.G0 = c
	d = Fn2159(m, l1, l2, 2)
	a = m.M
	if d != 0 {
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	o = E + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	if h == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, _consts[228]))
	if G == 2 {
		goto f
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = H
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	J = *(*int32)(unsafe.Add(a, _consts[228]))
	if J != 2 {
		goto g
	}
	Fn4273(m, q)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = p
	L = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if L == K {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = e + 16
f:
	N = *(*int32)(unsafe.Add(a, _consts[229]))
	if F == N {
		goto h
	}
	i = c + 8
	r = 0
	O = m.G0
	s = 48
	b = O - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn11411(m, b+36, b+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = Y
	m.G0 = b + s
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, l2)
	a = m.M
d:
	if d != 0 {
		goto i
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	k = c + 8
	Z = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
a:
	m.G0 = c + 48
	return
h:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 8
	f = c + t
	j = Fn12722(m, t)
	a = m.M
	if j != 0 {
		goto j
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, e+4)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	goto b
i:
	R = m.G0
	g = R - 48
	m.G0 = g
	x = Fn2163(m, d)
	a = m.M
	if -1 < x {
		goto k
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, _consts[228]))
	if T == 2 {
		goto m
	}
	Fn8564(m, g+47)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, _consts[229]))
	if S == U {
		goto n
	}
	Fn8565(m, g+8, l)
	a = m.M
o:
	n = g + 8
	ad = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	z = 1
p:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	m.G0 = g + 48
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
n:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(x != y))
	z = y
	goto p
l:
	Fn8566(m, g+8)
	a = m.M
	goto o
}
func Fn10588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, c, d, b, q, r, F, G, f, H, g, h, j, s, e, t int32
	var I, k, l, n, o, u, p, v, i, w int32
	var J, x, y, z, A, B, C, D int64
	var K float64
	E = m.G0
	c = E - 80
	m.G0 = c
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto e
	}
	b = c + 8
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < 0 {
		goto f
	}
	r = 3
g:
	switch r {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	Fn10560(m, c+64, c+8)
	a = m.M
	i = Fn12723(m, 48)
	a = m.M
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 2
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(l3)
		x = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
		y = *(*int64)(unsafe.Add(a, uint32(c)+72))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
		z = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
		B = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
		C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = D
		*(*int64)(unsafe.Add(a, uint32(d)+48)) = D
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
		*(*int64)(unsafe.Add(a, uint32(d))) = x
		w = 1
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = w
		*(*int32)(unsafe.Add(a, uint32(d)+60)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 80
		return
	}
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	if v < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if 0 <= u {
		goto o
	}
	goto b
l:
	s = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I != s {
		goto r
	}
	l = t
	n = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	K = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = K
	goto a
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto s
	}
	j = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(F)
	goto a
f:
	r = q ^ -2147483648
	goto g
s:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto q
	}
	if g == 0 {
		j = h
		goto d
	}
	base.MemoryCopy(m, h, H, g)
	j = h
	goto d
r:
	if e == 0 {
		l = 1
		n = 0
		goto c
	}
	k = Fn12722(m, e)
	a = m.M
	if k == 0 {
		goto p
	}
	if e == 0 {
		goto t
	}
	base.MemoryCopy(m, k, t, e)
t:
	l = k
	n = e
	goto c
}
func Fn10744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, y, z, j, f, A, B, C, D, d, k, l, E, F int32
	var G, H, g, n, I, o, b, J, p, e, h, q, i, r, s, t int32
	var u int32
	var K, L, N, O, P, Q, R, S, v int64
	w = m.G0
	c = w - 48
	m.G0 = c
	x = Fn2180(m, l1, l2, l3, 0)
	a = m.M
	if x != -1 {
		v = 0
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	j = z + 88
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if f == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, _consts[228]))
	if B == 2 {
		goto f
	}
	C = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = C
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	E = *(*int32)(unsafe.Add(a, _consts[228]))
	if E != 2 {
		goto g
	}
	Fn4273(m, l)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = k
	G = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if G == F {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	H = *(*int32)(unsafe.Add(a, _consts[229]))
	if A == H {
		goto h
	}
	g = c + 8
	n = 0
	I = m.G0
	o = 48
	b = I - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(J)
	Fn11411(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	m.G0 = b + o
i:
	i = c + 8
	P = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	v = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, l3)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	m.G0 = c + 48
	return
h:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = 8
	e = c + p
	h = Fn12722(m, p)
	a = m.M
	if h != 0 {
		goto j
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, d+4)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	goto i
}
func Fn10768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, g, h, c, n, d, e, o, f, i, p, q, b, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(g) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto d
	}
	e = 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn12723(m, 72)
	a = m.M
	if b != 0 {
		j = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = Fn12723(m, c)
	a = m.M
	if d == 0 {
		goto f
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, n, c)
	e = d
	goto a
}
func Fn10921(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, g, G, H, I, J, e, h, q, K, r, s, t, u, v int32
	var w, L, i, j, x, y, z, N, O, P, k, l, Q, R, A, S int32
	var T, U, c, V, n, B, W, X, C, f, D, E, Y, d, Z, aa int32
	var o, ab, ac, ad, p int32
	_, _ = K, ab
	F = m.G0
	b = F - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[221]))
	if g <= -1 {
		goto f
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = g + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if H == G {
		goto g
	}
	I = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if h == 1 {
		goto h
	}
	q = h
i:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(q)
	if h != 1 {
		goto b
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	if r == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[225]))
	if u == t {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[226]))
	L = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = v
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(v)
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
	if L == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = e + 16
g:
	Fn9376(m, b+8, l0+40, 0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto n
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, R, 16907809)
	a = m.M
	c = Q
c:
	if c == 0 {
		goto o
	}
	if P == 0 {
		o = c
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = c
e:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ac + -1
	m.G0 = b + 48
	return o
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G0
	p = ad - 16
	m.G0 = p
	if g != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = I
	goto i
k:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(N)
	goto b
j:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B != 0 {
		goto r
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	C = X + 88
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	if f == W {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	o = 0
	goto e
n:
	if k != 0 {
		A = 0
		S = Fn3050(m, k, l, 1, A, A)
		a = m.M
		c = S
		goto c
	}
	if l == 0 {
		c = 20275416
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, U, 16907861)
	a = m.M
	c = T
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, B, Z, aa)
	a = m.M
	goto a
q:
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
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
func Fn10926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, g, G, H, I, J, e, h, q, K, r, s, t, u, v int32
	var w, L, i, j, x, y, z, N, O, P, k, l, Q, R, A, S int32
	var T, U, c, V, n, B, W, X, C, f, D, E, Y, d, Z, aa int32
	var o, ab, ac, ad, p int32
	_, _ = K, ab
	F = m.G0
	b = F - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[221]))
	if g <= -1 {
		goto f
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = g + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if H == G {
		goto g
	}
	I = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if h == 1 {
		goto h
	}
	q = h
i:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(q)
	if h != 1 {
		goto b
	}
	K = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(r)
	if r == s {
		goto j
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[225]))
	if u == t {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[226]))
	L = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = v
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(v)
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
	if L == 0 {
		goto b
	}
	Fn12725(m, w)
	a = m.M
b:
	m.G0 = e + 16
g:
	Fn9376(m, b+8, l0+40, 0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < l {
		goto n
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, R, 16907809)
	a = m.M
	c = Q
c:
	if c == 0 {
		goto o
	}
	if P == 0 {
		o = c
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = c
e:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ac + -1
	m.G0 = b + 48
	return o
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = m.G0
	p = ad - 16
	m.G0 = p
	if g != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = I
	goto i
k:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(N)
	goto b
j:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B != 0 {
		goto r
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	C = X + 88
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	if f == W {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	o = 0
	goto e
n:
	if k != 0 {
		A = 0
		S = Fn3050(m, k, l, 1, A, A)
		a = m.M
		c = S
		goto c
	}
	if l == 0 {
		c = 20275416
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, U, 16907861)
	a = m.M
	c = T
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn8567(m, B, Z, aa)
	a = m.M
	goto a
q:
	Y = m.G0
	d = Y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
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
func Fn10960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, c, p, V, W, X, Y, l, q, z, Z, A, B, C, D, E int32
	var F, aa, r, s, G, H, I, ab, b, t, u, ac, J, ad, ae, h int32
	var v, d, af, K, n, o, f, e, ag, ah, L, N, ai, aj, ak, O int32
	var al, P, Q, am, an, g, R, S, ao, ap, aq, i, j, ar, as, w int32
	var x, at, au, T, av, aw, ax, k, ay, az, aA, aB, y int32
	_, _ = Z, az
	U = m.G0
	c = U - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, _consts[221]))
	if p <= -1 {
		goto i
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = p + 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if W == V {
		goto j
	}
	X = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	q = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if q == 1 {
		goto k
	}
	z = q
l:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(z)
	if q != 1 {
		goto c
	}
	Z = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(A)
	if A == B {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[225]))
	if D == C {
		goto n
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[226]))
	aa = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = E
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(E)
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
	Fn2144(m, s)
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
	Fn12725(m, F)
	a = m.M
c:
	m.G0 = l + 16
j:
	b = l0 + 8
	t = 24
	u = 20
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if ac != 1 {
		i = t
		j = u
		goto a
	}
	J = c + 8
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != 1 {
		goto p
	}
	K = l0 + 12
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ai != 1 {
		i = t
		j = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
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
	R = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = am
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	if ao == 3 {
		goto t
	}
	Fn9157(m, Q, g+4)
	a = m.M
h:
	m.G0 = g + 16
	i = P
	j = O
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b+j)))
	as = *(*int32)(unsafe.Add(a, uint32(b+i)))
	Fn10961(m, c+20, ar, as, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if -1 < x {
		goto u
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, au, 16907809)
	a = m.M
	k = at
d:
	if k != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if !(ay < 1) {
			Fn12726(m, w)
			a = m.M
		}
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, _consts[221])) = aA + -1
		m.G0 = c + 32
		return k
	}
	Fn8544(m, 19763332)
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
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, y+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = X
	goto l
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(ab)
	goto c
m:
	Fn10203(m, l+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8634(m, o, n, e, f, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 0 {
		K = l0 + 20
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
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
	Fn8634(m, v, h, d, h, 20105264)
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
	Fn4273(m, S)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = R
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if aq == ap {
		goto h
	}
	Fn8563(m)
	a = m.M
	goto h
u:
	if w != 0 {
		T = 0
		av = Fn3050(m, w, x, 1, T, T)
		a = m.M
		k = av
		goto d
	}
	if x == 0 {
		k = 20275416
		goto d
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ax, 16907861)
	a = m.M
	k = aw
	goto d
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, h, t, ah, ai, aj, ak, n, u, D, al, E, F, G, H, I int32
	var J, am, v, w, K, L, N, an, b, x, y, ao, O, ap, aq, i int32
	var z, c, ar, P, o, p, e, d, as, at, Q, R, au, av, aw, S int32
	var ax, T, U, ay, az, f, V, W, aA, aB, aC, j, k, X, A, aD int32
	var aE, Y, aF, aG, aH, l, aI, q, r, aJ, aK, Z, g, aa, ab, ac int32
	var ad, B, ae, aL, af, aM, s, aN, aO, aP, C int32
	_, _ = al, aN
	ag = m.G0
	h = ag - 16
	m.G0 = h
	t = *(*int32)(unsafe.Add(a, _consts[221]))
	if t <= -1 {
		goto i
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = t + 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if ai == ah {
		goto j
	}
	aj = 0
	ak = m.G0
	n = ak - 16
	m.G0 = n
	u = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if u == 1 {
		goto k
	}
	D = u
l:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(D)
	if u != 1 {
		goto c
	}
	al = 0
	E = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(E)
	if E == F {
		goto m
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[225]))
	if H == G {
		goto n
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[226]))
	am = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = I
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(I)
	v = G
o:
	w = *(*int32)(unsafe.Add(a, uint32(J+v)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	if L != 0 {
		goto f
	}
	Fn2144(m, w)
	a = m.M
f:
	N = v + 4
	if H<<2 != N {
		v = N
		goto o
	}
	if am == 0 {
		goto c
	}
	Fn12725(m, J)
	a = m.M
c:
	m.G0 = n + 16
j:
	b = l0 + 8
	x = 24
	y = 20
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if ao != 1 {
		j = x
		k = y
		goto a
	}
	O = h + 8
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap != 1 {
		goto p
	}
	P = l0 + 12
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto b
	}
	if uint32(o) < uint32(e) {
		goto b
	}
	if d == o {
		goto g
	}
	if d == 0 {
		goto r
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(p+d))))
	if as <= -65 {
		goto b
	}
r:
	if e == o {
		goto g
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(p+e))))
	if at <= -65 {
		goto b
	}
g:
	Q = e - d
	R = p + d
s:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if au != 1 {
		j = x
		k = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw != 47 {
		j = x
		k = y
		goto a
	}
	S = 76
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if ax == 3 {
		j = 80
		k = S
		goto a
	}
	T = 80
	U = l0 + T
	ay = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, _consts[221])) = ay
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if aA == 3 {
		goto t
	}
	Fn9157(m, U, f+4)
	a = m.M
h:
	m.G0 = f + 16
	j = T
	k = S
a:
	X = *(*int32)(unsafe.Add(a, uint32(b+k)))
	A = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if -1 < A {
		goto u
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aE, 16907809)
	a = m.M
	l = aD
d:
	if l == 0 {
		goto v
	}
	aI = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	if r == aI {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22]))) = aK + -1
	Fn2197(m, r)
	a = m.M
	g = r
x:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(4))
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	B = g + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	ae = g + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aL&3
	af = aa + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	s = g
y:
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(s)+16)) = l
		aN = 0
		aO = *(*int32)(unsafe.Add(a, _consts[221]))
		*(*int32)(unsafe.Add(a, _consts[221])) = aO + -1
		m.G0 = h + 16
		return s
	}
	Fn8544(m, 19763332)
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
	aP = m.G0
	C = aP - 16
	m.G0 = C
	if t != -1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, C+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = aj
	goto l
n:
	an = 0
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(an)
	goto c
m:
	Fn10203(m, n+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8634(m, p, o, d, e, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != 0 {
		P = l0 + 20
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto e
	}
	if uint32(c) < uint32(i) {
		goto A
	}
	if i == c {
		goto e
	}
B:
	Fn8634(m, z, i, c, i, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = i - c
	R = z + c
	goto s
A:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(z+c))))
	if ar < -64 {
		goto B
	}
	goto e
t:
	Fn4273(m, W)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = V
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if aC == aB {
		goto h
	}
	Fn8563(m)
	a = m.M
	goto h
u:
	if X != 0 {
		Y = 0
		aF = Fn3050(m, X, A, 1, Y, Y)
		a = m.M
		l = aF
		goto d
	}
	if A == 0 {
		l = 20275416
		goto d
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aH, 16907861)
	a = m.M
	l = aG
	goto d
C:
	s = 0
	goto y
w:
	Z = Fn4222(m, 20216096, 1)
	a = m.M
	if Z != 0 {
		g = Z
		goto x
	}
	goto C
z:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, e, q, r, f, g, h, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 257
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19623718, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8678(m, b+8, 19623730, 7, l0, 4922)
	a = m.M
	e = 5
	q = Fn8678(m, p, 19623713, e, l0+256, 4869)
	a = m.M
	r = Fn8678(m, q, 19623737, e, b+4, 4870)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19774971, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19630533, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, q, e, f, r, g, s, t, h, i, j int32
	var c, u, v, w, x, y, z, A, B, C, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 2
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 19623787, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 5
	f = 4869
	r = Fn8678(m, b+8, 19623713, e, l0, f)
	a = m.M
	g = 1
	s = Fn8678(m, r, 19623737, e, l0+g, f)
	a = m.M
	t = Fn8678(m, s, 19623756, e, b+4, 4870)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != g {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19774971, 1)
				a = m.M
				d = C
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19630533, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, j, q, r, s, t, g int32
	var k, u, v, w, x, y, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776235, 15)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[249])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[250]))))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q, r)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = y
	goto a
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[248]))))
	w = Fn9216(m, b, u, v)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = Fn9216(m, b, 19630309, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, j, q, r, s, t, g int32
	var k, u, v, w, x, y, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776235, 15)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[253])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[254]))))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q, r)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = y
	goto a
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[252]))))
	w = Fn9216(m, b, u, v)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = Fn9216(m, b, 19630309, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11436(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, D, E, n, F, G, H, I, h, i, o, J, p, q, r, s int32
	var t, u, K, j, k, v, w, x, L, c, d, y, e, l, z, A int32
	var f, N, O, P, Q, b, B, C int32
	_ = J
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n != 0 {
		goto e
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[221])) = E
	G = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if G == F {
		goto g
	}
	H = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	i = int32(*(*uint8)(unsafe.Add(a, _consts[222])))
	if i == 1 {
		goto h
	}
	o = i
i:
	*(*uint8)(unsafe.Add(a, _consts[222])) = uint8(o)
	if i != 1 {
		goto a
	}
	J = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(p)
	if p == q {
		goto j
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[225]))
	if s == r {
		goto k
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[226]))
	K = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, _consts[227])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[225])) = t
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(t)
	j = r
l:
	k = *(*int32)(unsafe.Add(a, uint32(u+j)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	x = j + 4
	if s<<2 != x {
		j = x
		goto l
	}
	if K == 0 {
		goto a
	}
	Fn12725(m, u)
	a = m.M
a:
	m.G0 = h + 16
g:
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < uint32(c) {
		goto c
	}
	d = c << 2
	if 2147483645 <= uint32(d) {
		goto c
	}
	if d != 0 {
		goto m
	}
	e = 4
n:
	if uint32(c) < 2 {
		goto o
	}
	l = d + -4
	if l == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), l)
p:
	z = l + e
q:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N == 0 {
		b = f
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		b = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12726(m, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	b = Q
d:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(B)
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	return C
e:
	Fn4781(m, n)
	a = m.M
	goto f
h:
	o = H
	goto i
k:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(L)
	goto a
j:
	Fn10203(m, h+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = Fn12723(m, d)
	a = m.M
	if y == 0 {
		goto s
	}
	e = y
	goto n
o:
	if c == 0 {
		goto r
	}
	z = e
	goto q
}
func Fn11481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, j, q, r, s, t, g int32
	var k, u, v, w, x, y, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776235, 15)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[257])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[258]))))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q, r)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = y
	goto a
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[256]))))
	w = Fn9216(m, b, u, v)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = Fn9216(m, b, 19630309, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, e, n, b, o, p, f, g, q, w, r, s, h, x, y int32
	var d, i, t, j, k, l int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	n = 4
	u = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) == 0 {
		goto i
	}
	j = 0
	k = e
	l = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(u)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		j = 0
		k = e
		l = n
		goto c
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		p = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto l
	}
	f = 48
e:
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto a
	}
	q = l5 * l1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, g, l2, q)
m:
	Fn12726(m, l2)
	a = m.M
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	t = 0
n:
	j = b
	k = t
	l = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	t = e
	goto n
b:
	if d != 0 {
		i = d
		goto f
	}
	goto a
j:
	if b != 0 {
		goto o
	}
	i = l4
	goto f
k:
	w = Fn12728(m, l2, b)
	a = m.M
	d = w
	goto b
d:
	f = p
	goto e
p:
	if o != 0 {
		goto q
	}
	f = 48
	goto e
l:
	o = Fn12731(m, 16, b)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	p = 0
	goto d
o:
	if uint32(l4) <= uint32(b) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		s = 28
		goto g
	}
	if uint32(b) <= 4294967228 {
		goto s
	}
	h = 48
h:
	if h != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
r:
	y = Fn12723(m, b)
	a = m.M
	d = y
	goto b
g:
	h = s
	goto h
t:
	if r != 0 {
		goto u
	}
	h = 48
	goto h
s:
	r = Fn12731(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	s = 0
	goto g
}
func Fn11675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, B, q, C, b, D, E, c, F, d, G, l, H, g, h, I int32
	var e, r, J, s, n, t, K, L, N, O, P, o, Q, i, j, R int32
	var f, u, S, v, p, w, T, U, V, W, X, x, Y, y, z int32
	var A int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(k) <= uint32(l2) {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = C + l2<<(uint(q)%32)
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	switch D {
	default:
		z = q
	case 2:
		goto f
	case 4, 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8, 9:
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+z))) = l3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	return
g:
	z = 12
	goto j
b:
	x = B + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(x+k<<4) <= uint32(y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != Q {
		goto c
	}
	i = 4
	j = b + i
	R = m.G0
	f = R - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = u << 1
	if uint32(i) < uint32(v) {
		goto k
	}
	p = i
l:
	w = 4
	Fn11529(m, f+i, u, S, p, w, w)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T != 1 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, U, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != H {
		goto d
	}
	g = 4
	h = b + g
	I = m.G0
	e = I - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = r << 1
	if uint32(g) < uint32(s) {
		goto n
	}
	n = g
o:
	t = 4
	Fn11529(m, e+g, r, J, n, t, t)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 1 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = m.G0
	d = F - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19773752
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19773788
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	A = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(P+l<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 1
	goto b
n:
	n = s
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	m.G0 = e + 16
	goto d
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(X+o<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1
	goto b
k:
	p = v
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = W
	m.G0 = f + 16
	goto c
}
func Fn11715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, ah, l, f, g, ai, x, aj, n, y, z, A, B, C, D, E int32
	var F, h, i, ak, G, al, o, H, I, J, K, L, N, O, P, Q int32
	var R, am, an, j, ao, S, s, T, p, k, d, ap, q, U, aq, c int32
	var t, V, u, W, ar, X, v, w, as, at, au, av, aw, r, Y, Z int32
	var aa, ab, ac, ad, ae, af, ax, e int32
	var ay, ag int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	ah = m.G0
	l = ah - 16
	m.G0 = l
	if b <= -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(f) {
		F = b
		goto e
	}
	g = b - f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(ai-f) {
		n = f
		goto f
	}
	x = 4
	Fn11525(m, l0, f, g, x, x)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = aj
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 2
	A = y + n<<(uint(z)%32)
	if uint32(g) < uint32(z) {
		D = n
		E = A
		goto g
	}
	B = g<<2 + -4
	if B == 0 {
		goto h
	}
	base.MemoryFill(m, A, int32(0), B)
h:
	C = n + g
	D = C + -1
	E = y + C<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = D + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b) <= uint32(h) {
		P = b
		goto i
	}
	i = b - h
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) <= uint32(ak-h) {
		o = h
		goto j
	}
	G = 4
	Fn11525(m, l0+12, h, i, G, G)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = al
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 2
	J = H + o<<(uint(I)%32)
	if uint32(i) < uint32(I) {
		N = J
		O = o
		goto k
	}
	K = i<<2 + -4
	if K == 0 {
		goto l
	}
	base.MemoryFill(m, J, int32(0), K)
l:
	L = o + i
	N = H + L<<2 + -4
	O = L + -1
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = O + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	m.G0 = l + 16
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if R != 0 {
		goto m
	}
	j = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	S = ao << 1
	if uint32(S) < uint32(j) {
		goto o
	}
	s = S
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	ag = ay * base.I64_extend_i32_u(j)
	if base.I32_wrap_i64(int64(uint64(ag)>>32)) != 0 {
		goto a
	}
	T = base.I32_wrap_i64(ag)
	p = T + s
	if uint32(p) < uint32(T) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(p) <= uint32(k) {
		af = p
		goto b
	}
	d = p - k
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) <= uint32(ap-k) {
		r = k
		goto c
	}
	q = l0 + 28
	U = 4
	aq = m.G0
	c = aq - 16
	m.G0 = c
	t = d + k
	if uint32(d) <= uint32(t) {
		goto q
	}
	V = 0
	Fn8633(m, V, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(int32(19769232))
	Fn8594(m, 16779088, l+8, 19773004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+R<<3+-4)))
	j = an
	goto n
o:
	s = j
	goto p
a:
	ax = m.G0
	e = ax - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(e))) = 19772824
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16780778, e+8, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	return
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = 2
	aa = Y + r<<(uint(Z)%32)
	if uint32(d) < uint32(Z) {
		ad = r
		ae = aa
		goto r
	}
	ab = d<<2 + -4
	if ab == 0 {
		goto s
	}
	base.MemoryFill(m, aa, int32(0), ab)
s:
	ac = r + d
	ad = ac + -1
	ae = Y + ac<<2 + -4
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = ad + 1
	goto b
t:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = aw
	goto c
q:
	u = 4
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = W << 1
	if uint32(t) < uint32(X) {
		goto u
	}
	v = t
v:
	if uint32(v) < uint32(u) {
		goto w
	}
	w = v
x:
	Fn11529(m, c+u, W, ar, w, U, U)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 1 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, at, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = X
	goto v
w:
	w = u
	goto x
y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = av
	m.G0 = c + 16
	goto t
}
func Fn11742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, c, g, h, o, p, q, r, e, s, t, u, i, v int32
	var d int32
	var j, k, l int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774958, 13)
	a = m.M
	if o != 0 {
		d = f
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(q)
	j = 32
	k = base.I64_extend_i32_u(int32(4972))<<(uint(j)%64) | base.I64_extend_i32_u(b+14)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = base.I64_extend_i32_u(int32(4968))<<(uint(j)%64) | base.I64_extend_i32_u(b+15)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	r = Fn8682(m, c, g, 16779204, b+16)
	a = m.M
	if r != 0 {
		d = f
		goto a
	}
	e = 1
c:
	s = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774836, 2)
	a = m.M
	if s == 0 {
		goto d
	}
	d = 1
a:
	m.G0 = b + 32
	return d
b:
	v = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, 19774971, 1)
	a = m.M
	d = v
	goto a
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	u = Fn8682(m, c, g, 16779204, b+16)
	a = m.M
	if u != 0 {
		d = f
		goto a
	}
	i = e + 1
	if i != 256 {
		e = i
		goto c
	}
	goto b
	goto b
}
func Fn11745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 96
	a = g - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19777652
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 19777636
	c = 19777604
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19775300
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19777620
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19776504
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19777080
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 72
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l0 + 93
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 64
	e = 92
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 91
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + 90
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 89
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 48
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + 88
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = l0 + 80
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + e
	f = 11
	h = Fn9323(m, l1, 19776536, 6, 19777820, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn11775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, f, g, i, o, p, q, r, s, t, u, v, j, k int32
	var w, c int32
	var l, d, h int64
	n = m.G0
	b = n - 16
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = l & 4398046511103
	h = int64(uint64(l) >> 42)
	if h != 4194303 {
		goto b
	}
	if d == 0 {
		goto c
	}
b:
	if h == 4194303 {
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(h)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b)
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn8682(m, e, f, 16780778, b+8)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	if d == 0 {
		c = g
		goto a
	}
	i = 1
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, e, 20105580, i)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	j = e
	k = f
e:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4979))<<32 | base.I64_extend_i32_u(b)
	w = Fn8682(m, j, k, 16780778, b+8)
	a = m.M
	c = w
a:
	m.G0 = b + 16
	return c
d:
	if base.B2i32(d == 0) == 0 {
		goto f
	}
	c = 0
	goto a
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19777106, 3)
	a = m.M
	c = t
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = u
	k = v
	goto e
}
func Fn11848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, e, k, l, f, n, d, o, p, q, c int32
	var g, h int64
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	Fn11010(m, b+28, l1+48, b+8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 2 {
		goto b
	}
	if e != 1 {
		f = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	f = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 48
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = 19776722
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19767144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 44
	h = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(h)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19776756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(g)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(g)%64) | base.I64_extend_i32_u(b+28)
	n = m.G0
	d = n - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16778523
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19766472
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, j, q, r, s, t, g int32
	var k, u, v, w, x, y, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776235, 15)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[261])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[262]))))
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q, r)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = y
	goto a
c:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[260]))))
	w = Fn9216(m, b, u, v)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = Fn9216(m, b, 19630309, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, e, f, g, r, s, t, h, u, i, j, k, v, w, l int32
	var x, n, o, p, y, c, z, A, d, B int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(e) {
		goto b
	}
	g = l1 + 4
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11831(m, b+4, g, s, t, e, f)
	a = m.M
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == h {
		k = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) < uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	k = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 16
	return
f:
	A = m.G0
	d = A - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19767312
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11830(m, b+4, g, v, w, e, f)
	a = m.M
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == l {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) < uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	p = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
}
func Fn11995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, h, e, c, g, l, v, w, x, i, y, z, n, j, A, b int32
	var B, o, C, p, D, E, f, F, q, G, d int32
	var k, r, s, t int64
	u = m.G0
	h = u - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(c) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto c
	}
	if uint32(g) <= uint32(c) {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+w))))
	if x != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	q = 8
	G = m.G0
	d = G - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = 19773836
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19773820
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + q
	t = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(t)%64) | base.I64_extend_i32_u(d+q)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(t)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19773880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = m.G0
	f = E - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767312
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if B == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + p
	goto a
c:
	if uint32(g) < uint32(e) {
		goto f
	}
	if e == c {
		goto a
	}
	i = 0
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l+c+i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if z != 0 {
		goto h
	}
	n = i + 1
	if e-c != n {
		i = n
		goto g
	}
	goto a
h:
	if i+c == -1 {
		goto e
	}
	goto b
f:
	j = 19776836
	A = m.G0
	b = A - 32
	m.G0 = b
	if uint32(g) < uint32(c) {
		goto i
	}
	if uint32(g) < uint32(e) {
		goto j
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, g, f, w, h, x, i, y, b, z, j, A, B, k, C int32
	var l, D, n, o, p, E, F, q, G, r, s, t, H, d, I, J int32
	var e, K int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(g) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == 0 {
		goto d
	}
	h = c + 4
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	y = m.G0
	b = y - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(i) < uint32(f) {
		goto a
	}
	if uint32(f+1) < uint32(g) {
		goto a
	}
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn11010(m, b+28, l1+48, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 2 {
		goto e
	}
	if j != 1 {
		k = 0
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	m.G0 = b + 48
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D == l {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	p = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
b:
	m.G0 = c + 16
	return
i:
	J = m.G0
	e = J - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11847(m, c+4, l1, E, F, g, f)
	a = m.M
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == q {
		t = q
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(s) < uint32(r) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	t = 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	Fn8600(m, 19776722, 34, b+44, 19767144, 19776756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	u = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(u)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(u)%64) | base.I64_extend_i32_u(b+28)
	Fn8594(m, 16778523, b+8, 19766472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, h, g, t, i, u, j, v, b, w, l, x, y, n, z int32
	var A, B, C, D, E, F, G, e, H, I, J, k, K, o, L, p int32
	var N, O, f, P, Q, d int32
	var q, r int64
	s = m.G0
	c = s - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(h) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == 0 {
		goto e
	}
	i = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if uint32(j) < uint32(g) {
		goto b
	}
	if uint32(g+1) < uint32(h) {
		goto b
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn11010(m, b+28, l0+48, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 2 {
		goto f
	}
	if l != 1 {
		n = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	n = 1
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	m.G0 = b + 48
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 0 {
		goto h
	}
	k = 0
c:
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if K == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L != 0 {
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + p
a:
	m.G0 = c + 16
	return
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = 19773836
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19773820
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 4
	r = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19773880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	O = m.G0
	f = O - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767312
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = 1
	goto c
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(J) < uint32(I) {
		goto j
	}
	goto d
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(E) <= uint32(F) {
		goto d
	}
	G = m.G0
	e = G - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11847(m, c+4, l0, B, C, h, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 0 {
		goto k
	}
	k = 0
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	Fn8600(m, 19776722, 34, b+44, 19767144, 19776756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(q)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(q)%64) | base.I64_extend_i32_u(b+28)
	Fn8594(m, 16778523, b+8, 19766472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, d, f, o, p, q, r, e, s, t, g, h, u, v, i int32
	var w, j, k, l, x, b, y int32
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(d) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(p) <= uint32(d) {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	if q == e {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&255 == e {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if t&255 != e {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + g
a:
	m.G0 = c + 16
	return
f:
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19767312
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	h = 4
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11867(m, c+h, l1+h, u, v, d, f)
	a = m.M
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == i {
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(j) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	l = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn12063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, e, n, b, o, p, f, g, q, w, r, s, h, x, y int32
	var d, i, t, j, k, l int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	n = 4
	u = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) == 0 {
		goto i
	}
	j = 0
	k = e
	l = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(u)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		j = 0
		k = e
		l = n
		goto c
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		p = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto l
	}
	f = 48
e:
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto a
	}
	q = l5 * l1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, g, l2, q)
m:
	Fn12726(m, l2)
	a = m.M
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	t = 0
n:
	j = b
	k = t
	l = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	t = e
	goto n
b:
	if d != 0 {
		i = d
		goto f
	}
	goto a
j:
	if b != 0 {
		goto o
	}
	i = l4
	goto f
k:
	w = Fn12728(m, l2, b)
	a = m.M
	d = w
	goto b
d:
	f = p
	goto e
p:
	if o != 0 {
		goto q
	}
	f = 48
	goto e
l:
	o = Fn12731(m, 16, b)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	p = 0
	goto d
o:
	if uint32(l4) <= uint32(b) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		s = 28
		goto g
	}
	if uint32(b) <= 4294967228 {
		goto s
	}
	h = 48
h:
	if h != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
r:
	y = Fn12723(m, b)
	a = m.M
	d = y
	goto b
g:
	h = s
	goto h
t:
	if r != 0 {
		goto u
	}
	h = 48
	goto h
s:
	r = Fn12731(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	s = 0
	goto g
}
func Fn12118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, l, e, c, C, D, f, E, F, ar, n int32
	var G, H, I, o, J, K, as, p, L, N, O, q, P, at, r, Q int32
	var R, s, S, T, au, av, U, V, aw, W, X, ax, ay, t, Y, g int32
	var d, u, v, Z, aa, ab, ac, az, w, ad, ae, af, x, y, h, ag int32
	var ah, i, aA, z, ai, aj, ak, aB, aC, A, B, aD, aE, j, k, al int32
	var aF int64
	am = m.G0
	b = am - 32
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 5:
		goto f
	}
b:
	l = b + 20
	e = 19780540
	c = 16
	C = Fn12675(m, 19780556, e, 6)
	a = m.M
	if C != 0 {
		goto g
	}
	D = -10
h:
	if 0 < D {
		goto i
	}
	f = 3
j:
	E = f + 2
	F = E << 4
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	n = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264])))
	if uint32(n) < uint32(c) {
		goto k
	}
	G = c
l:
	H = Fn12675(m, ar, e, G)
	a = m.M
	if H != 0 {
		goto m
	}
	I = n - c
n:
	if 0 < I {
		goto o
	}
	o = E
p:
	J = o + 1
	K = J << 4
	as = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	p = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[264])))
	if uint32(p) < uint32(c) {
		goto q
	}
	L = c
r:
	N = Fn12675(m, as, e, L)
	a = m.M
	if N != 0 {
		goto s
	}
	O = p - c
t:
	if 0 < O {
		goto u
	}
	q = J
v:
	P = q << 4
	at = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	r = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[264])))
	if uint32(r) < uint32(c) {
		goto w
	}
	Q = c
x:
	R = Fn12675(m, at, e, Q)
	a = m.M
	if R != 0 {
		goto y
	}
	s = r - c
z:
	if s != 0 {
		U = f
		V = 0
		goto A
	}
	S = int32(uint32(s)>>31) + q
	if 6 < uint32(S) {
		goto B
	}
	T = S << 4
	au = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266])))
	U = au
	V = av
A:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = V
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aw)
	X = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ax != X {
		goto C
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ay)
	al = X
D:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(al)
	m.G0 = b + 32
	return
E:
	Fn8672(m, 19631636, 43, 19830872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	al = 0
	goto D
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if ap^1768125281|(aq^105) != 0 {
		goto b
	}
	j = 19830888
	k = 5
	goto a
f:
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aF != 7234309766870430561 {
		goto b
	}
	j = 19830893
	k = 8
	goto a
d:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (an^28257|(ao^121))&65535 != 0 {
		goto b
	}
	j = 19830901
	k = 3
	goto a
g:
	D = C
	goto h
i:
	f = 0
	goto j
k:
	G = n
	goto l
m:
	I = H
	goto n
o:
	o = f
	goto p
B:
	W = 7
	Fn8611(m, W, W, 19951276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = p
	goto r
s:
	O = N
	goto t
u:
	q = o
	goto v
w:
	Q = r
	goto x
y:
	s = R
	goto z
C:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto E
	}
	Y = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = 0
	switch g {
	case 0:
		A = d
		B = d
		goto c
	case 1:
		h = d
		ag = d
		goto F
	default:
	}
	u = 0
	v = g
G:
	Z = int32(uint32(v) >> 1)
	aa = Z + u
	ab = 4
	ac = t + aa<<(uint(ab)%32)
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = *(*int32)(unsafe.Add(a, uint32(ac+ab)))
	if uint32(w) < uint32(l2) {
		goto H
	}
	ad = l2
I:
	ae = Fn12675(m, az, l1, ad)
	a = m.M
	if ae != 0 {
		goto J
	}
	af = w - l2
K:
	if 0 < af {
		goto L
	}
	x = aa
M:
	y = v - Z
	if 1 < uint32(y) {
		u = x
		v = y
		goto G
	}
	h = x
	ag = y
F:
	ah = 4
	i = t + h<<(uint(ah)%32)
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i+ah)))
	if uint32(z) < uint32(l2) {
		goto N
	}
	ai = l2
O:
	aj = Fn12675(m, aA, l1, ai)
	a = m.M
	if aj != 0 {
		goto P
	}
	ak = z - l2
Q:
	if ak != 0 {
		A = d
		B = ag
		goto c
	}
	if uint32(g) <= uint32(h) {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = aC
	B = aB
c:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(Y))) = A
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = aE
	k = aD
	goto a
R:
	Fn8611(m, h, g, 19830852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ad = w
	goto I
J:
	af = ae
	goto K
L:
	x = u
	goto M
N:
	ai = z
	goto O
P:
	ak = aj
	goto Q
}
func Fn12158(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, y, s, d, e, z, f, h, A, b, B, k, i, C, t, n int32
	var D, u, E, g, v, o, c, F, l, j, G, w, p, H, x, I int32
	var q int32
	r = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(y)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == d {
		q = r
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = m.G0
	f = z - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(A)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	if b == 0 {
		goto b
	}
	if uint32(b) < uint32(h) {
		goto g
	}
	if b == h {
		goto b
	}
h:
	Fn8634(m, e, h, b, h, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11158(m, e, d, c, d, 19779908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return q
c:
	c = o + s
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(d) {
		goto i
	}
	if c == d {
		goto d
	}
	goto f
j:
	if 2048 <= uint32(g) {
		goto k
	}
	o = 2
	goto c
l:
	if 128 <= uint32(g) {
		goto j
	}
	o = 1
	goto c
b:
	if b == h {
		goto m
	}
	k = e + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if i <= -1 {
		goto n
	}
	g = i & 255
e:
	m.G0 = f + 16
	goto l
g:
	B = int32(*(*int8)(unsafe.Add(a, uint32(e+b))))
	if B < -64 {
		goto h
	}
	goto b
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	g = u<<6 | E&63 | n<<18&1835008
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(f+4)
	Fn8594(m, 16778016, f+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	t = C & 63
	n = i & 31
	if !(4294967263 < uint32(i)) {
		g = n<<6 | t
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	u = t<<6 | D&63
	if 4294967280 <= uint32(i) {
		goto o
	}
	g = u | n<<12
	goto e
k:
	if uint32(g) < 65536 {
		goto p
	}
	v = 4
q:
	o = v
	goto c
p:
	v = 3
	goto q
d:
	if c == d {
		q = r
		goto a
	}
	l = e + c
	j = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if j <= -1 {
		goto r
	}
	return j & 255
i:
	F = int32(*(*int8)(unsafe.Add(a, uint32(e+c))))
	if F < -64 {
		goto f
	}
	goto d
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	w = G & 63
	p = j & 31
	if !(4294967263 < uint32(j)) {
		return p<<6 | w
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	x = w<<6 | H&63
	if !(4294967280 <= uint32(j)) {
		return x | p<<12
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	q = x<<6 | I&63 | p<<18&1835008
	goto a
}
func Fn12274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, e, n, b, o, p, f, g, q, w, r, s, h, x, y int32
	var d, i, t, j, k, l int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	n = 4
	u = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) == 0 {
		goto i
	}
	j = 0
	k = e
	l = n
c:
	*(*int32)(unsafe.Add(a, uint32(l0+l))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
i:
	b = base.I32_wrap_i64(u)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		j = 0
		k = e
		l = n
		goto c
	}
	if l1 == 0 {
		goto j
	}
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		p = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto l
	}
	f = 48
e:
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto a
	}
	q = l5 * l1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, g, l2, q)
m:
	Fn12726(m, l2)
	a = m.M
	i = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	t = 0
n:
	j = b
	k = t
	l = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	t = e
	goto n
b:
	if d != 0 {
		i = d
		goto f
	}
	goto a
j:
	if b != 0 {
		goto o
	}
	i = l4
	goto f
k:
	w = Fn12728(m, l2, b)
	a = m.M
	d = w
	goto b
d:
	f = p
	goto e
p:
	if o != 0 {
		goto q
	}
	f = 48
	goto e
l:
	o = Fn12731(m, 16, b)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	p = 0
	goto d
o:
	if uint32(l4) <= uint32(b) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		s = 28
		goto g
	}
	if uint32(b) <= 4294967228 {
		goto s
	}
	h = 48
h:
	if h != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
r:
	y = Fn12723(m, b)
	a = m.M
	d = y
	goto b
g:
	h = s
	goto h
t:
	if r != 0 {
		goto u
	}
	h = 48
	goto h
s:
	r = Fn12731(m, 16, b)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	s = 0
	goto g
}
func Fn12454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, E, e, F, G, t, H, f, I, u, b, v, g, J, K, L int32
	var N, k, l, O, P, ah, Q, ai, n, aj, c, h, R, S, o, T int32
	var w, ak, al, U, x, am, V, W, X, i, y, Y, z, Z, A, p int32
	var B, aa, q, r, an, d, j, ab, ac, s, ad, C, ao, ap, ae, D int32
	var aq, af int32
	_, _ = am, aq
	ag = *(*int32)(unsafe.Add(a, _consts[220]))
	if ag != -1 {
		goto l
	}
	Fn12409(m)
	a = m.M
l:
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[220]))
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
	n = *(*int32)(unsafe.Add(a, _consts[267]))
	if n == ai {
		w = l2
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[268]))
	c = l2
	h = aj
	R = n
q:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S != f {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn12725(m, f)
	a = m.M
s:
	return 0
a:
	y = i << 2
	Y = y + 8
	z = *(*int32)(unsafe.Add(a, _consts[269]))
	if e != z {
		goto t
	}
	Z = Fn12728(m, z, Y)
	a = m.M
	if Z != 0 {
		p = Z
		goto d
	}
u:
	Fn12726(m, l2)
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
	al = *(*int32)(unsafe.Add(a, _consts[268]))
	U = n << 2
	x = Fn12728(m, al, U+4)
	a = m.M
	if x == ak {
		goto e
	}
	am = 0
	*(*int32)(unsafe.Add(a, _consts[268])) = x
	*(*int32)(unsafe.Add(a, _consts[267])) = n + 1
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
	*(*int32)(unsafe.Add(a, _consts[269])) = p
	*(*int32)(unsafe.Add(a, _consts[220])) = p
	aa = p + i<<2
	*(*int32)(unsafe.Add(a, uint32(aa))) = l0
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = B
	if l2 == B {
		af = B
		goto A
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[267]))
	if r == q {
		C = l2
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[268]))
	d = l2
	j = an
	ab = r
B:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	Fn12725(m, q)
	a = m.M
D:
	af = q
A:
	return af
t:
	A = Fn12723(m, Y)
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
	Fn12726(m, z)
	a = m.M
	p = A
	goto d
g:
	if C == 0 {
		goto i
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[268]))
	ae = r << 2
	D = Fn12728(m, ap, ae+4)
	a = m.M
	if D == ao {
		goto i
	}
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[268])) = D
	*(*int32)(unsafe.Add(a, _consts[267])) = r + 1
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
func Fn12510(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn12498(m, 1, g+12)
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
	p = Fn12711(m, l0, -1, 20130276, l1, 2)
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
	X = Fn12498(m, W, 0)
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
func Fn12514(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn12498(m, 1, e+12)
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
	n = Fn12711(m, l0, w, 20130276, l1, 2)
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
	P = Fn12498(m, O, 0)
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
