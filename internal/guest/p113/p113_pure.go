//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p112"
	"math"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, i, d, D, j, f, k, l, e, n, o, E, F, b, p int32
	var g, h, q, r, s, t, u, G, H, v, c, w, I, x, J, y int32
	var K, z, L, N, A, O int32
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+l1<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if i == 0 {
		goto a
	}
	d = i
b:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == l2 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if j != 0 {
		d = j
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = 16
	l = 4
	e = *(*int32)(unsafe.Add(a, uint32(f+l)))
	n = *(*int32)(unsafe.Add(a, uint32(e+l)))
	o = n + k
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(E) < uint32(o) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	q = e
	r = n
	s = o
	t = F
e:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = s
	u = t + r
	if u != 0 {
		goto f
	}
g:
	G = Fn4136(m)
	a = m.M
	c = G
h:
	if c != 0 {
		goto i
	}
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l3
	A = 8
	O = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	*(*int32)(unsafe.Add(a, uint32(d+A))) = O
	return 0
i:
	w = 4
	*(*int32)(unsafe.Add(a, uint32(c+w))) = l3
	I = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	x = I + l1<<2
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 28
	K = *(*int32)(unsafe.Add(a, uint32(J+y)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	z = 8
	L = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	*(*int32)(unsafe.Add(a, uint32(c+z))) = L
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(N+y))) = c
	return 0
f:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	v = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = v
j:
	c = u
	goto h
d:
	b = Fn2361(m, 8208)
	a = m.M
	if b == 0 {
		goto g
	}
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b+p))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	g = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	*(*int32)(unsafe.Add(a, uint32(e+p))) = b
	h = (b+23)&-8 - g
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	q = b
	r = h
	s = h + k
	t = g
	goto e
}
func Fn117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, O, g, t, P, Q, R, S, T, b, h, U, i, V, j int32
	var W, u, k, X, n, e, v, w, x, y, o, z, A, B, p, C int32
	var D, Y, f, E, F, c, G, Z, aa, H, I, J, K, L, N, ab int32
	var ac, ad, ae, af, ag, ah, ai, d, q, l int32
	_ = T
	if l2 == 0 {
		return l1
	}
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	O = m.G0
	g = O - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(s+r)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if P&8 != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4102(m, S, 16945462, g)
	a = m.M
	b = R
g:
	m.G0 = g + 16
	if b == 0 {
		return 0
	}
	h = 0
	if b&3 == h {
		e = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 0 {
		goto h
	}
	E = b - b
i:
	F = 0
	c = Fn3049(m, b, E, 1, F, F)
	a = m.M
	if c == 0 {
		l = h
		goto c
	}
	G = l0 + 20
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	H = Fn1566(m, aa, c)
	a = m.M
	if H < 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	if -1 < H {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		l = h
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		l = h
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
f:
	b = s + 16
	goto g
c:
	return l
b:
	E = f - b
	goto i
a:
	v = e + -5
	w = e + -4
k:
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto k
	}
	B = y
	p = o
l:
	C = 1
	D = B + C
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		B = D
		p = p + C
		goto l
	}
	f = D
	goto b
h:
	i = b + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		f = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		f = j
		goto b
	}
	u = 3
	k = b + u
	if k&u == 0 {
		e = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		f = k
		goto b
	}
	n = b + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	e = n
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	af = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if N != 0 {
		goto m
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ai, 16901162)
	a = m.M
	q = ah
e:
	l = q
	goto c
m:
	d = Fn4697(m, ag, 28)
	a = m.M
	if d == 0 {
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d+24))) = af
	*(*int32)(unsafe.Add(a, uint32(d+20))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ad
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ab
	q = d
	goto e
}
func Fn196(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	if d != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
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
	J = Fn63(m, l0)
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
	P = Fn63(m, l0)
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
	x = Fn758(m, T)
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
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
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
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, G, 16916446)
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
	Fn3721(m, d)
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
	y = Fn74(m, l0, x)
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
	Z = Fn3509(m, y, 1, U, V, W, X, Y)
	a = m.M
	A = Z
	goto f
}
func Fn203(m *base.Module, l0 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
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
	C = Fn63(m, l0)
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
	g = Fn170(m, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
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
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, z, 16916446)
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
	Fn3721(m, b)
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
func Fn217(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, e, f, x, y, V, z, A, B, C, W, X, D, k, E int32
	var F, Y, Z, g, aa, l, ab, ac, ad, ae, G, af, ag, ah, n, H int32
	var ai, aj, ak, o, al, am, b, I, an, ao, J, K, ap, aq, h, ar int32
	var p, as, at, au, av, L, aw, ax, ay, q, N, az, aA, aB, r, aC int32
	var aD, c, O, aE, aF, P, Q, aG, aH, i, aI, s, aJ, aK, aL, aM int32
	var R, aN, aO, aP, t, S, aQ, aR, aS, u, aT, aU, d, T, aV, j int32
	var U, aW int32
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e != 0 {
		goto k
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X != 0 {
		goto d
	}
	D = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto l
	}
	Y = Fn4804(m)
	a = m.M
	Z = Fn3720(m, Y, 1)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	Fn94(m, l0)
	a = m.M
m:
	g = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		b = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != ab {
		goto h
	}
	ac = Fn63(m, l0)
	a = m.M
	if -1 < ac {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	I = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = an + -1
	if b != 0 {
		j = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		goto d
	}
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto o
	}
	ap = Fn4804(m)
	a = m.M
	aq = Fn3720(m, ap, 1)
	a = m.M
	if aq == 0 {
		goto p
	}
o:
	Fn94(m, l0)
	a = m.M
p:
	h = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != as {
		goto i
	}
	at = Fn63(m, l0)
	a = m.M
	if -1 < at {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	O = l0 + 88
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + -1
	if c != 0 {
		j = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto d
	}
	P = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	if Q == 4000 {
		goto r
	}
	aG = Fn4804(m)
	a = m.M
	aH = Fn3720(m, aG, 1)
	a = m.M
	if aH == 0 {
		goto s
	}
r:
	Fn94(m, l0)
	a = m.M
s:
	i = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		d = i
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != aJ {
		goto j
	}
	aK = Fn63(m, l0)
	a = m.M
	if -1 < aK {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
c:
	T = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + -1
	if d != 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
d:
	j = 0
e:
	U = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + -1
	return j
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, W, 16916446)
	a = m.M
	goto g
k:
	f = m.G0
	x = *(*int32)(unsafe.Add(a, uint32(e+788)))
	y = 8192
	if uint32(x+y) < uint32(f) {
		C = 0
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if V != 0 {
		A = 1
		B = x
		goto v
	}
	Fn3721(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	A = base.B2i32(uint32(f) <= uint32(z+y))
	B = z
v:
	C = A & base.B2i32(uint32(B+-16384) <= uint32(f))
u:
	m.G0 = f
	if C == 0 {
		goto g
	}
	goto f
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ae+l<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(G+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ah = Fn69(m, l0, 527)
	a = m.M
	if ah == 0 {
		goto w
	}
	n = Fn75(m, l0)
	a = m.M
	if n == 0 {
		b = g
		goto a
	}
	H = 20
	ai = *(*int32)(unsafe.Add(a, uint32(n+H)))
	aj = *(*int32)(unsafe.Add(a, uint32(n+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	o = Fn3481(m, ag, af, ai, aj, ak)
	a = m.M
	if o == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if al == 0 {
		b = o
		goto a
	}
x:
	am = Fn4116(m)
	a = m.M
	if am == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		b = g
		goto a
	}
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	b = g
	goto a
i:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(av+p<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ax = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ay = Fn69(m, l0, 528)
	a = m.M
	if ay == 0 {
		goto y
	}
	q = Fn75(m, l0)
	a = m.M
	if q == 0 {
		c = h
		goto b
	}
	N = 20
	az = *(*int32)(unsafe.Add(a, uint32(q+N)))
	aA = *(*int32)(unsafe.Add(a, uint32(q+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	r = Fn3482(m, ax, aw, az, aA, aB)
	a = m.M
	if r == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC == 0 {
		c = r
		goto b
	}
z:
	aD = Fn4116(m)
	a = m.M
	if aD == 0 {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
q:
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		c = h
		goto b
	}
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	c = h
	goto b
j:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aM+s<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(R+12)))
	aP = Fn69(m, l0, 529)
	a = m.M
	if aP == 0 {
		goto A
	}
	t = Fn75(m, l0)
	a = m.M
	if t == 0 {
		d = i
		goto c
	}
	S = 20
	aQ = *(*int32)(unsafe.Add(a, uint32(t+S)))
	aR = *(*int32)(unsafe.Add(a, uint32(t+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	u = Fn3483(m, aO, aN, aQ, aR, aS)
	a = m.M
	if u == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT == 0 {
		d = u
		goto c
	}
B:
	aU = Fn4116(m)
	a = m.M
	if aU == 0 {
		d = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto c
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		d = i
		goto c
	}
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	d = i
	goto c
}
func Fn247(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn63(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 3 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn63(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 59 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn63(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 62 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, F, 16916446)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3721(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
		goto d
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto q
}
func Fn249(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, t, j, k, l, n, u, v, o, e, p int32
	var w, q, x, r, d, s, y int32
	f = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
	if g == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 0 {
		goto d
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if v != 0 {
		goto a
	}
	o = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Fn225(m, l0)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if w != 0 {
		goto a
	}
	q = Fn224(m, l0)
	a = m.M
	if q != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	x = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if x != 0 {
		goto a
	}
	r = Fn286(m, l0)
	a = m.M
	if r != 0 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
a:
	d = 0
b:
	s = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, u, 16916446)
	a = m.M
	goto e
d:
	c = m.G0
	h = *(*int32)(unsafe.Add(a, uint32(b+788)))
	i = 8192
	if uint32(h+i) < uint32(c) {
		n = 0
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if t != 0 {
		k = 1
		l = h
		goto g
	}
	Fn3721(m, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = base.B2i32(uint32(c) <= uint32(j+i))
	l = j
g:
	n = k & base.B2i32(uint32(l+-16384) <= uint32(c))
f:
	m.G0 = c
	if n == 0 {
		goto e
	}
	goto c
	goto d
}
func Fn273(m *base.Module, l0 int32) {
	a := m.M
	var w, c, g, h, b, d, i, j, x, k, l, n, o, y, z, p int32
	var A, q, r, s, B, C, D, e, E, t, F, u, f, v, G int32
	w = m.G0
	c = w - 16
	m.G0 = c
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z != 0 {
		goto c
	}
	p = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn243(m, l0)
	a = m.M
	if q == 0 {
		goto d
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	if s != B {
		e = s
		goto f
	}
	C = Fn63(m, l0)
	a = m.M
	if C < 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(E+e<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != r {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = q
c:
	v = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G + -1
	m.G0 = c + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16916446)
	a = m.M
	goto b
e:
	d = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = 8192
	if uint32(i+j) < uint32(d) {
		o = 0
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if x != 0 {
		l = 1
		n = i
		goto k
	}
	Fn3721(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = base.B2i32(uint32(d) <= uint32(k+j))
	n = k
k:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(d))
j:
	m.G0 = d
	if o == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
}
func Fn300(m *base.Module, l0 int32) {
	a := m.M
	var C, e, k, l, c, f, n, o, D, p, q, r, s, E, F, t int32
	var g, G, H, I, h, J, u, K, v, i, w, L, N, O, j, P int32
	var b, Q, R, x, y, S, T, z, U, V, W, X, A, d, B, Y int32
	C = m.G0
	e = C - 16
	m.G0 = e
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if F != 0 {
		goto d
	}
	t = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != G {
		h = g
		goto h
	}
	H = Fn63(m, l0)
	a = m.M
	if H < 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = I
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if K != 54 {
		v = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	v = u
j:
	i = v
k:
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != L {
		j = w
		goto l
	}
	N = Fn63(m, l0)
	a = m.M
	if N < 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = O
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(P+j<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 1 {
		A = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = Fn758(m, R)
	a = m.M
	if x != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = i
d:
	B = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + -1
	m.G0 = e + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, E, 16916446)
	a = m.M
	goto c
g:
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(f) {
		s = 0
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if D != 0 {
		q = 1
		r = n
		goto p
	}
	Fn3721(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(f) <= uint32(p+o))
	r = p
p:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(f))
o:
	m.G0 = f
	if s == 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
f:
	d = A
	goto a
n:
	y = Fn74(m, l0, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+12)))
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = 20
	U = *(*int32)(unsafe.Add(a, uint32(b+z)))
	V = *(*int32)(unsafe.Add(a, uint32(b+24)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	X = Fn3509(m, y, 1, S, T, U, V, W)
	a = m.M
	A = X
	goto f
}
func Fn434(m *base.Module, l0 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto d
	}
	Fn4733(m, 16797950, 17038996)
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
	b = Fn78(m, l0)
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
	if D == 20159388 {
		f = b
		goto g
	}
f:
	s = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(b+24)))
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn130(m, l0, E, F, G, H, I, 16895522, s)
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
	K = *(*int32)(unsafe.Add(a, _consts[3]))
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
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16916446)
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
	Fn3721(m, c)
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
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto d
	}
	Fn4733(m, 16797950, 17038996)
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
	b = Fn78(m, l0)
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
	if D != 20159388 {
		f = b
		goto g
	}
f:
	s = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	G = *(*int32)(unsafe.Add(a, uint32(b+24)))
	H = *(*int32)(unsafe.Add(a, uint32(b+28)))
	I = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn130(m, l0, E, F, G, H, I, 16895567, s)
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
	K = *(*int32)(unsafe.Add(a, _consts[3]))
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
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16916446)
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
	Fn3721(m, c)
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
func Fn447(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, o, g, h, i, p, j, k, q, l, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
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
func Fn448(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, e, b, g, p, h, i, q, j, k, l, r, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	if c < 0 {
	} else {
		d = c << 6
		f = c + 1
		for {
			e = 0
			b = l0 + d
			g = *(*int32)(unsafe.Add(a, uint32(b+2792)))
			if g < e {
				h = e
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)))
				h = p + g
			}
			*(*int32)(unsafe.Add(a, uint32(b+2780))) = h
			i = *(*int32)(unsafe.Add(a, uint32(b+2796)))
			if i < 0 {
				j = e
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0)))
				j = q + i
			}
			*(*int32)(unsafe.Add(a, uint32(b+2784))) = j
			k = 0
			l = *(*int32)(unsafe.Add(a, uint32(b+2804)))
			if l < k {
				n = k
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l0)))
				n = r + l
			}
			*(*int32)(unsafe.Add(a, uint32(b+2800))) = n
			o = f + -1
			if 0 < o {
				d = d + -64
				f = o
				continue
			}
			break
			break
		}
	}
	return
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, c, d, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+480)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	switch l2 + -60 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	if l2 != 3 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	c = g
d:
	d = -1
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = d
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = c
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = d
	if l3 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+476)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = i
b:
	return l2
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	c = b
	goto d
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, az, f, G, aA, H, d, z, A, B, C, I, J, K, aB, j int32
	var k, l, L, N, O, D, h, aC, E, P, Q, R, S, g, n, aD int32
	var o, aE, F, T, U, e, V, p, W, X, q, Y, Z, r, aa, ab int32
	var s, ac, ad, t, ae, af, aF, aG, ag, ah, ai, aj, i, aH, aI, ak int32
	var u, al, am, v, an, ao, w, ap, aq, x, ar, as, y, at, au, aJ int32
	var aK, av, aw, ax, ay int32
	var c int64
	_, _, _ = az, aB, aH
	b = Fn2362(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto t
	}
	az = Fn4136(m)
	a = m.M
u:
	if b == 0 {
		ay = 0
		goto m
	}
	aA = Fn12684(m, l0)
	a = m.M
	H = aA + 2
	d = Fn2361(m, H)
	a = m.M
	if d == 0 {
		goto v
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto w
	}
	g = d
	n = 0
a:
	if l1 == 0 {
		o = g
		goto n
	}
	switch n & 255 {
	case 0, 10:
		o = g
		goto n
	default:
	}
	aD = 10
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aD)
	o = g + 1
n:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aE)
	F = o - d + 1
	if uint32(F) < uint32(H) {
		goto x
	}
	e = d
o:
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = e
	if e != 0 {
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if V == 0 {
		goto z
	}
	Fn2364(m, V)
	a = m.M
z:
	p = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto b
	}
	Fn2143(m, p)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if q == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto c
	}
	Fn2143(m, q)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if r == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto d
	}
	Fn2143(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if s == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto e
	}
	Fn2143(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if t == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto f
	}
	Fn2143(m, t)
	a = m.M
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aF != 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aG == 0 {
		goto p
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag == 0 {
		goto p
	}
	Fn2364(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if ah == 0 {
		goto B
	}
	Fn2364(m, ah)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ai == 0 {
		goto C
	}
	Fn2364(m, ai)
	a = m.M
C:
	Fn2364(m, b)
	a = m.M
	return 0
m:
	return ay
t:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = f
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = G
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = f
	*(*int32)(unsafe.Add(a, uint32(b+480))) = f
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = f
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = f
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto u
q:
	e = U
	goto o
r:
	U = 0
	goto q
D:
	j = l0
	k = d
	l = z
	L = 0
E:
	if L&1 == 0 {
		D = j
		h = l
		goto g
	}
	if l&255 != 10 {
		D = j
		h = l
		goto g
	}
	N = j + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O != 0 {
		D = N
		h = O
		goto g
	}
	g = k
	n = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aB = Fn4136(m)
	a = m.M
	goto r
w:
	if l2 == 0 {
		goto D
	}
	A = l0 + 1
	B = d
	C = z
F:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	I = 1
	J = B + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if K != 0 {
		A = A + I
		B = J
		C = K
		goto F
	}
	g = J
	n = C
	goto a
G:
	g = Q
	n = E
	goto a
g:
	aC = base.B2i32(h&255 == 13)
	if h&255 == 13 {
		goto H
	}
	E = h
I:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
	P = 1
	Q = k + P
	R = D + P
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S != 0 {
		j = R
		k = Q
		l = S
		L = aC
		goto E
	}
	goto G
H:
	E = 10
	goto I
x:
	if F == 0 {
		e = d
		goto o
	}
	T = Fn2363(m, d, F)
	a = m.M
	if T != 0 {
		U = T
		goto q
	}
	Fn2364(m, d)
	a = m.M
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = e
	*(*int32)(unsafe.Add(a, uint32(b+2728))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	aj = 5
	i = Fn2361(m, 6)
	a = m.M
	if i != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aH = Fn4136(m)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = i
	if i != 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ak == 0 {
		goto M
	}
	Fn2364(m, ak)
	a = m.M
M:
	u = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if u == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto h
	}
	Fn2143(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if v == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto i
	}
	Fn2143(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if w == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto j
	}
	Fn2143(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if x == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto k
	}
	Fn2143(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if y == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au != 0 {
		goto l
	}
	Fn2143(m, y)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aJ != 0 {
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aK == 0 {
		goto s
	}
N:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av == 0 {
		goto s
	}
	Fn2364(m, av)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aw == 0 {
		goto O
	}
	Fn2364(m, aw)
	a = m.M
O:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ax == 0 {
		goto P
	}
	Fn2364(m, ax)
	a = m.M
P:
	Fn2364(m, b)
	a = m.M
	return 0
J:
	base.MemoryCopy(m, i, int32(17000752), aj)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aj))) = uint8(aI)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 47
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	ay = b
	goto m
}
func Fn522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 60)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16781250
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 56)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16968348
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 52)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17052573
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 44)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17000467
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 48)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17000228
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 4)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17023737
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, d, k, e, f, g, l, h, n, o, p, q, r, i int32
	_ = r
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	d = Fn523(m, l0, l1, c)
	a = m.M
	if d != 20200580 {
		i = d
	} else {
		k = 0
		e = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = f
			if f != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		g = 4
		l = *(*int32)(unsafe.Add(a, uint32(l1+g)))
		h = 12
		n = *(*int32)(unsafe.Add(a, uint32(l+h)))
		o = *(*int32)(unsafe.Add(a, uint32(l0+g)))
		p = *(*int32)(unsafe.Add(a, uint32(o+h)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17041064
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		q = *(*int32)(unsafe.Add(a, _consts[0]))
		r = Fn4102(m, q, 17046922, b)
		a = m.M
		i = k
	}
	m.G0 = b + 16
	return i
}
func Fn532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 136)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16995664
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 116)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17004776
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 120)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17004884
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn523(m, l0, l1, 12)
	a = m.M
	if c != 20200580 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[8]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[8])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17052576
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 17046922, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, p, q, r, c, i, j, k, s, t, l, u, b, e int32
	var n, o, d int32
	if l1 != 0 {
		goto c
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == f {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p != 0 {
		d = f
		goto a
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	c = Fn3051(m, 16921545)
	a = m.M
	if c == q {
		goto b
	}
	Fn4106(m, g, r, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	return 0
a:
	return d
c:
	k = Fn12684(m, l1)
	a = m.M
	if -1 < k {
		goto e
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, t, 16901505)
	a = m.M
	b = s
f:
	if b == 0 {
		return 0
	}
	e = Fn503(m, l0, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		d = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = e
	goto a
e:
	l = 0
	u = Fn3049(m, l1, k, 1, l, l)
	a = m.M
	b = u
	goto f
}
func Fn614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, t, g, u, h, i, d, j, k, e, v, l, n, o, f, p int32
	var q, r, s, a int32
	c = 20151784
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
	n = *(*int32)(unsafe.Add(b, uint32(v<<(uint(l)%32))+uint32(_consts[11])))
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
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t<<(uint(g)%32))+uint32(_consts[11]))))
	if u&g != 0 {
		goto h
	}
	h = 20151784
i:
	return h
h:
	h = 20151768
	goto i
b:
	if r != 0 {
		goto j
	}
	s = 20151784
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
	s = 20151768
	goto k
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, h, g, r, s, t, i, j, c, k, d, u, b, v, e, l int32
	var f, n, o, p int32
	if -1 < l1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = q
f:
	j = 0
	c = i
g:
	k = 0
	d = j * c
	u = Fn643(m, l0, d)
	a = m.M
	if u < k {
		p = k
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto a
	}
	if c != 1 {
		goto h
	}
	if d == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	base.MemoryFill(m, b, v, d)
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
c:
	return l0
b:
	return p
e:
	if l1 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 == 0 {
		i = g
		goto f
	}
	r = base.I32_div_u_s(int32(2147483630), l1)
	if g <= r {
		j = l1
		c = g
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = Fn1131(m, s)
	a = m.M
	p = t
	goto b
a:
	goto i
h:
	if b == b {
		goto d
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, b, b, c)
d:
	if d <= c {
		goto a
	}
	e = c
k:
	l = d - e
	if e < l {
		goto l
	}
	f = l
m:
	if f == 0 {
		goto n
	}
	base.MemoryCopy(m, b+e, b, f)
n:
	n = f + e
	if n < d {
		e = n
		goto k
	}
	goto a
l:
	f = e
	goto m
}
func Fn671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, o, e, K, x, p, L, c, i, N, O, P, j, k, y int32
	var z, A, q, g, B, h, C, Q, r, R, s, f, D, E, S, F int32
	var t, u, T, G, H, I, v, U, d, l, V, W, X, n, w int32
	J = m.G0
	b = J - 32
	m.G0 = b
	o = Fn2702(m, l0, 0)
	a = m.M
	if o != 0 {
		goto g
	}
	w = 0
d:
	m.G0 = b + 32
	return w
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	x = 17038929
	p = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	i = Fn4647(m, x, p)
	a = m.M
	if i < p {
		j = p
		goto a
	}
	if i != 0 {
		goto i
	}
	j = 20199788
a:
	m.G0 = c + 16
	w = j
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch e {
	case 0:
		t = 20276568
		goto b
	case 1:
		goto j
	default:
	}
	q = k + e
	g = k
k:
	B = 127
	if uint32(q) <= uint32(g) {
		s = B
		goto e
	}
	if g&3 == 0 {
		goto l
	}
	r = g
m:
	R = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -1 < R {
		g = r + 1
		goto k
	}
n:
	s = 255
e:
	f = Fn3041(m, e, s)
	a = m.M
	if f != 0 {
		goto o
	}
	u = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17003421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	G = 17038920
	H = 16
	I = b + H
	v = 0
	U = m.G0
	d = U - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	l = Fn4647(m, G, v)
	a = m.M
	if l < v {
		n = v
		goto c
	}
	if l != 0 {
		goto p
	}
	n = 20199788
c:
	m.G0 = d + 16
	w = n
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if i == 1 {
		O = Fn4648(m, c+8, c+4)
		a = m.M
		j = O
		goto a
	}
	P = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = P
	goto a
b:
	u = t
	goto f
j:
	y = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = y & 255
	if y < 0 {
		goto q
	}
	A = z*24 + 20303428
r:
	u = A
	goto f
q:
	A = z<<5 + 20302404
	goto r
l:
	h = g
s:
	C = h + 4
	if uint32(q) < uint32(C) {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&-2139062144 == 0 {
		h = C
		goto s
	}
	goto n
t:
	if h == q {
		s = B
		goto e
	}
	r = h
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if D&32 == 0 {
		goto u
	}
	if D&64 != 0 {
		goto v
	}
	E = 28
w:
	F = f + E
x:
	if e == 0 {
		t = f
		goto b
	}
	base.MemoryCopy(m, F, k, e)
	t = f
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(f+28)))
	F = S
	goto x
v:
	E = 20
	goto w
p:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	if l == 1 {
		W = Fn4648(m, d+8, d+4)
		a = m.M
		n = W
		goto c
	}
	X = Fn4649(m, d+8, d+4, 0, l)
	a = m.M
	n = X
	goto c
}
func Fn679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, c, n, d, e, f, g, h, i, o, p, q, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == 0 {
		j = 20199788
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if 0 < l {
		goto c
	}
	b = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 16
	h = f + g
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	i = 8
	o = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = 0
	return 20199788
a:
	return j
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, q, 16948083)
	a = m.M
	j = p
	goto a
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, c, h, o, E, p, F, G, i, q, f, r, s, d int32
	var t, u, v, H, j, I, w, x, J, k, y, g, z, A, e, B int32
	var C, K, l int32
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if n < o {
		v = *(*int32)(unsafe.Add(a, uint32(l0+o)))
		if v != 0 {
			K = Fn857(m, c, v, l0, l1, l2)
			a = m.M
			l = K
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(h+12)))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
			j = 0
			I = *(*int32)(unsafe.Add(a, _consts[0]))
			w = 16
			x = b + w
			J = m.G0
			k = J - w
			m.G0 = k
			y = c + 88
			g = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = j
			*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
			if g == j {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < z {
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = A
					if A != 0 {
					} else {
						Fn2143(m, g)
						a = m.M
					}
				}
			}
			e = Fn3063(m, 16894272, x)
			a = m.M
			if e == 0 {
			} else {
				Fn4106(m, c, I, e)
				a = m.M
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < B {
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = C
					if C != 0 {
					} else {
						Fn2143(m, e)
						a = m.M
					}
				}
			}
			m.G0 = k + 16
			l = j
		}
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = E
		p = 0
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		G = m.G0
		i = G - 16
		m.G0 = i
		q = c + 88
		f = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = p
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
		if f == p {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = s
				if s != 0 {
				} else {
					Fn2143(m, f)
					a = m.M
				}
			}
		}
		d = Fn3063(m, 16894272, b)
		a = m.M
		if d == 0 {
		} else {
			Fn4106(m, c, F, d)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < t {
			} else {
				u = t + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = u
				if u != 0 {
				} else {
					Fn2143(m, d)
					a = m.M
				}
			}
		}
		m.G0 = i + 16
		l = n
	}
	m.G0 = b + 32
	return l
}
func Fn889(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, c, h, r, i, s, j, t, d, k, u, v, f, l, n int32
	var w, e, o, x, y, p, g int32
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		w = m.G0
		e = w - 48
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
		o = e + 12
		Fn2993(m, o)
		a = m.M
		x = Fn3064(m, o, 16998188, b)
		a = m.M
		if -1 < x {
			y = Fn3010(m, e+12)
			a = m.M
			p = y
		} else {
			Fn2997(m, e+12)
			a = m.M
			p = 0
		}
		m.G0 = e + 48
		g = p
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
		}
		r = *(*int32)(unsafe.Add(a, uint32(c+4)))
		i = 12
		s = *(*int32)(unsafe.Add(a, uint32(r+i)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		j = b + 16
		t = m.G0
		d = t - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
		k = d + i
		Fn2993(m, k)
		a = m.M
		u = Fn3064(m, k, 16998824, j)
		a = m.M
		if -1 < u {
			v = Fn3010(m, d+12)
			a = m.M
			f = v
		} else {
			Fn2997(m, d+12)
			a = m.M
			f = 0
		}
		m.G0 = d + 48
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
			g = f
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
				g = f
			} else {
				Fn2143(m, c)
				a = m.M
				g = f
			}
		}
	}
	m.G0 = b + 32
	return g
}
func Fn925(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn944(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, g, e, f, p, q, r, h, s, c, i, t, u, j, v int32
	var w, d, k, x, y, l, n int32
	o = m.G0
	b = o - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if g != 0 {
		goto b
	}
	e = -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if f == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	h = b + 16
	s = m.G0
	c = s - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = c + 12
	Fn2993(m, i)
	a = m.M
	t = Fn3064(m, i, 16999865, h)
	a = m.M
	if -1 < t {
		goto d
	}
	Fn2997(m, c+12)
	a = m.M
	j = 0
e:
	m.G0 = c + 48
	n = j
f:
	m.G0 = b + 32
	return n
b:
	e = g
	goto c
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G0
	d = w - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	k = d + 12
	Fn2993(m, k)
	a = m.M
	x = Fn3064(m, k, 16999790, b)
	a = m.M
	if -1 < x {
		goto g
	}
	Fn2997(m, d+12)
	a = m.M
	l = 0
h:
	m.G0 = d + 48
	n = l
	goto f
d:
	u = Fn3010(m, c+12)
	a = m.M
	j = u
	goto e
g:
	y = Fn3010(m, d+12)
	a = m.M
	l = y
	goto h
}
func Fn988(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l, n float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	n = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = base.F64_neg(l)
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_neg(n)
	return b
b:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[3]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = f + 1
	b = d
	goto a
}
func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2623(m, 20160928, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[14]))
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
	q = Fn12684(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, z, 16901505)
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
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3049(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	C = Fn3052(m, B, r, A)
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
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, d, u, v, f, e, j, k, l, n, g, o, w, p, x int32
	var q, b, h, r, s, y, i int32
	if l2&-2 != 2 {
		return 20200580
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t != 20191392 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 20191392 {
		goto a
	}
	if d == 20195064 {
		goto a
	}
	if d == 20194384 {
		goto a
	}
	if d == 20161888 {
		goto a
	}
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&32 != 0 {
		goto d
	}
c:
	Fn4146(m, 16961811, 4552)
	a = m.M
	b = 0
e:
	if b != 0 {
		goto f
	}
	return 0
b:
	return i
a:
	y = Fn2158(m, c, l1, l2)
	a = m.M
	i = y
	goto b
f:
	h = Fn2158(m, b, l1, l2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		i = h
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		i = h
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return h
d:
	f = 0
	e = Fn1843(m, c, f)
	a = m.M
	if e == f {
		q = f
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	g = e + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	o = e + -4
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | w&3
	p = j + 3824
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	q = e
g:
	b = q
	goto e
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn4102(m, Q, 16806973, f)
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
	k = 20310604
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
	Fn4146(m, 16962061, 40)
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
	B = *(*int32)(unsafe.Add(a, _consts[14]))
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
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	g = U + c<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if h == T {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = W + -1
	Fn2196(m, h)
	a = m.M
	p = h
	goto f
q:
	u = Fn4136(m)
	a = m.M
	if u != 0 {
		d = u
		goto e
	}
	goto d
g:
	t = Fn4221(m, 20217248, c)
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
	Fn2143(m, b)
	a = m.M
	l = e
	goto a
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, e, b, f, g int32
	if l1 == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, h, 16950872)
		a = m.M
		return -1
	}
	if l1 == 20199788 {
		d = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, k, 16880390)
	a = m.M
	return -1
b:
	e = l0 + 24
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
	Fn2143(m, b)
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
func Fn1164(m *base.Module, l0 int32) {
	a := m.M
	var j, k, i, N, l, n, o, p, O, P, q, Q, R, r, b, s int32
	var t, u, c, v, w, x, d, y, z, A, e, B, C, D, f, E int32
	var F, G, g, H, I, J, h, K, L, S, T int32
	j = 0
	k = -4
	i = l0 + k
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	l = N & k
	n = l0 + -8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	p = o + 4
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O&3 | l
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	q = P + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + -1
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R & 1
	r = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == j {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	x = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = z
			if z != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	A = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	D = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	G = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = I
			if I != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	J = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+160)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1196(m *base.Module, l0 int32) {
	a := m.M
	var j, k, i, N, l, n, o, p, O, P, q, Q, R, r, b, s int32
	var t, u, c, v, w, x, d, y, z, A, e, B, C, D, f, E int32
	var F, G, g, H, I, J, h, K, L, S, T int32
	j = 0
	k = -4
	i = l0 + k
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	l = N & k
	n = l0 + -8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	p = o + 4
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O&3 | l
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	q = P + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + -1
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R & 1
	r = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == j {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	x = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = z
			if z != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	A = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	D = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	G = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = I
			if I != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	J = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+160)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, d, p, G, h, q, r, f, s, H, I, t, J, u, K int32
	var v, L, N, O, w, e, x, y, z, A, n, P, b, i, Q, R int32
	var S, g, B, C, D, o, T, c, j, U, V, W, k, l int32
	E = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	p = 20293796
	G = m.G0
	h = G - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(q+56)))
	if r == E {
		goto e
	}
	f = r
f:
	s = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < s {
		goto g
	}
	if s == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f+28)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	t = I & -2
	J = *(*int32)(unsafe.Add(a, uint32(t+120)))
	if uint32(t+J<<1+128) <= uint32(H) {
		goto d
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if u != 0 {
		f = u
		goto f
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(q+8)))
	v = K + 3844
h:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = Fn507(m, L, p, h+12)
	a = m.M
	if N != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4110(m, O, p)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	y = 17038850
	z = 16
	A = d + z
	n = 0
	P = m.G0
	b = P - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = Fn4647(m, y, n)
	a = m.M
	if i < n {
		g = n
		goto a
	}
	if i != 0 {
		goto l
	}
	g = 20199788
a:
	m.G0 = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		l = g
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		l = g
		goto b
	}
	Fn2143(m, e)
	a = m.M
	l = g
b:
	m.G0 = d + 32
	return l
d:
	v = f + 16
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	D = 17040238
	o = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	j = Fn4647(m, D, o)
	a = m.M
	if j < o {
		k = o
		goto c
	}
	if j != 0 {
		goto m
	}
	k = 20199788
c:
	m.G0 = c + 16
	l = k
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if i == 1 {
		R = Fn4648(m, b+8, b+4)
		a = m.M
		g = R
		goto a
	}
	S = Fn4649(m, b+8, b+4, 0, i)
	a = m.M
	g = S
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	if j == 1 {
		V = Fn4648(m, c+8, c+4)
		a = m.M
		k = V
		goto c
	}
	W = Fn4649(m, c+8, c+4, 0, j)
	a = m.M
	k = W
	goto c
}
func Fn1252(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, d, q, b, i, r, s, f, t, u, j, e, k, l, g int32
	var n, o, c int32
	h = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	q = Fn1253(m, l0, h, d+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == h {
		goto c
	}
	c = b
a:
	m.G0 = d + 16
	return c
c:
	if b == 20199788 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if b != 0 {
		goto e
	}
	r = Fn848(m, i)
	a = m.M
	f = r
f:
	if f == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	j = u + 88
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if e == t {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	if b == 0 {
		c = 0
		goto a
	}
d:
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
	Fn2143(m, b)
	a = m.M
	c = g
	goto a
e:
	s = Fn861(m, i, b)
	a = m.M
	f = s
	goto f
}
func Fn1315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, I, J, i, j, K, L, N, k, l, O, d, P, Q int32
	var R, e, f, S, n, T, o, p, U, q, b, r, V, W, s, X int32
	var t, Y, u, Z, aa, v, ab, w, ac, g, ad, ae, x, af, y, ag int32
	var z, ah, A, c, B, C, D, E, ai, aj, h int32
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F == 2 {
		h = 20199788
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
	O = *(*int32)(unsafe.Add(a, _consts[23]))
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
	S = Fn1284(m, l, 1, O, e, f)
	a = m.M
	n = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn1268(m, T, S)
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
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if s == r {
		t = r
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = X
n:
	Y = Fn4117(m, t, V)
	a = m.M
	if Y != 0 {
		goto e
	}
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[27]))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if v == u {
		w = u
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = ab
o:
	ac = Fn4117(m, w, Z)
	a = m.M
	if ac != 0 {
		goto e
	}
	g = 0
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if x == g {
		y = g
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = af
p:
	ag = Fn4117(m, y, ad)
	a = m.M
	if ag == 0 {
		h = g
		goto a
	}
e:
	z = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2143(m, c)
	a = m.M
b:
	return 20199788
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
	Fn2143(m, b)
	a = m.M
f:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, aj, 16795402)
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
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, N, 16905009)
	a = m.M
	b = L
	goto d
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, J, 17041073)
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
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	e = R
	f = d
	goto c
k:
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	e = Q
	f = P
	goto c
}
func Fn1317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, v, w, g, x, h, y, i, z, A, j, B, k, C int32
	var d, D, E, l, F, n, G, o, H, p, c, q, r, s, t, I int32
	var J, e int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u == 2 {
		e = 20199788
		goto a
	}
	b = Fn1316(m, l0, 20163380, 1)
	a = m.M
	if b != 0 {
		goto e
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if g == f {
		h = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = x
f:
	y = Fn4117(m, h, v)
	a = m.M
	if y != 0 {
		goto c
	}
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[27]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if j == i {
		k = i
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = B
g:
	C = Fn4117(m, k, z)
	a = m.M
	if C != 0 {
		goto c
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if l == d {
		n = d
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = F
h:
	G = Fn4117(m, n, D)
	a = m.M
	if G == 0 {
		e = d
		goto a
	}
c:
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2143(m, c)
	a = m.M
b:
	return 20199788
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
	Fn2143(m, b)
	a = m.M
d:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, J, 16795402)
	a = m.M
	e = I
	goto a
}
func Fn1355(m *base.Module, l0 int32, l1 int32) float64 {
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
		n = Fn12595(m, l, i)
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
func Fn1387(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, z, n, Y, A, o, Z, g, p, aa, q, B, ab, C, ac, d int32
	var r, D, E, ad, ae, F, af, G, ag, h, i, ah, ai, H, c, I int32
	var J, K, L, N, s, O, aj, P, ak, b, t, al, am, an, ao, u int32
	var Q, R, ap, S, T, aq, U, e, ar, as, v, at, w, j, au, V int32
	var av, aw, W, f, ax, ay, x, az, y, k, aA, X, aB int32
	_, _ = av, aB
	l = Fn4795(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	if i == ag {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = ai + -1
	Fn2196(m, i)
	a = m.M
	c = i
m:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	s = c + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	O = c + -4
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aj&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = I
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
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
	if t == 20194384 {
		goto q
	}
	am = Fn2626(m, t, 20194384)
	a = m.M
	if am == 0 {
		goto e
	}
q:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, an, 16792923)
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
	Fn2143(m, b)
	a = m.M
d:
	aw = Fn4124(m)
	a = m.M
	W = Fn4795(m)
	a = m.M
	if W == 0 {
		goto a
	}
	f = Fn1800(m, W, 20277544)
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
	z = Fn1800(m, l, 20277544)
	a = m.M
	if z != 0 {
		g = z
		goto u
	}
	n = -1
	Y = Fn4116(m)
	a = m.M
	if Y != 0 {
		d = n
		goto c
	}
	A = 0
	o = Fn1557(m, A)
	a = m.M
	if o == A {
		d = n
		goto c
	}
	Z = Fn1803(m, l, 20277544, o)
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
	ac = Fn1566(m, g, l0)
	a = m.M
	d = ac >> 31
c:
	r = d
	goto i
k:
	D = 16781238
	E = Fn12684(m, D)
	a = m.M
	if -1 < E {
		goto x
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ae, 16901505)
	a = m.M
	G = ad
y:
	return G
x:
	F = 0
	af = Fn3049(m, D, E, 1, F, F)
	a = m.M
	G = af
	goto y
l:
	H = Fn4219(m, 20191392)
	a = m.M
	if H != 0 {
		c = H
		goto m
	}
	Fn1776(m, 20194596)
	a = m.M
	b = 0
	goto n
r:
	ap = Fn2152(m, b)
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
	Fn2143(m, b)
	a = m.M
g:
	aq = Fn4124(m)
	a = m.M
	U = Fn4795(m)
	a = m.M
	if U == 0 {
		goto b
	}
	e = Fn1800(m, U, 20277544)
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
	ao = Fn1824(m, b, l0, 1, 0)
	a = m.M
	u = ao
	goto f
e:
	Fn4146(m, 16961811, 4369)
	a = m.M
	u = -1
	goto f
B:
	return ap
b:
	Fn4104(m, aq)
	a = m.M
	goto B
A:
	av = Fn1572(m, e, j+-1, j, 0)
	a = m.M
	goto b
C:
	return 0
a:
	Fn4104(m, aw)
	a = m.M
	goto C
t:
	aB = Fn1572(m, f, k+-1, k, 0)
	a = m.M
	goto a
}
func Fn1397(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, g, h, i, s, j, t, d, e, k, u, l, v, w, f int32
	var n, x, y, o, z, A, B, c, p, C, D, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	g = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != -1 {
		e = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	j = s & -2
	t = *(*int32)(unsafe.Add(a, uint32(i+28)))
	d = Fn925(m, j, t-j+-128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	if -1 < d {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	f = -1
b:
	n = 12
	x = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	o = y & -2
	z = *(*int32)(unsafe.Add(a, uint32(o+80)))
	A = *(*int32)(unsafe.Add(a, uint32(o+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = m.G0
	c = B - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	p = c + n
	Fn2993(m, p)
	a = m.M
	C = Fn3064(m, p, 16999975, b)
	a = m.M
	if -1 < C {
		goto c
	}
	Fn2997(m, c+12)
	a = m.M
	q = 0
d:
	m.G0 = c + 48
	m.G0 = b + 16
	return q
a:
	if 0 < e {
		f = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	l = u & -2
	v = *(*int32)(unsafe.Add(a, uint32(k+28)))
	w = Fn925(m, l, v-l+-128)
	a = m.M
	f = w
	goto b
c:
	D = Fn3010(m, c+12)
	a = m.M
	q = D
	goto d
}
func Fn1430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, h, b, i, u, v, j, w, k, l, c, x, d, n, o int32
	var e, p, f, y, q, z, r, s int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if h == 0 {
		goto c
	}
	b = h
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < i {
		goto f
	}
	if i == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v & -2
	w = *(*int32)(unsafe.Add(a, uint32(j+120)))
	if uint32(j+w<<1+128) <= uint32(u) {
		goto d
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k != 0 {
		b = k
		goto e
	}
c:
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if q == f {
		r = f
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = z
g:
	if r != 0 {
		goto h
	}
	s = 20199788
i:
	return s
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
j:
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l != 0 {
		e = l
		goto b
	}
	c = Fn4124(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1400(m, x&-2)
	a = m.M
	if d != 0 {
		goto k
	}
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
	Fn2143(m, c)
	a = m.M
l:
	if d == 0 {
		goto c
	}
	e = d
	goto b
a:
	goto l
k:
	Fn4104(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
h:
	s = f
	goto i
}
func Fn1465(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, Z, w, x, y, z, k, A, aa, B, ab, d, C, D, E int32
	var F, e, ac, c, G, ad, H, l, n, I, J, f, o, K, ae, L int32
	var p, q, N, O, g, P, af, Q, r, s, R, S, h, T, ag, U int32
	var t, u, V, W, i, j, X, Y int32
	v = 0
	b = Fn2623(m, 20186228, v)
	a = m.M
	if b == v {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if Z&64 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | aa&3
	B = w + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
h:
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d != l0 {
		goto i
	}
	return b
a:
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
j:
	D = b + 8
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = m.G0
	c = ac - 16
	m.G0 = c
	G = 20281088
	ad = Fn2157(m, e, G, c+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		f = ad
		goto c
	}
	l = Fn2170(m, b, G, H)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		f = l
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		f = l
		goto c
	}
	Fn2143(m, n)
	a = m.M
	f = l
c:
	o = -1
	if f < 0 {
		j = o
		goto d
	}
	K = 20281184
	ae = Fn2157(m, e, K, c+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		g = ae
		goto e
	}
	p = Fn2170(m, b, K, L)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		g = p
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		g = p
		goto e
	}
	Fn2143(m, q)
	a = m.M
	g = p
e:
	if g < 0 {
		j = o
		goto d
	}
	P = 20281716
	af = Fn2157(m, e, P, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		h = af
		goto f
	}
	r = Fn2170(m, b, P, Q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		h = r
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		h = r
		goto f
	}
	Fn2143(m, s)
	a = m.M
	h = r
f:
	if h < 0 {
		j = o
		goto d
	}
	T = 20279184
	ag = Fn2157(m, e, T, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		i = ag
		goto g
	}
	t = Fn2170(m, b, T, U)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		i = t
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		i = t
		goto g
	}
	Fn2143(m, u)
	a = m.M
	i = t
g:
	j = i >> 31
d:
	m.G0 = c + 16
	if !(j <= -1) {
		return b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn1518(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, z, i, A, d, B, C, j, c, D, E, F, k, l, e int32
	var n, o, G, H, p, q, b, r, I, s, t, u, v, w, f, x int32
	var J, y, K int32
	_, _ = B, F
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if z&32 != 0 {
		d = g
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(h+52)))
		if i == 0 {
			d = g
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(i+12)))
			d = base.B2i32(A != 0)
		}
	}
	if d != 0 {
		k = 20187472
		l = 0
		e = *(*int32)(unsafe.Add(a, _consts[31]))
		n = *(*int32)(unsafe.Add(a, _consts[32]))
		if e&4 == l {
			q = n
		} else {
			o = *(*int32)(unsafe.Add(a, _consts[33]))
			G = *(*int32)(unsafe.Add(a, uint32(o+16)))
			H = *(*int32)(unsafe.Add(a, uint32(o+12)))
			p = G + H
			q = n + p<<2 + (p+3)&-4 + 4
		}
		b = Fn4220(m, q, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != l))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = k
			r = *(*int32)(unsafe.Add(a, _consts[34]))
			if 1073741823 < r {
			} else {
				*(*int32)(unsafe.Add(a, _consts[34])) = r + 1
			}
			Fn2196(m, b)
			a = m.M
			I = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
			if I&4 == 0 {
			} else {
				Fn1892(m, b, k)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < s {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
			}
			t = *(*int32)(unsafe.Add(a, _consts[14]))
			u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
			v = u + 4
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			f = b + -8
			*(*int32)(unsafe.Add(a, uint32(w))) = f
			x = b + -4
			J = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = w | J&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
			y = t + 3824
			K = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
			*(*int32)(unsafe.Add(a, uint32(f))) = u
			*(*int32)(unsafe.Add(a, uint32(v))) = f
			return b
		}
		return 0
	}
	B = 0
	C = m.G0
	j = 16
	c = C - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961894
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = Fn4107(m, D, E, 16881121, c)
	a = m.M
	m.G0 = c + j
	return 0
}
func Fn1522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, u, v, i, j, b, k, w, l, n, o, p int32
	var q, r, d, s, x, t, y int32
	e = 0
	f = 20187728
	c = *(*int32)(unsafe.Add(a, _consts[35]))
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[37]))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[38]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[38])) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
		if w&4 == 0 {
		} else {
			Fn1892(m, b, f)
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
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
		}
		o = *(*int32)(unsafe.Add(a, _consts[14]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		s = b + -4
		x = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | x&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
		t = o + 3824
		y = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = d
	}
	return b
}
func Fn1530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, u, v, i, j, b, k, w, l, n, o, p int32
	var q, r, d, s, x, t, y int32
	e = 0
	f = 20188032
	c = *(*int32)(unsafe.Add(a, _consts[39]))
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[41]))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[42]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[42])) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
		if w&4 == 0 {
		} else {
			Fn1892(m, b, f)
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
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
		}
		o = *(*int32)(unsafe.Add(a, _consts[14]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		s = b + -4
		x = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | x&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
		t = o + 3824
		y = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = d
	}
	return b
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, g, b, j, L, h, k, u, N, O, P, c, Q, R, S, T int32
	var U, V, W, l, v, w, e, X, Y, i, n, x, Z, aa, ab, d int32
	var ac, ad, ae, af, ag, ah, ai, o, y, z, f, s, A, B, p, aj int32
	var ak, C, al, D, am, E, an, F, q, G, H, I, J, ao, ap, t int32
	var r int32
	_, _ = V, ah
	K = m.G0
	g = K - 16
	m.G0 = g
	b = Fn1529(m, l0)
	a = m.M
	if b != 0 {
		goto h
	}
	r = 0
c:
	m.G0 = g + 16
	return r
h:
	if l2 != 0 {
		goto i
	}
	j = 0
	L = m.G0
	h = L - 16
	m.G0 = h
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == j {
		goto j
	}
	if l1 != 0 {
		goto k
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if u == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N == 0 {
		goto e
	}
	e = 0
a:
	m.G0 = h + 16
	s = e
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if s != 0 {
		r = s
		goto c
	}
	p = 0
	aj = *(*int32)(unsafe.Add(a, _consts[27]))
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if C == p {
		D = p
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = al
m:
	am = Fn4117(m, D, aj)
	a = m.M
	if am == 0 {
		r = p
		goto c
	}
	E = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	F = an + 88
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if q == E {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		goto d
	}
	Fn2143(m, q)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = *(*int32)(unsafe.Add(a, _consts[22]))
	if I != 0 {
		goto n
	}
	ao = Fn848(m, J)
	a = m.M
	t = ao
o:
	if t != 0 {
		goto p
	}
q:
	r = p
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	X = 0
	Y = m.G0
	i = Y - 16
	m.G0 = i
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == X {
		goto r
	}
	if l1 != 0 {
		goto s
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if x == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if Z == 0 {
		goto g
	}
	f = 0
b:
	m.G0 = i + 16
	s = f
	goto l
k:
	c = Fn2165(m, b, l1)
	a = m.M
	if c != 0 {
		goto t
	}
	e = 0
	goto a
e:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4114(m, k, P, 16921545)
	a = m.M
	e = O
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	Q = Fn2183(m, c)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = Fn4107(m, k, U, 16928891, h)
	a = m.M
	l = T
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		e = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		e = l
		goto a
	}
	Fn2143(m, c)
	a = m.M
	e = l
	goto a
u:
	W = Fn867(m, k, c, j, j)
	a = m.M
	l = W
	goto v
s:
	d = Fn2165(m, b, l1)
	a = m.M
	if d != 0 {
		goto w
	}
	f = 0
	goto b
g:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4114(m, n, ab, 16921545)
	a = m.M
	f = aa
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	ac = Fn2183(m, d)
	a = m.M
	if ac != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = Fn4107(m, n, ag, 16928891, i)
	a = m.M
	o = af
y:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = o
		goto b
	}
	Fn2143(m, d)
	a = m.M
	f = o
	goto b
x:
	ai = Fn867(m, n, d, 16986242, g)
	a = m.M
	o = ai
	goto y
n:
	ap = Fn861(m, J, I)
	a = m.M
	t = ap
	goto o
p:
	Fn4104(m, t)
	a = m.M
	goto q
}
func Fn1583(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, g, b, t, u, v, h, d, i, e, j, f, k int32
	var c, l, n, o int32
	_, _ = r, v
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&2 != 0 {
		h = l0 + 12
		d = *(*int32)(unsafe.Add(a, uint32(h)))
		if d != 0 {
			*(*int64)(unsafe.Add(a, uint32(h))) = 0
			i = l0 + 8
			e = *(*int32)(unsafe.Add(a, uint32(i)))
			j = 0
			*(*int32)(unsafe.Add(a, uint32(i))) = j
			if e+-1 < j {
			} else {
				f = e<<2 + d + -4
				k = e
				for {
					c = *(*int32)(unsafe.Add(a, uint32(f)))
					if c == 0 {
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(c)))
						if 1073741823 < l {
						} else {
							n = l + -1
							*(*int32)(unsafe.Add(a, uint32(c))) = n
							if n != 0 {
							} else {
								Fn2143(m, c)
								a = m.M
							}
						}
					}
					o = k + -1
					if 0 < o {
						f = f + -4
						k = o
						continue
					}
					break
					break
				}
			}
			Fn2364(m, d)
			a = m.M
			return 0
		}
		return 0
	}
	r = 0
	s = m.G0
	g = 16
	b = s - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1574
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = Fn4107(m, t, u, 16881121, b)
	a = m.M
	m.G0 = b + g
	return -1
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, e, j, f, k, l, n, b, c, g, r, s, o, p, q int32
	var t, u, v, w, x, y, z, h int32
	i = 8
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = base.B2i32(d < e)
	if d < e {
		goto b
	}
	f = e
c:
	if f < 1 {
		h = j
		goto a
	}
	k = 16
	l = l1 + k
	n = l0 + k
	b = n
	c = l
	g = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	o = Fn2161(m, r, s, 2)
	a = m.M
	if 0 <= o {
		goto e
	}
	return -1
a:
	return h
b:
	f = d
	goto c
f:
	if g != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l2+1572)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, u, l2)
	a = m.M
	return w
e:
	if o == 0 {
		goto f
	}
	p = 4
	q = g + 1
	if f != q {
		b = b + p
		c = c + p
		g = q
		goto d
	}
	h = j
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = Fn2161(m, x, y, 0)
	a = m.M
	h = z
	goto a
}
func Fn1671(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, o, e, b, p, q, r, s, t, u, f, g, v, h int32
	var i, j, w int32
	var x, k, d int64
	_, _ = n, r
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
		if t&1 != 0 {
			f = 8
			g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
			if uint32(f) < uint32(g&-5) {
				h = 8
				i = 1
				j = 0
				w = Fn1663(m, l0, c+h, h, i, j, i)
				a = m.M
				x = *(*int64)(unsafe.Add(a, uint32(c)+8))
				if w < j {
					k = -1
				} else {
					k = x
				}
				d = k
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				d = base.I64_extend_i32_u(v * (1 - g&3))
			}
		} else {
			u = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4115(m, u, 16952475)
			a = m.M
			d = -1
		}
	} else {
		n = 0
		o = m.G0
		e = 16
		b = o - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16961948
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1635
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = *(*int32)(unsafe.Add(a, _consts[10]))
		r = Fn4107(m, p, q, 16881121, b)
		a = m.M
		m.G0 = b + e
		d = -1
	}
	m.G0 = c + 16
	return d
}
func Fn1707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, i, j, r, E, s, t, F, G, e, f, H, I, c, J, u int32
	var g, k, v, w, l, h, n, d, x, y, o, z, A, K, L, N int32
	var b, B, C, p, D int64
	_ = J
	q = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if 15 < uint32(i|j) {
		goto b
	}
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	s = 1
	t = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	b = base.I64_extend_i32_s(E*(s-i&t)) + base.I64_extend_i32_s(F*(s-j&t))
	if 1029 < uint64(b+5) {
		goto c
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	x = 3
	y = i & x
	if j&x != 2 {
		goto d
	}
	if y != 2 {
		goto e
	}
	o = Fn1712(m, l0, l1)
	a = m.M
	if o != 0 {
		goto f
	}
	return 0
c:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto g
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if f == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = I + -1
	Fn2196(m, f)
	a = m.M
	g = f
i:
	k = base.I32_wrap_i64(b)
	v = k >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = k ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(g+w))) = int32(uint32(k)>>30)&2 | w
	d = g
	goto a
g:
	B = b >> 63
	C = b ^ B - B
	if uint64(C) < 1152921504606846976 {
		goto j
	}
	l = 3
k:
	h = Fn1645(m, l)
	a = m.M
	if h != 0 {
		goto l
	}
	d = 0
	goto a
h:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = u + 1
m:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	n = h + 12
	p = C
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(p) & 1073741823
	D = int64(uint64(p) >> 30)
	if D != 0 {
		n = n + 4
		p = D
		goto n
	}
	d = h
	goto a
j:
	l = 2
	goto k
d:
	if y != 2 {
		goto o
	}
	L = Fn1711(m, l0, l1)
	a = m.M
	return L
e:
	K = Fn1711(m, l1, l0)
	a = m.M
	return K
f:
	z = o + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	return o
o:
	N = Fn1712(m, l0, l1)
	a = m.M
	return N
}
func Fn1710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, i, j, r, E, s, t, F, G, e, f, H, I, c, J, u int32
	var g, k, v, w, l, h, n, d, x, y, K, o, z, A, L, N int32
	var b, B, C, p, D int64
	_ = J
	q = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if 15 < uint32(i|j) {
		goto b
	}
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	s = 1
	t = 3
	F = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	b = base.I64_extend_i32_s(E*(s-j&t)) - base.I64_extend_i32_s(F*(s-i&t))
	if 1029 < uint64(b+5) {
		goto c
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	x = 3
	y = i & x
	if j&x != 2 {
		goto d
	}
	if y != 2 {
		goto e
	}
	K = Fn1711(m, l1, l0)
	a = m.M
	return K
c:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto f
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if f == G {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = I + -1
	Fn2196(m, f)
	a = m.M
	g = f
h:
	k = base.I32_wrap_i64(b)
	v = k >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = k ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(g+w))) = int32(uint32(k)>>30)&2 | w
	d = g
	goto a
f:
	B = b >> 63
	C = b ^ B - B
	if uint64(C) < 1152921504606846976 {
		goto i
	}
	l = 3
j:
	h = Fn1645(m, l)
	a = m.M
	if h != 0 {
		goto k
	}
	d = 0
	goto a
g:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = u + 1
l:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	n = h + 12
	p = C
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(p) & 1073741823
	D = int64(uint64(p) >> 30)
	if D != 0 {
		n = n + 4
		p = D
		goto m
	}
	d = h
	goto a
i:
	l = 2
	goto j
d:
	if y != 2 {
		goto n
	}
	L = Fn1712(m, l0, l1)
	a = m.M
	return L
e:
	o = Fn1712(m, l0, l1)
	a = m.M
	if o == 0 {
		return 0
	}
	z = o + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	return o
n:
	N = Fn1711(m, l0, l1)
	a = m.M
	return N
}
func Fn1733(m *base.Module, l0 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, p)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h&4 == 0 {
		goto d
	}
	r = Fn4216(m, l0)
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
	v = *(*int32)(unsafe.Add(a, _consts[14]))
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
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if !(99 < uint32(o)) {
		z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = z
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = l0
		return
	}
f:
	Fn2374(m, l0)
	a = m.M
	goto a
}
func Fn1747(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, ab, ac, i, j, ad, ae, e, af, F, k, s, G, H, t, l int32
	var u, f, n, v, w, ag, I, J, ah, ai, K, L, x, N, O, aj int32
	var ak, al, b, P, y, am, an, ao, o, p, ap, aq, g, ar, Q, q int32
	var z, R, S, A, r, B, h, T, U int32
	var c, V, W, C, X, d, Y, Z, D, aa int64
	_, _ = af, ar
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(E) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = base.I64_extend_i32_s(ab*(1-E&3) ^ -1)
	if 1029 < uint64(c+5) {
		goto f
	}
	f = base.I32_wrap_i64(c)<<4 + 20253584
b:
	return f
e:
	n = 20253600
	v = *(*int32)(unsafe.Add(a, _consts[46]))
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(v|w) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[47]))
	I = 1
	J = 3
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = Fn1689(m, base.I64_extend_i32_s(ag*(I-v&J))+base.I64_extend_i32_s(ah*(I-w&J)))
	a = m.M
	b = ai
a:
	if b != 0 {
		goto h
	}
	return 0
f:
	if uint64(c+-1073741824) < 18446744071562067969 {
		goto i
	}
	ac = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	if j == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = ae + -1
	Fn2196(m, j)
	a = m.M
	k = j
k:
	s = base.I32_wrap_i64(c)
	G = s >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = s ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(k+H))) = int32(uint32(s)>>30)&2 | H
	f = k
	goto b
i:
	V = c >> 63
	W = c ^ V - V
	if uint64(W) < 1152921504606846976 {
		goto l
	}
	t = 3
m:
	l = Fn1645(m, t)
	a = m.M
	if l != 0 {
		goto n
	}
	f = 0
	goto b
j:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		af = Fn4136(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = F + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	k = e
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = l + 12
	C = W
p:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(C) & 1073741823
	X = int64(uint64(C) >> 30)
	if X != 0 {
		u = u + 4
		C = X
		goto p
	}
	f = l
	goto b
l:
	t = 2
	goto m
h:
	P = b + 8
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 2 - y&3 | y&-8
	return b
g:
	K = 3
	L = v & K
	if w&K != 2 {
		goto r
	}
	if L != 2 {
		goto s
	}
	x = Fn1712(m, l0, n)
	a = m.M
	if x != 0 {
		goto t
	}
	b = 0
	goto a
r:
	if L != 2 {
		goto u
	}
	ak = Fn1711(m, l0, n)
	a = m.M
	b = ak
	goto a
s:
	aj = Fn1711(m, n, l0)
	a = m.M
	b = aj
	goto a
t:
	N = x + 8
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = 2 - O&3 | O&-8
	b = x
	goto a
u:
	al = Fn1712(m, l0, n)
	a = m.M
	b = al
	goto a
q:
	an = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = 0 - base.I64_extend_i32_s(an*(1-y&3))
	if 1029 < uint64(d+5) {
		goto v
	}
	h = base.I32_wrap_i64(d)<<4 + 20253584
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	return h
v:
	if uint64(d+-1073741824) < 18446744071562067969 {
		goto w
	}
	ao = 0
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if p == ao {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20]))) = aq + -1
	Fn2196(m, p)
	a = m.M
	q = p
y:
	z = base.I32_wrap_i64(d)
	R = z >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = z ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(q+S))) = int32(uint32(z)>>30)&2 | S
	h = q
	goto c
w:
	Y = d >> 63
	Z = d ^ Y - Y
	if uint64(Z) < 1152921504606846976 {
		goto z
	}
	A = 3
A:
	r = Fn1645(m, A)
	a = m.M
	if r != 0 {
		goto B
	}
	h = 0
	goto c
x:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		ar = Fn4136(m)
		a = m.M
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = Q + 1
C:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	q = g
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = A<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	B = r + 12
	D = Z
D:
	*(*int32)(unsafe.Add(a, uint32(B))) = base.I32_wrap_i64(D) & 1073741823
	aa = int64(uint64(D) >> 30)
	if aa != 0 {
		B = B + 4
		D = aa
		goto D
	}
	h = r
	goto c
z:
	A = 2
	goto A
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var l, c, d, e, f, h, g, i, j, k, a int32
	l = m.G0
	c = l - 16
	m.G0 = c
	d = -1
	e = Fn2164(m, l1)
	b = m.M
	if e == d {
		a = d
	} else {
		f = Fn1780(m, l0, l1, e, c+12)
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
								Fn1788(m, k, 2, l0, l1, 0)
								b = m.M
							}
							Fn1814(m, l0, e, f, g)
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
func Fn1827(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, v, w, i, j, b, k, x, l, n, o, p int32
	var q, d, r, y, s, t, u, z int32
	e = 0
	f = 20191664
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[50]))
		v = *(*int32)(unsafe.Add(a, uint32(h+16)))
		w = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = v + w
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[51]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[51])) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		x = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
		if x&4 == 0 {
		} else {
			Fn1892(m, b, f)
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
		n = *(*int32)(unsafe.Add(a, _consts[14]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		r = b + -4
		y = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | y&3
		s = 8
		*(*int32)(unsafe.Add(a, uint32(b+s))) = l0
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		*(*int32)(unsafe.Add(a, uint32(b+24))) = t
		*(*int32)(unsafe.Add(a, uint32(b+12))) = t
		u = n + 3824
		z = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = d
	}
	return b
}
func Fn1833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if aa != 20226624 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		B = s
		goto e
	}
j:
	t = Fn2164(m, l1)
	a = m.M
	if t != -1 {
		B = t
		goto e
	}
	b = Fn4124(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if ab == u {
		goto k
	}
	Fn4104(m, b)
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
	if i == 20194384 {
		goto m
	}
	C = 20194384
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
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ai, 16792923)
	a = m.M
	return -1
e:
	af = Fn1812(m, l0, l1, B)
	a = m.M
	e = af
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 20194384 {
		goto r
	}
	x = 17038132
	y = u
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	ae = Fn4102(m, y, x, d)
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
	Fn2143(m, b)
	a = m.M
	e = j
	goto a
r:
	ac = Fn2626(m, v, 20194384)
	a = m.M
	if ac != 0 {
		goto t
	}
	w = 17038173
u:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	x = w
	y = ad
	goto s
t:
	w = 17038132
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
	if ap != 20226624 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != -1 {
		r = L
		goto g
	}
x:
	N = Fn2164(m, l1)
	a = m.M
	if N != -1 {
		r = N
		goto g
	}
	c = Fn4124(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if aq == O {
		goto y
	}
	Fn4104(m, c)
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
	Fn2143(m, l1)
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
	Fn2143(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2799
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = Fn4107(m, al, am, 16881121, f)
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
	if au != 20194596 {
		goto C
	}
	av = Fn1804(m, l0, l1, r, l2)
	a = m.M
	h = av
	goto b
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P != 20194384 {
		goto D
	}
	R = 17038132
	S = O
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	at = Fn4102(m, S, R, g)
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
	Fn2143(m, c)
	a = m.M
	goto c
D:
	ar = Fn2626(m, P, 20194384)
	a = m.M
	if ar != 0 {
		goto F
	}
	Q = 17038173
G:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Q
	S = as
	goto E
F:
	Q = 17038132
	goto G
C:
	aw = Fn1805(m, l0, l1, r, l2)
	a = m.M
	h = aw
	goto b
}
func Fn1884(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, c, p, y, q, V, z, r, W, j, s, X, t, A, Y, B int32
	var Z, f, u, C, D, aa, ab, E, ac, F, G, H, I, ad, ae, af int32
	var g, d, k, J, K, L, N, h, b, ag, O, ah, ai, e, P, aj int32
	var ak, l, Q, R, n, al, S, i, am, an, v, ao, w, o, ap, T int32
	var aq, x int32
	_ = aq
	U = m.G0
	c = U - 16
	m.G0 = c
	p = Fn4795(m)
	a = m.M
	if p != 0 {
		goto h
	}
	u = 0
i:
	if u == 0 {
		goto j
	}
	if 1 <= u {
		goto k
	}
	x = 0
e:
	m.G0 = c + 16
	return x
j:
	if l0 != 0 {
		goto l
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if I == G {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ad != 0 {
		h = G
		goto b
	}
m:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4114(m, H, af, 16921545)
	a = m.M
	b = ae
f:
	if b != 0 {
		goto n
	}
	n = 0
d:
	al = Fn4124(m)
	a = m.M
	S = Fn4795(m)
	a = m.M
	if S == 0 {
		goto a
	}
	i = Fn1800(m, S, 20277544)
	a = m.M
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&2 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if v+-1 < 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	w = v<<2 + ao + -4
	o = v
o:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == l0 {
		goto p
	}
	T = o + -1
	if T < 1 {
		goto a
	}
	w = w + -4
	o = T
	goto o
h:
	y = Fn1800(m, p, 20277544)
	a = m.M
	if y != 0 {
		j = y
		goto q
	}
	q = -1
	V = Fn4116(m)
	a = m.M
	if V != 0 {
		f = q
		goto c
	}
	z = 0
	r = Fn1557(m, z)
	a = m.M
	if r == z {
		f = q
		goto c
	}
	W = Fn1803(m, p, 20277544, r)
	a = m.M
	if W < 0 {
		f = q
		goto c
	}
	j = r
q:
	s = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if s+-1 < 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+12)))
	t = s<<2 + X + -4
	A = s
s:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if Y == l0 {
		f = 1
		goto c
	}
	B = A + -1
	if 1 <= B {
		t = t + -4
		A = B
		goto s
	}
r:
	Z = Fn1566(m, j, l0)
	a = m.M
	f = Z >> 31
c:
	u = f
	goto i
k:
	C = 17020534
	D = Fn12684(m, C)
	a = m.M
	if -1 < D {
		goto t
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ab, 16901505)
	a = m.M
	F = aa
u:
	x = F
	goto e
t:
	E = 0
	ac = Fn3049(m, C, D, 1, E, E)
	a = m.M
	F = ac
	goto u
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = 12
	ah = *(*int32)(unsafe.Add(a, uint32(ag+O)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	ai = m.G0
	e = ai - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	P = e + O
	Fn2993(m, P)
	a = m.M
	aj = Fn3064(m, P, 17038503, c)
	a = m.M
	if -1 < aj {
		goto v
	}
	Fn2997(m, e+12)
	a = m.M
	l = 0
w:
	m.G0 = e + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		n = l
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		n = l
		goto d
	}
	Fn2143(m, b)
	a = m.M
	n = l
	goto d
b:
	b = h
	goto f
l:
	g = 0
	d = Fn1557(m, g)
	a = m.M
	if d == g {
		h = g
		goto b
	}
	k = Fn1574(m, d, l0)
	a = m.M
	if k != 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		h = g
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		h = g
		goto b
	}
	Fn2143(m, d)
	a = m.M
	b = 0
	goto f
x:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto g
	}
	Fn2143(m, k)
	a = m.M
g:
	h = d
	goto b
v:
	ak = Fn3010(m, e+12)
	a = m.M
	l = ak
	goto w
y:
	x = n
	goto e
a:
	Fn4104(m, al)
	a = m.M
	goto y
p:
	aq = Fn1572(m, i, o+-1, o, 0)
	a = m.M
	goto a
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, r, b, s, k, d, l, n, o, p, t, e int32
	var q, c int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if h&16 == f {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if i == 0 {
		goto c
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j == 0 {
		goto a
	}
	c = j
b:
	return c
a:
	c = 0
	goto b
c:
	if h&4 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g+16)))
	b = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if s == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		goto a
	}
	d = b + 4
	l = k
	n = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		e = l
		goto e
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		c = p
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = t
e:
	q = n + 1
	if uint32(q) < uint32(e&255) {
		d = d + 4
		l = e
		n = q
		goto d
	}
	goto a
	goto a
}
func Fn1914(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, r, s, h, t, u, c, i, v, w, j, e, x, k, y int32
	var l, z, d, n, A, B, g, o, p, f int32
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r != 0 {
		e = Fn1859(m, l0)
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
			Fn2993(m, n)
			a = m.M
			A = Fn3064(m, n, 17037963, l)
			a = m.M
			if -1 < A {
				B = Fn3010(m, d+12)
				a = m.M
				g = B
			} else {
				Fn2997(m, d+12)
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
					Fn2143(m, e)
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
		Fn2993(m, i)
		a = m.M
		v = Fn3064(m, i, 17040504, b)
		a = m.M
		if -1 < v {
			w = Fn3010(m, c+12)
			a = m.M
			j = w
		} else {
			Fn2997(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		f = j
	}
	m.G0 = b + 32
	return f
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, j, ab, b, u, k, c, ac, l, q, ad, ae, af, ag, r, ah int32
	var v, w, g, ai, x, y, aj, z, ak, A, B, al, C, D, E, F int32
	var am, d, G, e, an, n, s, ao, ap, aq, ar, t, as, H, I, h int32
	var at, J, K, au, L, av, N, O, aw, P, Q, R, S, ax, f, ay int32
	var T, U, V, p, W, X, az, aA, i, aB, Y, Z, o int32
	_, _ = al, aw
	aa = m.G0
	j = aa - 16
	m.G0 = j
	if uint32(l2+-1) < 2 {
		goto h
	}
	ab = Fn4244(m, 16875025, l2, 1, 2)
	a = m.M
	if ab != 0 {
		goto h
	}
	o = 0
c:
	m.G0 = j + 16
	return o
h:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		goto m
	}
	u = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	c = j + 12
	ac = m.G0
	l = ac - 16
	m.G0 = l
	q = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ad&32 != 0 {
		goto n
	}
	if c == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
o:
	if q == 20194384 {
		goto p
	}
	ae = Fn2626(m, q, 20194384)
	a = m.M
	if ae == 0 {
		goto q
	}
p:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, af, 16880755)
	a = m.M
	d = -1
a:
	m.G0 = l + 16
	if d != 0 {
		goto i
	}
	if k == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		o = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	o = k
	goto c
j:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = U + 88
	p = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	if p == T {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto d
	}
	Fn2143(m, p)
	a = m.M
d:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	i = Fn861(m, aA, b)
	a = m.M
	if i == az {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4106(m, U, aB, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto e
	}
	Fn2143(m, i)
	a = m.M
e:
	o = 0
	goto c
i:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = ay
	goto c
m:
	e = j + 12
	an = m.G0
	n = an - 16
	m.G0 = n
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if ao&32 != 0 {
		goto r
	}
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
s:
	if s == 20194384 {
		goto t
	}
	ap = Fn2626(m, s, 20194384)
	a = m.M
	if ap == 0 {
		goto u
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aq, 16880755)
	a = m.M
	f = -1
b:
	m.G0 = n + 16
	if f == 0 {
		goto j
	}
	goto i
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto v
	}
	r = 0
	if c == r {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = r
	goto a
q:
	Fn4146(m, 16961811, 3288)
	a = m.M
	d = -1
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ah != 20226624 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if v != -1 {
		F = v
		goto k
	}
w:
	w = Fn2164(m, b)
	a = m.M
	if w != -1 {
		F = w
		goto k
	}
	g = Fn4124(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai == x {
		goto x
	}
	Fn4104(m, g)
	a = m.M
f:
	E = -1
	if c == 0 {
		d = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = E
	goto a
k:
	am = Fn1820(m, l0, b, F, c)
	a = m.M
	d = am
	goto a
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y != 20194384 {
		goto y
	}
	A = 17038132
	B = x
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	al = Fn4102(m, B, A, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
	goto f
y:
	aj = Fn2626(m, y, 20194384)
	a = m.M
	if aj != 0 {
		goto A
	}
	z = 17038173
B:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	A = z
	B = ak
	goto z
A:
	z = 17038132
	goto B
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar != 0 {
		goto C
	}
	t = 0
	if e == t {
		f = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = t
	goto b
u:
	Fn4146(m, 16961811, 3288)
	a = m.M
	f = -1
	goto b
C:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if as != 20226624 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if H != -1 {
		S = H
		goto l
	}
D:
	I = Fn2164(m, b)
	a = m.M
	if I != -1 {
		S = I
		goto l
	}
	h = Fn4124(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if at == J {
		goto E
	}
	Fn4104(m, h)
	a = m.M
g:
	R = -1
	if e == 0 {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	f = R
	goto b
l:
	ax = Fn1820(m, l0, b, S, e)
	a = m.M
	f = ax
	goto b
E:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K != 20194384 {
		goto F
	}
	N = 17038132
	O = J
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	aw = Fn4102(m, O, N, n)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	Fn2143(m, h)
	a = m.M
	goto g
F:
	au = Fn2626(m, K, 20194384)
	a = m.M
	if au != 0 {
		goto H
	}
	L = 17038173
I:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	N = L
	O = av
	goto G
H:
	L = 17038132
	goto I
}
func Fn1947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, d, e, l, n, o, f, p, z, q, g, h, r, b int32
	var s, t, u, v, i, w, A, x, B, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 20194384 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto d
	}
	return l0
c:
	k = 20194384
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto e
	}
	e = c
f:
	if e != k {
		goto g
	}
	h = 1
b:
	r = 0
	b = Fn1843(m, l0, base.B2i32(h != r))
	a = m.M
	if b == r {
		y = 0
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	w = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | A&3
	x = s + 3824
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	y = b
h:
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	return l0
a:
	h = g
	goto b
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if o < 1 {
		g = n
		goto a
	}
	f = d + 16
	p = o
i:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == k {
		goto j
	}
	q = p + -1
	if q == 0 {
		g = n
		goto a
	}
	f = f + 4
	p = q
	goto i
k:
	g = 0
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if l != 0 {
		e = l
		goto f
	}
	goto k
j:
	h = 1
	goto b
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, h, w, i, d, n, j, o, e, p, x, b, g, k, y, f int32
	var z, q, A, r, s, B, C, D, t, E, u, F, G, c, l int32
	v = m.G0
	h = v - 16
	m.G0 = h
	if l3 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = w + l2
c:
	d = 0
	n = Fn4243(m, l1, l2, d, l3, 20196476, 1, 2, d, d, h+8)
	a = m.M
	if n == d {
		l = d
		goto d
	}
	j = n
	o = i
f:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	p = 0
	if o == 1 {
		b = p
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b = x
g:
	g = Fn2164(m, e)
	a = m.M
	if g == -1 {
		l = p
		goto d
	}
	k = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if z == k {
		goto b
	}
	q = Fn1959(m, l0, e, g)
	a = m.M
	if q < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	r = *(*int32)(unsafe.Add(a, uint32(A+q<<2)))
	if r == 0 {
		goto b
	}
	s = 0
	B = Fn1958(m, l0, r, e, g)
	a = m.M
	if B < s {
		c = s
		goto a
	}
	C = Fn1820(m, l0, e, g, f+12)
	a = m.M
	if C == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = D
a:
	m.G0 = f + 16
	l = c
d:
	m.G0 = h + 16
	return l
e:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		i = l2
		goto c
	}
	j = l1
	o = l2
	goto f
b:
	E = Fn4116(m)
	a = m.M
	if E != 0 {
		c = k
		goto a
	}
	if b == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	c = b
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(t <= 1073741823) {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	c = b
	goto a
i:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn4110(m, G, e)
	a = m.M
	c = F
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	c = b
	goto a
}
func Fn2012(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2075(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, l, e, n, f, g, o, p, q, h, r, B, s, i, j int32
	var C, D, E, c, t, F, G, u, H, I, k, v, J, K, w, L int32
	var d, x, N, O, y, z int32
	A = m.G0
	b = A - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e == 20199196 {
		goto b
	}
	n = 20199196
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto d
	}
	g = e
e:
	if g != n {
		goto f
	}
	j = 1
c:
	if j == 0 {
		goto g
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = m.G0
	c = E - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	t = c + 12
	Fn2993(m, t)
	a = m.M
	F = Fn3064(m, t, 16998550, b)
	a = m.M
	if -1 < F {
		goto h
	}
	Fn2997(m, c+12)
	a = m.M
	u = 0
i:
	m.G0 = c + 48
	z = u
j:
	m.G0 = b + 32
	return z
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	J = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	w = b + 16
	L = m.G0
	d = L - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	x = d + k
	Fn2993(m, x)
	a = m.M
	N = Fn3064(m, x, 16998896, w)
	a = m.M
	if -1 < N {
		goto k
	}
	Fn2997(m, d+12)
	a = m.M
	y = 0
l:
	m.G0 = d + 48
	z = y
	goto j
a:
	j = i
	goto c
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q < 1 {
		i = p
		goto a
	}
	h = f + 16
	r = q
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B == n {
		goto n
	}
	s = r + -1
	if s == 0 {
		i = p
		goto a
	}
	h = h + 4
	r = s
	goto m
o:
	i = 0
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if o != 0 {
		g = o
		goto e
	}
	goto o
n:
	j = 1
	goto c
h:
	G = Fn3010(m, c+12)
	a = m.M
	u = G
	goto i
k:
	O = Fn3010(m, d+12)
	a = m.M
	y = O
	goto l
}
func Fn2149(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, e, f, g, r, s, t, h, u, i, j, k, l, n, v, c int32
	var b, w, x, y, z, A, B, C, D, d, E, o, F, G, H, p int32
	_, _, _, _, _, _, _, _, _, _, _ = w, x, y, z, A, B, C, D, E, G, H
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+196)))
	if f == 0 {
		goto b
	}
	g = e + 85
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r&64 == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-4))))
	if s&1 != 0 {
		goto b
	}
d:
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t&64 == 0 {
		goto b
	}
	h = l0 + -4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u | 1
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		n = -1
		goto e
	}
	j = -1
	k = i + j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k != 0 {
		goto f
	}
	l = 0
g:
	n = l
e:
	return n
c:
	v = m.G0
	c = v - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 601
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16962229
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	w = Fn12633(m, b, 17054130, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16960086
	x = Fn12633(m, b, 17053966, c+48)
	a = m.M
	y = Fn12619(m, b)
	a = m.M
	z = Fn12645(m, 16953913, 16, 1, b)
	a = m.M
	A = Fn12619(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16790615
	B = Fn12633(m, b, 16860552, c+16)
	a = m.M
	C = Fn12636(m, 10, b)
	a = m.M
	D = Fn12619(m, b)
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(d) < 256 {
		goto a
	}
	if d == -842150451 {
		goto a
	}
	if d == -572662307 {
		goto a
	}
	if d == -33686019 {
		goto a
	}
	if uint32(d) < 4294967040 {
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	E = Fn12633(m, b, 17057563, c)
	a = m.M
i:
	H = Fn12619(m, b)
	a = m.M
	p = 16954709
	Fn4733(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = j
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(d+84)))
	F = Fn12624(m, b)
	a = m.M
	Fn5173(m, F, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	Fn2142(m, l0)
	a = m.M
	G = Fn12636(m, 10, b)
	a = m.M
	goto i
}
func Fn2203(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, i, y, z, o, ab, b, p, ac, d, q, ad, ae, af, A, B int32
	var j, g, ag, C, D, ah, E, ai, F, G, aj, H, I, J, ak, al int32
	var e, r, K, am, L, an, N, O, P, k, l, ao, ap, Q, f, R int32
	var S, T, U, s, V, aq, W, ar, n, as, c, t, at, u, X, au int32
	var Y, av, aw, Z, ax, aa, v, ay, az, w, h int32
	_, _ = aj, ak
	x = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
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
	o = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	if o != 0 {
		b = o
		goto c
	}
	Fn4108(m, i)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i+96)))
	b = ab
c:
	if b == 0 {
		return 0
	}
	p = 20277544
	ac = m.G0
	d = ac - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if q == 20194384 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ad&536870912 != 0 {
		goto d
	}
	ae = Fn2626(m, q, 20194384)
	a = m.M
	if ae != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2624)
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
	am = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	if l == P {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = ap + -1
	Fn2196(m, l)
	a = m.M
	f = l
k:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	R = *(*int32)(unsafe.Add(a, _consts[14]))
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
	as = Fn1791(m, b, 20277544, n)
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
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	if af != 20226624 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	if A != -1 {
		J = A
		goto g
	}
q:
	B = Fn2164(m, p)
	a = m.M
	if B != -1 {
		J = B
		goto g
	}
	j = 0
	g = Fn4124(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if ag == C {
		goto r
	}
	Fn4104(m, g)
	a = m.M
	e = j
	goto a
g:
	ak = Fn1780(m, b, p, J, d+12)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = al
	goto a
r:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D != 20194384 {
		goto s
	}
	F = 17038132
	G = C
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	aj = Fn4102(m, G, F, d)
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
	Fn2143(m, g)
	a = m.M
	e = j
	goto a
s:
	ah = Fn2626(m, D, 20194384)
	a = m.M
	if ah != 0 {
		goto u
	}
	E = 17038173
v:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E
	G = ai
	goto t
u:
	E = 17038132
	goto v
w:
	n = P
	goto l
j:
	Q = Fn4219(m, 20188816)
	a = m.M
	if Q == 0 {
		goto w
	}
	f = Q
	goto k
e:
	Fn4146(m, 16961758, 569)
	a = m.M
	w = -1
	goto f
p:
	az = Fn1565(m, c, l0)
	a = m.M
	w = az
	goto f
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ca, t, aZ, cb, aa, cc, l, c, cd, a0, B, n, b, ab, a1, au int32
	var av, ac, a2, a3, ad, p, C, a4, ae, aw, a5, af, ag, k, a6, ax int32
	var ah, D, a7, a8, a9, u, i, E, ba, bb, ay, bc, bd, F, ai, y int32
	var z, az, aA, be, aj, bf, bg, bh, bi, bj, bk, bl, ce, cf, bm, cg int32
	var bn, bo, bp, ak, f, q, bq, br, bs, r, s, G, H, aB, bt, bu int32
	var I, bv, A, bw, J, aC, ch, aD, aE, aF, bx, K, v, ci, L, cj int32
	var N, by, ck, O, cl, aG, bz, bA, bB, w, al, cm, bC, aH, aI, P int32
	var aJ, cn, Q, bD, R, bE, S, aK, co, aL, aM, aN, bF, T, x, cp int32
	var U, cq, V, bG, cr, W, cs, aO, bH, aP, bI, bJ, bK, bL, ct, d int32
	var g, e, h, j, X, aQ, bM, bN, bO, bP, aR, am, bQ, bR, bS, bT int32
	var an, ao, bU, ap, cu, bV, cv, bW, cw, cx, aS, aT, aU, aV, bX, cy int32
	var aW, bY, aX, bZ, b0, aq, o, cz, cA, cB, cC, b1, cD, cE, cF, b2 int32
	var b3, cG int32
	var cH, cI, Y, b4, b5, ar, as, b6, b7, cJ, cK, Z, b8, at, aY, b9 int64
	_ = cE
	ca = m.G0
	t = ca - 528
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l3
	if l2 == 0 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if aZ != 0 {
		goto q
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cb)
q:
	if aZ^1 == 0 {
		goto d
	}
	aa = t + 16
	cc = m.G0
	l = cc - 160
	m.G0 = l
	if aa == 0 {
		goto g
	}
	if l2 == 0 {
		goto g
	}
	c = t + 526
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cd)
	if uint32(c) <= uint32(aa) {
		o = aa
		goto b
	}
	a0 = l + -1
	B = l2
	n = l3
	b = aa
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab == 0 {
		o = b
		goto b
	}
	a1 = B + 1
	au = ab & 255
	if au == 37 {
		goto s
	}
	if uint32((ab+-32)&255) < 95 {
		goto t
	}
	if 13 < uint32(au) {
		av = b
		goto h
	}
	if int32(1)<<(uint(au)%32)&9728 == 0 {
		av = b
		goto h
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	av = b + 1
h:
	bZ = a1
	b0 = n
	aq = av
u:
	if uint32(aq) < uint32(c) {
		B = bZ
		n = b0
		b = aq
		goto r
	}
	o = aq
b:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cz)
g:
	m.G0 = l + 160
	cA = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cA)
	if l0 == 0 {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, _consts[59]))
	if l0 == cB {
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, _consts[53]))
	if l0 != cC {
		goto v
	}
i:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if b1 != 0 {
		goto w
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cD)
w:
	if b1^1 == 0 {
		goto d
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[60]))
	b2 = *(*int32)(unsafe.Add(a, _consts[61]))
	if b2 != 0 {
		goto x
	}
	b3 = 989
y:
	m.T0[b3].(func(*base.Module, int32, int32))(m, t+16, cF)
	a = m.M
	cG = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cG)
d:
	m.G0 = t + 528
	return
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ac == 0 {
		o = b
		goto b
	}
	a2 = B + 2
	switch ac + -32 {
	case 0, 11:
		goto z
	default:
		ad = a2
		p = 0
		C = ac
	}
A:
	if C == 45 {
		goto B
	}
	ae = ad
	aw = C
C:
	if aw != 48 {
		af = ae
		ag = aw
		k = 32
		goto D
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a5 == 0 {
		o = b
		goto b
	}
	af = ae + 1
	ag = a5
	k = 48
D:
	if uint32((ag+-49)&255) <= 8 {
		goto E
	}
	u = af
	i = 0
	E = ag
F:
	ba = E + -76
	switch (ba<<7 | int32(uint32(ba&254)>>1)) & 255 {
	case 0, 20, 23:
		goto G
	default:
		F = 100
		ai = u
		y = E
	case 16:
		goto H
	}
e:
	z = y & 255
	if z != 115 {
		goto I
	}
	az = n + 4
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA != 0 {
		goto J
	}
	d = b
	g = i
	e = b
	h = k
	j = az
a:
	X = d - e
	if uint32(X) < uint32(g) {
		goto K
	}
	aX = d
j:
	bZ = ai
	b0 = j
	aq = aX
	goto u
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if a3 == 0 {
		o = b
		goto b
	}
	ad = B + 3
	p = ac
	C = a3
	goto A
B:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a4 == 0 {
		o = b
		goto b
	}
	ae = ad + 1
	aw = a4
	goto C
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a6 == 0 {
		o = b
		goto b
	}
	ax = a6
	ah = af + 1
	D = (ag + -48) & 255
L:
	a7 = (ax + -48) & 255
	if !(uint32(a7) <= 9) {
		u = ah
		i = D
		E = ax
		goto F
	}
	if uint32(D) < 4194303 {
		goto M
	}
	a8 = D
N:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a9 != 0 {
		ax = a9
		ah = ah + 1
		D = a8
		goto L
	}
	o = b
	goto b
M:
	a8 = D*10 + a7
	goto N
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ay == 0 {
		o = b
		goto b
	}
	bc = u + 1
	if ay == 108 {
		goto O
	}
	F = E
	ai = bc
	y = ay
	goto e
G:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bb == 0 {
		o = b
		goto b
	}
	F = E
	ai = u + 1
	y = bb
	goto e
O:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd == 0 {
		o = b
		goto b
	}
	F = 76
	ai = u + 2
	y = bd
	goto e
I:
	switch z + -100 {
	case 0, 5:
		goto P
	default:
	case 12:
		goto Q
	case 17, 20:
		goto R
	}
	if uint32((y+-32)&255) <= 94 {
		goto S
	}
	aH = b
k:
	d = aH
	g = i
	e = b
	h = k
	j = n
	goto a
J:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if be == 0 {
		d = b
		g = i
		e = b
		h = k
		j = az
		goto a
	}
	aj = 0
	bf = be
T:
	bg = b + aj
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bf)
	bh = 1
	bi = aj + bh
	if uint32(c) <= uint32(bg+bh) {
		goto U
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1+aj))))
	if bj&255 != 0 {
		aj = bi
		bf = bj
		goto T
	}
U:
	d = b + bi
	g = i
	e = b
	h = k
	j = az
	goto a
l:
	ct = 48
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ct)
	d = aP + 1
	g = bI
	e = bJ
	h = bK
	j = bL
	goto a
m:
	P = 0
	aJ = 1
	at = b8
V:
	aY = 10
	b9 = base.I64_div_u_s(at, aY)
	cn = base.I32_wrap_i64(at-b9*aY) | 48
	*(*uint8)(unsafe.Add(a, uint32(l+P))) = uint8(cn)
	Q = P + 1
	if uint64(at) < uint64(aY) {
		goto W
	}
	if uint32(P) < 159 {
		P = Q
		aJ = aJ + 1
		at = b9
		goto V
	}
W:
	bD = P + 0
	if 158 < uint32(bD) {
		d = b
		g = i
		e = b
		h = k
		j = w
		goto a
	}
	if aI == 0 {
		R = b
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	R = b + 1
X:
	if uint32(c) <= uint32(R) {
		d = R
		g = i
		e = b
		h = k
		j = w
		goto a
	}
	if Q&3 == 0 {
		aN = R
		bF = Q
		goto Y
	}
	bE = 0
	S = R
	aK = bE
Z:
	if uint32(c) <= uint32(S) {
		aL = S
		goto aa
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a0+Q+aK))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(co)
	aL = S + 1
aa:
	aM = aK + -1
	if bE-aJ&3 != aM {
		S = aL
		aK = aM
		goto Z
	}
	aN = aL
	bF = Q + aM
Y:
	if uint32(bD) < 3 {
		d = aN
		g = i
		e = b
		h = k
		j = w
		goto a
	}
	T = aN
	x = bF + -4
ab:
	if uint32(c) <= uint32(T) {
		U = T
		goto ac
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+x+3))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cp)
	U = T + 1
ac:
	if uint32(c) <= uint32(U) {
		V = U
		goto ad
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l+x+2))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cq)
	V = U + 1
ad:
	if uint32(c) <= uint32(V) {
		W = V
		goto ae
	}
	bG = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l+x+bG))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cr)
	W = V + bG
ae:
	if uint32(c) <= uint32(W) {
		aO = W
		goto af
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cs)
	aO = W + 1
af:
	bH = 4
	if bH < x+bH {
		T = aO
		x = x + -4
		goto ab
	}
	d = aO
	g = i
	e = b
	h = k
	j = w
	goto a
P:
	bA = F + -76
	switch (bA<<7 | int32(uint32(bA&254)>>1)) & 255 {
	case 0:
		goto ag
	default:
	}
	cK = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	w = n + 4
	Z = cK
ah:
	if -1 < Z {
		goto ai
	}
	aI = 45
	b8 = 0 - Z
	goto m
f:
	if ak != 0 {
		r = ak
		s = k
		goto n
	}
	switch z + -112 {
	case 0, 8:
		goto aj
	default:
		r = 0
		s = k
	}
n:
	if Y != 0 {
		goto ak
	}
	if p == 0 {
		G = f
		goto o
	}
	if uint32(c) <= uint32(f) {
		G = f
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	G = f + 1
o:
	if uint32(c) <= uint32(G) {
		d = G
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	aP = G
	bI = r
	bJ = f
	bK = s
	bL = q
	goto l
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	cf = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cf)
	bm = b + 1
	if uint32(c) <= uint32(bm) {
		bn = bm
		goto al
	}
	cg = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(cg)
	bn = b + 2
al:
	bo = i + -2
	if uint32(i) < uint32(bo) {
		goto am
	}
	bp = bo
an:
	ak = bp
	f = bn
	q = n + 4
	Y = base.I64_extend_i32_u(ce)
	goto f
R:
	bk = F + -76
	switch (bk<<7 | int32(uint32(bk&254)>>1)) & 255 {
	case 0:
		goto ao
	default:
	}
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	ak = i
	f = b
	q = n + 4
	Y = cI
	goto f
ao:
	bl = (n + 7) & -8
	cH = *(*int64)(unsafe.Add(a, uint32(bl)))
	ak = i
	f = b
	q = bl + 8
	Y = cH
	goto f
am:
	bp = 0
	goto an
aj:
	if uint64(Y+-281474976710656) < 18446462603027808256 {
		goto ap
	}
	bq = 12
aq:
	if z == 112 {
		goto ar
	}
	br = 2
as:
	if C == 45 {
		goto at
	}
	bs = 48
au:
	r = br
	s = bs
	goto n
ap:
	bq = 8
	goto aq
ar:
	br = bq
	goto as
at:
	bs = k
	goto au
ak:
	b4 = 16
	if z == 112 {
		goto av
	}
	b5 = 10
aw:
	if z == 120 {
		goto ax
	}
	ar = b5
ay:
	H = 0
	aB = 1
	as = Y
az:
	b6 = base.I64_div_u_s(as, ar)
	b7 = as - b6*ar
	bt = base.I32_wrap_i64(b7)
	if uint64(b7) < 10 {
		goto aA
	}
	bu = bt + 55
aB:
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(bu)
	I = H + 1
	if uint64(as) < uint64(ar) {
		goto aC
	}
	if uint32(H) < 159 {
		H = I
		aB = aB + 1
		as = b6
		goto az
	}
aC:
	bv = H + 0
	if 158 < uint32(bv) {
		d = f
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if p == 0 {
		A = f
		goto p
	}
	if uint32(c) <= uint32(f) {
		A = f
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	A = f + 1
p:
	if uint32(c) <= uint32(A) {
		d = A
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if I&3 == 0 {
		aF = A
		bx = I
		goto aD
	}
	bw = 0
	J = A
	aC = bw
aE:
	if uint32(c) <= uint32(J) {
		aD = J
		goto aF
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a0+I+aC))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ch)
	aD = J + 1
aF:
	aE = aC + -1
	if bw-aB&3 != aE {
		J = aD
		aC = aE
		goto aE
	}
	aF = aD
	bx = I + aE
aD:
	if uint32(bv) < 3 {
		d = aF
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	K = aF
	v = bx + -4
aG:
	if uint32(c) <= uint32(K) {
		L = K
		goto aH
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l+v+3))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ci)
	L = K + 1
aH:
	if uint32(c) <= uint32(L) {
		N = L
		goto aI
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l+v+2))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cj)
	N = L + 1
aI:
	if uint32(c) <= uint32(N) {
		O = N
		goto aJ
	}
	by = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l+v+by))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ck)
	O = N + by
aJ:
	if uint32(c) <= uint32(O) {
		aG = O
		goto aK
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cl)
	aG = O + 1
aK:
	bz = 4
	if bz < v+bz {
		K = aG
		v = v + -4
		goto aG
	}
	d = aG
	g = r
	e = f
	h = s
	j = q
	goto a
av:
	b5 = b4
	goto aw
ax:
	ar = b4
	goto ay
aA:
	bu = bt | 48
	goto aB
ag:
	bB = (n + 7) & -8
	cJ = *(*int64)(unsafe.Add(a, uint32(bB)))
	w = bB + 8
	Z = cJ
	goto ah
ai:
	if Z != 0 {
		aI = p
		b8 = Z
		goto m
	}
	if p == 0 {
		al = b
		goto aL
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	al = b + 1
aL:
	if uint32(al) < uint32(c) {
		aP = al
		bI = i
		bJ = b
		bK = k
		bL = w
		goto l
	}
	d = al
	g = i
	e = b
	h = k
	j = w
	goto a
S:
	cm = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cm)
	bC = b + 1
	if uint32(c) <= uint32(bC) {
		aH = bC
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(y)
	aH = b + 2
	goto k
K:
	aQ = g - X
	if uint32(c) <= uint32(d) {
		am = d
		goto aM
	}
	bM = -1
	bN = d ^ bM + c
	bO = aQ + bM
	if uint32(bN) < uint32(bO) {
		goto aN
	}
	bP = bO
aO:
	aR = bP + 1
	if aR == 0 {
		goto aP
	}
	base.MemoryFill(m, d, h, aR)
aP:
	am = d + aR
aM:
	if C == 45 {
		goto c
	}
	if uint32(c) < uint32(am) {
		goto c
	}
	if uint32(c) <= uint32(e+g) {
		goto c
	}
	if d == e {
		goto c
	}
	bQ = X & 3
	if 4294967292 < uint32(e-d) {
		aT = 1
		goto aQ
	}
	bR = 0
	bS = -4
	bT = e + bS
	an = bR
aR:
	ao = bT + g + an
	bU = 3
	ap = bT + X + an
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bU))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bU))) = uint8(cu)
	bV = 2
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bV))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bV))) = uint8(cv)
	bW = 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bW))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bW))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cx)
	aS = an + -4
	if bR-X&bS != aS {
		an = aS
		goto aR
	}
	if bQ == 0 {
		goto aS
	}
	aT = 1 - aS
aQ:
	aU = d - aT
	aV = e + (g - aT)
	bX = bQ
aT:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cy)
	aW = -1
	bY = bX + aW
	if bY != 0 {
		aU = aU + aW
		aV = aV + aW
		bX = bY
		goto aT
	}
aS:
	if aQ == 0 {
		goto c
	}
	base.MemoryFill(m, e, h, aQ)
	aX = am
	goto j
aN:
	bP = bN
	goto aO
c:
	aX = am
	goto j
v:
	m.T0[l0].(func(*base.Module, int32, int32))(m, t+16, l1)
	a = m.M
	goto d
x:
	b3 = b2
	goto y
}
func Fn2429(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 8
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2449(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, u, v, j, k, b, l, w, n, x, o int32
	var p, q, r, d, s, y, t, z int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = 20213984
	c = *(*int32)(unsafe.Add(a, _consts[62]))
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if c&4 == e {
		k = h
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[64]))
		u = *(*int32)(unsafe.Add(a, uint32(i+16)))
		v = *(*int32)(unsafe.Add(a, uint32(i+12)))
		j = u + v
		k = h + j<<2 + (j+3)&-4 + 4
	}
	b = Fn4220(m, k, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = g
		l = *(*int32)(unsafe.Add(a, _consts[65]))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, _consts[65])) = l + 1
		}
		Fn2196(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
		if w&4 == 0 {
		} else {
			Fn1892(m, b, g)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
		}
		x = 0
		o = *(*int32)(unsafe.Add(a, _consts[14]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		s = b + -4
		y = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | y&3
		*(*int32)(unsafe.Add(a, uint32(b+20))) = f
		*(*int32)(unsafe.Add(a, uint32(b+16))) = x
		*(*int32)(unsafe.Add(a, uint32(b+12))) = f
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		t = o + 3824
		z = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = d
	}
	return b
}
func Fn2543(m *base.Module, l0 int32) {
	a := m.M
	var h, d, i, e, C, j, k, D, E, F, l, G, H, b, I, J int32
	var n, o, f, c, p, q, r, K, s, t, g, u, L, v, N, w int32
	var O, P, x, Q, R, y, z, S, A, B int32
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
		F = *(*int32)(unsafe.Add(a, _consts[14]))
		l = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = G + -1
		H = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = H & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(b+16)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = int32(uint32(I+-16)>>2) + J
	if n < 1 {
	} else {
		o = n
		f = l0 + 16
		for {
			c = *(*int32)(unsafe.Add(a, uint32(f)))
			if c == 0 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = q
					if q != 0 {
					} else {
						Fn2143(m, c)
						a = m.M
					}
				}
			}
			r = o + -1
			if r != 0 {
				o = r
				f = f + 4
				continue
			}
			break
			break
		}
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(K+84)))
	t = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
	} else {
		u = -4
		L = *(*int32)(unsafe.Add(a, uint32(l0+u)))
		v = L & u
		*(*int32)(unsafe.Add(a, uint32(v))) = g
		N = 0
		*(*int32)(unsafe.Add(a, uint32(t))) = N
		w = g + 4
		O = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = O&3 | v
		P = *(*int32)(unsafe.Add(a, _consts[14]))
		x = P + 3824
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = Q + -1
	}
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	y = R + 3752
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
	}
	Fn2374(m, l0+(s<<17>>31-base.B2i32(s&24 != 0))<<3)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if S&2 == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = B
			if B != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, c, f, u, l, n, d, g, o, p, q, j, v, b, i int32
	var w, x, y, e, r, s, h int32
	var z int64
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	f = Fn3051(m, 16962993)
	a = m.M
	if f != 0 {
		u = Fn4395(m, f)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = n
			if n != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
		d = u
	} else {
		d = 0
	}
	if d == 0 {
		h = k
	} else {
		g = Fn2165(m, d, 16926461)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
		if g == 0 {
			h = k
		} else {
			z = *(*int64)(unsafe.Add(a, uint32(l0+8)))
			*(*int64)(unsafe.Add(a, uint32(c)+4)) = z
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			q = 17038819
			j = 0
			v = m.G0
			b = v - 16
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
			i = Fn4647(m, q, j)
			a = m.M
			if i < j {
				e = j
			} else {
				if i != 0 {
					w = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
					if i != 1 {
						y = Fn4649(m, b+8, b+4, 0, i)
						a = m.M
						e = y
					} else {
						x = Fn4648(m, b+8, b+4)
						a = m.M
						e = x
					}
				} else {
					e = 20199788
				}
			}
			m.G0 = b + 16
			r = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < r {
				h = e
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = s
				if s != 0 {
					h = e
				} else {
					Fn2143(m, g)
					a = m.M
					h = e
				}
			}
		}
	}
	m.G0 = c + 16
	return h
}
func Fn2659(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	_, _, _ = g, h, i
	d = m.G0
	b = d - 48
	m.G0 = b
	if 110 < uint32(l0) {
		c = *(*int32)(unsafe.Add(a, _consts[10]))
		if l0 != 65535 {
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16790455
			i = Fn4102(m, c, 16787010, b+32)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
			h = Fn4102(m, c, 17024801, b+16)
			a = m.M
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16790455
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		e = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[66])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int32)(unsafe.Add(a, _consts[10]))
		g = Fn4102(m, f, 17028724, b)
		a = m.M
	}
	m.G0 = b + 48
	return
}
func Fn2794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, B, o, p, C, D, b, k, E, q, F, r, G int32
	var g, h, H, I, e, J, s, i, t, u, d, K, v, w, l, n int32
	var x, f, j int32
	_, _, _ = D, J, K
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20217248 {
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, B, 16925457)
	a = m.M
	j = A
b:
	m.G0 = c + 16
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16860558
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		D = Fn4102(m, C, 16939027, c)
		a = m.M
		j = p
		goto b
	}
	b = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b != -1 {
		goto d
	}
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if q == k {
		r = k
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = F
e:
	if r != 0 {
		j = k
		goto b
	}
d:
	if 1029 < uint32(b+5) {
		goto f
	}
	f = b<<4 + 20253584
a:
	j = f
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto g
	}
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if h == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = I + -1
	Fn2196(m, h)
	a = m.M
	i = h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ t - t
	u = 8
	*(*int32)(unsafe.Add(a, uint32(i+u))) = int32(uint32(b)>>30)&2 | u
	f = i
	goto a
g:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	K = Fn4136(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		J = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
k:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	w = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = w + 1
l:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	l = d + 12
	n = b ^ v - v
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	x = int32(uint32(n) >> 30)
	if x != 0 {
		l = l + 4
		n = x
		goto m
	}
	f = d
	goto a
}
func Fn2814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, o, p, f, d int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20217248 {
		e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if e == 1 {
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, c)
			a = m.M
			if p < c {
				f = c
			} else {
				f = 20199788
			}
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17064835
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[0]))
			n = Fn4102(m, l, 16939027, b)
			a = m.M
			d = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4115(m, j, 16925457)
		a = m.M
		d = i
	}
	m.G0 = b + 16
	return d
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, f, p, q, g, d, r, h, s, i, j int32
	var c int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 20217248 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, o, 16925457)
	a = m.M
	c = n
a:
	m.G0 = b + 16
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16860558
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4102(m, p, 16939027, b)
		a = m.M
		c = f
		goto a
	}
	g = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if g != -1 {
		goto c
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if h == d {
		i = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = s
d:
	if i != 0 {
		c = d
		goto a
	}
c:
	if g != 0 {
		goto e
	}
	j = 20151784
f:
	c = j
	goto a
e:
	j = 20151768
	goto f
}
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, B, o, p, C, D, b, k, E, q, F, r, G int32
	var g, h, H, I, e, J, s, i, t, u, d, K, v, w, l, n int32
	var x, f, j int32
	_, _, _ = D, J, K
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20217248 {
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, B, 16925457)
	a = m.M
	j = A
b:
	m.G0 = c + 16
	return j
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16860558
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		D = Fn4102(m, C, 16939027, c)
		a = m.M
		j = p
		goto b
	}
	b = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b != -1 {
		goto d
	}
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if q == k {
		r = k
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = F
e:
	if r != 0 {
		j = k
		goto b
	}
d:
	if 1029 < uint32(b+5) {
		goto f
	}
	f = b<<4 + 20253584
a:
	j = f
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto g
	}
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if h == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = I + -1
	Fn2196(m, h)
	a = m.M
	i = h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ t - t
	u = 8
	*(*int32)(unsafe.Add(a, uint32(i+u))) = int32(uint32(b)>>30)&2 | u
	f = i
	goto a
g:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	K = Fn4136(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		J = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	s = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = s + 1
k:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	w = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = w + 1
l:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	l = d + 12
	n = b ^ v - v
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	x = int32(uint32(n) >> 30)
	if x != 0 {
		l = l + 4
		n = x
		goto m
	}
	f = d
	goto a
}
func Fn2893(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, t, i, j, b, e, k, l, f, g, n, o, p, q, r int32
	var s, c int32
	h = 0
	d = Fn3051(m, 16904633)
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
	e = Fn2165(m, b, 16898187)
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
	t = Fn4395(m, d)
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
	Fn2143(m, d)
	a = m.M
c:
	b = t
	goto f
b:
	Fn2143(m, s)
	a = m.M
	c = r
	goto a
g:
	g = Fn503(m, e, l0)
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
	Fn2143(m, b)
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
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, e, f, n, o, d, g, p, c, q, r int32
	var s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&16 != 0 {
		goto b
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	b = Fn3051(m, 16886895)
	a = m.M
	if b == j {
		goto a
	}
	Fn4106(m, l, k, b)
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
	Fn2143(m, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4115(m, o, 16930626)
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
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		r = Fn3111(m, p+n*b, n, l, l1, l4)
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
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, d, i, q, a, j, e, k, f, l, n, g, o, h, p int32
	c = l3
	d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	if d&32 == 0 {
		goto b
	}
	if d&64 != 0 {
		goto c
	}
	i = 28
d:
	a = l0 + i
e:
	switch int32(uint32(d)>>2)&7 + -1 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	if l2 == 0 {
		goto a
	}
	base.MemoryFill(m, a+l1, c, l2)
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	a = q
	goto e
c:
	i = 20
	goto d
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	n = 2
	g = a + l1<<(uint(n)%32)
	o = g + l2<<(uint(n)%32)
	if uint32(o) <= uint32(g) {
		goto a
	}
	h = g
i:
	*(*int32)(unsafe.Add(b, uint32(h))) = c
	p = h + 4
	if uint32(p) < uint32(o) {
		h = p
		goto i
	}
	goto a
f:
	j = 1
	e = a + l1<<(uint(j)%32)
	k = e + l2<<(uint(j)%32)
	if uint32(k) <= uint32(e) {
		goto a
	}
	f = e
j:
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(c)
	l = f + 2
	if uint32(l) < uint32(k) {
		f = l
		goto j
	}
	goto a
	goto a
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, c int32
	_, _ = i, p
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		if l1 != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
			if l&16 != 0 {
				q = Fn3189(m, l0, l1, l2)
				a = m.M
				c = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
				n = 0
				o = *(*int32)(unsafe.Add(a, _consts[0]))
				p = Fn4102(m, o, 16975259, b+16)
				a = m.M
				c = n
			}
		} else {
			j = Fn3189(m, l0, 0, l2)
			a = m.M
			c = j
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		i = Fn4102(m, h, 16975259, b)
		a = m.M
		c = g
	}
	m.G0 = b + 32
	return c
}
func Fn3205(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3330(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, y, d, e, z, A, B, f, n, C, D, q, E, c, r, F int32
	var g, s, t, h, G, H, I, b, J, K, L, o, u, N, O, P int32
	var Q, v, i, w, x, j, R, S, T, k, U, V int32
	var l int64
	p = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	d = *(*int32)(unsafe.Add(a, uint32(y+p)))
	if d < 357913942 {
		goto h
	}
	e = d
i:
	if -1 < e {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, A, 16909303)
	a = m.M
	b = z
a:
	if b == 0 {
		return 0
	}
	if d < 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(J+16)))
	L = Fn2884(m, b, K)
	a = m.M
	if L < 0 {
		goto c
	}
	if d == 1 {
		goto b
	}
	o = 20
	u = d + -1
k:
	N = Fn3005(m, b, 17052986, 3)
	a = m.M
	if N < 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(O+o)))
	Q = Fn2884(m, b, P)
	a = m.M
	if Q <= -1 {
		goto c
	}
	v = u + -1
	if v == 0 {
		goto b
	}
	o = o + 4
	u = v
	goto k
h:
	e = d * 6
	goto i
j:
	B = 0
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	if n == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = D + -1
	c = n
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if e == r {
		goto f
	}
	F = Fn2995(m, c, e, 127)
	a = m.M
	if -1 < F {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	if G != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))) = c
	b = 0
	goto a
l:
	q = Fn2361(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto m
	}
	E = Fn4136(m)
	a = m.M
	b = E
	goto a
f:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(I)
	b = c
	goto a
n:
	Fn2364(m, c)
	a = m.M
	b = 0
	goto a
b:
	T = Fn3010(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	if U != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68]))) = b
p:
	return T
c:
	if b == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	if R != 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))) = b
r:
	return 0
g:
	goto r
q:
	Fn2364(m, b)
	a = m.M
	goto g
o:
	Fn2364(m, b)
	a = m.M
	goto p
}
func Fn3354(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, c, h, i, q, d, j, r, s, f, k, l, t, e, n int32
	var u, v, o, g int32
	p = m.G0
	b = p - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h < 1 {
		goto b
	}
	if 1073741823 < uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	i = b + 16
	q = m.G0
	d = q - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = d + 12
	Fn2993(m, j)
	a = m.M
	r = Fn3064(m, j, 16999249, i)
	a = m.M
	if -1 < r {
		goto d
	}
	Fn2997(m, d+12)
	a = m.M
	f = 0
e:
	m.G0 = d + 48
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		g = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		g = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	g = f
a:
	m.G0 = b + 32
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	t = m.G0
	e = t - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	n = e + 12
	Fn2993(m, n)
	a = m.M
	u = Fn3064(m, n, 16999690, b)
	a = m.M
	if -1 < u {
		goto f
	}
	Fn2997(m, e+12)
	a = m.M
	o = 0
g:
	m.G0 = e + 48
	g = o
	goto a
d:
	s = Fn3010(m, d+12)
	a = m.M
	f = s
	goto e
f:
	v = Fn3010(m, e+12)
	a = m.M
	o = v
	goto g
}
func Fn3355(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn2151(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3375(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn554(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3376(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn555(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3377(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn557(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3379(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn556(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3385(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn560(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3386(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20229792 {
		goto e
	}
	if f != 20230004 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20199788 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1 {
		goto a
	}
	if uint32(d) < 1073741824 {
		e = c
		h = d
		goto b
	}
	b = c
c:
	n = Fn561(m, b)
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
	Fn2143(m, b)
	a = m.M
d:
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		b = l0
		goto c
	}
	e = l0
	h = g
	goto b
a:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, l, 16804332)
	a = m.M
	return k
}
func Fn3401(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, p, q, i, f, j, c, b, r, s, k, l, g, n int32
	var o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20229792 {
		goto g
	}
	if h != 20230004 {
		goto h
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 20199788 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 1 {
		goto a
	}
	if uint32(e) < 1073741824 {
		f = d
		j = e
		goto b
	}
	c = d
c:
	b = Fn506(m, c)
	a = m.M
	if b != 0 {
		goto i
	}
	g = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	c = f
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		c = l0
		goto c
	}
	f = l0
	j = i
	goto b
a:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, q, 16804332)
	a = m.M
	return p
i:
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == 20190420 {
		g = b
		goto d
	}
	s = Fn1646(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto f
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	g = s
	goto d
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2993(m, i)
	a = m.M
	s = Fn3064(m, i, l2, l3)
	a = m.M
	if -1 < s {
		t = Fn3010(m, d+12)
		a = m.M
		b = t
	} else {
		Fn2997(m, d+12)
		a = m.M
		b = 0
	}
	m.G0 = d + 48
	if b != 0 {
		h = 0
		u = *(*int32)(unsafe.Add(a, _consts[71]))
		if l0 != 0 {
			j = l0
		} else {
			j = u
		}
		k = 0
		e = Fn3415(m, b, j, l1, k, k)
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
					Fn2143(m, e)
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
				Fn2143(m, b)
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
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2993(m, i)
	a = m.M
	r = Fn3064(m, i, l3, l4)
	a = m.M
	if -1 < r {
		s = Fn3010(m, d+12)
		a = m.M
		b = s
	} else {
		Fn2997(m, d+12)
		a = m.M
		b = 0
	}
	m.G0 = d + 48
	if b != 0 {
		h = 0
		t = *(*int32)(unsafe.Add(a, _consts[71]))
		if l1 != 0 {
			j = l1
		} else {
			j = t
		}
		e = Fn3415(m, b, j, 1, l0, 0)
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
					Fn2143(m, e)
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
				Fn2143(m, b)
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
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, t, 16907653)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, v, 16907612)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l11+h)))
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
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l10
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l9
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l11+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l11+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, t, 16907462)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, v, 16907416)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l11+h)))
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
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l10
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l9
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l11+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l11+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, g, h, d, i, j, z, A, c, k, e int32
	var f, l, n, o, p, q, B, C, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, u, 16890162)
		a = m.M
		return t
	}
	if l1 == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, w, 16890203)
		a = m.M
		return v
	}
	if l2 == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, y, 16890240)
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
	B = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, t, 16876255)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, v, 16876290)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, x, 16876219)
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
	A = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, t, 16874469)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, v, 16874434)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, x, 16874504)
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
	A = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, g, d, h, i, j, y, z, c, k, e int32
	var f, l, n, o, p, q, A, B, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, t, 16914577)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, v, 16914538)
		a = m.M
		return u
	}
	if l2 == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, x, 16914500)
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
	A = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, v, w, x, y, g, d, h, i, j, z, A, c, k, e int32
	var f, l, n, o, p, q, B, C, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, u, 16789993)
		a = m.M
		return t
	}
	if l1 == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, w, 16790033)
		a = m.M
		return v
	}
	if l2 == 0 {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, y, 16789955)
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
	B = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4146(m, 16961758, 265)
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
	Fn2143(m, c)
	a = m.M
	return 0
f:
	A = 0
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	if i == B {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))) = X + -1
	Fn2196(m, i)
	a = m.M
	e = i
k:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	D = *(*int32)(unsafe.Add(a, _consts[14]))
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
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	if g == o {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = S + -1
	Fn2196(m, g)
	a = m.M
	b = g
n:
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
p:
	u = *(*int32)(unsafe.Add(a, _consts[14]))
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
	p = Fn4219(m, 20188816)
	a = m.M
	if p == 0 {
		t = o
		goto d
	}
	b = p
	goto n
o:
	q = Fn2362(m, d, 4)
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
	Fn2143(m, b)
	a = m.M
e:
	T = Fn4136(m)
	a = m.M
	t = T
	goto d
q:
	J = B
	goto l
j:
	C = Fn4219(m, 20188816)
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
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, J, e, f, K, L, p, q, i, d, r, s, t, u, v int32
	var j, w, N, x, O, b, g, y, z, P, Q, h, A, R, S, T int32
	var B, k, C, l, D, E, U, n, F, G, H, c int32
	o = -1
	if l3 != 0 {
		goto g
	}
	b = 20310604
b:
	if b == 0 {
		c = o
		goto a
	}
	if l3 == 0 {
		goto c
	}
	g = 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l2+g)))
	z = Fn12684(m, y)
	a = m.M
	if -1 < z {
		goto i
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, Q, 16901505)
	a = m.M
	k = P
j:
	if k != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = o
		goto a
	}
	l = -1
	D = C + l
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		H = l
		goto d
	}
	c = l
a:
	return c
g:
	if !(-1 < l3) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(l3) {
		goto l
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	e = J + l3<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if f == I {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = L + -1
	Fn2196(m, f)
	a = m.M
	i = f
m:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	d = i
n:
	r = l3 << 2
	if r == 0 {
		goto o
	}
	base.MemoryFill(m, d+16, int32(0), r)
o:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = d + -4
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | N&3
	x = s + 3824
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	b = d
	goto b
f:
	b = 0
	goto b
p:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		d = q
		goto n
	}
	goto f
e:
	p = Fn4221(m, 20217248, l3)
	a = m.M
	if p != 0 {
		i = p
		goto m
	}
	goto f
l:
	if 536870907 < uint32(l3) {
		goto p
	}
	goto e
d:
	Fn2143(m, b)
	a = m.M
	c = H
	goto a
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0+580)))
	n = Fn2170(m, l1, U, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = n
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = n
		goto a
	}
	H = n
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b+g+16))) = k
	E = g + 4
	if l3<<2 != E {
		g = E
		goto h
	}
	goto c
i:
	h = 0
	A = Fn3049(m, y, z, 1, h, h)
	a = m.M
	if A == h {
		B = h
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = Fn3052(m, S, A, R)
	a = m.M
	B = T
q:
	k = B
	goto j
}
func Fn3625(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, F, q, b, r, s, G, t, H, u, I, d, v, J, K, e int32
	var f, w, L, x, N, y, O, g, h, i, z, P, A, Q, B, R int32
	var j, k, l, C, S, D, T, E, U, n, o, V, W, X, p int32
	_, _ = K, X
	c = 0
	F = m.G0
	q = 16
	b = F - q
	m.G0 = b
	r = 16968346
	s = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if s&64 == c {
		d = c
		goto b
	}
	G = Fn12684(m, r)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G != t {
		d = c
		goto b
	}
	if s&32 == 0 {
		goto g
	}
	u = l0 + 20
h:
	I = Fn12674(m, u, r, t)
	a = m.M
	d = base.B2i32(I == 0)
b:
	if d == 0 {
		goto i
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = Fn4102(m, J, 16835885, v)
	a = m.M
	p = v
c:
	m.G0 = b + 16
	return p
i:
	e = 16921210
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if w&64 == f {
		g = f
		goto d
	}
	L = Fn12684(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if L != x {
		g = f
		goto d
	}
	if w&32 == 0 {
		goto j
	}
	y = l0 + 20
k:
	O = Fn12674(m, y, e, x)
	a = m.M
	g = base.B2i32(O == 0)
d:
	if g != 0 {
		o = e
		goto a
	}
	h = 16910450
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z&64 == i {
		j = i
		goto e
	}
	P = Fn12684(m, h)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P != A {
		j = i
		goto e
	}
	if z&32 == 0 {
		goto l
	}
	B = l0 + 20
m:
	R = Fn12674(m, B, h, A)
	a = m.M
	j = base.B2i32(R == 0)
e:
	if j != 0 {
		o = h
		goto a
	}
	k = 16916646
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C&64 == l {
		n = l
		goto f
	}
	S = Fn12684(m, k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S != D {
		n = l
		goto f
	}
	if C&32 == 0 {
		goto n
	}
	E = l0 + 20
o:
	U = Fn12674(m, E, k, D)
	a = m.M
	n = base.B2i32(U == 0)
f:
	if n != 0 {
		o = k
		goto a
	}
	p = 1
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	u = H
	goto h
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = Fn4102(m, W, 16794648, b)
	a = m.M
	p = V
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	y = N
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	B = Q
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = T
	goto o
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, t, j, e, k, u, c, v, w, l, x, y, z, A, B, b int32
	var C, n, g, D, E, o, p, h, i, q, r, s, d int32
	_ = A
	f = 0
	t = m.G0
	j = 16
	e = t - j
	m.G0 = e
	k = 16896802
	u = m.G0
	c = u - j
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	l = *(*int32)(unsafe.Add(a, uint32(w+3840)))
	if l != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, x, 16924017)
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
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	E = Fn5017(m, D, 16790964, 16986242, e)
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
	y = Fn1868(m, l, k, c+12)
	a = m.M
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	A = Fn4102(m, z, 16858220, c)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = B
	goto d
b:
	Fn2143(m, b)
	a = m.M
	d = s
	goto a
e:
	i = Fn858(m, b, l1, l2, l3)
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
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, b, f, c, g, l, n, o, h, p, i int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l3 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	e = k + l2
a:
	b = 0
	f = Fn4243(m, l1, l2, b, l3, 20233596, 2, 3, b, b, d+4)
	a = m.M
	if f == b {
		i = b
		goto c
	}
	c = f
	g = e
d:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 2 {
		h = 20199788
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = o
e:
	p = Fn537(m, n, l, h, 17040314)
	a = m.M
	i = p
c:
	m.G0 = d + 16
	return i
b:
	if l1 == 0 {
		e = l2
		goto a
	}
	if l2&-2 != 2 {
		e = l2
		goto a
	}
	c = l1
	g = l2
	goto d
}
func Fn3738(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, x, i, j, y, z, k, b, l, A, n, o, p, B int32
	var C, D, E, q, c, r, s, d, t, F, u, G, H, e, v, w int32
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g != 20190420 {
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
	b = Fn506(m, l0)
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
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn3051(m, 16944509)
	a = m.M
	if e == G {
		goto b
	}
	Fn4106(m, f, H, e)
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
	Fn2143(m, e)
	a = m.M
b:
	return 0
h:
	l = Fn1655(m, b)
	a = m.M
	if l != -1 {
		c = l
		goto f
	}
	A = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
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
	D = Fn4117(m, p, C)
	a = m.M
	if D == B {
		goto c
	}
	Fn4108(m, n)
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
	Fn2143(m, b)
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
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, I, e, J, K, L, t, u, j, N, k, O, f, l, v int32
	var P, c, w, n, Q, R, x, S, y, z, g, o, T, p, A, h int32
	var U, B, d, C, q, V, W, D, X, E, F, i, r, G, s int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	_ = O
	H = m.G0
	b = H - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	e = Fn3915(m, I, 20199788, 1)
	a = m.M
	if e != 0 {
		goto f
	}
	j = -1
g:
	if 0 <= j {
		goto h
	}
	s = -1
b:
	m.G0 = b + 32
	return s
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(T+28)))
	A = 0
	ad = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	h = -1
	U = m.G0
	B = 16
	d = U - B
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	C = p + 8
	af = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	q = p + B
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = Fn3827(m, d, V+1)
	a = m.M
	if W == h {
		r = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = X
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if F == 0 {
		r = h
		goto c
	}
	i = D + E*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 33
	*(*int32)(unsafe.Add(a, uint32(i+4))) = A
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ah
	r = 0
c:
	m.G0 = d + 16
	if r == -1 {
		goto i
	}
	G = A
j:
	s = G
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(N+28)))
	O = 0
	Y = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	f = -1
	l = 16
	v = b + l
	P = m.G0
	c = P - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	w = k + 8
	aa = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	n = k + l
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = Fn3827(m, c, Q+1)
	a = m.M
	if R == f {
		o = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = S
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = y + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if z == 0 {
		o = f
		goto d
	}
	g = x + y*44
	*(*int32)(unsafe.Add(a, uint32(g))) = 81
	*(*int32)(unsafe.Add(a, uint32(g+4))) = j
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ac
	o = 0
d:
	m.G0 = c + 16
	if o == -1 {
		s = f
		goto b
	}
	goto a
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	K = *(*int32)(unsafe.Add(a, uint32(J+728)))
	L = Fn3913(m, K, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	j = L
	goto g
i:
	G = h
	goto j
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, e, N, i, r, O, c, s, P, t, u, j, v, Q, k, w int32
	var l, x, R, f, n, y, z, A, B, b, S, o, g, T, C, d int32
	var D, p, U, V, E, W, F, G, h, q, H, I, J, K int32
	var X, Y, Z, aa, ab int64
	L = m.G0
	e = L - 16
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(N+744)))
	r = 20278692
	O = m.G0
	c = O - 16
	m.G0 = c
	s = -1
	P = Fn1798(m, i, r, c+12)
	a = m.M
	if P < 0 {
		b = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = Fn1669(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = s
		goto a
	}
	v = -1
	Q = Fn1806(m, i, r, j)
	a = m.M
	if v < Q {
		f = u
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		b = v
		goto a
	}
	l = -1
	x = w + l
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x == 0 {
		A = k
		B = l
		goto c
	}
	b = l
a:
	m.G0 = c + 16
	if b == -1 {
		I = -1
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(S+28)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
	g = -1
	T = m.G0
	C = 16
	d = T - C
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	D = o + 8
	Z = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Z
	p = o + C
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = Fn3827(m, d, U+1)
	a = m.M
	if V == g {
		q = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = W
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G == 0 {
		q = g
		goto d
	}
	h = E + F*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 82
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ab
	q = 0
d:
	m.G0 = d + 16
	if q == -1 {
		goto h
	}
	H = 0
i:
	I = H
g:
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[74])) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, 20278692)
	a = m.M
e:
	m.G0 = e + 16
	return I
c:
	Fn2143(m, A)
	a = m.M
	b = B
	goto a
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y <= 1073741823 {
		goto j
	}
	b = f
	goto a
f:
	R = Fn1653(m, t)
	a = m.M
	f = R
	goto b
j:
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if z != 0 {
		b = f
		goto a
	}
	A = n
	B = f
	goto c
h:
	H = g
	goto i
}
func Fn3903(m *base.Module, l0 int32, l1 int32) int32 {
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
	V = Fn3827(m, c, U+1)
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
		aa = Fn3827(m, d, Z+1)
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
			af = Fn3827(m, e, ae+J)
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
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, i, r, s, j, k, W, X, t, b, u, v, w, x, y, z int32
	var A, B, p, C, Y, D, Z, l, n, E, q, e, F, aa, g, G int32
	var f, H, ab, c, ac, I, J, K, h, L, N, O, P, Q, R, ad int32
	var ae, d, o, S, T int32
	var U, af, ag int64
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = V
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(i+136)))
	if r != 0 {
		E = r
		goto d
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if k == s {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))) = X + -1
	Fn2196(m, k)
	a = m.M
	b = k
g:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = U
	*(*int64)(unsafe.Add(a, uint32(b+8))) = U
	u = Fn4291(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	if u != 0 {
		goto h
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		l = v
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		l = v
		goto b
	}
	Fn2143(m, b)
	a = m.M
	n = 0
i:
	if n != 0 {
		goto j
	}
	return -1
d:
	q = E + 12
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	F = 0
	aa = m.G0
	g = aa - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	G = Fn2164(m, l0)
	a = m.M
	if G == -1 {
		d = F
		goto a
	}
	f = 0
	H = e + 8
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn4283(m, ab, f, G, l0, l1, g+12)
	a = m.M
	if c == f {
		d = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if c != ac {
		goto k
	}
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
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K <= 1073741823 {
		goto l
	}
	d = e
a:
	m.G0 = g + 16
	if d != 0 {
		goto m
	}
	return -1
j:
	*(*int32)(unsafe.Add(a, uint32(i+136))) = n
	E = n
	goto d
b:
	n = l
	goto i
f:
	t = Fn4219(m, 20234224)
	a = m.M
	if t == 0 {
		l = s
		goto b
	}
	b = t
	goto g
h:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	C = b + -4
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Y&3
	D = y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	l = b
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	af = *(*int64)(unsafe.Add(a, uint32(i+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = ag
	o = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if o == 0 {
		goto c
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
	Fn2143(m, o)
	a = m.M
c:
	return 0
k:
	h = Fn4219(m, 20236656)
	a = m.M
	if h != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = f
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = f
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	d = e
	goto a
n:
	O = h + 8
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	P = 16
	Q = h + P
	R = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	Fn4214(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(e+P)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + base.B2i32(ae != R)
	d = h
	goto a
}
func Fn3978(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, e, s, h, i, t, u, v, j, w, x, k, b, l int32
	var n, o, c, p, q, y, z int32
	var r int64
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		h = s & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		t = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = t&3 | h
		u = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = u
		v = *(*int32)(unsafe.Add(a, _consts[14]))
		j = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = x & 1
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 12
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = r
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn3987(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 8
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, f, n, e, g, h, d int32
	_ = l
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20234568 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		n = Fn4293(m, c, l1, b+12)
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
				Fn2143(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		k = *(*int32)(unsafe.Add(a, _consts[0]))
		l = Fn4102(m, k, 16982356, b)
		a = m.M
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2143(m, f)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	e = N
c:
	Fn4106(m, l0, e, l3)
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
	Fn2143(m, i)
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
	Fn2143(m, j)
	a = m.M
d:
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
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
	Fn2143(m, g)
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
	Fn1103(m, c, b)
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
	Fn2143(m, h)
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
	Fn2143(m, c)
	a = m.M
	goto a
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, r, s, L, t, u, v, w, x, N, e, O, k, l, y int32
	var z, A, c, f, n, h, B, P, C, d, o, D, E, Q, p, i int32
	var R, F, S, T, G, U, H, V, q, g, I, J, j int32
	var W int64
	_ = R
	K = m.G0
	b = K - 32
	m.G0 = b
	r = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(s+3720)))
	t = L + 952
	if t == 0 {
		j = r
		goto a
	}
	u = s + 5524
	if u == 0 {
		j = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	v = b + 16
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	N = *(*int32)(unsafe.Add(a, uint32(x+84)))
	e = *(*int32)(unsafe.Add(a, uint32(b+24+int32(uint32(N)>>7)&w)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == 0 {
		goto c
	}
	k = e + 8
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != 0 {
		goto j
	}
	y = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(y)
	if l == 0 {
		goto c
	}
	Fn4609(m, k)
	a = m.M
c:
	z = e + 12
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto d
	}
	c = A
e:
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if n == 20199788 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h < 1 {
		goto g
	}
	if 1073741824 <= uint32(h) {
		goto f
	}
	if h == 1073741823 {
		goto l
	}
	B = h
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = B
f:
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if P == x {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 0 {
		c = C
		goto e
	}
d:
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q == 0 {
		goto h
	}
	p = e + 8
	i = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	R = base.B2i32(i == 1)
	if i == 1 {
		goto p
	}
	F = i
q:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(F)
	if i == 1 {
		goto h
	}
	Fn4610(m, p)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S|T == 0 {
		goto r
	}
	j = 0
a:
	m.G0 = b + 32
	return j
j:
	y = l
	goto k
n:
	W = *(*int64)(unsafe.Add(a, uint32(c+20)))
	*(*int64)(unsafe.Add(a, uint32(v))) = W
	goto o
g:
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = d
t:
	if d == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto i
	}
	Fn2143(m, f)
	a = m.M
i:
	Fn2360(m, c)
	a = m.M
	if d != 0 {
		c = d
		goto e
	}
	goto d
l:
	B = 1073741824
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	goto t
p:
	F = 0
	goto q
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if G == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if U != 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	H = 0
	V = m.G0
	q = V - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	g = Fn3063(m, 16963471, b)
	a = m.M
	if g == H {
		goto b
	}
	Fn4023(m, l0, H, 0, g)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	m.G0 = q + 16
w:
	j = -1
	goto a
}
func Fn4069(m *base.Module, l0 int32) {
	a := m.M
	var f, n, g, b, h, e, o, d, i, p, j, c, k, l, q int32
	f = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 <= n {
		g = 0
		b = l0 + 12
		for {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if h == 0 {
			} else {
				Fn2360(m, h)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
			}
			Fn4070(m, b)
			a = m.M
			e = g + 1
			o = *(*int32)(unsafe.Add(a, uint32(f)))
			if e < o {
				g = e
				b = b + 8
				continue
			}
			break
			break
		}
		d = e
	} else {
		d = 0
	}
	i = l0 + 4
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p <= d {
	} else {
		j = d
		c = d<<3 + l0 + 12
		for {
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if k == 0 {
			} else {
				Fn2360(m, k)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
			}
			Fn4070(m, c)
			a = m.M
			l = j + 1
			q = *(*int32)(unsafe.Add(a, uint32(i)))
			if l < q {
				j = l
				c = c + 8
				continue
			}
			break
			break
		}
	}
	Fn2360(m, l0)
	a = m.M
	return
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, T, s, t, U, e, f, V, W, u, b, v, w, x, y, z int32
	var k, A, X, B, Y, g, l, Z, c, C, aa, n, ab, ac, ad, o int32
	var D, E, ae, d, p, F, G, h, H, af, ag, ah, I, ai, aj, ak int32
	var J, q, al, K, i, L, N, am, an, O, j, P, Q, R, r int32
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 1 {
		T = *(*int32)(unsafe.Add(a, _consts[26]))
		Fn4115(m, T, 16909492)
		a = m.M
		return -1
	}
	s = l0 + 28
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		l = t
		goto d
	}
	U = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if f == U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = W + -1
	Fn2196(m, f)
	a = m.M
	b = f
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | X&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = v
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = v
	B = w + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	g = b
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	if g != 0 {
		l = g
		goto d
	}
	H = 16808586
j:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	I = ah + 88
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	Fn4115(m, ag, H)
	a = m.M
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	J = ak + 88
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(q+32))) = uint8(al)
	K = q + 28
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	Fn2143(m, i)
	a = m.M
a:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	O = an + 88
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = q
	if j == am {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	R = -1
	if l3 == 0 {
		r = R
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -7
	r = R
e:
	return r
d:
	Z = m.G0
	c = Z - 16
	m.G0 = c
	C = Fn3051(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		goto k
	}
	h = -1
c:
	m.G0 = c + 16
	if -1 < h {
		r = 0
		goto e
	}
	H = 16800189
	goto j
g:
	u = Fn4219(m, 20191392)
	a = m.M
	if u != 0 {
		b = u
		goto h
	}
	Fn1776(m, 20194596)
	a = m.M
	g = 0
	goto i
k:
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, aa, c+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ab&32 != 0 {
		goto l
	}
	if n == 20194384 {
		goto m
	}
	ac = Fn2626(m, n, 20194384)
	a = m.M
	if ac == 0 {
		goto n
	}
m:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, ad, 16792923)
	a = m.M
	d = -1
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		h = d
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		h = d
		goto c
	}
	Fn2143(m, p)
	a = m.M
	h = d
	goto c
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
o:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E + 1
p:
	ae = Fn1791(m, l, o, l2)
	a = m.M
	d = ae
	goto f
n:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto f
}
func Fn4098(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, D, E, f, g, F, G, l, n, i, d, o, p, q, r int32
	var s, j, t, H, u, I, b, J, v, h, w, K, x, L, y, z int32
	var A, B, C, N, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto f
	}
	b = 20310604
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
	Fn2143(m, b)
	a = m.M
	return 0
f:
	if !(-1 < c) {
		Fn4146(m, 16962061, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(c) {
		goto i
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	f = E + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if g == D {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = G + -1
	Fn2196(m, g)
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
	p = *(*int32)(unsafe.Add(a, _consts[14]))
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
	n = Fn4136(m)
	a = m.M
	if n != 0 {
		d = n
		goto k
	}
	goto e
d:
	l = Fn4221(m, 20217248, c)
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
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, e, g, h, d, i, j, p, c, k, q, r, b, l, n int32
	f = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[3]))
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	p = m.G0
	c = p - 48
	m.G0 = c
	k = c + 12
	Fn2993(m, k)
	a = m.M
	q = Fn3064(m, k, l1, l2)
	a = m.M
	if -1 < q {
		r = Fn3010(m, c+12)
		a = m.M
		b = r
	} else {
		Fn2997(m, c+12)
		a = m.M
		b = 0
	}
	m.G0 = c + 48
	if b == 0 {
	} else {
		Fn4106(m, g, l0, b)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	m.G0 = e + 16
	return 0
}
func Fn4130(m *base.Module, l0 int32) {
	a := m.M
	var e, g, b, q, f, h, i, c, j, k, d, l, n, o, p int32
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn2143(m, c)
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
	Fn2143(m, d)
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
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn4149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, g, h, N, O, r, b, s, t, u, v, w, l, x, P, y int32
	var Q, i, j, e, z, R, S, A, T, c, U, d, B, V, n, W int32
	var X, Y, o, C, D, Z, f, p, E, F, k, G, H, I, aa, q int32
	var J, K int32
	if l3 != 0 {
		j = l3
		e = 0
		goto c
	}
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if h == L {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = O + -1
	Fn2196(m, h)
	a = m.M
	b = h
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	x = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | P&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	y = t + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	i = b
j:
	if i != 0 {
		j = i
		e = i
		goto c
	}
	return 0
c:
	if l1 == 0 {
		goto d
	}
	z = Fn12684(m, l1)
	a = m.M
	if -1 < z {
		goto k
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, S, 16901505)
	a = m.M
	c = R
l:
	if c != 0 {
		goto m
	}
	q = 0
e:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	return q
h:
	r = Fn4219(m, 20191392)
	a = m.M
	if r != 0 {
		b = r
		goto i
	}
	Fn1776(m, 20194596)
	a = m.M
	i = 0
	goto j
d:
	aa = Fn4148(m, l0, l2, j)
	a = m.M
	q = aa
	goto e
m:
	U = m.G0
	d = U - 16
	m.G0 = d
	B = Fn3051(m, 16968090)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	if B != 0 {
		goto n
	}
	k = -1
b:
	m.G0 = d + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	I = 0
	if k < I {
		q = I
		goto e
	}
	goto d
k:
	A = 0
	T = Fn3049(m, l1, z, 1, A, A)
	a = m.M
	c = T
	goto l
n:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, V, d+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(j+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if W&32 != 0 {
		goto o
	}
	if n == 20194384 {
		goto p
	}
	X = Fn2626(m, n, 20194384)
	a = m.M
	if X == 0 {
		goto q
	}
p:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, Y, 16792923)
	a = m.M
	f = -1
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		k = f
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		k = f
		goto b
	}
	Fn2143(m, p)
	a = m.M
	k = f
	goto b
o:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
s:
	Z = Fn1791(m, j, o, c)
	a = m.M
	f = Z
	goto g
q:
	Fn4146(m, 16961811, 2799)
	a = m.M
	f = -1
	goto g
}
func Fn4152(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, l, n, f, g, o, p, h, q, b, i, j, r, s, t int32
	var u, v, w, k, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20537984 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = 16840065
	g = Fn12684(m, f)
	a = m.M
	if -1 < g {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, p, 16901505)
	a = m.M
	b = o
d:
	if b == 0 {
		c = d
		goto a
	}
	Fn4106(m, e, n, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	w = Fn4153(m, e, r, s, t, u, v)
	a = m.M
	if w < 0 {
		goto e
	}
	k = 20199788
f:
	c = k
	goto a
c:
	h = 0
	q = Fn3049(m, f, g, 1, h, h)
	a = m.M
	b = q
	goto d
e:
	k = 0
	goto f
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, y, r, z, A, ah, ai, B, C, k, aj, ak, D, E, s, F int32
	var e, al, G, am, f, H, t, an, I, u, v, ao, l, ap, J, aq int32
	var g, K, L, h, n, N, O, P, w, Q, ar, as, R, S, at, i int32
	var au, av, aw, ax, ay, d, o, T, az, U, p, V, W, aA, b, X int32
	var Y, Z, c, j, aa, ab, aB, aC, aD, ac, ad, ae, af, ag, x int32
	_, _ = ak, aB
	q = 0
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r == q {
		goto m
	}
	z = r + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto n
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, ah, 16867002)
	a = m.M
	s = -1
g:
	if -1 < s {
		x = q
		goto h
	}
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if G == F {
		f = F
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(G+4)))
	f = am
o:
	H = -1
	t = 0
	if f == t {
		d = t
		goto a
	}
	if e == 0 {
		d = t
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	I = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if I&67108864 == 0 {
		goto p
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = Fn3720(m, v, 2)
	a = m.M
	if ao == u {
		goto q
	}
	l = v + 88
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	aq = *(*int32)(unsafe.Add(a, _consts[79]))
	g = Fn3051(m, 16925332)
	a = m.M
	if g == J {
		goto d
	}
	Fn4106(m, v, aq, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	h = 0
	Fn4118(m, 16925283, h)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if n == h {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		d = h
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		d = h
		goto a
	}
	Fn2143(m, n)
	a = m.M
	o = 0
e:
	if o == 0 {
		x = H
		goto h
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	U = az + 88
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if p == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	Fn2143(m, p)
	a = m.M
f:
	aA = m.G0
	b = aA - 32
	m.G0 = b
	X = Fn4158(m, l1, l2, 0)
	a = m.M
	if X != 0 {
		c = X
		goto i
	}
	Y = 20199788
	Z = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < Z {
		c = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = Z + 1
	c = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = Fn4646(m, 17031376, b)
	a = m.M
	if j != 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = c
		goto j
	}
b:
	m.G0 = b + 32
	x = H
h:
	return x
n:
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn4605(m, A+5576)
	a = m.M
	if y != 0 {
		goto s
	}
	B = ai
t:
	C = 0
	k = Fn3419(m, r, B, l0, l1, l2, l6, q, C, C)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = Fn4608(m, aj+5576)
	a = m.M
	if k != 0 {
		goto u
	}
	s = -1
	goto g
s:
	B = y
	goto t
u:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto k
	}
	Fn2143(m, k)
	a = m.M
k:
	s = 0
	goto g
a:
	o = d
	goto e
p:
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if at&64 != 0 {
		goto v
	}
	i = f
w:
	au = *(*int32)(unsafe.Add(a, uint32(i+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	if -1 < av {
		goto c
	}
	if -1 < I {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if aw&1073741824 == 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if ax&64 == 0 {
		goto c
	}
	ay = Fn2626(m, i, e)
	a = m.M
	o = ay
	goto e
q:
	P = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if P < 1 {
		d = u
		goto a
	}
	w = e + 16
	Q = P
x:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = Fn4117(m, f, ar)
	a = m.M
	if as != 0 {
		goto y
	}
	R = Q + -1
	if R == 0 {
		d = u
		goto a
	}
	w = w + 4
	Q = R
	goto x
y:
	o = 1
	goto e
c:
	d = base.B2i32(i == e)
	goto a
v:
	i = S
	goto w
j:
	Fn2143(m, ag)
	a = m.M
	goto b
r:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4106(m, aC, aD, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	Fn2143(m, c)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto b
	}
	ag = j
	goto j
}
func Fn4219(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, f, o, p, G, H, q, g, r, I, h, J, s, i, c int32
	var t, K, u, v, L, N, w, O, j, P, Q, b, x, R, y, z int32
	var k, A, B, S, C, T, d, U, l, D, V, E int32
	var F int64
	n = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	f = (int32(uint32(e)>>14)&1 + base.B2i32(e&24 != n)) << 3
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e&4 == n {
		g = o
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	G = *(*int32)(unsafe.Add(a, uint32(p+16)))
	H = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = G + H
	g = o + q<<2 + (q+3)&-4 + 4
e:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(g) <= uint32(f^2147483647) {
		goto f
	}
	I = Fn1131(m, r)
	a = m.M
	b = I
b:
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
g:
	Fn2196(m, b)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if R&4 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	z = y + 12
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	if k < 2 {
		B = k
		goto h
	}
	A = k + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = A
h:
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = 16
	T = *(*int32)(unsafe.Add(a, uint32(S+C)))
	d = b + T
	U = *(*int32)(unsafe.Add(a, uint32(y+C)))
	l = U + B
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(D)
	V = 256
	*(*uint16)(unsafe.Add(a, uint32(d+D))) = uint16(V)
	if l == 0 {
		goto d
	}
	E = l << 2
	if E == 0 {
		goto d
	}
	base.MemoryFill(m, d+4, int32(0), E)
d:
	*(*int32)(unsafe.Add(a, uint32(b+-12))) = 0
c:
	return b
f:
	h = Fn2371(m, f+g)
	a = m.M
	if h == 0 {
		J = Fn1131(m, r)
		a = m.M
		b = J
		goto b
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	s = h + f
	*(*int64)(unsafe.Add(a, uint32(s+-8))) = F
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(i+8)))
	t = c + 3752
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	u = K + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c+3748)))
	if u <= v {
		goto a
	}
	if v == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+3732)))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+3808)))
	if N != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if w == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O != 0 {
		goto a
	}
i:
	j = i + 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P&16 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q | 16
a:
	b = s
	goto b
}
func Fn4250(m *base.Module) {
	a := m.M
	var e, b, f, g, h, d, o, i, c, j, k, p, l int32
	var n int64
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if e == 0 {
	} else {
		b = e
		for {
			f = b + 40
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			h = 0
			*(*int32)(unsafe.Add(a, uint32(f))) = h
			d = b + 20
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			if o == h {
			} else {
				i = b + 36
				c = *(*int32)(unsafe.Add(a, uint32(i)))
				if c == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(i))) = 0
					j = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < j {
					} else {
						k = j + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = k
						if k != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
				}
			}
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			if p == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
			}
			n = 0
			*(*int64)(unsafe.Add(a, uint32(d))) = n
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
			l = 0
			*(*uint8)(unsafe.Add(a, uint32(b+16))) = uint8(l)
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l
			if g != 0 {
				b = g
				continue
			}
			break
			break
		}
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	return
}
func Fn4290(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, s, t, f, g, c, h, i, b, j, u, k, l, n, o int32
	var e, p, v, q, w int32
	if l0 != 0 {
		r = 20237080
		if -1 < l0 {
			d = 0
			s = *(*int32)(unsafe.Add(a, _consts[82]))
			t = *(*int32)(unsafe.Add(a, _consts[83]))
			f = 3
			g = *(*int32)(unsafe.Add(a, _consts[84]))
			c = Fn4220(m, (s+t*l0+f)&-4, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != d))<<(uint(f)%32))
			a = m.M
			if c == d {
				i = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(c+4))) = r
				h = *(*int32)(unsafe.Add(a, _consts[85]))
				if 1073741823 < h {
				} else {
					*(*int32)(unsafe.Add(a, _consts[85])) = h + 1
				}
				Fn2196(m, c)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c+8))) = l0
				i = c
			}
			b = i
		} else {
			Fn4146(m, 16962569, 2056)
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
			k = *(*int32)(unsafe.Add(a, _consts[14]))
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
	return 20310632
}
func Fn4417(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, f, o, p, q, g, r, c, h, i, d, e, b, j, k int32
	var s int32
	if l0 == 20199788 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn2143(m, b)
	a = m.M
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, s, 16928782)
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
	r = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, e, q, r, s, f, t, u, d, v, g int32
	var w, h, i, x, y, z, j, A, B, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn1652(m, l1, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		c = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, p, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	if e != q {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, s, 16867194)
	a = m.M
	return r
c:
	d = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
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
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	if i != x {
		goto f
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, z, 16867194)
	a = m.M
	return y
d:
	f = e + 3864
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = Fn1647(m, t)
	a = m.M
	return u
a:
	return k
f:
	j = i + 3864
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	B = Fn1647(m, A)
	a = m.M
	k = B
	goto a
}
func Fn4448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, f, j, k, l, n, o, p, c int32
	g = -1
	b = Fn2165(m, l1, 16923720)
	a = m.M
	if b == 0 {
		c = g
		goto a
	}
	d = Fn2165(m, l1, 16889722)
	a = m.M
	if d != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		c = g
		goto a
	}
	e = -1
	i = h + e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i == 0 {
		o = e
		p = b
		goto b
	}
	c = e
a:
	return c
b:
	Fn2143(m, p)
	a = m.M
	c = o
	goto a
d:
	f = Fn4446(m, l0, b, d, 3)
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
	Fn2143(m, b)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		c = f
		goto a
	}
	o = f
	p = d
	goto b
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, f, g, h, i, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = Fn1647(m, l5-k&-2+-128)
	a = m.M
	if c != 0 {
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l3+28)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		n = Fn4499(m, l0, l1, l2, l3, l4, 3, b)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2143(m, c)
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
func Fn4540(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[87])))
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
	Fn2364(m, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
a:
	return 0
}
func Fn4541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, p, b, q, r, k, E, c, l, s, t, u, F, v, G, d int32
	var w, n, x, H, e, I, y, f, z, g, h, J, i, A, K, B int32
	var C, j, o int32
	var L, N, O int64
	_, _, _ = G, I, J
	D = m.G0
	p = 16
	b = D - p
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
	q = l0 + 8
	L = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	r = -1
	k = l0 + p
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	c = E + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if c < s {
		goto e
	}
	t = c
f:
	u = t + s
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = Fn2362(m, u, F)
	a = m.M
	if v != 0 {
		g = v
		h = u
		goto a
	}
	G = Fn4136(m)
	a = m.M
	i = -1
b:
	if i == -1 {
		o = r
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = K
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C == 0 {
		o = r
		goto c
	}
	j = A + B*44
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	*(*int32)(unsafe.Add(a, uint32(j+4))) = l2
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = O
	o = 0
c:
	m.G0 = b + 16
	return o
g:
	J = Fn4136(m)
	a = m.M
	i = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	i = 0
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c < d {
		g = l
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	n = w * d
	x = d << 1
	if c < x {
		e = x
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = H + c
h:
	if -1 < n {
		goto i
	}
	I = Fn4136(m)
	a = m.M
	i = -1
	goto b
e:
	t = 0
	goto f
i:
	y = e * w
	f = Fn2363(m, l, y)
	a = m.M
	if f == 0 {
		goto g
	}
	z = y - n
	if z == 0 {
		g = f
		h = e
		goto a
	}
	base.MemoryFill(m, f+n, int32(0), z)
	g = f
	h = e
	goto a
}
func Fn4546(m *base.Module, l0 int32) {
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2364(m, y)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	l = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn2364(m, z)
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
					Fn2143(m, d)
					a = m.M
				}
			}
		}
		q = b + 24
		A = *(*int32)(unsafe.Add(a, uint32(q)))
		Fn2364(m, A)
		a = m.M
		h = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = h
		r = b + 8
		B = *(*int32)(unsafe.Add(a, uint32(r)))
		Fn2364(m, B)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = h
		s = b + 36
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == h {
		} else {
			Fn4546(m, t)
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
						Fn2143(m, e)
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
					Fn2143(m, f)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn4574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 20199788
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if f == e {
		b = e
		goto a
	}
	c = f
d:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < g {
		goto e
	}
	if g == 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t & -2
	u = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if uint32(h+u<<1+128) <= uint32(s) {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i != 0 {
		c = i
		goto d
	}
	b = e
a:
	if b == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4115(m, w, 17010560)
		a = m.M
		return v
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+80)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(d+72)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b, y, 20199788)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 20199788
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4186(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4126(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 20199788
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if f == e {
		b = e
		goto a
	}
	c = f
d:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < g {
		goto e
	}
	if g == 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t & -2
	u = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if uint32(h+u<<1+128) <= uint32(s) {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i != 0 {
		c = i
		goto d
	}
	b = e
a:
	if b == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4115(m, w, 17010560)
		a = m.M
		return v
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+80)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(d+72)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b, y, 20199788)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 20199788
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4186(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4126(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 20199788
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if f == e {
		b = e
		goto a
	}
	c = f
d:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < g {
		goto e
	}
	if g == 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t & -2
	u = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if uint32(h+u<<1+128) <= uint32(s) {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i != 0 {
		c = i
		goto d
	}
	b = e
a:
	if b == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4115(m, w, 17010560)
		a = m.M
		return v
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+80)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(d+72)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b, y, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 20199788
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4186(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4126(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn4597(m *base.Module, l0 int32) {
	a := m.M
	var q, b, d, r, s, t, c, e, u, h, f, i, v, j, w, k int32
	var x, l, y, n, g, o, z, A, B, p int32
	_, _, _, _, _ = u, w, z, A, B
	q = m.G0
	b = q - 80
	m.G0 = b
	d = b + 4
	r = Fn12486(m, d, 0)
	a = m.M
	if r != 0 {
		goto b
	}
	s = Fn12493(m, b+28, 0)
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
	Fn4733(m, 16795645, 16953827)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn4733(m, 16795645, 16953788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = Fn12485(m, d)
	a = m.M
	B = Fn12492(m, b+28)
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
	w = Fn12503(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if k != 0 {
		n = -3
		g = k
		goto l
	}
	x = Fn12502(m, b+28, d)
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
	z = Fn12507(m, d)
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
func Fn4695(m *base.Module) int32 {
	a := m.M
	var c, b, k, l, g, n, o, e, f, z, A, p, d, q, r, s int32
	var t, h, u, B, v, C, i, w, j, x, D, E, y int32
	c = Fn2361(m, 12)
	a = m.M
	if c == 0 {
		goto b
	}
	b = Fn2361(m, 8208)
	a = m.M
	if b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
a:
	Fn2364(m, c)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn1131(m, D)
	a = m.M
	y = E
d:
	return y
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	k = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	l = 8
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+l))) = g
	n = 4
	*(*int32)(unsafe.Add(a, uint32(c+n))) = b
	*(*int32)(unsafe.Add(a, uint32(b+n))) = (b+23)&-8 - k
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if f == o {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = A + -1
	Fn2196(m, f)
	a = m.M
	d = f
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = d + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = d + -4
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | B&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = g
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	v = q + 3824
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(c+l))) = i
	if i != 0 {
		y = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		goto a
	}
	j = w
h:
	x = *(*int32)(unsafe.Add(a, uint32(j+8)))
	Fn2364(m, j)
	a = m.M
	if x != 0 {
		j = x
		goto h
	}
	goto a
i:
	i = o
	goto g
e:
	p = Fn4219(m, 20188816)
	a = m.M
	if p == 0 {
		goto i
	}
	d = p
	goto f
}
func Fn4792(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, b, g, j, r, k, s, l, h, i, e, t, n, o, d int32
	var c, u, p int32
	_, _, _ = r, t, u
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(f+3720)))
	b = q + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if g == 0 {
		goto e
	}
	r = Fn4594(m, b, -1, 0)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(f+3696)))
	if k != l0 {
		l = k
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = s
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = h
g:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+3696))) = l0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(e == 1)
	if e == 1 {
		goto i
	}
	n = e
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if e == 1 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o&1 == 0 {
		goto b
	}
	d = o
k:
	if d&2 == 0 {
		goto l
	}
	Fn4673(m, b, 1904, b)
	a = m.M
a:
	return l
c:
	j = g
	goto d
i:
	n = 0
	goto j
b:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto b
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.B2i32(c == d&255)
	if c == d&255 {
		goto n
	}
	p = c
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto k
	}
	goto m
n:
	p = 0
	goto o
}
func Fn4840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, y, k, z, A, h, l, n, o, B, i, f, C, D, E, F int32
	var p, G, H, I, J, K, L, b, N, q, d, O, r, P, Q, j int32
	var s, t, g, u, v, e, R, w, x int32
	_, _ = z, P
	if l1 != 0 {
		goto i
	}
	c = Fn3051(m, 16996610)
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
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4835(m, R, 1)
	a = m.M
	return -1
i:
	B = 0
	i = Fn12684(m, l1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	if C == B {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	F = Fn3049(m, l1, i, D, E, 0)
	a = m.M
	b = F
c:
	if b != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4835(m, N, 1)
	a = m.M
	return -1
j:
	y = Fn4739(m, l0, c)
	a = m.M
	if y == 0 {
		goto o
	}
	k = Fn4832(m, l0, c, l3)
	a = m.M
	if l2 == 0 {
		h = k
		goto d
	}
	z = Fn12616(m, l0)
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
	Fn2143(m, c)
	a = m.M
e:
	o = h
	goto k
o:
	A = Fn4833(m, l0, c, l2, l3)
	a = m.M
	h = A
	goto d
n:
	if b != 0 {
		d = b
		goto f
	}
	q = Fn3051(m, 16996610)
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
	Fn2143(m, b)
	a = m.M
	e = g
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	if p != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
		H = Fn3078(m, l1, i, p, G)
		a = m.M
		b = H
		goto c
	}
	I = Fn4788(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(I+76)))
	K = Fn3093(m, J)
	a = m.M
	L = Fn3104(m, l1, i, K, 0)
	a = m.M
	b = L
	goto c
f:
	O = Fn4739(m, l0, d)
	a = m.M
	if O == 0 {
		goto q
	}
	r = Fn4832(m, l0, d, l3)
	a = m.M
	if l2 == 0 {
		j = r
		goto g
	}
	P = Fn12616(m, l0)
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
	Fn2143(m, d)
	a = m.M
b:
	g = j
	goto p
q:
	Q = Fn4833(m, l0, d, l2, l3)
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
	Fn2143(m, e)
	a = m.M
h:
	return 0
}
func Fn4854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		K = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, K, 16791655)
		a = m.M
		return J
	}
e:
	h = 0
	c = Fn2361(m, 12)
	a = m.M
	if c == h {
		goto f
	}
	b = Fn2361(m, 8208)
	a = m.M
	if b != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
b:
	Fn2364(m, c)
	a = m.M
f:
	L = Fn4136(m)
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
	O = Fn5018(m, 16926522, 16985766, g)
	a = m.M
	if O < v {
		e = v
		goto j
	}
	P = Fn84(m, l0, l2, l1, l3, d, l5)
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
	R = Fn4190(m, e, l1, i+12)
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
	X = Fn3534(m, e)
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
	Fn2364(m, l)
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
	Fn2143(m, n)
	a = m.M
d:
	Fn2364(m, d)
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
	s = Fn1557(m, q)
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
	Fn2364(m, k)
	a = m.M
	if u != 0 {
		k = u
		goto o
	}
	goto b
c:
	f = Fn3956(m, e, l1, l3, l4, d, l5)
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
	U = Fn4822(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(U+140)))
	x = V
r:
	y = 0
	W = Fn3626(m, e, d, l1, x, S|T, base.B2i32(w&33792 == 1024), y, l5)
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
	Z = Fn3957(m, f, e)
	a = m.M
	if Z < B {
		C = B
		goto u
	}
	aa = Fn3953(m, f, base.B2i32(Y != 3))
	a = m.M
	C = aa
u:
	ab = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if ab == 0 {
		goto v
	}
	Fn3920(m, f)
	a = m.M
v:
	Fn3958(m, f)
	a = m.M
	D = C
	goto q
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, i, j, k, l, n, o, p, q, e, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	if b == 20180756 {
		goto a
	}
	if b != 20181316 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if f != 0 {
		goto c
	}
	d = 1
d:
	if d != 0 {
		h = 203
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
		i = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(i)
		return
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	e = l1 + 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r&7<<1)+uint32(_consts[95]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(b+208)))
	if j == 0 {
		goto f
	}
	k = 204
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
	l = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(l)
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	d = base.B2i32(g != 0)
	goto d
f:
	if b != 20182448 {
		goto e
	}
	n = 202
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(o)
	return
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 16839146
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = Fn4102(m, l, c, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4156(m, o, p, q+f, r, s+f)
	a = m.M
	g = k
c:
	m.G0 = b + 16
	return g
b:
	j = *(*int32)(unsafe.Add(a, uint32(e+40)))
	switch j {
	case 0:
		c = 16836313
		goto a
	case 1:
	default:
		g = 1
		goto c
	}
	c = 16843499
	goto a
}
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, q, e, h, r, s, t, i, f, j, u, k, v, l, w int32
	var g, n, o, x, y, z, A, B, C, p, D, E, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = 16
	r = *(*int32)(unsafe.Add(a, uint32(e+h)))
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = 16967706
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(d+h)))
	if j&64 == f {
		g = f
		goto b
	}
	u = Fn12684(m, i)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u != k {
		g = f
		goto b
	}
	if j&32 == 0 {
		goto c
	}
	l = d + 20
d:
	w = Fn12674(m, l, i, k)
	a = m.M
	g = base.B2i32(w == 0)
b:
	if g == 0 {
		b = c
		goto a
	}
	n = l1 + 32
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < o {
		goto e
	}
	if o != s {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if x <= r {
		b = c
		goto a
	}
e:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, z, 16926782)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4156(m, A, B, C+p, D, E+p)
	a = m.M
	b = y
a:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = v
	goto d
}
func Fn4993(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k == 20194384 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if P&536870912 != 0 {
		goto a
	}
	Q = Fn2626(m, k, 20194384)
	a = m.M
	if Q != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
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
	E = Fn1652(m, D, h+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, Z, 16902024)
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
	Fn2143(m, n)
	a = m.M
g:
	if -1 < E {
		K = E
		goto f
	}
	H = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, ac, 16893983)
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
	if R != 20226624 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto h
	}
l:
	r = Fn2164(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto h
	}
	c = Fn4124(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == s {
		goto m
	}
	Fn4104(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto d
h:
	W = Fn1780(m, i, l1, z, b+12)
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
	if t != 20194384 {
		goto o
	}
	v = 17038132
	w = s
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = Fn4102(m, w, v, b)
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
	Fn2143(m, c)
	a = m.M
	goto b
o:
	T = Fn2626(m, t, 20194384)
	a = m.M
	if T != 0 {
		goto q
	}
	u = 17038173
r:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u
	w = U
	goto p
q:
	u = 17038132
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
func Fn5032(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, u, c, v, i, w, x, y, z, A, g, e, B, j, C, D int32
	var E, F, G, h, k, d, l, b, H, I, J, n, o, K, L, p int32
	var N, q, O, r, P, s, t int32
	_, _ = A, G
	f = 20538972
	u = m.G0
	c = u - 32
	m.G0 = c
	v = Fn2607(m, f)
	a = m.M
	i = Fn1800(m, v, 20295972)
	a = m.M
	if i != 0 {
		g = 0
		e = Fn1655(m, i)
		a = m.M
		if e < g {
			b = g
		} else {
			B = Fn2607(m, f)
			a = m.M
			j = Fn1800(m, B, 20296004)
			a = m.M
			if j != 0 {
				h = 0
				k = Fn1655(m, j)
				a = m.M
				if k < h {
					b = h
				} else {
					d = Fn4221(m, f, e)
					a = m.M
					if d == 0 {
						b = h
					} else {
						*(*int32)(unsafe.Add(a, uint32(d+8))) = k
						*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
						if e == 0 {
						} else {
							l = e << 2
							if l == 0 {
							} else {
								base.MemoryFill(m, d+16, int32(0), l)
							}
						}
						b = d
					}
				}
			} else {
				C = Fn4116(m)
				a = m.M
				if C != 0 {
					b = g
				} else {
					D = *(*int32)(unsafe.Add(a, _consts[96]))
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20296004
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
					E = 0
					F = *(*int32)(unsafe.Add(a, _consts[0]))
					G = Fn4102(m, F, 16860175, c+16)
					a = m.M
					b = E
				}
			}
		}
	} else {
		w = Fn4116(m)
		a = m.M
		if w != 0 {
			b = 0
		} else {
			x = *(*int32)(unsafe.Add(a, _consts[96]))
			*(*int32)(unsafe.Add(a, uint32(c))) = 20295972
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[0]))
			A = Fn4102(m, z, 16860175, c)
			a = m.M
			b = y
		}
	}
	m.G0 = c + 32
	if b != 0 {
		H = Fn1647(m, 3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+16))) = H
		I = Fn1647(m, 15)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+20))) = I
		J = Fn1647(m, 2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+24))) = J
		n = 16895880
		o = Fn12684(m, n)
		a = m.M
		if -1 < o {
			p = 0
			N = Fn3049(m, n, o, 1, p, p)
			a = m.M
			q = N
		} else {
			K = 0
			L = *(*int32)(unsafe.Add(a, _consts[9]))
			Fn4115(m, L, 16901505)
			a = m.M
			q = K
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = q
		O = Fn1647(m, 0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+32))) = O
		r = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		if r != 0 {
			P = *(*int32)(unsafe.Add(a, uint32(r+4)))
			if P != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < s {
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = t
					if t != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
				return 0
			}
			return b
		}
		return b
	}
	return 0
}
func Fn5209(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, g, d, r, h, e, i, j, k, l, n, o, p, c, f int32
	if 7 < l0 {
		goto c
	}
	q = 0
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	g = b + l0<<2
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	if d == q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = r
	f = d
e:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = p
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	f = c
	goto e
b:
	o = Fn2361(m, l&-8)
	a = m.M
	if o != 0 {
		p = n
		c = o
		goto a
	}
	return 0
c:
	l = int32(int64(int32(4)<<(uint(l0)%32)) + int64(int32(24)))
	n = int32(1) << (uint(l0) % 32)
	goto b
d:
	h = int32(1) << (uint(l0) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	i = 3
	j = int32(int64(int32(4)<<(uint(l0)%32)) + int64(int32(24)))
	k = int32(uint32(j) >> (uint(i) % 32))
	if 288 < uint32((e-b+-6224)>>(uint(i)%32)+k) {
		l = j
		n = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = e + k<<3
	p = h
	c = e
	goto a
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, a, d, f, g, c, h, i int32
	_, _ = g, i
	e = m.G0
	a = e - 32
	m.G0 = a
	if l2 == -6 {
		goto b
	}
	d = l1
c:
	if d != 0 {
		c = d
		goto a
	}
	switch l2 + 5 {
	case 0:
		c = 16893607
		goto a
	default:
	case 2:
		goto d
	case 3:
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a))) = l2
	g = Fn4102(m, f, 16860265, a)
	b = m.M
f:
	m.G0 = a + 32
	return
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	i = Fn4102(m, h, 16856242, a+16)
	b = m.M
	goto f
b:
	d = 16900708
	goto c
e:
	c = 16915476
	goto a
d:
	c = 16963370
	goto a
}
func Fn5345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, c, b, l, n, o, p, g, h, f, i, q, j, r, d int32
	var s int64
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	b = Fn2641(m, e, 20434936, e, l0, e)
	a = m.M
	if b != 0 {
		goto d
	}
	d = -1
a:
	m.G0 = c + 16
	return d
d:
	l = Fn2607(m, b)
	a = m.M
	if l != 0 {
		goto b
	}
	n = Fn2677(m, b)
	a = m.M
	if 0 <= n {
		goto b
	}
	g = -1
e:
	if -1 < g {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		d = -1
		goto a
	}
	f = -1
	i = h + f
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		d = f
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2156
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if j != 0 {
		goto c
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = Fn2618(m, b)
	a = m.M
	p = Fn4653(m, l0, o, b)
	a = m.M
	g = p
	goto e
c:
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	r = Fn4016(m, j, 20197620, c)
	a = m.M
	d = r >> 31
	goto a
	goto c
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	p = Fn2626(m, d, 20199196)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4135(m)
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
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto h
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		c = o
		goto a
	}
h:
	c = 0
a:
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto c
}
func Fn5360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn4243(m, l1, l2, f, l3, 20435396, s, s, f, f, c+12)
	a = m.M
	if t == f {
		p = f
		goto a
	}
	u = t
j:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	F = 0
	aj = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ak
	G = m.G0
	b = G - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v != 0 {
		goto k
	}
	i = 16993316
l:
	H = Fn558(m, g)
	a = m.M
	if H == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	q = Fn1672(m, g, b+60)
	a = m.M
	if q != -1 {
		goto n
	}
	I = Fn4116(m)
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
	N = Fn4102(m, L, 16982333, b+16)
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
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	W = Fn5124(m, V, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[102]))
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
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn4102(m, T, 16857006, b)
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
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn4102(m, O, 16982049, b+48)
	a = m.M
	goto d
n:
	if -1 < q {
		goto r
	}
	goto e
g:
	ai = Fn5358(m, C, l0, r)
	a = m.M
	if ai != 0 {
		goto s
	}
	D = 20199788
t:
	p = D
	goto a
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	an = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, _consts[103])) = an + -1
	A = k + 20
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	Fn2360(m, k)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn5123(m, Z)
	a = m.M
	l = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	B = 1
	ab = Fn5124(m, aa, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = o
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5123(m, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad < B {
		goto u
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	af = Fn5124(m, ae, 1)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5123(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ah {
		goto v
	}
u:
	Fn5375(m, h)
	a = m.M
	C = 0
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	k = d
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[102])) = z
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
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn5123(m, Y)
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
func Fn5364(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var q, r, s, k, d, l, t, i, e, u, n, b, v, f, w, j int32
	var g, x, o, y, c, z, A, h, B, p, C int32
	var D, E int64
	_, _, _, _, _ = r, u, x, z, B
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	r = Fn4594(m, q, -1, 0)
	a = m.M
	s = 0
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	if k == s {
		goto a
	}
	d = k
b:
	D = *(*int64)(unsafe.Add(a, uint32(d+8)))
	if D == l0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		d = l
		goto b
	}
a:
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = base.B2i32(e == 1)
	if e == 1 {
		goto d
	}
	n = e
e:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(n)
	if e == 1 {
		goto f
	}
	Fn4610(m, i)
	a = m.M
f:
	return -14
c:
	b = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + f
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = base.B2i32(g == f)
	if g == f {
		goto g
	}
	o = g
h:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(o)
	if g == f {
		goto i
	}
	Fn4610(m, j)
	a = m.M
i:
	E = *(*int64)(unsafe.Add(a, uint32(b+28)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[101]))
	if c == y {
		goto j
	}
	z = Fn4594(m, c, -1, 0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + -1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = base.B2i32(h == 1)
	if h == 1 {
		goto k
	}
	p = h
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	if h == 1 {
		goto m
	}
	Fn4610(m, c)
	a = m.M
m:
	return 0
d:
	n = t
	goto e
g:
	o = w
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + -1
	return 0
k:
	p = 0
	goto l
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = Fn4243(m, l1, l2, e, l3, 20435696, u, u, e, e, c+12)
	a = m.M
	if v == e {
		r = e
		goto d
	}
	w = v
g:
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	J = 0
	am = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	K = m.G0
	b = K - 64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if x != 0 {
		goto h
	}
	i = 16993316
i:
	L = Fn558(m, f)
	a = m.M
	if L == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	s = Fn1672(m, f, b+60)
	a = m.M
	if s != -1 {
		goto k
	}
	N = Fn4116(m)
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
	R = Fn4102(m, Q, 16982333, b+16)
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
	Z = *(*int32)(unsafe.Add(a, _consts[101]))
	aa = Fn5124(m, Z, 1)
	a = m.M
	y = -14
	g = *(*int32)(unsafe.Add(a, _consts[102]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn5123(m, ak)
	a = m.M
	G = n
o:
	al = Fn5358(m, G, l0, t)
	a = m.M
	if al != 0 {
		goto p
	}
	H = 20199788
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn4102(m, X, 16857006, b)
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
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn4102(m, S, 16982049, b+48)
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
	*(*int32)(unsafe.Add(a, _consts[102])) = D
t:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	aq = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, _consts[103])) = aq + -1
	E = d + 20
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	Fn2360(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn5123(m, ab)
	a = m.M
	l = h + 4
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	F = 1
	ad = Fn5124(m, ac, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = q
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5123(m, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af < F {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = Fn5124(m, ag, 1)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn5123(m, ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aj {
		goto v
	}
u:
	Fn5375(m, h)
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
func Fn5445(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, e, v, Z, f, aa, i, ab, w, x, j, y, z, ac, k, ad int32
	var A, ae, af, ag, ah, l, n, B, g, o, p, C, D, E, q, F int32
	var ai, G, r, s, aj, ak, H, d, al, am, an, I, c, J, t, K int32
	var L, ao, ap, N, O, b, P, aq, Q, R, S, ar, as, h, at, T int32
	var U, V, W, X, au, Y, av int32
	_, _, _ = ah, aj, an
	u = l0 + 4
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 20436120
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
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = Fn4102(m, ag, 16924376, f)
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16962461
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3317
		al = *(*int32)(unsafe.Add(a, _consts[3]))
		am = *(*int32)(unsafe.Add(a, _consts[10]))
		an = Fn4107(m, al, am, 16881121, d)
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
	b = Fn4220(m, O, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != J))<<3)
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
	Fn2196(m, b)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aq&4 == 0 {
		goto f
	}
	Fn1892(m, b, c)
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
	r = base.B2i32(g == 20218840)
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
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	return b
t:
	T = *(*int32)(unsafe.Add(a, _consts[14]))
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
func Fn5453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, k, z, A, B, n, i, d, C, D, E, b, F, G, H int32
	var I, J, K, L, o, N, p, q, r, O, s, l, t, P, u, Q int32
	var g, c, e, R, f, v, j, w, x int32
	_ = Q
	if l1 == 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if k == 0 {
		goto d
	}
	z = base.I32_div_s(int32(2147483647), k)
	if h <= z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = Fn1131(m, A)
	a = m.M
	return B
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
j:
	return l0
d:
	n = 0
	if n < l1 {
		goto k
	}
	i = n
l:
	d = k * h
	if l1 < 1 {
		goto e
	}
	C = base.I32_div_u_s(int32(2147483647), i)
	if d <= C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn1131(m, D)
	a = m.M
	return E
k:
	i = l1
	goto l
e:
	b = h * i
	F = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if F < 1 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, H, 16811542)
	a = m.M
	g = -1
a:
	if g == -1 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = d * i
	if e == 0 {
		goto b
	}
	if d != 1 {
		goto m
	}
	if e == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	base.MemoryFill(m, c, R, e)
n:
	goto c
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I < b {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= J {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		g = 0
		goto a
	}
g:
	if b == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2364(m, L)
		a = m.M
		o = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		g = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(N+p)))
	r = 7
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < O {
		goto o
	}
	s = 3
p:
	l = b>>(uint(p)%32) + b + s
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(q)*base.I64_extend_i32_u(l))>>32)) != 0 {
		goto h
	}
	t = l * q
	if t < 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn2363(m, P, t)
	a = m.M
	if u != 0 {
		goto q
	}
h:
	Q = Fn4136(m)
	a = m.M
	g = -1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	g = 0
	goto a
o:
	s = r
	goto p
b:
	goto n
m:
	if c == c {
		goto i
	}
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, c, c, d)
i:
	if e <= d {
		goto b
	}
	f = d
r:
	v = e - f
	if f < v {
		goto s
	}
	j = v
t:
	if j == 0 {
		goto u
	}
	base.MemoryCopy(m, c+f, c, j)
u:
	w = j + f
	if w < e {
		f = w
		goto r
	}
	goto b
s:
	j = f
	goto t
}
func Fn5476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, k, e, f, C, D, l, b, n, o, p, E, q, r, s int32
	var t, u, g, v, F, w, G, c, H, x, h, i, I, J, y, K int32
	var z, L, A, B int32
	j = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if -1 < d {
		goto e
	}
	Fn4146(m, 16961758, 265)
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
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	if f == k {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = D + -1
	Fn2196(m, f)
	a = m.M
	b = f
h:
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
j:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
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
	l = Fn4219(m, 20188816)
	a = m.M
	if l == 0 {
		q = k
		goto b
	}
	b = l
	goto h
i:
	n = Fn2362(m, d, 4)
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
	Fn2143(m, b)
	a = m.M
c:
	E = Fn4136(m)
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
	Fn2143(m, c)
	a = m.M
d:
	return 0
}
func Fn5485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, d, G, H, I, J, f, K, p, q, L, N, O, P, r, Q int32
	var s, R, S, g, t, u, e, v, T, U, w, V, x, W, y, X int32
	var Y, Z, z, A, B, l, aa, b, h, ab, ac, ad, i, ae, C, D int32
	var E, n, af, c, j, ag, ah, ai, k, o int32
	_ = P
	F = m.G0
	d = F - 32
	m.G0 = d
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if G == 0 {
		goto c
	}
f:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, I, 16806148)
	a = m.M
	o = H
d:
	m.G0 = d + 32
	return o
c:
	J = m.G0
	f = J - 16
	m.G0 = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if K&2 != 0 {
		goto g
	}
	q = 16918435
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4102(m, O, q, f)
	a = m.M
	r = N
i:
	m.G0 = f + 16
	Q = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	R = 0
	S = m.G0
	g = S - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if u == R {
		goto j
	}
	e = u
k:
	v = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < v {
		goto l
	}
	if v == 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+28)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	w = U & -2
	V = *(*int32)(unsafe.Add(a, uint32(w+120)))
	if uint32(w+V<<1+128) <= uint32(T) {
		goto e
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if x != 0 {
		e = x
		goto k
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(t+8)))
	y = W + 3844
m:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = Fn507(m, X, s, g+12)
	a = m.M
	if Y != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4110(m, Z, s)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	B = 17040238
	l = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	h = Fn4647(m, B, l)
	a = m.M
	if h < l {
		i = l
		goto a
	}
	if h != 0 {
		goto p
	}
	i = 20199788
a:
	m.G0 = b + 16
	o = i
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if p != 0 {
		r = p
		goto i
	}
	q = 16924610
	goto h
e:
	y = e + 16
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	C = 16891893
	D = 16
	E = d + D
	n = 0
	af = m.G0
	c = af - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	j = Fn4647(m, C, n)
	a = m.M
	if j < n {
		k = n
		goto b
	}
	if j != 0 {
		goto q
	}
	k = 20199788
b:
	m.G0 = c + 16
	o = k
	goto d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if h == 1 {
		ac = Fn4648(m, b+8, b+4)
		a = m.M
		i = ac
		goto a
	}
	ad = Fn4649(m, b+8, b+4, 0, h)
	a = m.M
	i = ad
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	if j == 1 {
		ah = Fn4648(m, c+8, c+4)
		a = m.M
		k = ah
		goto b
	}
	ai = Fn4649(m, c+8, c+4, 0, j)
	a = m.M
	k = ai
	goto b
}
func Fn5516(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 12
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5520(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 12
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 32
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	p = Fn2626(m, d, 20199196)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4135(m)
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
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto h
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		c = o
		goto a
	}
h:
	c = 0
a:
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto c
}
func Fn5559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, b, U, V, W, v, X, c, e, w, Y, d, f, k int32
	var l, x, n, y, z, g, A, B, o, p, C, q, D, E, h, F int32
	var G, r, s, H, t, I, J, i, K, L, Z, u, j, N, O, P int32
	var aa, Q int32
	_ = X
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&16 != 0 {
		goto g
	}
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto h
	}
	v = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16902603
	X = Fn4102(m, U, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e&32 == 0 {
		goto j
	}
	if e&64 != 0 {
		goto k
	}
	w = 28
l:
	d = l1 + w
m:
	f = int32(uint32(e)>>2) & 7
	if 1 <= c {
		goto n
	}
	j = 2
b:
	if j < 0 {
		Q = 0
		goto o
	}
	if f == 2 {
		goto p
	}
	N = 1114111
q:
	if f == 1 {
		goto r
	}
	O = N
s:
	if e&64 != 0 {
		goto t
	}
	P = O
u:
	aa = Fn5561(m, d, P, c, j)
	a = m.M
	Q = aa
o:
	return Q
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	v = W
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d = Y
	goto m
k:
	w = 20
	goto l
n:
	switch f + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	o = d
	p = 2
	C = c
x:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	D = q + -8
	if 26 < uint32(D) {
		goto y
	}
	if int32(1)<<(uint(D)%32)&67108919 != 0 {
		h = 2
		goto c
	}
y:
	if q == 92 {
		h = 2
		goto c
	}
	if uint32(q) < 32 {
		goto z
	}
	E = 1
A:
	h = E
c:
	if h^2147483647 < p {
		goto a
	}
	F = h + p
	G = C + -1
	if G != 0 {
		o = o + 4
		p = F
		C = G
		goto x
	}
	u = F
d:
	j = u
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, Z, 16919994)
	a = m.M
	j = -1
	goto b
w:
	r = d
	s = f
	H = c
B:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	I = t + -8
	if 26 < uint32(I) {
		goto C
	}
	if int32(1)<<(uint(I)%32)&67108919 != 0 {
		i = 2
		goto e
	}
C:
	if t == 92 {
		i = 2
		goto e
	}
	if uint32(t) < 32 {
		goto D
	}
	J = 1
E:
	i = J
e:
	if i^2147483647 < s {
		goto a
	}
	K = i + s
	L = H + -1
	if L != 0 {
		r = r + 2
		s = K
		H = L
		goto B
	}
	u = K
	goto d
v:
	k = d
	l = 2
	x = c
F:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = n + -8
	if 26 < uint32(y) {
		goto G
	}
	if int32(1)<<(uint(y)%32)&67108919 != 0 {
		g = 2
		goto f
	}
G:
	if n == 92 {
		g = 2
		goto f
	}
	if uint32(n) < 32 {
		goto H
	}
	z = 1
I:
	g = z
f:
	if g^2147483647 < l {
		goto a
	}
	A = g + l
	B = x + -1
	if B != 0 {
		k = k + 1
		l = A
		x = B
		goto F
	}
	u = A
	goto d
H:
	z = 6
	goto I
z:
	E = 6
	goto A
D:
	J = 6
	goto E
p:
	N = 65535
	goto q
r:
	O = 255
	goto s
t:
	P = 127
	goto u
}
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, d, p, g, h, c, q, i, f, r, e, s, j, k, l int32
	var n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = Fn4395(m, 20276684)
	a = m.M
	if d != 0 {
		p = Fn2166(m, d, 20277480)
		a = m.M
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
		c = p
	} else {
		c = 0
	}
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		q = m.G0
		i = 16
		f = q - i
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		e = Fn867(m, r, c, 16891799, b)
		a = m.M
		m.G0 = f + i
		if e == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, _consts[3]))
			Fn4106(m, s, c, e)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = k
				if k != 0 {
				} else {
					Fn2143(m, e)
					a = m.M
				}
			}
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn5593(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20199196 {
		goto d
	}
	p = Fn2626(m, f, 20199196)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4135(m)
	a = m.M
	b = 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	i = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	l = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn5702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, b, c, e, g, p, d, h, i, j, q, k, l, n, r int32
	f = 8
	o = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	b = *(*int32)(unsafe.Add(a, uint32(o+f)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if c+-1 < 0 {
			k = c
		} else {
			e = c<<3 + -8
			g = c
			for {
				p = *(*int32)(unsafe.Add(a, uint32(b+12)))
				d = *(*int32)(unsafe.Add(a, uint32(p+e)))
				if d == 0 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = i
						if i != 0 {
						} else {
							Fn2143(m, d)
							a = m.M
						}
					}
				}
				j = g + -1
				if 0 < j {
					e = e + -8
					g = j
					continue
				}
				break
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(b+8)))
			k = q
		}
		l = 0
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l
		n = k << 3
		if n == l {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b+12)))
			base.MemoryFill(m, r, int32(0), n)
		}
	}
	return 20199788
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, i, P, j, d, r, k, s, g, t, u, Q, R, b, v, S int32
	var T, c, w, x, y, e, h, l, U, z, A, f, B, V, W, C int32
	var D, E, X, F, Y, G, n, o, H, Z, aa, I, J, K, ab, L int32
	var N, ac, ad, p, q int32
	_ = ad
	O = m.G0
	i = O - 16
	m.G0 = i
	if l3 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = P + l2
a:
	d = 0
	r = Fn4243(m, l1, l2, d, l3, 20443264, 1, 3, d, d, i+4)
	a = m.M
	if r == d {
		q = d
		goto b
	}
	k = r
	s = j
h:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if t == 0 {
		goto c
	}
	u = 0
	Q = Fn2162(m, t)
	a = m.M
	if Q < u {
		q = u
		goto b
	}
c:
	R = m.G0
	b = R - 16
	m.G0 = b
	v = l0 + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if S != 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn4673(m, v, 2441, b+4)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T != 0 {
		p = 20199788
		goto d
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != w {
		n = c
		o = w
		goto e
	}
	x = c << 1
	y = 8
	if y < x {
		goto j
	}
	e = y
k:
	if e == c {
		n = c
		o = c
		goto e
	}
	h = Fn2362(m, e, 4)
	a = m.M
	if h == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	A = U - z
	if l < A {
		goto m
	}
	f = A
n:
	if f < 1 {
		C = l
		goto o
	}
	B = f << 2
	if B == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, h, V+z<<2, B)
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	C = W
o:
	D = C - f
	if D < 1 {
		goto f
	}
	E = D << 2
	if E == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, h+f<<2, X, E)
f:
	F = l0 + 20
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn2364(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = e
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = G
	n = G
	o = e
e:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		I = n
		J = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	I = Z
	J = aa
q:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = I + K
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = l0 + 12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(ab+N<<2))) = g
	ac = base.I32_rem_s(N+K, J)
	*(*int32)(unsafe.Add(a, uint32(L))) = ac
	p = 20199788
d:
	m.G0 = b + 16
	q = p
b:
	m.G0 = i + 16
	return q
g:
	if l1 == 0 {
		j = l2
		goto a
	}
	if 3 <= uint32(l2+-1) {
		j = l2
		goto a
	}
	k = l1
	s = l2
	goto h
l:
	ad = Fn4136(m)
	a = m.M
	p = 0
	goto d
j:
	e = x
	goto k
m:
	f = l
	goto n
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, x, c, y, f, z, n, o, g, p, q, A, h, B int32
	var r, C, D, E, F, i, s, G, t, u, H, I, J, d, v, K int32
	var L, N, O, P, e, j, Q, R, w, S, T, U int32
	_, _ = F, P
	k = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 20443380
	x = m.G0
	c = x - 16
	m.G0 = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if y&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if f == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if z == l {
		i = f
		goto d
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto c
	}
	g = n + 20
	p = o + -1
i:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if A&2 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if h == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if B == l {
		i = h
		goto d
	}
e:
	r = p + -1
	if r != 0 {
		g = g + 4
		p = r
		goto i
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn4102(m, E, 16924376, c)
	a = m.M
	i = D
d:
	m.G0 = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(i+12)))
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	if s == t {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	u = 156
	H = *(*int32)(unsafe.Add(a, uint32(s+u)))
	I = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if H == I {
		goto f
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(j) < 2 {
		w = j
		goto g
	}
	Q = Fn4244(m, 16892737, j, 0, 1)
	a = m.M
	if Q != 0 {
		goto k
	}
	return -1
f:
	J = m.G0
	d = J - 16
	m.G0 = d
	v = 1
	if l2 == 0 {
		e = v
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if K == 20191392 {
		goto l
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	e = 0
b:
	m.G0 = d + 16
	if e != 0 {
		goto a
	}
	return -1
j:
	if l2 == 0 {
		goto a
	}
	goto f
l:
	L = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if L == 0 {
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16892737
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn4102(m, O, 16806929, d)
	a = m.M
	e = N
	goto b
g:
	if 1 <= w {
		goto m
	}
	S = Fn5760(m, l0, 0)
	a = m.M
	return S
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = R
	goto g
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = Fn5760(m, l0, T)
	a = m.M
	return U
}
func Fn5774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn4244(m, 16898108, l2, p, p)
	a = m.M
	if D == 0 {
		h = o
		goto b
	}
c:
	q = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = Fn5773(m, E, F, e+q)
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
	K = Fn2662(m, J, 20443664)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d+s)))
	if L != 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, O, 16948360)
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
	Fn2143(m, f)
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
		R = Fn4102(m, Q, 17004413, t)
		a = m.M
		c = t
		goto a
	}
	l = 0
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b = Fn2624(m, S, l)
	a = m.M
	if b == l {
		c = l
		goto a
	}
	j = 0
	T = Fn515(m, H, b+12, j)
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
	Fn2143(m, b)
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
	X = Fn4102(m, W, 16842879, i)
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
	Fn2143(m, b)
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
func Fn5776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, c, w, l, x, y, z, b, n, o, A, p, d, B, C int32
	var D, E, F, q, r, s, G, H, k, I, i, J, K, L, N, e int32
	var O, f, g, t, u, h int32
	_ = H
	j = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j < l2 {
		goto c
	}
	w = Fn4244(m, 16898189, l2, 1, 2147483647)
	a = m.M
	if w == 0 {
		h = j
		goto a
	}
c:
	l = 12
	x = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = Fn5773(m, x, y, c+l)
	a = m.M
	if z == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 4
	o = l2 + -1
	A = m.G0
	p = 16
	d = A - p
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b+n)))
	C = Fn2662(m, B, 20443664)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b+p)))
	if D != 0 {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4115(m, F, 16948360)
	a = m.M
	e = E
b:
	m.G0 = d + 16
	f = b
	g = e
f:
	if f == 0 {
		h = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		h = g
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		h = g
		goto a
	}
	Fn2143(m, f)
	a = m.M
	h = g
a:
	m.G0 = c + 16
	return h
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = O
	g = 0
	goto f
e:
	q = 12
	r = *(*int32)(unsafe.Add(a, uint32(C+q)))
	s = *(*int32)(unsafe.Add(a, uint32(b+q)))
	if o != s {
		G = *(*int32)(unsafe.Add(a, uint32(r+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(d))) = s
		H = Fn4102(m, G, 17034729, d)
		a = m.M
		e = 0
		goto b
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = Fn744(m, I)
	a = m.M
	if i == k {
		e = k
		goto b
	}
	J = Fn753(m, i)
	a = m.M
	K = Fn5784(m, b, l1+n, J, r)
	a = m.M
	if K != 0 {
		Fn746(m, i)
		a = m.M
		e = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = Fn743(m, i, L)
	a = m.M
	e = N
	goto b
}
func Fn5786(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, k, r, c, d, l, f, s, n, o, p, g, t, h, i int32
	var u, q, v, w, C, D, E, F, x, y, z, j, A, B int32
	var G int64
	e = 17563920
	b = 20444480
	k = 16785897
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		goto d
	}
	c = r
	d = 0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		h = l
		i = f
		goto a
	}
	if f != l&255 {
		h = l
		i = f
		goto a
	}
	s = 1
	n = c + s
	o = k + s
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == 0 {
		h = p
		i = g
		goto a
	}
	t = 1
	if g == p&255 {
		n = n + t
		o = o + t
		goto f
	}
	h = p
	i = g
a:
	if i-h&255 != 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	u = 20
i:
	q = b + u
	v = b + d
	w = 4
	C = *(*int32)(unsafe.Add(a, uint32(v+w)))
	D = *(*int32)(unsafe.Add(a, uint32(e+w)))
	if C == D {
		goto j
	}
	j = q
b:
	A = e + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		e = A
		b = j
		k = B
		goto c
	}
d:
	return 0
k:
	j = b
	goto b
g:
	y = 20
	z = *(*int32)(unsafe.Add(a, uint32(b+d+y)))
	if z != 0 {
		c = z
		d = d + y
		goto e
	}
	goto k
h:
	u = 0
	goto i
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 63 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if F == 0 {
		j = q
		goto b
	}
l:
	x = 12
	G = *(*int64)(unsafe.Add(a, uint32(e+x)))
	*(*int64)(unsafe.Add(a, uint32(v+x))) = G
	j = q
	goto b
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, d, t, e, u, f, g, b, v, c, h, w, x, i int32
	var j, k, l, y, n, z, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if d != 0 {
		goto d
	}
	e = 0
e:
	if e != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, u, 16871316)
	a = m.M
g:
	p = -1
h:
	return p
a:
	v = m.G0
	c = v - 16
	m.G0 = c
	h = Fn1652(m, b, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, x, 16902024)
	a = m.M
i:
	m.G0 = c + 16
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
	k = -1
	if h != k {
		goto j
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == l {
		o = l
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
k:
	if o != 0 {
		p = k
		goto h
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 0
f:
	g = Fn506(m, l1)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	b = l1
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(d+132)))
	e = base.B2i32(t != 0)
	goto e
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, B, i, C, j, D, k, l, b, E, F, G, n, c, H int32
	var I, d, o, e, p, f, J, q, r, K, g, h, s, t, u, v int32
	var L, w, N, x, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&1 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if i != 0 {
		goto f
	}
	j = 0
g:
	if j != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, D, 16871316)
	a = m.M
i:
	y = -1
j:
	return y
a:
	if b != 0 {
		goto k
	}
	Fn4146(m, 16961948, 763)
	a = m.M
b:
	g = -1
c:
	h = g
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	u = -1
	if h != u {
		goto m
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if w == v {
		x = v
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = N
n:
	if x != 0 {
		y = u
		goto j
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 0
h:
	l = Fn506(m, l1)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
	goto i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(i+132)))
	j = base.B2i32(C != 0)
	goto g
k:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&1 == 0 {
		G = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, G, 16952475)
		a = m.M
		goto b
	}
	n = 8
	c = *(*int32)(unsafe.Add(a, uint32(b+n)))
	if !(uint32(n) < uint32(c&-5)) {
		H = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = H * (1 - c&3)
		goto l
	}
	if c&3 == 2 {
		I = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, I, 16791257)
		a = m.M
		goto b
	}
	d = int32(uint32(c) >> 3)
	o = *(*int32)(unsafe.Add(a, uint32(b+d<<2+8)))
	if uint32(c) < 16 {
		g = o
		goto c
	}
	e = d<<2 + b + 4
	p = d + -1
	f = o
o:
	if 3 < uint32(f) {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	q = J | f<<30
	r = p + -1
	if 0 < r {
		e = e + -4
		p = r
		f = q
		goto o
	}
	g = q
	goto c
p:
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, K, 16901973)
	a = m.M
	goto b
}
func Fn5884(m *base.Module, l0 int32) int32 {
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
	g = 16918435
c:
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn4102(m, s, g, c)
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
	g = 16924610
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
	Fn2143(m, b)
	a = m.M
a:
	Fn514(m, l0+12)
	a = m.M
	return 0
f:
	l = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	w = *(*int32)(unsafe.Add(a, uint32(h+l)))
	x = Fn5781(m, b, v+i, w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	A = *(*int32)(unsafe.Add(a, uint32(z+n)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + A
	return x
}
func Fn6033(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20199196 {
		goto d
	}
	p = Fn2626(m, f, 20199196)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4135(m)
	a = m.M
	b = 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	i = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	l = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn6198(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20199196 {
		goto d
	}
	p = Fn2626(m, f, 20199196)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4135(m)
	a = m.M
	b = 0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	i = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	l = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn6206(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = 20199788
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
	if u == 20194384 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if ak&536870912 != 0 {
		goto d
	}
	al = Fn2626(m, u, 20194384)
	a = m.M
	if al != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2568)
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
	if w == 20194384 {
		goto o
	}
	at = Fn2626(m, w, 20194384)
	a = m.M
	if at == 0 {
		goto p
	}
o:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, au, 16792923)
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
	Fn2143(m, b)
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
	J = Fn3049(m, l1, I, 0, 16798100, 0)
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
	if am != 20226624 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if K != -1 {
		U = K
		goto j
	}
u:
	L = Fn2164(m, b)
	a = m.M
	if L != -1 {
		U = L
		goto j
	}
	e = Fn4124(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if an == N {
		goto v
	}
	Fn4104(m, e)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
	goto g
j:
	ar = Fn1780(m, l, b, U, c+12)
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
	if O != 20194384 {
		goto x
	}
	Q = 17038132
	R = N
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	aq = Fn4102(m, R, Q, c)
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
	Fn2143(m, e)
	a = m.M
	goto e
x:
	ao = Fn2626(m, O, 20194384)
	a = m.M
	if ao != 0 {
		goto z
	}
	P = 17038173
A:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = P
	R = ap
	goto y
z:
	P = 17038132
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
	av = Fn1791(m, Y, b, b)
	a = m.M
	x = av
	goto h
p:
	Fn4146(m, 16961811, 2799)
	a = m.M
	x = -1
	goto h
}
func Fn6208(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, b, d, l, e, c, f, g, n, o, p, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if i == 0 {
	} else {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[104]))
		if k == j {
		} else {
			b = 20455088
			d = 0
			for {
				l = *(*int32)(unsafe.Add(a, uint32(l0+52)))
				e = l + d
				c = *(*int32)(unsafe.Add(a, uint32(e)))
				if c == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = 0
					f = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = g
						if g != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
				}
				n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				o = *(*int32)(unsafe.Add(a, uint32(b+-28)))
				m.T0[o].(func(*base.Module, int32, int32))(m, n, 0)
				a = m.M
				p = *(*int32)(unsafe.Add(a, uint32(b)))
				if p != 0 {
					b = b + 32
					d = d + 4
					continue
				}
				break
				break
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h+132))) = 2863
	}
	return
}
func Fn6216(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, e, p, f, b, g, q, h, c, i, r, s, t, j, k int32
	var u, l, v, n, w int32
	_ = v
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	e = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if e == d {
		f = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = p
c:
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b == 0 {
		goto b
	}
	g = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 <= q-c {
		k = b
		goto d
	}
	if c == 0 {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = i
	r = Fn6205(m, l0, b, c)
	a = m.M
	if r < i {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if t == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if j == 0 {
		goto b
	}
	k = j
d:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 <= u-l {
		goto f
	}
b:
	v = Fn6205(m, l0, l1, l2)
	a = m.M
	return
a:
	return
f:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, k+l, l1, l2)
g:
	n = l0 + 40
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + l2
	goto a
}
func Fn6270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, r, h, N, O, P, c, Q, R, S, s, T, b, U, i, V int32
	var j, W, t, k, X, n, d, u, v, w, x, o, y, z, A, p int32
	var B, C, Y, e, D, Z, aa, ab, q, f, ac, l, ad, E, ae, F int32
	var af, G, H, I, J, K, ag, ah, g int32
	_ = T
	L = m.G0
	r = 16
	h = L - r
	m.G0 = h
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&r != 0 {
		goto e
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto f
	}
	s = 16921210
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16916999
	T = Fn4102(m, Q, 16849158, c)
	a = m.M
	m.G0 = c + 16
	g = 0
c:
	m.G0 = h + 16
	return g
e:
	b = Fn3113(m, l1, h+12)
	a = m.M
	if b != 0 {
		goto h
	}
	g = 0
	goto c
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	s = S
	goto g
h:
	if b&3 == 0 {
		d = b
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 0 {
		goto i
	}
	D = b - b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != Z {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, ab, 16868217)
		a = m.M
		g = aa
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q == 0 {
		goto d
	}
	if b != 0 {
		goto k
	}
	J = 0
l:
	*(*int32)(unsafe.Add(a, uint32(q+388))) = J
	K = 1
m:
	if K == 0 {
		goto n
	}
	g = 20199788
	goto c
b:
	D = e - b
	goto j
a:
	u = d + -5
	v = d + -4
o:
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto o
	}
	A = x
	p = o
p:
	B = 1
	C = A + B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != 0 {
		A = C
		p = p + B
		goto p
	}
	e = C
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		e = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		e = j
		goto b
	}
	t = 3
	k = b + t
	if k&t == 0 {
		d = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		e = k
		goto b
	}
	n = b + 4
	if n&3 != 0 {
		e = n
		goto b
	}
	d = n
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = Fn1131(m, ag)
	a = m.M
	g = ah
	goto c
d:
	K = 0
	goto m
k:
	f = *(*int32)(unsafe.Add(a, uint32(q+384)))
	ac = Fn8238(m, b)
	a = m.M
	l = ac + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(f+88)))
	E = *(*int32)(unsafe.Add(a, uint32(f+92)))
	if uint32(l) <= uint32(ad-E) {
		goto r
	}
	ae = Fn8250(m, f+80)
	a = m.M
	if ae != 0 {
		goto q
	}
	goto d
r:
	if l == 0 {
		goto s
	}
	base.MemoryCopy(m, E, b, l)
s:
	F = f + 92
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	G = af + l
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = f + 96
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if I != 0 {
		J = I
		goto l
	}
	goto d
	goto d
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, c, d, r, s, t, k, N, u, O, P, l, v, n, o, Q int32
	var p, R, i, S, w, x, T, U, V, W, X, q, y, z, Y, A int32
	var Z, e, aa, b, B, C, f, ab, D, E, g, ac, F, G, h, ad int32
	var H, I, ae, J, K, j int32
	var af, ag, ah int64
	_ = W
	L = m.G0
	c = L - 16
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		t = l2
		goto k
	}
d:
	d = 0
	r = 1
	s = Fn4243(m, l2, l3, d, l4, 20457944, r, r, d, d, c+12)
	a = m.M
	if s == d {
		j = d
		goto c
	}
	t = s
k:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn1664(m, N, c, 8, 31)
	a = m.M
	if u < k {
		l = k
		goto e
	}
	if uint32(u) < 9 {
		l = 1
		goto e
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, P, 16901886)
	a = m.M
	l = O
e:
	if l == 0 {
		j = k
		goto c
	}
	v = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	o = 0
	if n == o {
		p = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if Q != 0 {
		p = o
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n+584))) = af
	p = 1
f:
	if p == 1 {
		j = 20199788
		goto c
	}
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto l
	}
	x = 16918435
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = Fn4102(m, V, x, i)
	a = m.M
	q = U
n:
	m.G0 = i + 16
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = Fn8308(m, y)
	a = m.M
	ah = Fn8310(m, y)
	a = m.M
	z = 16868715
	Y = m.G0
	A = Y - 32
	m.G0 = A
	Z = Fn12684(m, z)
	a = m.M
	e = Fn3048(m, z, Z)
	a = m.M
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b = Fn861(m, aa, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto g
	}
	Fn2143(m, e)
	a = m.M
g:
	if b == 0 {
		goto b
	}
	f = Fn1647(m, 41)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = Fn2170(m, b, 20288076, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto h
	}
	Fn2143(m, f)
	a = m.M
h:
	if ab == -1 {
		goto a
	}
	g = Fn1649(m, ag)
	a = m.M
	if g == 0 {
		goto a
	}
	ac = Fn2169(m, b, 16877185, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto i
	}
	Fn2143(m, g)
	a = m.M
i:
	if ac == -1 {
		goto a
	}
	h = Fn1649(m, ah)
	a = m.M
	if h == 0 {
		goto a
	}
	ad = Fn2169(m, b, 16796873, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto j
	}
	Fn2143(m, h)
	a = m.M
j:
	if ad == -1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4110(m, ae, b)
	a = m.M
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	m.G0 = A + 32
	j = 0
c:
	m.G0 = c + 16
	return j
o:
	X = *(*int32)(unsafe.Add(a, uint32(w+12)))
	q = X
	goto n
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if w != 0 {
		goto o
	}
	x = 16924610
	goto m
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, c, d, r, s, t, k, N, u, O, P, l, v, n, o, Q int32
	var p, R, i, S, w, x, T, U, V, W, X, q, y, z, Y, A int32
	var Z, e, aa, b, B, C, f, ab, D, E, g, ac, F, G, h, ad int32
	var H, I, ae, J, K, j int32
	var af, ag, ah int64
	_ = W
	L = m.G0
	c = L - 16
	m.G0 = c
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		t = l2
		goto k
	}
d:
	d = 0
	r = 1
	s = Fn4243(m, l2, l3, d, l4, 20458032, r, r, d, d, c+12)
	a = m.M
	if s == d {
		j = d
		goto c
	}
	t = s
k:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn1664(m, N, c, 8, 31)
	a = m.M
	if u < k {
		l = k
		goto e
	}
	if uint32(u) < 9 {
		l = 1
		goto e
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, P, 16901886)
	a = m.M
	l = O
e:
	if l == 0 {
		j = k
		goto c
	}
	v = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	o = 0
	if n == o {
		p = o
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if Q != 0 {
		p = o
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n+608))) = af
	p = 1
f:
	if p == 1 {
		j = 20199788
		goto c
	}
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto l
	}
	x = 16918435
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = Fn4102(m, V, x, i)
	a = m.M
	q = U
n:
	m.G0 = i + 16
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = Fn8308(m, y)
	a = m.M
	ah = Fn8310(m, y)
	a = m.M
	z = 16868715
	Y = m.G0
	A = Y - 32
	m.G0 = A
	Z = Fn12684(m, z)
	a = m.M
	e = Fn3048(m, z, Z)
	a = m.M
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b = Fn861(m, aa, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto g
	}
	Fn2143(m, e)
	a = m.M
g:
	if b == 0 {
		goto b
	}
	f = Fn1647(m, 41)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = Fn2170(m, b, 20288076, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto h
	}
	Fn2143(m, f)
	a = m.M
h:
	if ab == -1 {
		goto a
	}
	g = Fn1649(m, ag)
	a = m.M
	if g == 0 {
		goto a
	}
	ac = Fn2169(m, b, 16877185, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto i
	}
	Fn2143(m, g)
	a = m.M
i:
	if ac == -1 {
		goto a
	}
	h = Fn1649(m, ah)
	a = m.M
	if h == 0 {
		goto a
	}
	ad = Fn2169(m, b, 16796873, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto j
	}
	Fn2143(m, h)
	a = m.M
j:
	if ad == -1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4110(m, ae, b)
	a = m.M
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	m.G0 = A + 32
	j = 0
c:
	m.G0 = c + 16
	return j
o:
	X = *(*int32)(unsafe.Add(a, uint32(w+12)))
	q = X
	goto n
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if w != 0 {
		goto o
	}
	x = 16924610
	goto m
}
func Fn6340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, d, e, f int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[80]))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, _consts[80])) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 20199788
		e = *(*int32)(unsafe.Add(a, _consts[80]))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, _consts[80])) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 20199788
		f = *(*int32)(unsafe.Add(a, _consts[80]))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, _consts[80])) = f + 1
		}
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		*(*int32)(unsafe.Add(a, uint32(b+16))) = 20199788
	}
	return b
}
func Fn6349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, C, g, h, o, p, c, D, E, q, F, d, e, G, H, r int32
	var b, s, t, u, v, w, i, x, I, y, J, f, K, j, k, L int32
	var N, O, z, A, P, l, B int32
	_ = E
	if l2 == 2 {
		goto d
	}
	n = 2
	C = Fn4244(m, 16797689, l2, n, n)
	a = m.M
	if C == 0 {
		return 0
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l0 + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto e
	}
	c = Fn2361(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	if c != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn1131(m, D)
	a = m.M
	return 0
a:
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if L&32 != 0 {
		goto g
	}
	if k == 20194384 {
		goto h
	}
	N = Fn2626(m, k, 20194384)
	a = m.M
	if N == 0 {
		goto i
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, O, 16792923)
	a = m.M
	l = -1
b:
	if l < 0 {
		goto j
	}
	B = 20199788
k:
	return B
c:
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if e == F {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = H + -1
	Fn2196(m, e)
	a = m.M
	b = e
m:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	x = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | I&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	y = t + 3824
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	f = b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(K))) = f
	if f != 0 {
		j = f
		goto a
	}
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		j = q
		goto a
	}
	goto c
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 4
	goto c
l:
	r = Fn4219(m, 20191392)
	a = m.M
	if r != 0 {
		b = r
		goto m
	}
	Fn1776(m, 20194596)
	a = m.M
	f = 0
	goto n
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
p:
	P = Fn1791(m, j, h, g)
	a = m.M
	l = P
	goto b
i:
	Fn4146(m, 16961811, 2799)
	a = m.M
	l = -1
	goto b
j:
	B = 0
	goto k
}
func Fn6388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, f, p, g, h, q, i, r, s, t, u, c, v, d, j int32
	var k, b, l, n int32
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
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
	t = Fn6326(m, h)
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
	Fn2143(m, b)
	a = m.M
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if u == 0 {
		goto a
	}
	c = Fn6403(m, l0, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	d = Fn861(m, v, c)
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
	Fn2143(m, c)
	a = m.M
	b = d
	goto b
}
func Fn6463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, r, i, d, j, e, k, s, l, c, t, f, n, g, o int32
	var u, p, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = *(*int32)(unsafe.Add(a, uint32(h+44)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = r << 3
	d = q + i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if uint32(e) < uint32(k) {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if uint32(s) < uint32(e) {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j+(e-k)<<1))))
	if l != 65534 {
		b = l
		goto a
	}
b:
	c = 65535
	t = *(*int32)(unsafe.Add(a, uint32(h+56)))
	f = t + i
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if uint32(g) < uint32(o) {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if uint32(u) < uint32(g) {
		b = c
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n+(g-o)<<1))))
	if p == 65534 {
		b = c
		goto a
	}
	b = p | 131072
a:
	return b
}
func Fn6468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, q, r, i, d, j, e, k, s, l, c, t, f, n, g, o int32
	var u, p, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = *(*int32)(unsafe.Add(a, uint32(h+44)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = r << 3
	d = q + i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if uint32(e) < uint32(k) {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if uint32(s) < uint32(e) {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j+(e-k)<<1))))
	if l != 65534 {
		b = l
		goto a
	}
b:
	c = 65535
	t = *(*int32)(unsafe.Add(a, uint32(h+56)))
	f = t + i
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if uint32(g) < uint32(o) {
		b = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if uint32(u) < uint32(g) {
		b = c
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n+(g-o)<<1))))
	if p == 65534 {
		b = c
		goto a
	}
	b = p | 131072
a:
	return b
}
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	p = Fn2626(m, d, 20199196)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4135(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(b)))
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
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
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
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if n == 0 {
		goto h
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		c = o
		goto a
	}
h:
	c = 0
a:
	return c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto c
}
func Fn6512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, K, L, i, N, e, r, O, P, s, j, Q, k, l, R int32
	var f, S, T, g, n, t, U, u, V, W, X, v, w, c, x, o int32
	var y, z, Y, Z, A, B, b, C, aa, p, D, h, ab, E, F, G int32
	var H, I, ac, J, ad int32
	_ = W
	d = 0
	q = 16961506
	if l1 == d {
		e = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K != 20156548 {
		e = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if L == 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if i != 0 {
		goto h
	}
	r = base.B2i32(i == q)
i:
	if r == 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, P, 16947425)
		a = m.M
		return O
	}
	s = 16961506
	j = 16800297
	if l1 == 0 {
		f = j
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 20156548 {
		f = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k == 0 {
		f = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l == 0 {
		goto j
	}
	R = Fn12678(m, s, l)
	a = m.M
	if R != 0 {
		goto c
	}
	g = k
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if t == 0 {
		goto e
	}
	U = m.T0[t].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if U == 0 {
		goto e
	}
	return 0
a:
	r = e
	goto i
h:
	N = Fn12678(m, i, q)
	a = m.M
	e = base.B2i32(N == 0)
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 20199196 {
		goto f
	}
	V = Fn2626(m, u, 20199196)
	a = m.M
	if V != 0 {
		goto f
	}
	W = Fn4135(m)
	a = m.M
	v = 0
k:
	w = 16
	c = *(*int32)(unsafe.Add(a, uint32(v+w)))
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(c+84)))
	y = *(*int32)(unsafe.Add(a, uint32(c+w)))
	if o&4 == x {
		B = y
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Y = *(*int32)(unsafe.Add(a, uint32(z+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = Y + Z
	B = y + A<<2 + (A+3)&-4 + 4
l:
	b = Fn4220(m, B, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != x))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
m:
	Fn2196(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aa&4 == 0 {
		goto g
	}
	Fn1892(m, b, c)
	a = m.M
g:
	if b != 0 {
		goto n
	}
	return 0
b:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, T, f)
	a = m.M
	g = S
	goto d
c:
	f = 16923073
	goto b
j:
	if s == l {
		g = k
		goto d
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	h = b + -8
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab == 0 {
		goto p
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = X
	goto k
q:
	return b
p:
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	I = b + -4
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | ac&3
	J = E + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	goto q
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, d, b, g, e, h, o, i, p, j, k, q, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	d = n + l2
a:
	b = 0
	g = Fn4243(m, l1, l2, b, l3, 20461976, 1, 2, b, b, c+8)
	a = m.M
	if g == b {
		f = b
		goto b
	}
	e = g
	h = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 1 {
		k = 0
		goto e
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = Fn2162(m, p)
	a = m.M
	if j < i {
		f = i
		goto b
	}
	k = j
e:
	q = Fn6528(m, l0, o, k)
	a = m.M
	f = q
b:
	m.G0 = c + 16
	return f
c:
	if l1 == 0 {
		d = l2
		goto a
	}
	if 2 <= uint32(l2+-1) {
		d = l2
		goto a
	}
	e = l1
	h = l2
	goto d
}
func Fn6617(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, i, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	h = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	k = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = n
			if n != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6618(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, h, d, i, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	h = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	k = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = n
			if n != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn6627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, p, q, r, s, t, e, u, f, c, h, i, v, k int32
	var w, x, l, y, n, j, z int32
	var d int64
	_ = v
	g = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	p = Fn515(m, l1, b, g)
	a = m.M
	if p != 0 {
		j = g
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if q == 4 {
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			e = *(*int32)(unsafe.Add(a, uint32(t)))
			Fn514(m, b)
			a = m.M
			u = m.G0
			f = 16
			c = u - f
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32(e) >> 24)
			h = 255
			*(*int32)(unsafe.Add(a, uint32(c))) = e & h
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32(e)>>(uint(f)%32)) & h
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(e)>>8) & h
			i = 20541376
			v = Fn12656(m, i, f, 16957894, c)
			a = m.M
			m.G0 = c + f
			k = Fn12684(m, i)
			a = m.M
			if -1 < k {
				l = 0
				y = Fn3049(m, i, k, 1, l, l)
				a = m.M
				n = y
			} else {
				w = 0
				x = *(*int32)(unsafe.Add(a, _consts[9]))
				Fn4115(m, x, 16901505)
				a = m.M
				n = w
			}
			j = n
		} else {
			r = 0
			s = *(*int32)(unsafe.Add(a, _consts[105]))
			Fn4115(m, s, 16963791)
			a = m.M
			Fn514(m, b)
			a = m.M
			j = r
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
	} else {
		Fn514(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return j
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, E, j, F, g, o, G, H, e, d, p, q, I, b, r, J int32
	var K, L, N, c, s, t, u, v, w, O, P, Q, h, k, x, y int32
	var f, z, A, i, B, C, D, l int32
	n = 0
	E = m.G0
	j = E - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l4
	F = m.G0
	g = F - 48
	m.G0 = g
	o = g + 12
	Fn2993(m, o)
	a = m.M
	G = Fn3064(m, o, l3, l4)
	a = m.M
	if -1 < G {
		H = Fn3010(m, g+12)
		a = m.M
		e = H
	} else {
		Fn2997(m, g+12)
		a = m.M
		e = 0
	}
	m.G0 = g + 48
	if e == 0 {
		l = n
	} else {
		d = Fn861(m, l2, e)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			if q != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
		if d == 0 {
			l = n
		} else {
			I = m.G0
			b = I - 16
			m.G0 = b
			r = 4
			J = *(*int32)(unsafe.Add(a, uint32(l1+r)))
			K = Fn2662(m, J, 20465120)
			a = m.M
			L = *(*int32)(unsafe.Add(a, uint32(K+12)))
			N = *(*int32)(unsafe.Add(a, uint32(L+r)))
			c = Fn4219(m, N)
			a = m.M
			if c != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < s {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
				}
				*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
				if d == 0 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < t {
					} else {
						*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
					}
				}
				*(*int32)(unsafe.Add(a, uint32(c+12))) = d
				Fn4214(m, c)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
				v = *(*int32)(unsafe.Add(a, uint32(l1+76)))
				if v != 0 {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(b))) = u
					P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					Q = Fn872(m, 20286888, b, -2147483646, P)
					a = m.M
					h = Q
				} else {
					w = 0
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(b))) = u
					O = Fn872(m, 20286888, b, -2147483645, w)
					a = m.M
					h = O
				}
				if h != 0 {
					k = 0
					x = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < x {
						f = k
					} else {
						y = x + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = y
						if y != 0 {
							f = k
						} else {
							Fn2143(m, h)
							a = m.M
							f = k
						}
					}
				} else {
					f = -1
				}
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < z {
					i = f
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = A
					if A != 0 {
						i = f
					} else {
						Fn2143(m, c)
						a = m.M
						i = f
					}
				}
			} else {
				i = -1
			}
			m.G0 = b + 16
			B = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < B {
			} else {
				C = B + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = C
				if C != 0 {
				} else {
					Fn2143(m, d)
					a = m.M
				}
			}
			if i == -1 {
				D = 0
			} else {
				D = 20199788
			}
			l = D
		}
	}
	m.G0 = j + 16
	return l
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, d, e, b, f, g, h, n, i, o, p, q, r, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	if l4 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	e = l
a:
	b = 0
	f = Fn4243(m, l2, l3, b, l4, 20468040, b, b, b, b, c+4)
	a = m.M
	if f == b {
		j = b
		goto c
	}
	g = f
	h = e
d:
	if l3 == 0-h {
		i = 20199788
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	i = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = *(*int32)(unsafe.Add(a, uint32(p+52)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	r = Fn858(m, q, c+8, 2, 0)
	a = m.M
	j = r
c:
	m.G0 = c + 16
	return j
b:
	d = 0
	if l2 == d {
		e = d
		goto a
	}
	if l3 == 0 {
		g = l2
		h = d
		goto d
	}
	e = d
	goto a
}
func Fn6791(m *base.Module, l0 int32) {
	a := m.M
	var n, o, d, b, p, f, q, r, g, h, i, s, t, u, v, w int32
	var x, y, z, A, e, c, B, j int32
	var k, C, l int64
	_, _ = p, B
c:
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	k = *(*int64)(unsafe.Add(a, _consts[107]))
	if 0 <= k {
		goto d
	}
	l = -1
e:
	o = Fn4594(m, n, l, 0)
	a = m.M
	if o != 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[106]))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.B2i32(b == 1)
	if b == 1 {
		goto g
	}
	f = b
h:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	if b == 1 {
		goto a
	}
	Fn4610(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = base.B2i32(c == 1)
	if c == 1 {
		goto i
	}
	j = c
j:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(j)
	if c == 1 {
		goto k
	}
	Fn4610(m, e)
	a = m.M
k:
	return
l:
	Fn12371(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto a
f:
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto n
	}
	i = h
b:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = s
	t = Fn12335(m, q, r, i)
	a = m.M
	if -1 < t {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[112]))
	if u == 27 {
		goto b
	}
o:
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	y = Fn5146(m, v, w, 0, x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[115]))
	if z != 0 {
		goto l
	}
	if y != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	if A != 0 {
		goto c
	}
	goto m
d:
	C = Fn4869(m, k)
	a = m.M
	l = C
	goto e
g:
	f = 0
	goto h
n:
	i = g
	goto b
i:
	j = 0
	goto j
}
func Fn6857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, n, b, o, p, q, c, i, d, r, s, e, t, j, u int32
	var k, f, v, w, g int32
	_, _ = s, w
	l = m.G0
	h = l - 32
	m.G0 = h
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn1652(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		c = o
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, q, 16791302)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		e = 0
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		j = *(*int32)(unsafe.Add(a, uint32(t+88)))
		if j == e {
			k = e
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(j+4)))
			k = u
		}
		if k != 0 {
			g = e
		} else {
			*(*int32)(unsafe.Add(a, _consts[112])) = 28
			f = 0
			v = *(*int32)(unsafe.Add(a, _consts[105]))
			w = Fn4138(m, v, f, f)
			a = m.M
			g = f
		}
	} else {
		if c&-5 != 0 {
			i = 28
		} else {
			i = 58
		}
		*(*int32)(unsafe.Add(a, _consts[112])) = i
		d = 0
		r = *(*int32)(unsafe.Add(a, _consts[105]))
		s = Fn4138(m, r, d, d)
		a = m.M
		g = d
	}
	m.G0 = h + 32
	return g
}
func Fn6862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, S, b, q, r, A, B, c, T, U, V, e, W, X, Y, Z int32
	var C, aa, ab, ac, ad, ae, af, j, D, E, d, ag, ah, F, ai, G int32
	var H, s, f, I, aj, ak, J, t, al, am, g, K, u, an, v, k int32
	var L, h, i, w, ao, ap, l, x, N, O, n, P, y, aq, ar, o int32
	var p, Q, R int32
	_ = ar
	z = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	q = b + 12
	if l1 != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	if B != 0 {
		goto f
	}
	Fn2143(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	f = 1
a:
	if f == 0 {
		o = z
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aj = 0
	ak = m.G0
	J = 16
	t = ak - J
	m.G0 = t
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	am = Fn5017(m, al, 16786452, 17038851, b)
	a = m.M
	m.G0 = t + J
	if am < 0 {
		o = aj
		goto b
	}
	g = I + 16
	K = Fn12677(m, g, 61)
	a = m.M
	if K == g {
		goto k
	}
	u = K - g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+u))))
	if an == 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, _consts[112])) = 28
	P = -1
m:
	if P != 0 {
		goto n
	}
	o = 20199788
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto c
	}
	Fn2143(m, p)
	a = m.M
c:
	m.G0 = b + 16
	return o
j:
	c = Fn6805(m, l1)
	a = m.M
	if c == 0 {
		f = 0
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&8 == 0 {
		goto o
	}
	d = c
p:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ah = Fn12684(m, d+16)
	a = m.M
	if ag == ah {
		goto q
	}
	F = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ai, 16913726)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		s = F
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		s = F
		goto d
	}
	Fn2143(m, d)
	a = m.M
	f = 0
	goto a
o:
	V = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	if W == V {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	Z = Fn3091(m, c, X, Y)
	a = m.M
	j = Z
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
h:
	if j != 0 {
		d = j
		goto p
	}
	f = 0
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	if C != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
		ab = Fn3092(m, c, C, aa)
		a = m.M
		j = ab
		goto g
	}
	ac = Fn4788(m, e)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(ac+76)))
	ae = Fn3093(m, ad)
	a = m.M
	af = Fn3089(m, c, ae, 0)
	a = m.M
	j = af
	goto g
d:
	f = s
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	s = 131072
	goto d
n:
	y = 0
	aq = *(*int32)(unsafe.Add(a, _consts[105]))
	ar = Fn4138(m, aq, y, y)
	a = m.M
	o = y
	goto b
l:
	Fn12407(m)
	a = m.M
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	if k == v {
		n = v
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if L == 0 {
		n = v
		goto e
	}
	h = k
	i = L
	w = k
s:
	ao = Fn12686(m, g, i, u)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+u))))
	if ap != 61 {
		goto i
	}
	Fn12454(m, i, 0)
	a = m.M
	l = h
t:
	x = w + 4
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N != 0 {
		h = l
		i = N
		w = x
		goto s
	}
	O = 0
	if x == l {
		n = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = O
e:
	P = n
	goto m
i:
	if w == h {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
u:
	l = h + 4
	goto t
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, H, e, I, o, p, q, r, J, i, j, s, K, f int32
	var t, u, L, v, d, w, x, k, N, y, O, z, P, Q, A, b int32
	var l, R, S, B, C, T, g, D, E, h, U, V, W, X, n int32
	c = Fn506(m, l1)
	a = m.M
	if c == 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	Fn4146(m, 16961948, 714)
	a = m.M
c:
	v = -1
l:
	d = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	if d != -1 {
		goto m
	}
j:
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if y == k {
		z = k
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = O
n:
	if z == 0 {
		goto f
	}
	n = k
g:
	return n
o:
	A = 0
	b = Fn742(m, d, A)
	a = m.M
	if b == 0 {
		n = A
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if l == 0 {
		B = b
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if R == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+20)))
	C = S
q:
	T = Fn4900(m, C, d, 1)
	a = m.M
	if T != -1 {
		goto r
	}
	if b == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if g == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto a
	}
	Fn2143(m, g)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	if U != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))) = b
t:
	return 0
f:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, Q, 16909909)
	a = m.M
	return P
m:
	if -1 < d {
		goto o
	}
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&1 == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, H, 16952475)
		a = m.M
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(e)) {
		I = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = I * (1 - e&3)
		goto d
	}
	o = 3
	p = int32(uint32(e) >> (uint(o) % 32))
	q = e & o
	r = p<<2 + c
	J = *(*int32)(unsafe.Add(a, uint32(r+8)))
	i = J
	j = r + 4
	s = p + -1
u:
	if 3 < uint32(i) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	f = K | i<<30
	t = s + -1
	if 0 < t {
		i = f
		j = j + -4
		s = t
		goto u
	}
	if f < 0 {
		goto v
	}
	d = f * (1 - q)
	goto d
b:
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, L, 16803312)
	a = m.M
	goto c
v:
	if uint32(q) < 2 {
		goto b
	}
	u = -2147483648
	if f == u {
		v = u
		goto l
	}
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(b+260)))
	X = Fn743(m, b, W)
	a = m.M
	n = X
	goto g
h:
	C = B
	goto q
p:
	B = l + 16
	goto h
i:
	goto t
s:
	Fn2364(m, b)
	a = m.M
	goto i
}
func Fn6899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, i, G, f, j, d, n, o, p, k, H, q, l, g, r, b int32
	var I, J, K, L, N, c, s, O, t, u, v, w, x, y, z, A int32
	var e, B, P, C, Q, D, E, h int32
	F = m.G0
	i = F - 16
	m.G0 = i
	if l4 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j = G
d:
	d = 0
	n = Fn4243(m, l2, l3, d, l4, 20474472, d, d, d, d, i+12)
	a = m.M
	if n == d {
		h = d
		goto c
	}
	o = n
	p = j
i:
	k = 0
	if l3 == k-p {
		l = 1
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn2162(m, H)
	a = m.M
	if q < 0 {
		h = k
		goto c
	}
	l = q
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if g == 0 {
		goto k
	}
	r = 0
	if base.B2i32(l != r)&base.B2i32(g == 7) == r {
		goto l
	}
k:
	b = Fn6905(m, l0, l1, l)
	a = m.M
	if b != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	J = Fn4121(m, I)
	a = m.M
	if J != 0 {
		goto n
	}
	e = -1
a:
	if e != -1 {
		goto o
	}
	B = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if C == B {
		D = B
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Q
p:
	if D != 0 {
		h = k
		goto c
	}
o:
	if e != 0 {
		goto q
	}
	E = 20151784
r:
	h = E
c:
	m.G0 = i + 16
	return h
h:
	f = 0
	if l2 == f {
		j = f
		goto d
	}
	if l3 == 0 {
		o = l2
		p = f
		goto i
	}
	j = f
	goto d
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	e = -1
	goto a
s:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
l:
	if g != 7 {
		goto t
	}
	e = 0
	goto a
m:
	K = Fn2660(m, l1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	c = Fn2166(m, b, N)
	a = m.M
	if c == 0 {
		goto b
	}
	s = Fn1653(m, c)
	a = m.M
	if s != -1 {
		goto u
	}
	O = Fn4116(m)
	a = m.M
	if O != 0 {
		goto s
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	e = base.B2i32(s&61440 == 16384)
	goto a
n:
	Fn4126(m)
	a = m.M
	e = 0
	goto a
t:
	e = base.B2i32(g == 3)
	goto a
q:
	E = 20151768
	goto r
}
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, i, G, f, j, d, n, o, p, k, H, q, l, g, r, b int32
	var I, J, K, L, N, c, s, O, t, u, v, w, x, y, z, A int32
	var e, B, P, C, Q, D, E, h int32
	F = m.G0
	i = F - 16
	m.G0 = i
	if l4 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j = G
d:
	d = 0
	n = Fn4243(m, l2, l3, d, l4, 20474544, d, d, d, d, i+12)
	a = m.M
	if n == d {
		h = d
		goto c
	}
	o = n
	p = j
i:
	k = 0
	if l3 == k-p {
		l = 1
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn2162(m, H)
	a = m.M
	if q < 0 {
		h = k
		goto c
	}
	l = q
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if g == 0 {
		goto k
	}
	r = 0
	if base.B2i32(l != r)&base.B2i32(g == 7) == r {
		goto l
	}
k:
	b = Fn6905(m, l0, l1, l)
	a = m.M
	if b != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	J = Fn4121(m, I)
	a = m.M
	if J != 0 {
		goto n
	}
	e = -1
a:
	if e != -1 {
		goto o
	}
	B = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if C == B {
		D = B
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Q
p:
	if D != 0 {
		h = k
		goto c
	}
o:
	if e != 0 {
		goto q
	}
	E = 20151784
r:
	h = E
c:
	m.G0 = i + 16
	return h
h:
	f = 0
	if l2 == f {
		j = f
		goto d
	}
	if l3 == 0 {
		o = l2
		p = f
		goto i
	}
	j = f
	goto d
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	e = -1
	goto a
s:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
l:
	if g != 7 {
		goto t
	}
	e = 0
	goto a
m:
	K = Fn2660(m, l1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	c = Fn2166(m, b, N)
	a = m.M
	if c == 0 {
		goto b
	}
	s = Fn1653(m, c)
	a = m.M
	if s != -1 {
		goto u
	}
	O = Fn4116(m)
	a = m.M
	if O != 0 {
		goto s
	}
u:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	e = base.B2i32(s&61440 == 32768)
	goto a
n:
	Fn4126(m)
	a = m.M
	e = 0
	goto a
t:
	e = base.B2i32(g == 4)
	goto a
q:
	E = 20151768
	goto r
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn4244(m, 16895949, l2, k, k)
	a = m.M
	if C == 0 {
		return 0
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = m.G0
	h = E - 16
	m.G0 = h
	F = Fn1652(m, D, h+12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		c = F
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, H, 16791302)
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
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(d+8)))
	K = Fn4828(m)
	a = m.M
	if K == I {
		goto k
	}
	L = Fn4808(m)
	a = m.M
	if J == L {
		goto l
	}
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4114(m, d, O, 16867280)
	a = m.M
	e = N
a:
	return e
j:
	v = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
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
		Q = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4114(m, d, Q, 16930881)
		a = m.M
		e = P
		goto a
	}
	R = Fn2183(m, b)
	a = m.M
	if R == 0 {
		goto o
	}
	i = 3498
f:
	W = Fn6923(m, d)
	a = m.M
	if W != 0 {
		u = 0
		goto g
	}
	X = Fn4741(m, c, i)
	a = m.M
	if X != 1914 {
		goto p
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[105]))
	aa = Fn4140(m, Z)
	a = m.M
	e = Y
	goto a
b:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4114(m, d, ac, 16800513)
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
	if S != 20190420 {
		goto c
	}
	T = Fn2161(m, b, o, 2)
	a = m.M
	if T == 1 {
		i = 1913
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
	if U != 20190420 {
		goto b
	}
	V = Fn2161(m, b, p, 2)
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
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122]))) = b
	if r != 0 {
		goto r
	}
	t = 20199788
s:
	u = t
	goto g
r:
	t = r
	goto s
n:
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ag = Fn5114(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[121]))
	if base.B2i32(ag == ah) == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, _consts[86]))
	if af == ai {
		goto u
	}
t:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn3051(m, 16867280)
	a = m.M
	if f == aj {
		goto d
	}
	Fn4106(m, j, ak, f)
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
	return 0
u:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn3051(m, 16930881)
	a = m.M
	if g == al {
		goto e
	}
	Fn4106(m, j, am, g)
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
	Fn2143(m, g)
	a = m.M
e:
	return 0
}
func Fn6932(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, g, s, t, u, b, h, l, v, w, x, y, z, i, n int32
	var c, o, A, p, j, q, d, B, k, C, D, E, F, e int32
	_, _ = t, z
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, f)
	a = m.M
	r = Fn8060(m, l0)
	a = m.M
	if f != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if r == 0 {
		goto f
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	t = Fn4138(m, s, g, g)
	a = m.M
	return g
d:
	Fn4780(m, f)
	a = m.M
	goto e
f:
	u = 0
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	h = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l&16 == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v & -17
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3732)))
	if y == w {
		goto c
	}
	z = Fn4206(m, b, -1, 0)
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
	Fn4112(m, b, c)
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
	Fn2143(m, c)
	a = m.M
	d = j
a:
	if d < 0 {
		goto h
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = 20199788
	C = Fn5114(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	if base.B2i32(C == D) == 0 {
		e = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	if B != E {
		e = k
		goto b
	}
	F = Fn6923(m, b)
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
func Fn7110(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, f, u, c, h, v, w, i, j, k, l, x, d, n int32
	var y, z, o, p, A, e, q, B, C, r, g int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if l0 != 20475452 {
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
			Fn2993(m, q)
			a = m.M
			B = Fn3064(m, q, 17038673, p)
			a = m.M
			if -1 < B {
				C = Fn3010(m, e+12)
				a = m.M
				r = C
			} else {
				Fn2997(m, e+12)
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
			Fn2993(m, n)
			a = m.M
			y = Fn3064(m, n, 17038503, l)
			a = m.M
			if -1 < y {
				z = Fn3010(m, d+12)
				a = m.M
				o = z
			} else {
				Fn2997(m, d+12)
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
		Fn2993(m, h)
		a = m.M
		v = Fn3064(m, h, 16959882, b)
		a = m.M
		if -1 < v {
			w = Fn3010(m, c+12)
			a = m.M
			i = w
		} else {
			Fn2997(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		g = i
	}
	m.G0 = b + 48
	return g
}
func Fn7176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, r, g, J, K, L, c, N, O, P, s, Q, l, b, R, h int32
	var S, i, T, t, j, U, n, d, u, v, w, x, o, y, z, A int32
	var p, B, C, V, e, D, W, X, Y, Z, k, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, q, E, ao, F, ap, G, H int32
	var f int32
	_, _ = Q, an
	I = m.G0
	r = 16
	g = I - r
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&r != 0 {
		goto e
	}
	L = m.G0
	c = L - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20199788 {
		goto f
	}
	s = 16921210
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16863535
	Q = Fn4102(m, N, 16849158, c)
	a = m.M
	m.G0 = c + 16
	f = 0
d:
	m.G0 = g + 16
	return f
e:
	l = 0
	b = Fn3113(m, l1, g+12)
	a = m.M
	if b == l {
		f = l
		goto d
	}
	if b&3 == 0 {
		d = b
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 0 {
		goto h
	}
	D = b - b
i:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == W {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, Y, 16868217)
	a = m.M
	f = X
	goto d
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+12)))
	s = P
	goto g
j:
	Z = m.G0
	k = Z - 16
	m.G0 = k
	aa = Fn12678(m, b, 16798100)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = Fn12678(m, b, 16917317)
	a = m.M
	if ab == 0 {
		goto a
	}
	ac = Fn12678(m, b, 16938035)
	a = m.M
	if ac == 0 {
		goto a
	}
	ad = Fn12678(m, b, 16938013)
	a = m.M
	if ad == 0 {
		goto a
	}
	ae = Fn12678(m, b, 16937996)
	a = m.M
	if ae == 0 {
		goto a
	}
	af = Fn12678(m, b, 16938031)
	a = m.M
	if af == 0 {
		goto a
	}
	ag = Fn12678(m, b, 16809078)
	a = m.M
	if ag == 0 {
		goto a
	}
	ah = Fn12678(m, b, 16919915)
	a = m.M
	if ah == 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	al = Fn1822(m, ak, b, ai)
	a = m.M
	q = al
k:
	m.G0 = k + 16
	if q != -1 {
		goto l
	}
	E = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if F == E {
		G = E
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ap
m:
	if G != 0 {
		f = l
		goto d
	}
l:
	if q != 0 {
		goto n
	}
	H = 20151784
o:
	f = H
	goto d
c:
	D = e - b
	goto i
b:
	u = d + -5
	v = d + -4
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if V != 0 {
		A = C
		p = p + B
		goto q
	}
	e = C
	goto c
h:
	h = b + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 0 {
		e = h
		goto c
	}
	i = b + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		e = i
		goto c
	}
	t = 3
	j = b + t
	if j&t == 0 {
		d = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		e = j
		goto c
	}
	n = b + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	d = n
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn4102(m, am, 17047720, k)
	a = m.M
	q = -1
	goto k
n:
	H = 20151768
	goto o
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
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
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	b = 0
a:
	return b
}
func Fn7227(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 20199788
}
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, e, b, g, f, r, s, c, t, u, v, h, i, w, j, x int32
	var k, y, z, d, A, B, C, l, n, D, o, E, p, F, G, H int32
	q = m.G0
	e = q - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l4 != 0 {
		goto b
	}
	if uint32(l3+-1) < 2 {
		f = l2
		goto d
	}
b:
	b = 0
	g = Fn4243(m, l2, l3, b, l4, 20484284, 1, 2, b, b, e+8)
	a = m.M
	if g == b {
		goto a
	}
	f = g
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = m.G0
	c = s - 16
	m.G0 = c
	t = Fn1652(m, r, c+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		h = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, v, 16791302)
	a = m.M
	h = -1
e:
	m.G0 = c + 16
	if h != -1 {
		goto f
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if j == i {
		k = i
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = x
g:
	if k != 0 {
		goto a
	}
f:
	if l3 < 2 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	z = m.G0
	d = z - 16
	m.G0 = d
	A = Fn1652(m, y, d+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		l = A
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, C, 16791302)
	a = m.M
	l = -1
h:
	m.G0 = d + 16
	if l != -1 {
		goto c
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == n {
		p = n
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
i:
	if p != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	Fn4115(m, H, 16897044)
	a = m.M
a:
	m.G0 = e + 16
	return 0
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, V, d, W, X, w, x, c, y, Y, z, n, Z, A, B, C int32
	var D, aa, E, ab, F, o, ac, g, p, G, H, I, J, ad, ae, q int32
	var af, ag, ah, h, i, ai, aj, e, ak, K, j, r, L, N, s, k int32
	var t, f, O int32
	var al, P, u, Q, am, l, b, R, S, v, T int64
	_, _ = ag, ak
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto g
	}
	Q = 0
h:
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, o)
	a = m.M
	ac = m.G0
	g = ac - 16
	m.G0 = g
	p = Fn12356(m, U, Q, l2&255, g+8)
	a = m.M
	if p == 0 {
		goto i
	}
	if p == 76 {
		goto j
	}
	G = p
k:
	*(*int32)(unsafe.Add(a, _consts[112])) = G
	l = -1
l:
	m.G0 = g + 16
	if o != 0 {
		goto m
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return O
g:
	V = m.G0
	d = V - 16
	m.G0 = d
	if l1 != 0 {
		goto n
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	u = -1
d:
	m.G0 = d + 16
	D = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if E == D {
		F = D
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ab
o:
	if F != 0 {
		O = 0
		goto c
	}
	Q = u
	goto h
n:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+84)))
	w = X & 16777216
	if w != 0 {
		c = l1
		goto e
	}
	x = Fn506(m, l1)
	a = m.M
	if x != 0 {
		c = x
		goto e
	}
	u = -1
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(y) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(Y * (1 - y&3))
	A = 0
q:
	if w != 0 {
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
	Fn2143(m, c)
	a = m.M
b:
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if A != 0 {
		goto r
	}
	P = al
s:
	u = P
	goto d
p:
	z = 8
	n = 1
	Z = Fn1663(m, c, d+z, z, n, n, n)
	a = m.M
	A = int32(uint32(Z) >> 31)
	goto q
r:
	P = -1
	goto s
i:
	am = *(*int64)(unsafe.Add(a, uint32(g)+8))
	l = am
	goto l
j:
	G = 70
	goto k
t:
	H = l0 + 12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I&32 == 0 {
		goto u
	}
	if -1 < l {
		goto v
	}
	J = 0
w:
	ad = I&207 | J
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
u:
	if -1 < l {
		b = l
		goto f
	}
	if l3 == 0 {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	if ae == 70 {
		b = 0
		goto f
	}
x:
	q = 0
	af = *(*int32)(unsafe.Add(a, _consts[105]))
	ag = Fn4138(m, af, q, q)
	a = m.M
	return q
m:
	Fn4780(m, o)
	a = m.M
	goto t
v:
	J = 16
	goto w
f:
	if 1029 < uint64(b+5) {
		goto y
	}
	f = base.I32_wrap_i64(b)<<4 + 20253584
a:
	O = f
	goto c
y:
	if 2147483646 < uint64(b+1073741823) {
		goto z
	}
	ah = 0
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if i == ah {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = aj + -1
	Fn2196(m, i)
	a = m.M
	j = i
B:
	r = base.I32_wrap_i64(b)
	L = r >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = r ^ L - L
	N = 8
	*(*int32)(unsafe.Add(a, uint32(j+N))) = int32(uint32(r)>>30)&2 | N
	f = j
	goto a
z:
	R = b >> 63
	S = b ^ R - R
	if uint64(S) < 1152921504606846976 {
		goto C
	}
	s = 3
D:
	k = Fn1645(m, s)
	a = m.M
	if k != 0 {
		goto E
	}
	f = 0
	goto a
A:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		ak = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = K + 1
F:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto B
E:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = s<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	t = k + 12
	v = S
G:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(v) & 1073741823
	T = int64(uint64(v) >> 30)
	if T != 0 {
		t = t + 4
		v = T
		goto G
	}
	f = k
	goto a
C:
	s = 2
	goto D
}
func Fn7354(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, z, A, b, B, g, C, D, E, F, G, c, p, H, q int32
	var e, k, d, I, J, r, l, n, s, t, K, o, u, v, w, x int32
	var L, h, y, i int32
	j = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, A, 17016575)
		a = m.M
		return z
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b < 2 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if B < 1 {
		goto g
	}
f:
	g = f + 16
	if -1 < b {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, D, 16908936)
	a = m.M
	d = C
a:
	return d
g:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if b == I {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 1 {
		goto i
	}
	r = 0
	l = Fn739(m, r, b)
	a = m.M
	if l != 0 {
		goto j
	}
	w = -1
k:
	if 0 <= w {
		goto b
	}
	i = r
c:
	return i
h:
	if g == 0 {
		goto l
	}
	if b == 1 {
		E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		d = E*24 + 20270004
		goto a
	}
l:
	if b == 0 {
		d = 20269984
		goto a
	}
	if !(uint32(b) < 2147483631) {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, G, 16930143)
		a = m.M
		d = F
		goto a
	}
	c = Fn2371(m, b+17)
	a = m.M
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = p + 1
n:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(H)
	e = c
o:
	if g == 0 {
		k = e
		goto d
	}
	if b == 0 {
		k = e
		goto d
	}
	base.MemoryCopy(m, e+16, g, b)
	d = e
	goto a
d:
	d = k
	goto a
m:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		e = q
		goto o
	}
	k = 0
	goto d
b:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	i = h
	goto c
i:
	x = 0
	L = Fn778(m, j, b)
	a = m.M
	if L < x {
		i = x
		goto c
	}
	goto b
j:
	n = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if s == 0 {
		goto p
	}
	t = 16
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, l+t, K+t, s)
p:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		goto e
	}
	Fn2143(m, o)
	a = m.M
e:
	w = 0
	goto k
}
func Fn7419(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 8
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, d, b, g, e, h, o, i, p, j, k, q, f int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	d = n + l2
a:
	b = 0
	g = Fn4243(m, l1, l2, b, l3, 20489560, 1, 2, b, b, c+8)
	a = m.M
	if g == b {
		f = b
		goto b
	}
	e = g
	h = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 1 {
		k = 0
		goto e
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = Fn2162(m, p)
	a = m.M
	if j < i {
		f = i
		goto b
	}
	k = j
e:
	q = Fn7434(m, l0, o, k)
	a = m.M
	f = q
b:
	m.G0 = c + 16
	return f
c:
	if l1 == 0 {
		d = l2
		goto a
	}
	if 2 <= uint32(l2+-1) {
		d = l2
		goto a
	}
	e = l1
	h = l2
	goto d
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	b = 0
a:
	return b
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	b = 0
a:
	return b
}
func Fn7550(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7560(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7564(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2143(m, c)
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7574(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7578(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7582(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7618(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7620(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, n, o, b, p, h, i, j, c, q, r, s, f, k, l int32
	var d int32
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+112)))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == e {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p != 20217248 {
		goto c
	}
	c = b
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	f = Fn859(m, s, q, c, r)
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
	Fn2143(m, c)
	a = m.M
	d = f
a:
	return d
c:
	h = Fn569(m, b)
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
	if h == 0 {
		d = e
		goto a
	}
	c = h
	goto d
}
func Fn7622(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, q, r int32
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
		v = *(*int32)(unsafe.Add(a, _consts[14]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn7640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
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
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	b = 0
a:
	return b
}
func Fn7659(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7697(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 12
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn4244(m, 16891443, l2, y, 1)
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
	b = e<<4 + 20253584
b:
	if b == 0 {
		i = j
		goto a
	}
	if 1029 < uint32(d+5) {
		goto m
	}
	c = d<<4 + 20253584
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
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return i
j:
	ao = Fn558(m, k)
	a = m.M
	if ao == 0 {
		goto o
	}
	ap = Fn504(m, k, 0)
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
	av = Fn4116(m)
	a = m.M
	if av != 0 {
		A = J
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, _consts[67]))
	Fn4115(m, aw, 16874696)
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
	z = Fn1800(m, I, k)
	a = m.M
	if z == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if as&1 == 0 {
		goto d
	}
	at = Fn1655(m, z)
	a = m.M
	o = at
	goto p
l:
	if 2147483646 < uint32(e+1073741823) {
		goto q
	}
	ax = 0
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	if q == ax {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20]))) = az + -1
	Fn2196(m, q)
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
	g = Fn2371(m, 20)
	a = m.M
	if g != 0 {
		goto t
	}
	aB = Fn4136(m)
	a = m.M
	b = 0
	goto b
r:
	l = Fn2371(m, 16)
	a = m.M
	if l == 0 {
		aA = Fn4136(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20190420
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = L + 1
u:
	Fn2196(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	r = l
	goto s
t:
	P = e >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = Q + 1
v:
	Fn2196(m, g)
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
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	if w == aH {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126]))) = aJ + -1
	Fn2196(m, w)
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
	af = *(*int32)(unsafe.Add(a, _consts[14]))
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
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if t == aC {
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = aE + -1
	Fn2196(m, t)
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
	h = Fn2371(m, 20)
	a = m.M
	if h != 0 {
		goto E
	}
	aG = Fn4136(m)
	a = m.M
	c = 0
	goto c
C:
	n = Fn2371(m, 16)
	a = m.M
	if n == 0 {
		aF = Fn4136(m)
		a = m.M
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20190420
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = S + 1
F:
	Fn2196(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	u = n
	goto D
E:
	V = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	W = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = W + 1
G:
	Fn2196(m, h)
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
	aa = Fn4221(m, 20217248, 2)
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
	Fn2143(m, b)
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
	Fn2143(m, c)
	a = m.M
	x = G
	goto e
}
func Fn7789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn7800(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = Fn1652(m, l1, f+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ab == 0 {
		o = aa
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ac, 16791302)
	a = m.M
	o = -1
f:
	m.G0 = f + 16
	if o != -1 {
		goto c
	}
	y = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	C = Fn12691(m, B, 46)
	a = m.M
	if C != 0 {
		goto h
	}
	D = B
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	ai = Fn4102(m, ag, 16858823, b)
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
	F = Fn12341(m, ak, 1, g+8)
	a = m.M
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = F
	H = -1
k:
	m.G0 = g + 16
	if H == 0 {
		goto l
	}
	q = 0
	al = *(*int32)(unsafe.Add(a, _consts[105]))
	am = Fn4138(m, al, q, q)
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
	Fn4115(m, an, 16803517)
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
	e = base.I32_wrap_i64(c)<<4 + 20253584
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
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	if i == ao {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = aq + -1
	Fn2196(m, i)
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
	k = Fn1645(m, t)
	a = m.M
	if k != 0 {
		goto x
	}
	e = 0
	goto a
t:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		ar = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	K = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = K + 1
y:
	Fn2196(m, d)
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
func Fn7804(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16925506)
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
	if f != 20199788 {
		goto i
	}
h:
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	v = 1000000000
	O = Fn12341(m, 0, v, g+8)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aj = base.I64_div_u_s(ai, v)
	m.G0 = g + 16
	x = aj
j:
	o = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = o
	t = 8
	aa = m.G0
	j = aa - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	ab = Fn12519(m, j+t, b+t)
	a = m.M
	if ab != 0 {
		u = o
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[112]))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 28
l:
	ad = *(*int32)(unsafe.Add(a, _consts[105]))
	ae = Fn4140(m, ad)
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
	ah = Fn7805(m, ag, b+8)
	a = m.M
	k = ah
c:
	m.G0 = b + 64
	return k
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4229(m, l1, l1+16, K, 16921948, i+12, 0)
	a = m.M
	r = L
	goto g
i:
	n = b + 8
	s = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = Fn558(m, f)
	a = m.M
	if Q == s {
		goto m
	}
	w = Fn1670(m, f)
	a = m.M
	if w != -1 {
		goto n
	}
	R = Fn4116(m)
	a = m.M
	if R == 0 {
		goto e
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = Fn4121(m, T)
	a = m.M
	if U == S {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, V, 16803474)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(n))) = -1
	W = Fn4116(m)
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
	y = Fn1340(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = y
	if base.F64_ne(y, float64(-1)) != 0 {
		goto o
	}
	X = Fn4116(m)
	a = m.M
	if X != 0 {
		h = -1
		goto a
	}
o:
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(z, z) == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, Y, 17028996)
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
	al = Fn12589(m, e, c+8)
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
	Fn4115(m, Z, 16803474)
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
	A = Fn12594(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, A)), float64(0.5)) != 0 {
		e = A
		goto b
	}
	B = Fn12594(m, base.F64_mul(d, float64(0.5)))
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
func Fn7806(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16925506)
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
	if f != 20199788 {
		goto i
	}
h:
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	v = 1000000000
	O = Fn12341(m, 0, v, g+8)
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
	*(*int32)(unsafe.Add(a, _consts[112])) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	ab = Fn12522(m, j+t, b+t)
	a = m.M
	if ab != 0 {
		u = o
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[112]))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 28
l:
	ad = *(*int32)(unsafe.Add(a, _consts[105]))
	ae = Fn4140(m, ad)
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
	ah = Fn7805(m, ag, b+8)
	a = m.M
	k = ah
c:
	m.G0 = b + 64
	return k
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4229(m, l1, l1+16, K, 16921977, i+12, 0)
	a = m.M
	r = L
	goto g
i:
	n = b + 8
	s = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = Fn558(m, f)
	a = m.M
	if Q == s {
		goto m
	}
	w = Fn1670(m, f)
	a = m.M
	if w != -1 {
		goto n
	}
	R = Fn4116(m)
	a = m.M
	if R == 0 {
		goto e
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = Fn4121(m, T)
	a = m.M
	if U == S {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, V, 16803474)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(n))) = -1
	W = Fn4116(m)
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
	y = Fn1340(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = y
	if base.F64_ne(y, float64(-1)) != 0 {
		goto o
	}
	X = Fn4116(m)
	a = m.M
	if X != 0 {
		h = -1
		goto a
	}
o:
	z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(z, z) == 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4115(m, Y, 17028996)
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
	al = Fn12589(m, e, c+8)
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
	Fn4115(m, Z, 16803474)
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
	A = Fn12594(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, A)), float64(0.5)) != 0 {
		e = A
		goto b
	}
	B = Fn12594(m, base.F64_mul(d, float64(0.5)))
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
func Fn7854(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, d, l, n int32
	e = l0 + 8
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = n
			if n != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, f, d, j, k, l, g, D, n, c, o, h, p, q, E, F int32
	var r, s, b, t, G, u, v, e, H, w, x, y, z, A, I, B int32
	var J, i int32
	C = m.G0
	f = C - 16
	m.G0 = f
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		l = l1
		goto d
	}
a:
	d = 0
	j = 1
	k = Fn4243(m, l1, l2, d, l3, 20500156, j, j, d, d, f+12)
	a = m.M
	if k == d {
		i = d
		goto b
	}
	l = k
d:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = 16
	c = *(*int32)(unsafe.Add(a, uint32(D+n)))
	o = 0
	h = *(*int32)(unsafe.Add(a, uint32(c+84)))
	p = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if h&4 == o {
		s = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+444)))
	E = *(*int32)(unsafe.Add(a, uint32(q+16)))
	F = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = E + F
	s = p + r<<2 + (r+3)&-4 + 4
e:
	b = Fn4220(m, s, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != o))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
f:
	Fn2196(m, b)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if G&4 == 0 {
		goto c
	}
	Fn1892(m, b, c)
	a = m.M
c:
	if b != 0 {
		goto g
	}
	i = 0
b:
	m.G0 = f + 16
	return i
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
h:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	e = b + -8
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == v {
		goto i
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = b
	goto b
i:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	A = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | I&3
	B = w + 3824
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	goto j
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn7885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, f, g, h, p, i, j, q, k, c, r, s, d, l, t int32
	var e, u, v, n int32
	o = m.G0
	b = o - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	i = *(*int32)(unsafe.Add(a, uint32(p+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if j != -1 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		d = 16
		l = b + d
		t = m.G0
		e = t - d
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
		u = *(*int32)(unsafe.Add(a, _consts[3]))
		v = Fn867(m, u, h, 16889582, l)
		a = m.M
		m.G0 = e + d
		n = v
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20199788
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		q = m.G0
		k = 16
		c = q - k
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = Fn867(m, r, h, 16891803, b)
		a = m.M
		m.G0 = c + k
		n = s
	}
	m.G0 = b + 32
	return n
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, E, l, d, F, e, n, G, H, I, J, K, L, o, p, c int32
	var q, h, r, s, N, O, t, u, b, v, P, i, w, j, x, f int32
	var Q, y, z, A, B, C, R, D, S, k int32
	g = 0
	E = m.G0
	l = 16
	d = E - l
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	F = m.G0
	e = F - l
	m.G0 = e
	if l1 == g {
		goto a
	}
	n = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&n == 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if J&536870912 == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4234(m, l1+16, K, l2, 0, 16988663, 20501304, e+12)
	a = m.M
	o = L
e:
	m.G0 = e + 16
	if o == 0 {
		k = g
		goto b
	}
	p = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	q = 0
	h = *(*int32)(unsafe.Add(a, uint32(c+84)))
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if h&p == q {
		u = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+444)))
	N = *(*int32)(unsafe.Add(a, uint32(s+16)))
	O = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = N + O
	u = r + t<<2 + (t+3)&-4 + 4
f:
	b = Fn4220(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
g:
	Fn2196(m, b)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if P&4 == 0 {
		goto c
	}
	Fn1892(m, b, c)
	a = m.M
c:
	if b == 0 {
		k = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	f = b + -8
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		goto j
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	return k
a:
	Fn4146(m, 16962332, 1435)
	a = m.M
	o = 0
	goto e
k:
	k = b
	goto b
j:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	C = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | R&3
	D = y + 3824
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	goto k
}
func Fn7897(m *base.Module, l0 int32) {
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20502084, i, i, b, b, g+12)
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
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16791302)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	f = y & 1
a:
	if f != 0 {
		goto g
	}
	q = 20151784
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = 20151768
	goto h
}
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, g, b, i, j, k, t, u, c, v, w, x, d, l, n, y int32
	var z, o, e, A, p, B, q, f, r, h int32
	s = m.G0
	g = s - 16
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
	j = Fn4243(m, l1, l2, b, l3, 20502156, i, i, b, b, g+12)
	a = m.M
	if j == b {
		h = b
		goto c
	}
	k = j
d:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = m.G0
	c = u - 16
	m.G0 = c
	v = Fn1652(m, t, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = v
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, x, 16791302)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if y == 0 {
		f = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	o = 1
	f = int32(uint32(z)>>(uint(o)%32)) & o
a:
	if f != 0 {
		goto g
	}
	r = 20151784
h:
	h = r
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if p == e {
		q = e
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = B
i:
	if q != 0 {
		h = e
		goto c
	}
	f = e
	goto a
g:
	r = 20151768
	goto h
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20502228, i, i, b, b, g+12)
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
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16791302)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	f = int32(uint32(y)>>2) & 1
a:
	if f != 0 {
		goto g
	}
	q = 20151784
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = 20151768
	goto h
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20502300, i, i, b, b, g+12)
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
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16791302)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	f = int32(uint32(y)>>3) & 1
a:
	if f != 0 {
		goto g
	}
	q = 20151784
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = 20151768
	goto h
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20502372, i, i, b, b, g+12)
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
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16791302)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	f = int32(uint32(y)>>4) & 1
a:
	if f != 0 {
		goto g
	}
	q = 20151784
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = 20151768
	goto h
}
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20502444, i, i, b, b, g+12)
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
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		d = u
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, w, 16791302)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	f = int32(uint32(y)>>5) & 1
a:
	if f != 0 {
		goto g
	}
	q = 20151784
h:
	h = q
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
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
	q = 20151768
	goto h
}
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, c, i, j, k, r, s, e, t, u, v, b, l, w, f int32
	var x, n, y, o, d, p, h int32
	q = m.G0
	g = q - 16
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
	c = 0
	i = 1
	j = Fn4243(m, l1, l2, c, l3, 20502516, i, i, c, c, g+12)
	a = m.M
	if j == c {
		h = c
		goto c
	}
	k = j
d:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = m.G0
	e = s - 16
	m.G0 = e
	t = Fn1652(m, r, e+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		b = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, v, 16791302)
	a = m.M
	b = -1
e:
	m.G0 = e + 16
	if b == -1 {
		goto f
	}
	l = 0
	if 266 < uint32(b) {
		d = l
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[127]))))
	if w == 0 {
		d = l
		goto a
	}
	if b&510 == 264 {
		d = 1
		goto a
	}
	d = base.B2i32(b == 263)
a:
	if d != 0 {
		goto g
	}
	p = 20151784
h:
	h = p
c:
	m.G0 = g + 16
	return h
f:
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if n == f {
		o = f
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = y
i:
	if o != 0 {
		h = f
		goto c
	}
	d = f
	goto a
g:
	p = 20151768
	goto h
}
func Fn7927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, d, e, D, E, l, b, n, o, p, F, q, r, s, t int32
	var u, h, v, G, w, H, c, i, x, f, y, z, A, B, C, j int32
	g = 4
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if e == k {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = E + -1
	Fn2196(m, e)
	a = m.M
	b = e
e:
	n = Fn2362(m, g, 4)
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
	Fn2143(m, b)
	a = m.M
b:
	F = Fn4136(m)
	a = m.M
	q = F
g:
	c = q
h:
	if c == 0 {
		return 0
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	if x == i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if y == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = y
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	if z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = z
	A = *(*int32)(unsafe.Add(a, _consts[131]))
	if A == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = A
	j = c
c:
	return j
f:
	r = *(*int32)(unsafe.Add(a, _consts[14]))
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
	l = Fn4219(m, 20188816)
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
	Fn2143(m, c)
	a = m.M
	return 0
}
func Fn7931(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = b + 4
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	k = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = n
			if n != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7932(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, d, i, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = b + 4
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	k = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = n
			if n != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn8042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, b, o, c, h, p, q, r, s, t, u, i, v, d, w int32
	var j, e, x, y, k, z, A, B, C, l, f int32
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G0
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	h = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&h != 0 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, s, 16925506)
	a = m.M
	i = r
d:
	m.G0 = c + 16
	if i != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = b + 16
	return f
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn3073(m, v, b+8)
	a = m.M
	if d != 0 {
		goto f
	}
	f = 0
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = Fn4229(m, l1, l1+16, t, 16972231, c+12, 0)
	a = m.M
	i = u
	goto d
f:
	w = m.G0
	j = 16
	e = w - j
	m.G0 = e
	x = Fn5249(m, d, -1, e+12)
	a = m.M
	m.G0 = e + j
	y = Fn5244(m, x, b+4)
	a = m.M
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto b
	}
	z = Fn3046(m, k, -1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2360(m, A)
	a = m.M
	l = z
g:
	Fn2364(m, d)
	a = m.M
	f = l
	goto a
b:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn4115(m, C, 16913830)
	a = m.M
	l = B
	goto g
}
func Fn8049(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, x, 16925506)
	a = m.M
	l = w
d:
	m.G0 = d + 16
	if l == 0 {
		f = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = Fn3073(m, A, b+152)
	a = m.M
	if g == 0 {
		f = j
		goto a
	}
	n = 20151784
	h = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	C = Fn5225(m, g, e+12, h, h, 1, h, 2)
	a = m.M
	if C != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, _consts[112])) = 28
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
	q = 20151784
i:
	c = q
b:
	Fn2364(m, g)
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
	z = Fn4229(m, l1, l1+16, y, 16972231, d+12, 0)
	a = m.M
	l = z
	goto d
f:
	D = Fn12423(m, i, b+8)
	a = m.M
	Fn2360(m, i)
	a = m.M
	o = D
	goto g
h:
	q = 20151768
	goto i
}
func Fn8122(m *base.Module, l0 int32, l1 int32) {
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
func Fn8344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, h, k, e, l, n, f, o int32
	var g, d int64
	var i float32
	_ = o
	j = m.G0
	b = j - 48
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
	k = *(*int32)(unsafe.Add(a, uint32(c+576)))
	if k == 0 {
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(c+568)))
		d = *(*int64)(unsafe.Add(a, uint32(c+560)))
		if d == 0 {
			i = base.F32_div(base.F32_convert_i64_u(g+22), float32(22))
		} else {
			i = base.F32_div(base.F32_convert_i64_u(g+d), base.F32_convert_i64_u(d))
		}
		*(*int32)(unsafe.Add(a, uint32(b+32))) = l1
		*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(i)
		e = 16
		*(*int64)(unsafe.Add(a, uint32(b+e))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		l = *(*int32)(unsafe.Add(a, _consts[53]))
		n = m.G0
		f = n - e
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
		o = Fn12716(m, l, 16858113, b)
		a = m.M
		m.G0 = f + e
	}
	m.G0 = b + 48
	return
}
func Fn8364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, d, h, i, j, k, g, a, b, e int32
	f = 0
	d = 4477
	switch l1 + -11 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		e = f
		goto b
	case 4:
		a = f
		b = d
		goto a
	case 5:
		goto g
	default:
	case 18:
		goto h
	}
	if l1 != 28 {
		goto c
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if k == 0 {
		e = 59
		goto b
	}
c:
	g = -1
i:
	a = g
	b = 4479
a:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = a
b:
	return e
h:
	g = 2
	goto i
g:
	h = *(*int32)(unsafe.Add(c, uint32(l4+64)))
	i = *(*int32)(unsafe.Add(c, uint32(l4+24)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+h<<1, l3, 19570044)
	c = m.M
	if j == 0 {
		goto c
	}
	a = 3
	b = 4478
	goto a
f:
	a = 56
	b = d
	goto a
d:
	a = 55
	b = d
	goto a
e:
	a = 1
	b = d
	goto a
}
func Fn8596(m *base.Module, l0 int32) {
	a := m.M
	var p, q, d, h, i, r, e, s, t, u, b, f, j, v, k, g int32
	var l, w, x, y, z, A, B, n, C, c, o int32
	_, _, _ = p, r, t
	p = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(h)
	if h == i {
		goto b
	}
	r = 0
	e = *(*int32)(unsafe.Add(a, _consts[133]))
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if e != s {
		goto a
	}
	t = 20516236
	u = m.G0
	b = u - 16
	m.G0 = b
	f = 4
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	k = j << 1
	if uint32(f) < uint32(k) {
		goto c
	}
	g = f
d:
	l = 4
	Fn11411(m, b+f, j, v, g, l, l)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17064835
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 15
	o = 20103944
	Fn9153(m, 0, c+8, o, c+12, o, 20104814, 65, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = l0
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[133])) = e + n
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(A)
	m.G0 = d + 16
	return
c:
	g = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[134])) = g
	*(*int32)(unsafe.Add(a, _consts[135])) = z
	m.G0 = b + 16
	goto a
}
func Fn8639(m *base.Module) int32 {
	a := m.M
	var d, b, j, c, e, f, g, h, k, i int32
	_ = j
	d = Fn12722(m, 4)
	a = m.M
	if d == 0 {
		i = 4
		Fn11116(m, i, i)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 19760824
		b = Fn12722(m, 8)
		a = m.M
		if b == 0 {
			Fn11116(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19760856
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			j = 0
			c = *(*int32)(unsafe.Add(a, _consts[137]))
			if c != 0 {
				e = c
			} else {
				e = b
			}
			*(*int32)(unsafe.Add(a, _consts[137])) = e
			if c != 0 {
				f = *(*int32)(unsafe.Add(a, uint32(b)))
				g = *(*int32)(unsafe.Add(a, uint32(b)+4))
				h = *(*int32)(unsafe.Add(a, uint32(g)))
				if h == 0 {
				} else {
					m.T0[h].(func(*base.Module, int32))(m, f)
					a = m.M
				}
				k = *(*int32)(unsafe.Add(a, uint32(g)+4))
				if k == 0 {
				} else {
					Fn12725(m, f)
					a = m.M
				}
				Fn12725(m, b)
				a = m.M
				return c
			}
			return b
		}
	}
}
func Fn8671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, k, c, A, B, l, i, n, C, f, g, D int32
	var E, o, d, p, q, r, s, j, t, F, u, G, h, v, H, e int32
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if y == 3 {
		l = 20513768
		goto b
	}
	z = m.G0
	k = 16
	c = z - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602764
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19602564
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20513728, 4634, 19579611, 22, c+4)
	a = m.M
	m.G0 = c + k
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = B
b:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
d:
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	if g == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))) = E + -1
	Fn2196(m, g)
	a = m.M
	d = g
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	base.MemoryFill(m, d+16, int32(0), int32(4))
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	j = d + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	t = d + -4
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | F&3
	u = p + 3824
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	h = d
g:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 48
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = 16
	H = m.G0
	e = H - v
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579611
	Fn11407(m, b+v)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8589(m, 16964439, e+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = 0
	goto g
e:
	o = Fn4221(m, 20217248, 1)
	a = m.M
	if o != 0 {
		d = o
		goto f
	}
	goto a
	goto a
}
func Fn8715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, o, y, z, A, B, f, g, C, D, e, E, p, h, j int32
	var q, r, k, i, l, d, s, t int32
	var c, u, v, n, w, F, G, H, I int64
	_ = E
	x = m.G0
	b = x - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == -1 {
		goto b
	}
	Fn8828(m, b+8, l1)
	a = m.M
	if o != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		Fn12725(m, y)
		a = m.M
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = A
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	t = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 48
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	t = 1
	goto e
b:
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1029 < uint64(c+5) {
		goto f
	}
	d = base.I32_wrap_i64(c)<<4 + 20253584
a:
	if d != 0 {
		s = d
		goto d
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 2147483646 < uint64(c+1073741823) {
		goto g
	}
	B = 0
	f = *(*int32)(unsafe.Add(a, _consts[14]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if g == B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = D + -1
	Fn2196(m, g)
	a = m.M
	h = g
i:
	j = base.I32_wrap_i64(c)
	q = j >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = j ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(j)>>30)&2 | r
	d = h
	goto a
g:
	u = c >> 63
	v = c ^ u - u
	if uint64(v) < 1152921504606846976 {
		goto j
	}
	k = 3
k:
	i = Fn1645(m, k)
	a = m.M
	if i != 0 {
		goto l
	}
	d = 0
	goto a
h:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		E = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = p + 1
m:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = k<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	l = i + 12
	n = v
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(n) & 1073741823
	w = int64(uint64(n) >> 30)
	if w != 0 {
		l = l + 4
		n = w
		goto n
	}
	d = i
	goto a
j:
	k = 2
	goto k
}
func Fn8718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, e, o, p, c int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -1 {
		d = b + 8
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn8795(m, d, k)
		a = m.M
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(d)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = Fn8793(m, l, n, 16780778, b+24)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if o < 1 {
			c = e
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Fn12725(m, p)
			a = m.M
			c = e
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+24)
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = Fn8793(m, h, i, 16780778, b+8)
		a = m.M
		c = j
	}
	m.G0 = b + 32
	return c
}
func Fn8809(m *base.Module, l0 int32) {
	a := m.M
	var j, c, e, f, k, b, d, g, l, n, o, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		Fn2143(m, c)
		a = m.M
		return
	}
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto a
	}
	Fn12725(m, d)
	a = m.M
	return
c:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	if !(n < o) {
		Fn8596(m, b)
		a = m.M
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn8941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, f, j, d, c, k, l, n, o, p, g, h, q int32
	var r, s, t int64
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	e = Fn3113(m, l1, b+44)
	a = m.M
	if e != 0 {
		goto b
	}
	f = b + 8
	j = m.G0
	d = j - 16
	m.G0 = d
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	if l == 2 {
		goto d
	}
	Fn8559(m, d+15)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	if k == n {
		goto e
	}
	Fn8560(m, f, c)
	a = m.M
f:
	m.G0 = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	r = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = t
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto a
	}
	Fn2143(m, l1)
	a = m.M
a:
	m.G0 = b + 48
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8561(m, f)
	a = m.M
	goto f
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, d, c, h, e int32
	var f, i int64
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	f = base.I64_extend_i32_u(int32(4630)) << 32
	d = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	Fn8586(m, b+36, 16778685, b+16)
	a = m.M
	c = Fn12722(m, d)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19766676
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
		m.G0 = b + 48
		return
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8971(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, i, j, F, G, w, H, I, J int32
	var c, K, L, N, O, k int32
	_, _ = C, L
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	Fn8787(m, b+4, l0+36)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
b:
	if c != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if K != 0 {
			Fn12725(m, i)
			a = m.M
		}
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = N + -1
		m.G0 = b + 16
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	k = O - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(E)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		H = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = H
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, f, d, s, c, g, k, l, t, n, o, h, i int32
	var u, v, w, x, y, j, z, A, B, C, D, E, F, G, H, e int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != f {
		j = f
		goto b
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	k = 0
	Fn8629(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(e+15)
	Fn8589(m, 16780778, e, 19581676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8589(m, 19780656, 81, 19581660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8987(m, l0, D, E, b, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 44
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(A)
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = y
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(n) {
		goto i
	}
	i = h
j:
	Fn8631(m, c+4, l, t, i, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = o
	goto h
i:
	i = n
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto f
}
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, f, d, s, c, g, k, l, t, n, o, h, i int32
	var u, v, w, x, y, j, z, A, B, C, D, E, F, G, H, e int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != f {
		j = f
		goto b
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	k = 0
	Fn8629(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(e+15)
	Fn8589(m, 16780778, e, 19581676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8589(m, 19780656, 81, 19581660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8989(m, l0, D, E, b, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 44
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(A)
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = y
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(n) {
		goto i
	}
	i = h
j:
	Fn8631(m, c+4, l, t, i, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = o
	goto h
i:
	i = n
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto f
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, e, j, k, t, c, f, l, n, u, o, p, g, h int32
	var v, w, x, y, z, i, A, B, C, q, D, E, F, G, H, I int32
	var J, d int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(s-e) {
		i = e
		goto a
	}
	j = 2
	k = 1
	t = m.G0
	c = t - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto c
	}
	l = 0
	Fn8629(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(d+15)
	Fn8589(m, 16780778, d, 19581676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8589(m, 19780656, 81, 19581836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 8250
	*(*uint16)(unsafe.Add(a, uint32(A+i))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto d
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8990(m, l0, D, E, b, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != q {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
e:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = z
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn8631(m, c+4, n, u, h, k, k)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	m.G0 = c + 16
	goto f
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, e, j, k, t, c, f, l, n, u, o, p, g, h int32
	var v, w, x, y, z, i, A, B, C, q, D, E, F, G, H, I int32
	var J, d int32
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(s-e) {
		i = e
		goto a
	}
	j = 2
	k = 1
	t = m.G0
	c = t - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto c
	}
	l = 0
	Fn8629(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(d+15)
	Fn8589(m, 16780778, d, 19581676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8589(m, 19780656, 81, 19581836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 8250
	*(*uint16)(unsafe.Add(a, uint32(A+i))) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C != 0 {
		goto d
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8991(m, l0, D, E, b, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H != q {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(I)
e:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = z
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn8631(m, c+4, n, u, h, k, k)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	m.G0 = c + 16
	goto f
}
func Fn9215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var q, c, r, i, j, a int64
	var d, e, f, k, g, l, n, h, o, s, p int32
	q = *(*int64)(unsafe.Add(b, uint32(l0)))
	d = l0
	e = l1
	f = l0 + 8
	c = (q ^ -1) & -9187201950435737472
b:
	if e != 0 {
		goto c
	}
	return 0
a:
	return p
c:
	if c != 0 {
		h = d
		o = f
		a = c
		goto d
	}
	k = d
	g = f
e:
	l = g + 8
	n = k + -128
	r = *(*int64)(unsafe.Add(b, uint32(g)))
	i = -9187201950435737472
	j = r & i
	if j == i {
		k = n
		g = l
		goto e
	}
	h = n
	o = l
	a = j ^ -9187201950435737472
d:
	s = *(*int32)(unsafe.Add(b, uint32(h-base.I32_wrap_i64(base.I64_ctz(a))<<1&240+-4)))
	p = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, s, l3)
	b = m.M
	if p == 0 {
		d = h
		e = e + -1
		f = o
		c = (a + -1) & a
		goto b
	}
	goto a
	goto a
}
func Fn9415(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, w, i, x, y, z, A, c, e, j, B, k, l, n, o int32
	var p, q, C, f, g, r, s, t, D, E, b, F, G, u, v, H int32
	_ = B
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = w
	y = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if y == x {
		goto f
	}
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if e == 1 {
		goto g
	}
	j = e
h:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(j)
	if e != 1 {
		goto b
	}
	B = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	if k == l {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	if o == n {
		goto j
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = p
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(p)
	f = n
k:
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
	Fn2143(m, g)
	a = m.M
c:
	t = f + 4
	if o<<2 != t {
		f = t
		goto k
	}
	if C == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = c + 16
f:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if b == 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	if F < G {
		goto l
	}
	Fn8596(m, b)
	a = m.M
a:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 20310604
	return 1
d:
	Fn4780(m, i)
	a = m.M
	goto e
g:
	j = z
	goto h
j:
	D = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(D)
	goto b
i:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9416(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, w, h, x, y, z, A, c, e, i, B, j, k, l, n, o int32
	var p, C, f, g, q, r, s, D, t, E, b, F, G, u, v, H int32
	_ = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = w
	y = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if y == x {
		goto f
	}
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(i)
	if e != 1 {
		goto b
	}
	B = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	if j == k {
		goto i
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	if n == l {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = o
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	f = l
k:
	g = *(*int32)(unsafe.Add(a, uint32(p+f)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
c:
	s = f + 4
	if n<<2 != s {
		f = s
		goto k
	}
	if C == 0 {
		goto b
	}
	Fn12724(m, p)
	a = m.M
b:
	m.G0 = c + 16
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if b == 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	if F < G {
		goto l
	}
	Fn8596(m, b)
	a = m.M
a:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 20310604
	return 1
d:
	Fn4780(m, h)
	a = m.M
	goto e
g:
	i = z
	goto h
j:
	D = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(D)
	goto b
i:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, h, p, q, i, c, r, s, j, g, k, t, u, l int32
	var v, w, x, e, n, y, d int32
	o = m.G0
	b = o - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if p == 3 {
		j = 20514432
		goto b
	}
	q = m.G0
	i = 16
	c = q - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19603724
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20514392, 4621, 19579584, 11, c+4)
	a = m.M
	m.G0 = c + i
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
b:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
d:
	if -1 < f {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, u, 16908986)
	a = m.M
	e = t
a:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 48
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 16
	y = m.G0
	d = y - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579584
	Fn11407(m, b+n)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 0 {
		l = 0
		v = Fn3049(m, h, f, 1, l, l)
		a = m.M
		e = v
		goto a
	}
	if f == 0 {
		e = 20276568
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, x, 16909038)
	a = m.M
	e = w
	goto a
}
func Fn9557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, i, j, k, l, n, o, p, q, r, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < 0 {
		e = d ^ -2147483648
	} else {
		e = 2
	}
	switch e {
	default:
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = *(*int32)(unsafe.Add(a, uint32(h)+12))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, 19583053, 6)
		a = m.M
		c = j
	case 1:
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l)+12))
		o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19590509, 4)
		a = m.M
		c = o
	case 2:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+4)
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn8793(m, p, q, 16780778, b+8)
		a = m.M
		c = r
	}
	m.G0 = b + 16
	return c
}
func Fn9588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, h, p, q, i, c, r, s, j, g, k, t, u, l int32
	var v, w, x, e, n, y, d int32
	o = m.G0
	b = o - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if p == 3 {
		j = 20515616
		goto b
	}
	q = m.G0
	i = 16
	c = q - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19606300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515576, 4617, 19579797, 26, c+4)
	a = m.M
	m.G0 = c + i
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
b:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
d:
	if -1 < f {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, u, 16908986)
	a = m.M
	e = t
a:
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 48
		return
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 16
	y = m.G0
	d = y - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579797
	Fn11407(m, b+n)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 0 {
		l = 0
		v = Fn3049(m, h, f, 1, l, l)
		a = m.M
		e = v
		goto a
	}
	if f == 0 {
		e = 20276568
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, x, 16909038)
	a = m.M
	e = w
	goto a
}
func Fn9644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, g, e, k, f, l, h, n, o, i, p, q, r, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	if k != 0 {
		d = 1
		goto a
	}
	f = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11156(m, b, l, f, 0)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(h) < 129 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	if o == 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
b:
	r = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	d = r
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, b+i, h-i)
	a = m.M
	if q != 0 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn9656(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, F, i, j, G, H, w, I, J int32
	var K, c, L, N, O, P, k int32
	_, _ = C, N
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	Fn9357(m, b+4, l0+36, 0, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, H, 16908986)
	a = m.M
	c = G
b:
	if c != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if L != 0 {
			Fn12725(m, i)
			a = m.M
		}
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = O + -1
		m.G0 = b + 16
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G0
	k = P - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(E)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		I = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = I
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, K, 16909038)
	a = m.M
	c = J
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9657(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, F, i, j, G, H, w, I, J int32
	var K, c, L, N, O, P, k int32
	_, _ = C, N
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	Fn9357(m, b+4, l0+36, 0, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, H, 16908986)
	a = m.M
	c = G
b:
	if c != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if L != 0 {
			Fn12725(m, i)
			a = m.M
		}
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = O + -1
		m.G0 = b + 16
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G0
	k = P - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(E)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		I = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = I
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, K, 16909038)
	a = m.M
	c = J
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9708(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, c, i, Q, R, S, T, g, j, t, U, u, v, w, x, y int32
	var z, V, k, l, A, B, C, W, e, d, X, b, h, D, Y, Z int32
	var aa, E, F, G, n, H, I, J, o, K, ab, ac, p, q, ad, ae int32
	var L, af, ag, ah, f, ai, aj, ak, al, r int32
	var N, s, O, am int64
	_, _, _ = U, Y, aj
	P = m.G0
	c = P - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[141]))
	if i <= -1 {
		goto e
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = i + 1
	R = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if R == Q {
		goto f
	}
	S = 0
	T = m.G0
	g = T - 16
	m.G0 = g
	j = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if j == 1 {
		goto g
	}
	t = j
h:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(t)
	if j != 1 {
		goto a
	}
	U = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(u)
	if u == v {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	if x == w {
		goto j
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[135]))
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = y
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(y)
	k = w
k:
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
	Fn2143(m, l)
	a = m.M
c:
	C = k + 4
	if x<<2 != C {
		k = C
		goto k
	}
	if V == 0 {
		goto a
	}
	Fn12724(m, z)
	a = m.M
a:
	m.G0 = g + 16
f:
	e = c + 4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = m.G0
	b = X - 64
	m.G0 = b
	if d != 0 {
		goto l
	}
	h = Fn12721(m, 3)
	a = m.M
	if h == 0 {
		goto m
	}
	D = 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	Y = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, _consts[147])))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aa)
n:
	m.G0 = b + 64
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < q {
		goto o
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, ae, 16908986)
	a = m.M
	f = ad
b:
	if f != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if ai != 0 {
			Fn12725(m, p)
			a = m.M
		}
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = ak + -1
		m.G0 = c + 16
		return f
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	al = m.G0
	r = al - 16
	m.G0 = r
	if i != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, r+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = S
	goto h
j:
	W = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(W)
	goto a
i:
	Fn10196(m, g+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	am = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	goto n
m:
	Fn8629(m, 1, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if -1 < d {
		goto q
	}
	E = 20103613
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = base.I32_div_s(d, int32(3600))
	if d < -3599 {
		goto s
	}
	G = F
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	n = 60
	H = base.I32_div_s(d, n)
	I = base.I32_rem_s(H, n)
	J = I >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I ^ J - J
	N = 32
	s = base.I64_extend_i32_u(int32(4663)) << (uint(N) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s | base.I64_extend_i32_u(b+28)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s | base.I64_extend_i32_u(b+24)
	O = base.I64_extend_i32_u(b + 16)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4606))<<(uint(N)%64) | O
	Fn8586(m, b+4, 19596111, b+32)
	a = m.M
	o = d - H*n
	if o == 0 {
		goto d
	}
	K = o >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o ^ K - K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s | O
	ab = Fn8793(m, b+4, 19619176, 19596129, b+32)
	a = m.M
	if ab == 0 {
		goto d
	}
	Fn8595(m, 19596139, 35, b+63, 19590532, 19596176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = 19631328
	goto r
s:
	G = 0 - F
	goto t
o:
	if p != 0 {
		L = 0
		af = Fn3049(m, p, q, 1, L, L)
		a = m.M
		f = af
		goto b
	}
	if q == 0 {
		f = 20276568
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, ah, 16909038)
	a = m.M
	f = ag
	goto b
p:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9787(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, k, l, f, g, b, h, n, i, o, p, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
			if e != 1 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
				Fn11504(m, k, l)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
	} else {
		b = f
		h = g
		for {
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			Fn12725(m, n)
			a = m.M
			i = h + -1
			if i != 0 {
				b = b + 4
				h = i
				continue
			}
			break
			break
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o == 0 {
	} else {
		Fn12725(m, f)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn12725(m, p)
	a = m.M
	if l0 == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + -1
		if j != 1 {
		} else {
			Fn12725(m, l0)
			a = m.M
		}
	}
	return
}
func Fn10065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, x, d, i, y, z, l, A, B, C, n, D, E, F int32
	var G, e, o, p, q, H, j, g, I, J, K, r, L, N, O, P int32
	var Q, h, c, R, f, s, t, S, k, u, T, U, V int32
	var W, X, Y, Z int64
	_, _ = T, U
	v = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	x = m.G0
	d = x - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[141]))
	if v < i {
		goto c
	}
	if i == -1 {
		goto d
	}
	y = Fn4711(m)
	a = m.M
	z = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if y == z {
		goto e
	}
	if l&255 == 3 {
		goto f
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(A)
	Fn11400(m, d+14)
	a = m.M
f:
	B = Fn4709(m)
	a = m.M
	if B != 0 {
		goto g
	}
h:
	G = Fn11402(m)
	a = m.M
	e = G
a:
	m.G0 = d + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn2151(m, o)
	a = m.M
	if p != 0 {
		goto i
	}
	q = b + 48
	H = m.G0
	j = H - 16
	m.G0 = j
	g = Fn4124(m)
	a = m.M
	if g == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	if J == 2 {
		goto k
	}
	Fn8559(m, j+15)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, _consts[143]))
	if I == K {
		goto l
	}
	Fn8560(m, q, g)
	a = m.M
m:
	m.G0 = j + 16
	W = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	r = 1
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = Fn8794(m, o, b, L, N)
	a = m.M
	if e == 2 {
		goto o
	}
	P = 0
	Q = m.G0
	h = Q - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, _consts[148]))
	if c == P {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != R {
		goto q
	}
	f = c + 100
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	Fn4759(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + -1
	k = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	*(*int32)(unsafe.Add(a, _consts[14])) = k
	Fn4762(m, c, 1, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != u+114856 {
		goto s
	}
	base.MemoryCopy(m, c, int32(17485152), int32(840))
	*(*int32)(unsafe.Add(a, uint32(u+3700))) = c
b:
	m.G0 = h + 16
o:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = V + -1
	m.G0 = b + 80
	return O
g:
	Fn8589(m, 19765372, 127, 19765436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l&255 == 3 {
		goto h
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(E)
	Fn11401(m, d+15)
	a = m.M
	F = Fn11402(m)
	a = m.M
	e = F
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, d, 19765356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = i + 1
	n = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if D == C {
		e = n
		goto a
	}
	Fn8558(m)
	a = m.M
	e = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	r = 0
	goto n
l:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8561(m, q)
	a = m.M
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn4737(m, 16916806, 16902545, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn4733(m, 16916806, 16957049)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e != 1 {
		goto b
	}
	T = Fn4271(m)
	a = m.M
	goto b
s:
	Fn2360(m, c)
	a = m.M
	goto b
}
func Fn10166(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, g, c, e, h, i, n, o, j, k, l, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == d {
	} else {
		b = d
		g = int32(uint32(f-d) >> 3)
		for {
			c = *(*int32)(unsafe.Add(a, uint32(b+4)))
			e = *(*int32)(unsafe.Add(a, uint32(b)))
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
			n = 0
			o = *(*int32)(unsafe.Add(a, _consts[141]))
			if n < o {
				j = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < j {
				} else {
					k = j + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = k
					if k != 0 {
					} else {
						Fn2143(m, c)
						a = m.M
					}
				}
			} else {
				Fn8596(m, c)
				a = m.M
			}
			l = g + -1
			if l != 0 {
				b = b + 8
				g = l
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		Fn12725(m, q)
		a = m.M
	}
	return
}
func Fn10466(m *base.Module, l0 int32) {
	a := m.M
	var j, k, d, l, b, n, o, p, e, f, g, c, h, q, r, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12725(m, k)
		a = m.M
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(d) < 2 {
		goto a
	}
	switch d + -2 {
	default:
	case 1:
		goto b
	}
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if g == 0 {
		goto d
	}
	c = f + 20
	h = g
e:
	q = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if q != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		Fn12725(m, r)
		a = m.M
	}
	i = h + -1
	if i != 0 {
		c = c + 72
		h = i
		goto e
	}
d:
	if e != 0 {
		Fn12725(m, f)
		a = m.M
	}
c:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn12725(m, p)
	a = m.M
	goto a
	goto a
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, p, y, z, h, b, q, r, A, B, e, C, f, g, i int32
	var s, d, t, D, j, k, l, n, u, o, v, w int32
	var E int64
	var F float64
	x = m.G0
	c = x - 96
	m.G0 = c
	p = l2 & 255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))))
	z = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[151])))
	h = Fn12722(m, 72)
	a = m.M
	if h != 0 {
		goto e
	}
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = c + 80
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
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
	w = c + 8
	Fn10553(m, w, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -2147483566
	base.MemoryCopy(m, h, w, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8629(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8629(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
	if v < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	if 0 <= u {
		goto o
	}
	goto b
l:
	s = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != s {
		goto r
	}
	k = t
	l = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	F = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = F
	goto a
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto s
	}
	i = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(A)
	goto a
f:
	r = q ^ -2147483648
	goto g
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn12721(m, f)
	a = m.M
	if g == 0 {
		goto q
	}
	if f == 0 {
		i = g
		goto d
	}
	base.MemoryCopy(m, g, C, f)
	i = g
	goto d
r:
	if d == 0 {
		k = 1
		l = 0
		goto c
	}
	j = Fn12721(m, d)
	a = m.M
	if j == 0 {
		goto p
	}
	if d == 0 {
		goto t
	}
	base.MemoryCopy(m, j, t, d)
t:
	k = j
	l = d
	goto c
}
func Fn10809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i, j int64
	g = m.G0
	b = g - 48
	m.G0 = b
	d = 8
	Fn9798(m, b+d, l1+d)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+16)
	Fn8586(m, b+36, 16778371, b+24)
	a = m.M
	c = Fn12722(m, 12)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		j = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 48
		return
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, e, n, b, o, h, f, p, q, i, r, s, t, d, j int32
	var k, g int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = n + 1
	if b == 0 {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto e
	}
	if c == b {
		goto a
	}
f:
	Fn11154(m, e, c, b, c, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	return
d:
	j = 20199788
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1073741823 < k {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = k + 1
	g = j
	goto b
a:
	h = e + b
	f = c - b
	if -1 < f {
		goto g
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, q, 16908986)
	a = m.M
	d = p
c:
	if d != 0 {
		g = d
		goto b
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = int32(*(*int8)(unsafe.Add(a, uint32(e+b))))
	if o <= -65 {
		goto f
	}
	goto a
g:
	if h != 0 {
		i = 0
		r = Fn3049(m, h, f, 1, i, i)
		a = m.M
		d = r
		goto c
	}
	if f == 0 {
		d = 20276568
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, t, 16909038)
	a = m.M
	d = s
	goto c
}
func Fn10963(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11213(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11213(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn10976(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, i, j, F, G, w, H, I, J int32
	var c, K, L, N, O, k int32
	_, _ = C, L
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	Fn8937(m, b+4, l0+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
b:
	if c != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if !(K < 1) {
			Fn12725(m, i)
			a = m.M
		}
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = N + -1
		m.G0 = b + 16
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	k = O - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(E)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		H = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = H
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, i, j, F, G, w, H, I, J int32
	var c, K, L, N, O, k int32
	_, _ = C, L
	x = m.G0
	b = x - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[133]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	Fn10979(m, b+4, l0+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, G, 16908986)
	a = m.M
	c = F
b:
	if c != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if !(K < 1) {
			Fn12725(m, i)
			a = m.M
		}
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = N + -1
		m.G0 = b + 16
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	k = O - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(E)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		H = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = H
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16909038)
	a = m.M
	c = I
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11009(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65), l2)
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11009(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65), l2)
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11015(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11016(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11016(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, c, af, ag, ah, E, s, g, f, F, ai, n, aj, o, ak, p int32
	var t, i, u, G, v, H, I, J, K, L, N, O, P, Q, w, j int32
	var x, R, S, y, T, k, z, U, V, W, X, Y, Z, A, h, B int32
	var l, C, aa, D, d, e, al, q, am, b, an, ab int32
	var r, ac, ad int64
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ah)
	if uint32(l5) < uint32(l4) {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 19
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 18
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 17
	E = c + 8
	s = c + 20
	g = l2 + l4
	f = l2 + l5
	F = 0
	if uint32(g) < uint32(f) {
		goto f
	}
	d = g
	e = F
a:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al&1 != 0 {
		goto g
	}
	ab = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = c + 32
	return
g:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an - g + l4
	ab = 2
	goto h
c:
	q = 19625044
	am = m.G0
	b = am - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto i
	}
	if uint32(l3) < uint32(l5) {
		goto j
	}
	r = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 3 < uint32(f-g) {
		goto l
	}
	t = 1
	i = g
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n == u {
		d = i
		e = t
		goto a
	}
	if p == u {
		d = i
		e = t
		goto a
	}
	if o == u {
		d = i
		e = t
		goto a
	}
	G = i + 1
	if G != f {
		i = G
		goto m
	}
	D = f + -1
d:
	d = D
	e = 0
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	H = p * 16843009
	I = v ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto e
	}
	K = o * 16843009
	L = v ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto e
	}
	O = n * 16843009
	P = v ^ O
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		goto n
	}
e:
	w = 1
	j = g
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n == x {
		d = j
		e = w
		goto a
	}
	if p == x {
		d = j
		e = w
		goto a
	}
	if o == x {
		d = j
		e = w
		goto a
	}
	R = j + 1
	if R != f {
		j = R
		goto o
	}
	D = f + -1
	goto d
n:
	S = -4
	y = g&S + 4
	T = f + S
	if uint32(T) < uint32(y) {
		h = y
		goto b
	}
	k = y
p:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	U = z ^ H
	V = -2139062144
	if (16843008-U|U)&V != V {
		h = k
		goto b
	}
	W = z ^ K
	X = -2139062144
	if (16843008-W|W)&X != X {
		h = k
		goto b
	}
	Y = z ^ O
	Z = -2139062144
	if (16843008-Y|Y)&Z != Z {
		h = k
		goto b
	}
	A = k + 4
	if uint32(A) <= uint32(T) {
		k = A
		goto p
	}
	h = A
b:
	if !(uint32(h) < uint32(f)) {
		d = h
		e = F
		goto a
	}
	B = 1
	l = h
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == C {
		d = l
		e = B
		goto a
	}
	if p == C {
		d = l
		e = B
		goto a
	}
	if o == C {
		d = l
		e = B
		goto a
	}
	aa = l + 1
	if aa != f {
		l = aa
		goto q
	}
	D = f + -1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11199(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11200(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11200(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11208(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11209(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11209(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11215(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11216(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11216(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, i, j, k, l, c int32
	var d int64
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != -1 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(int32(4942))<<32 | base.I64_extend_i32_u(a+12)
		j = *(*int32)(unsafe.Add(b, uint32(l1)))
		k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		l = Fn8793(m, j, k, 16780778, a+16)
		b = m.M
		c = l
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0 + 4
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 5
		d = base.I64_extend_i32_u(int32(4941)) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d | base.I64_extend_i32_u(a+8)
		g = *(*int32)(unsafe.Add(b, uint32(l1)))
		h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		i = Fn8793(m, g, h, 16778896, a+16)
		b = m.M
		c = i
	}
	m.G0 = a + 32
	return c
}
func Fn11334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, g, h, A, t, d, k, l, n, B, J, K, u, L, v, C int32
	var D, N, o, w, E, O, x, P, y, Q, z, i, p, R, F, j int32
	var S, f, T, q, r, U, b int32
	var e, c, s, G, H, V int64
	I = m.G0
	g = I - 16
	m.G0 = g
	if l3 != 0 {
		goto i
	}
	h = g + 4
	if l2 == 0 {
		goto g
	}
	A = l2 + -7
	if uint32(l2) < uint32(A) {
		goto j
	}
	t = A
k:
	d = 0
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	l = base.I32_extend8_s(k)
	if l < 0 {
		goto m
	}
	if ((l1+3)&-4-l1-d)&3 != 0 {
		goto n
	}
	if uint32(t) <= uint32(d) {
		i = d
		goto h
	}
	n = d
o:
	B = l1 + n
	J = *(*int32)(unsafe.Add(a, uint32(B+4)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if (J|K)&-2139062144 != 0 {
		i = n
		goto h
	}
	u = n + 8
	if uint32(u) < uint32(t) {
		n = u
		goto o
	}
	i = u
h:
	if uint32(l2) <= uint32(i) {
		j = i
		goto b
	}
	p = i
p:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1+p))))
	if R < 0 {
		j = p
		goto b
	}
	F = p + 1
	if l2 != F {
		p = F
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
q:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S == 0 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if T == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + l4
d:
	m.G0 = g + 16
	return
r:
	V = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
j:
	t = 0
	goto k
b:
	if uint32(j) < uint32(l2) {
		d = j
		goto l
	}
	goto g
n:
	j = d + 1
	goto b
m:
	e = 1103806595072
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[152]))))
	switch L + -2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		c = e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto q
e:
	j = z + 1
	goto b
c:
	y = d + 2
	if uint32(l2) <= uint32(y) {
		c = 0
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if Q <= -65 {
		z = y
		goto e
	}
	c = 2203318222848
	goto a
w:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	switch k + -240 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	if 2 < uint32((l+15)&255) {
		c = e
		goto a
	}
	if w < -64 {
		goto f
	}
	c = e
	goto a
z:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1+C))))
	switch k + -224 {
	case 0:
		goto A
	default:
	case 13:
		goto B
	}
	if uint32((l+31)&255) < 12 {
		goto C
	}
	if l&-2 != -18 {
		c = e
		goto a
	}
	if o < -64 {
		goto c
	}
	c = e
	goto a
D:
	N = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if -65 < N {
		c = e
		goto a
	}
	z = v
	goto e
v:
	D = d + 1
	if uint32(D) < uint32(l2) {
		goto w
	}
	c = 0
	goto a
u:
	C = d + 1
	if uint32(C) < uint32(l2) {
		goto z
	}
	c = 0
	goto a
t:
	v = d + 1
	if uint32(v) < uint32(l2) {
		goto D
	}
	c = 0
	goto a
B:
	if -97 < o {
		c = e
		goto a
	}
	goto c
A:
	if o&-32 == -96 {
		goto c
	}
	c = e
	goto a
C:
	if o < -64 {
		goto c
	}
	c = e
	goto a
f:
	E = d + 2
	if uint32(E) < uint32(l2) {
		goto E
	}
	c = 0
	goto a
y:
	if -113 < w {
		c = e
		goto a
	}
	goto f
x:
	if uint32((w+112)&255) < 48 {
		goto f
	}
	c = e
	goto a
E:
	O = int32(*(*int8)(unsafe.Add(a, uint32(l1+E))))
	if !(O <= -65) {
		c = 2203318222848
		goto a
	}
	x = d + 3
	if uint32(l2) <= uint32(x) {
		c = 0
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1+x))))
	if P < -64 {
		z = x
		goto e
	}
	c = 3302829850624
	goto a
s:
	if !(uint32(l2) < uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		goto d
	}
	q = 0
	r = 19761548
	U = m.G0
	b = U - 32
	m.G0 = b
	if uint32(l2) < uint32(q) {
		goto F
	}
	if uint32(l2) < uint32(f) {
		goto G
	}
	s = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(q) <= uint32(f) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, k, c, l, f, g, n, o, d, h, i, j, p int32
	var q, r, s, t int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(b) < 9 {
		g = l0 + 4
		if b == 8 {
			Fn11356(m, l0)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			d = g
			h = n
			i = o
		} else {
			d = l0 + 132
			h = b
			i = g
		}
		j = i + h<<4
		s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(j))) = t
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != b {
		c = e
	} else {
		Fn11356(m, l0)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l + c<<4
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	return
}
func Fn11401(m *base.Module, l0 int32) {
	a := m.M
	var i, d, e, j, k, l, f, g, n, c, h, o, b, p, q int32
	i = m.G0
	d = i - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if uint32(e) < 2 {
		goto b
	}
	switch e + -2 {
	default:
	case 1:
		goto a
	}
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
c:
	q = 3
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(q)
	goto a
b:
	j = 0
	k = 2
	*(*uint8)(unsafe.Add(a, _consts[149])) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	if l != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto c
	}
	g = 12
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19782496
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + g
	h = 20103976
	Fn9153(m, 1, c+8, h, c+g, h, 19764680, 341, 19764852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8668(m, 19632748, 43, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, h, i, l, z, A, B, b, n, o, C, D, E, j, p, F int32
	var G, q, H, I, J, d, K, e, f, L, N, r, c, s, t, u int32
	var v, k, w, O, x, P, g int32
	y = m.G0
	h = y - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, _consts[142]))
	if z == 2 {
		goto d
	}
	A = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = A
	o = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 15
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	if C != 2 {
		goto e
	}
	Fn4272(m, o)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if E == D {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = b + 16
d:
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
f:
	if -1 < i {
		goto g
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, G, 16908986)
	a = m.M
	d = F
a:
	if d == 0 {
		goto h
	}
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	if f == K {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = N + -1
	Fn2196(m, f)
	a = m.M
	c = f
j:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(4))
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	w = c + -4
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | O&3
	x = s + 3824
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	g = c
k:
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = h + 16
	return
e:
	Fn11405(m, b+4)
	a = m.M
	goto b
l:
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
	if l != 0 {
		q = 0
		H = Fn3049(m, l, i, 1, q, q)
		a = m.M
		d = H
		goto a
	}
	if i == 0 {
		d = 20276568
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, J, 16909038)
	a = m.M
	d = I
	goto a
c:
	g = 0
	goto k
i:
	r = Fn4221(m, 20217248, 1)
	a = m.M
	if r != 0 {
		c = r
		goto j
	}
	goto c
	goto c
}
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, o, d, z, p, A, q, B, e, g, h, C, i, D, b, E int32
	var f, r, l, n, F, c int32
	var s, j, t, u, v, w, x, y int64
	if l0 == 1 {
		goto a
	}
	k = int32(uint32(l4&134217727) >> (uint(l1) % 32))
	if uint32(l3) <= uint32(k) {
		goto b
	}
	o = l2 + k<<3
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = z + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A&2 != 0 {
		goto d
	}
a:
	return 0
e:
	r = 0
	l = 4
	n = 19775588
	F = m.G0
	c = F - 32
	m.G0 = c
	if uint32(h) < uint32(r) {
		goto f
	}
	if uint32(h) < uint32(l) {
		goto g
	}
	w = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = m.G0
	f = E - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = v | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v | base.I64_extend_i32_u(f+12)
	Fn8589(m, 16778292, f+16, 19770088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l5<<2 + 13
	if uint32(d) < uint32(g) {
		goto h
	}
	h = d - g
	if uint32(h) <= 3 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+g)))
	return C
c:
	q = 0
	B = m.G0
	e = B - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = s | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s | base.I64_extend_i32_u(e+12)
	Fn8589(m, 16778292, e+16, 19768160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = 19773528
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(d) < uint32(g) {
		goto i
	}
	if uint32(d) < uint32(d) {
		goto j
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, e, f, l, n, g, c, o, h, p, q, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = b
e:
	if uint32(e) <= uint32(c) {
		goto f
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+c))))
	if o <= -65 {
		goto b
	}
a:
	d = 0
c:
	return d
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(b) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l+b))))
	if !(n <= -65) {
		d = 0
		goto c
	}
h:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return g
g:
	if b == f {
		d = 0
		goto c
	}
	goto h
b:
	h = Fn11559(m, l2, l3, l0, l1)
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = q
	goto e
f:
	if c == e {
		goto a
	}
	goto b
	goto b
}
func Fn11560(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 500000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 257 {
		goto f
	}
	if 268435455 < uint32(c) {
		goto a
	}
	e = a << 4
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn11561(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11561(m, l0, l1, b, 256, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn11612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, b, i, j, d, k, f, l, c int32
	var n, o, g int64
	e = l1
	h = m.G0
	b = h - 32
	m.G0 = b
	Fn11650(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != -1 {
		n = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		f = 16
		l = m.G0
		c = l - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768676
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+f, 19768692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12722(m, 16)
		a = m.M
		if d == 0 {
			Fn11116(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(e)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			k = int32(uint32(e) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(d+14))) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768888
			m.G0 = b + 32
			return
		}
	}
}
func Fn11613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, e, j, c int32
	var k, l, f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn11650(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != -1 {
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		e = 16
		j = m.G0
		c = j - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768676
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+e, 19768692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12722(m, 88)
		a = m.M
		if d == 0 {
			Fn11116(m, 88, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(72))
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768948
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, e, j, c int32
	var k, l, f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn11650(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != -1 {
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		e = 16
		j = m.G0
		c = j - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768676
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+e, 19768692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12722(m, 412)
		a = m.M
		if d == 0 {
			Fn11116(m, 412, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(400))
			*(*int32)(unsafe.Add(a, uint32(d)+408)) = i
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768708
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, e, j, c int32
	var k, l, f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn11650(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != -1 {
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		e = 16
		j = m.G0
		c = j - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768676
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+e, 19768692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12722(m, 268)
		a = m.M
		if d == 0 {
			Fn11116(m, 268, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(256))
			*(*int32)(unsafe.Add(a, uint32(d)+264)) = i
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19769008
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, j, e, k, c int32
	var l, n, o, f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	Fn11650(m, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != -1 {
		n = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		e = 16
		k = m.G0
		c = k - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768676
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+e, 19768692)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12722(m, 24)
		a = m.M
		if d == 0 {
			Fn11116(m, 24, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(d)+12)) = l
			j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19768616
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, c, h, f, o, p, i, q, r, j, d, s, b, g int32
	var e, k, l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	h = l5 - l4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(h) < uint32(f) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, c, l1, c+8, l2+l4, h, o, f)
	a = m.M
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&1 == i {
		g = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = r + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + f
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
c:
	g = 0
	goto b
a:
	d = 19777908
	s = m.G0
	b = s - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	e = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	l = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	k = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, y, n, h, z, k, A, d, o, l, p, q, r, i, B int32
	var b, s, C, e, D, f int32
	var t, j, u, v, w, x int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < uint32(l1) {
		goto b
	}
	if c == l1 {
		goto c
	}
	g = c - l1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = y + l1<<2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h != 255 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = z + 2
	if uint32(k) < uint32(g) {
		p = k
		goto a
	}
	A = m.G0
	d = A - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t | base.I64_extend_i32_u(d+12)
	Fn8589(m, 16778292, d+16, 19771080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = m.G0
	f = D - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x | base.I64_extend_i32_u(f+12)
	Fn8589(m, 16778292, f+16, 19771096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = 0
	C = m.G0
	e = C - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	w = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w | base.I64_extend_i32_u(e+12)
	Fn8589(m, 16778292, e+16, 19771016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 19776276
	B = m.G0
	b = B - 32
	m.G0 = b
	if uint32(c) < uint32(l1) {
		goto f
	}
	if uint32(c) < uint32(c) {
		goto g
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l1) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(n+p<<2)))
	if -1 < q {
		goto i
	}
	r = 1
j:
	return r
d:
	o = 2
	l = h + int32(uint32(h)>>(uint(o)%32)) + base.B2i32(h&3 != 0) + o
	if uint32(g) <= uint32(l) {
		goto e
	}
	p = l
	goto a
i:
	r = q
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, c, e, i, l, n, o, p, f, q, r, j, s, t, g int32
	var u, v, d, w, b, x int32
	h = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(i) < uint32(e) {
		d = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(n) <= uint32(e) {
		d = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(p+e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	d = base.B2i32(o == f) | base.B2i32(q == f) | base.B2i32(r == f)
a:
	m.G0 = c + 16
	return d
c:
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19768424
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 4
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11866(m, c+j, l0+j, s, t, e, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 1 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(u) {
		goto c
	}
	d = g
	goto a
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ac, e, b, c, ad, ae, af, ag, y, ah, z, s, A, B, C int32
	var i, q, r, f, t, D, j, E, F, G, H, I, J, K, L, N int32
	var u, O, P, k, Q, R, S, T, U, v, l, n, V, W, X, o int32
	var Y, Z, g, aa, ab, h, w, ai, aj, p, ak, d, al int32
	x = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		p = x
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(ae) <= uint32(b) {
		p = x
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ag+b))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	p = base.B2i32(af == y) | base.B2i32(ah == y)
c:
	m.G0 = e + 16
	return p
h:
	ak = m.G0
	d = ak - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = 4
	s = e + z
	A = l0 + z
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(C) < uint32(c) {
		goto e
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	f = B + b
	t = c - b
	if 3 < uint32(t) {
		goto i
	}
	D = t
	j = f
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == E {
		g = j
		goto a
	}
	if q == E {
		g = j
		goto a
	}
	F = D + -1
	if F != 0 {
		D = F
		j = j + 1
		goto j
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w != 1 {
		p = w
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aj) < uint32(ai) {
		goto h
	}
	p = w
	goto c
a:
	aa = g - f + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa + ab
	h = ab
	goto b
f:
	X = t
	o = f
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r == Y {
		g = o
		goto a
	}
	if q == Y {
		g = o
		goto a
	}
	Z = X + -1
	if Z != 0 {
		X = Z
		o = o + 1
		goto k
	}
	h = i
	goto b
d:
	if uint32(u) <= uint32(l) {
		h = i
		goto b
	}
	n = l
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if r == V {
		g = n
		goto a
	}
	if q == V {
		g = n
		goto a
	}
	W = n + 1
	if W != u {
		n = W
		goto l
	}
	h = i
	goto b
e:
	Fn8613(m, b, c, C, 19776840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = r * 16843009
	I = G ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto f
	}
	K = q * 16843009
	L = G ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto f
	}
	u = B + c
	O = 4 - f&3
	P = f + O
	if c+-4 < O+b {
		l = P
		goto d
	}
	k = P
m:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = Q ^ H
	S = -2139062144
	if (16843008-R|R)&S != S {
		l = k
		goto d
	}
	T = Q ^ K
	U = -2139062144
	if (16843008-T|T)&U != U {
		l = k
		goto d
	}
	v = k + 4
	if uint32(v) <= uint32(u+-4) {
		k = v
		goto m
	}
	l = v
	goto d
}
func Fn12048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, g, e, l, f, n, h, o, p, i, q, r, s int32
	var d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	if l != 0 {
		d = 1
		goto a
	}
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11156(m, b, n, f, 0)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(h) < 129 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	if p == 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
b:
	s = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	d = s
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, b+i, h-i)
	a = m.M
	if r != 0 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn12052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, f, L, g, c, N, O, aD, aE, aF, h, i, j, X, Y int32
	var Z, k, l, P, aa, n, ab, ac, ad, ae, o, p, d, Q, R, aG int32
	var aH, aI, q, r, s, af, ag, ah, t, u, S, ai, v, aj, ak, al int32
	var am, w, x, e, T, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		b = int32(uint32(l3) >> 3)
		K = b * 96
		f = l0 + K
		L = b * 168
		g = l0 + L
		if uint32(b) < 8 {
			h = l0
			i = f
			j = g
		} else {
			c = int32(uint32(b) >> 3)
			N = c * 96
			O = c * 168
			aD = Fn12052(m, l0, l0+N, l0+O, c)
			a = m.M
			aE = Fn12052(m, f, f+N, f+O, c)
			a = m.M
			aF = Fn12052(m, g, g+N, g+O, c)
			a = m.M
			h = aD
			i = aE
			j = aF
		}
		X = 12
		Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+X)))
		k = *(*int32)(unsafe.Add(a, uint32(h)))
		l = *(*int32)(unsafe.Add(a, uint32(i)))
		if k == l {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(k) < uint32(l))
		}
		aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
		n = *(*int32)(unsafe.Add(a, uint32(j)))
		if k == n {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(k) < uint32(n))
		}
		if P != ab {
			ae = h
		} else {
			if l == n {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(l) < uint32(n))
			}
			if P^ac != 0 {
				ad = j
			} else {
				ad = i
			}
			ae = ad
		}
		o = l1 + K
		p = l1 + L
		if uint32(b) < 8 {
			q = l1
			r = o
			s = p
		} else {
			d = int32(uint32(b) >> 3)
			Q = d * 96
			R = d * 168
			aG = Fn12052(m, l1, l1+Q, l1+R, d)
			a = m.M
			aH = Fn12052(m, o, o+Q, o+R, d)
			a = m.M
			aI = Fn12052(m, p, p+Q, p+R, d)
			a = m.M
			q = aG
			r = aH
			s = aI
		}
		af = 12
		ag = *(*int32)(unsafe.Add(a, uint32(q+af)))
		ah = *(*int32)(unsafe.Add(a, uint32(r+af)))
		t = *(*int32)(unsafe.Add(a, uint32(q)))
		u = *(*int32)(unsafe.Add(a, uint32(r)))
		if t == u {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(t) < uint32(u))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(s+12)))
		v = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == v {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(t) < uint32(v))
		}
		if S != aj {
			am = q
		} else {
			if u == v {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(u) < uint32(v))
			}
			if S^ak != 0 {
				al = s
			} else {
				al = r
			}
			am = al
		}
		w = l2 + K
		x = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = w
			A = x
		} else {
			e = int32(uint32(b) >> 3)
			T = e * 96
			U = e * 168
			aJ = Fn12052(m, l2, l2+T, l2+U, e)
			a = m.M
			aK = Fn12052(m, w, w+T, w+U, e)
			a = m.M
			aL = Fn12052(m, x, x+T, x+U, e)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 12
		ao = *(*int32)(unsafe.Add(a, uint32(y+an)))
		ap = *(*int32)(unsafe.Add(a, uint32(z+an)))
		B = *(*int32)(unsafe.Add(a, uint32(y)))
		C = *(*int32)(unsafe.Add(a, uint32(z)))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = *(*int32)(unsafe.Add(a, uint32(A+12)))
		D = *(*int32)(unsafe.Add(a, uint32(A)))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 12
	aw = *(*int32)(unsafe.Add(a, uint32(E+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(F+av)))
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+12)))
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn12055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, b, L, d, N, e, O, aD, aE, aF, f, g, h, X, Y int32
	var Z, i, j, P, aa, k, ab, ac, ad, ae, l, n, Q, o, R, aG int32
	var aH, aI, p, q, r, af, ag, ah, s, t, S, ai, u, aj, ak, al int32
	var am, v, w, T, x, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		K = l3 & -8
		c = l0 + K
		b = int32(uint32(l3) >> 3)
		L = b * 14
		d = l0 + L
		if uint32(b) < 8 {
			f = l0
			g = c
			h = d
		} else {
			N = b & -8
			e = int32(uint32(b) >> 3)
			O = e * 14
			aD = Fn12055(m, l0, l0+N, l0+O, e)
			a = m.M
			aE = Fn12055(m, c, c+N, c+O, e)
			a = m.M
			aF = Fn12055(m, d, d+N, d+O, e)
			a = m.M
			f = aD
			g = aE
			h = aF
		}
		X = 1
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+X))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+X))))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if i == j {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(i) < uint32(j))
		}
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		if i == k {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(i) < uint32(k))
		}
		if P != ab {
			ae = f
		} else {
			if j == k {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(j) < uint32(k))
			}
			if P^ac != 0 {
				ad = h
			} else {
				ad = g
			}
			ae = ad
		}
		l = l1 + K
		n = l1 + L
		if uint32(b) < 8 {
			p = l1
			q = l
			r = n
		} else {
			Q = b & -8
			o = int32(uint32(b) >> 3)
			R = o * 14
			aG = Fn12055(m, l1, l1+Q, l1+R, o)
			a = m.M
			aH = Fn12055(m, l, l+Q, l+R, o)
			a = m.M
			aI = Fn12055(m, n, n+Q, n+R, o)
			a = m.M
			p = aG
			q = aH
			r = aI
		}
		af = 1
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(p+af))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(q+af))))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		if s == t {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(s) < uint32(t))
		}
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		if s == u {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(s) < uint32(u))
		}
		if S != aj {
			am = p
		} else {
			if t == u {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(t) < uint32(u))
			}
			if S^ak != 0 {
				al = r
			} else {
				al = q
			}
			am = al
		}
		v = l2 + K
		w = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = v
			A = w
		} else {
			T = b & -8
			x = int32(uint32(b) >> 3)
			U = x * 14
			aJ = Fn12055(m, l2, l2+T, l2+U, x)
			a = m.M
			aK = Fn12055(m, v, v+T, v+U, x)
			a = m.M
			aL = Fn12055(m, w, w+T, w+U, x)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 1
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(y+an))))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(z+an))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
		D = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E+av))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+av))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn12057(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, g, d, a, e, f int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = Fn12722(m, e)
	if f == 0 {
		goto g
	}
	Fn12058(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	Fn12725(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn8566(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19760164, 35, 19625136)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn12058(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn12060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, f, L, g, c, N, O, aD, aE, aF, h, i, j, X, Y int32
	var Z, k, l, P, aa, n, ab, ac, ad, ae, o, p, d, Q, R, aG int32
	var aH, aI, q, r, s, af, ag, ah, t, u, S, ai, v, aj, ak, al int32
	var am, w, x, e, T, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		b = int32(uint32(l3) >> 3)
		K = b << 5
		f = l0 + K
		L = b * 56
		g = l0 + L
		if uint32(b) < 8 {
			h = l0
			i = f
			j = g
		} else {
			c = int32(uint32(b) >> 3)
			N = c << 5
			O = c * 56
			aD = Fn12060(m, l0, l0+N, l0+O, c)
			a = m.M
			aE = Fn12060(m, f, f+N, f+O, c)
			a = m.M
			aF = Fn12060(m, g, g+N, g+O, c)
			a = m.M
			h = aD
			i = aE
			j = aF
		}
		X = 4
		Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+X)))
		k = *(*int32)(unsafe.Add(a, uint32(h)))
		l = *(*int32)(unsafe.Add(a, uint32(i)))
		if k == l {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(k) < uint32(l))
		}
		aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
		n = *(*int32)(unsafe.Add(a, uint32(j)))
		if k == n {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(k) < uint32(n))
		}
		if P != ab {
			ae = h
		} else {
			if l == n {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(l) < uint32(n))
			}
			if P^ac != 0 {
				ad = j
			} else {
				ad = i
			}
			ae = ad
		}
		o = l1 + K
		p = l1 + L
		if uint32(b) < 8 {
			q = l1
			r = o
			s = p
		} else {
			d = int32(uint32(b) >> 3)
			Q = d << 5
			R = d * 56
			aG = Fn12060(m, l1, l1+Q, l1+R, d)
			a = m.M
			aH = Fn12060(m, o, o+Q, o+R, d)
			a = m.M
			aI = Fn12060(m, p, p+Q, p+R, d)
			a = m.M
			q = aG
			r = aH
			s = aI
		}
		af = 4
		ag = *(*int32)(unsafe.Add(a, uint32(q+af)))
		ah = *(*int32)(unsafe.Add(a, uint32(r+af)))
		t = *(*int32)(unsafe.Add(a, uint32(q)))
		u = *(*int32)(unsafe.Add(a, uint32(r)))
		if t == u {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(t) < uint32(u))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
		v = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == v {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(t) < uint32(v))
		}
		if S != aj {
			am = q
		} else {
			if u == v {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(u) < uint32(v))
			}
			if S^ak != 0 {
				al = s
			} else {
				al = r
			}
			am = al
		}
		w = l2 + K
		x = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = w
			A = x
		} else {
			e = int32(uint32(b) >> 3)
			T = e << 5
			U = e * 56
			aJ = Fn12060(m, l2, l2+T, l2+U, e)
			a = m.M
			aK = Fn12060(m, w, w+T, w+U, e)
			a = m.M
			aL = Fn12060(m, x, x+T, x+U, e)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 4
		ao = *(*int32)(unsafe.Add(a, uint32(y+an)))
		ap = *(*int32)(unsafe.Add(a, uint32(z+an)))
		B = *(*int32)(unsafe.Add(a, uint32(y)))
		C = *(*int32)(unsafe.Add(a, uint32(z)))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = *(*int32)(unsafe.Add(a, uint32(A+4)))
		D = *(*int32)(unsafe.Add(a, uint32(A)))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 4
	aw = *(*int32)(unsafe.Add(a, uint32(E+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(F+av)))
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+4)))
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k, l, n, v, o, p, q int32
	var r, s, t, u int32
	b = l2
a:
	if b != 0 {
		goto b
	}
	u = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
d:
	u = b
	goto c
b:
	c = l1 + b
	e = -1
	f = c + e
	d = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if e < d {
		s = f
		t = d
		goto e
	}
	g = c + -2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = base.I32_extend8_s(h)
	if i < -64 {
		goto f
	}
	q = g
	r = h & 31
g:
	s = q
	t = r<<6 | d&63
e:
	if t == 48 {
		b = s - l1
		goto a
	}
	goto d
f:
	j = c + -3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = base.I32_extend8_s(k)
	if l < -64 {
		goto h
	}
	o = j
	p = k & 15
i:
	q = o
	r = p<<6 | i&63
	goto g
h:
	n = c + -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n
	p = v&7<<6 | l&63
	goto i
}
func Fn12230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, f, i, d, e, r, s, t, j, u, g int32
	var b, k, l, n, o, p, q int64
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 4294967295
	if uint64(b) < uint64(k) {
		l = b
	} else {
		l = k
	}
	i = f - base.I32_wrap_i64(l)
	if uint32(f) < uint32(i) {
		d = h
	} else {
		d = i
	}
	if uint32(l2) < uint32(d) {
		e = l2
	} else {
		e = d
	}
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		n = base.I64_extend_i32_u(f)
		if uint64(b) < uint64(n) {
			o = b
		} else {
			o = n
		}
		base.MemoryCopy(m, r+base.I32_wrap_i64(o), l1, e)
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b + base.I64_extend_i32_u(e)
	if uint32(l2) <= uint32(d) {
		g = h
	} else {
		s = 0
		p = *(*int64)(unsafe.Add(a, _consts[154]))
		q = 255
		if p&q == q {
			g = s
		} else {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if t != 3 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				u = *(*int32)(unsafe.Add(a, uint32(j)+12))
				m.T0[u].(func(*base.Module, int32))(m, j)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = p
			g = 1
		}
	}
	return g
}
func Fn12408(m *base.Module) {
	a := m.M
	var n, c, o, g, e, p, f, h, i, j, d, b, q, r, k int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn12339(m, c+12, c+8)
	a = m.M
	if o != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
	k = 20541012
f:
	*(*int32)(unsafe.Add(a, _consts[117])) = k
	m.G0 = c + 16
	return
b:
	Fn12371(m, 71)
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
	f = Fn12722(m, p)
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
	b = Fn12722(m, d)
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
	Fn12725(m, f)
	a = m.M
c:
	Fn12371(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = Fn12338(m, b, f)
	a = m.M
	if r == 0 {
		k = b
		goto f
	}
	Fn12725(m, f)
	a = m.M
	Fn12725(m, b)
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
func Fn12459(m *base.Module) {
	a := m.M
	var p, e, q, f, b, g, h, i, r, j, k, s, t, c, l, u int32
	var n, o, v, d, w int32
	_ = v
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[155]))
	if e == p {
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[156]))
		f = e
		b = q
		for {
			g = b + -1
			*(*int32)(unsafe.Add(a, _consts[156])) = g
			if b < 1 {
				n = f
			} else {
				h = b
				i = g
				for {
					r = 0
					j = *(*int32)(unsafe.Add(a, _consts[155]))
					k = 2
					s = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)+132)))
					t = *(*int32)(unsafe.Add(a, uint32(j+h<<(uint(k)%32))))
					m.T0[t].(func(*base.Module, int32))(m, s)
					a = m.M
					c = *(*int32)(unsafe.Add(a, _consts[156]))
					l = c + -1
					*(*int32)(unsafe.Add(a, _consts[156])) = l
					if r < c {
						h = c
						i = l
						continue
					}
					break
					break
				}
				u = *(*int32)(unsafe.Add(a, _consts[155]))
				n = u
			}
			o = 32
			v = 0
			*(*int32)(unsafe.Add(a, _consts[156])) = o
			d = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, _consts[155])) = d
			if d != 0 {
				f = d
				b = o
				continue
			}
			break
			break
		}
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[157])) = uint8(w)
	return
}
func Fn12525(m *base.Module, l0 int32) int64 {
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
	v = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[158])))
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
func Fn12593(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn12616(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, C, D, E, F, j, b, k, q, r, e, s, t, c, u, l int32
	var v, w, f, x, g, y, G, H, I, n, d, z, A, J, K, o int32
	var h, L, N, O, i, p, P, Q int32
	_, _, _ = F, N, O
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= B {
		goto d
	}
	y = 1
e:
	G = Fn12619(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if y != 0 {
		goto b
	}
	n = l0 + 68
f:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == d {
		goto g
	}
	z = d
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	if d != d {
		goto f
	}
	if d&1073741824 == 0 {
		goto b
	}
	A = 1
	Fn12490(m, n, A, A)
	a = m.M
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J&1 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if K == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = o
j:
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+116)) = h
l:
	O = 20542772
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = i
m:
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = p
n:
	P = *(*int32)(unsafe.Add(a, _consts[161]))
	if P != l0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn12725(m, Q)
	a = m.M
	Fn12725(m, l0)
	a = m.M
i:
	return I | G
d:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[159]))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 20542480 {
		goto p
	}
	F = Fn12479(m, 20542480)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	if E&-1073741825 == j {
		g = C
		goto a
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto q
	}
	q = j
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = 1
	if k == 0 {
		g = r
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	s = j | 1073741824
	if e != 0 {
		goto s
	}
	t = s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if e == 0 {
		g = r
		goto a
	}
	c = e
u:
	if c&1073741824 != 0 {
		w = c
		goto v
	}
	u = c | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == c {
		goto w
	}
	v = l
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if l != c {
		goto y
	}
	w = u
v:
	Fn12491(m, b, w, 1)
	a = m.M
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto z
	}
	x = s
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if f != 0 {
		c = f
		goto u
	}
	g = 1
a:
	y = base.B2i32(g == 0)
	goto e
q:
	q = k
	goto r
s:
	t = e
	goto t
w:
	v = u
	goto x
z:
	x = f
	goto A
g:
	z = 0
	goto h
c:
	goto l
k:
	L = *(*int32)(unsafe.Add(a, _consts[159]))
	if L == 20542480 {
		goto B
	}
	N = Fn12479(m, 20542480)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, _consts[162])) = h
	goto c
}
func Fn12661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
