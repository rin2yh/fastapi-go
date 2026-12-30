//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p55"
	"math"
	"unsafe"
)

func Fn63(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = Fn4493(m)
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
	b = Fn2579(m, 8208)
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
func Fn92(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, z, A, c, al, B, C, D, E, F, am, h, an, i, ao, G int32
	var j, ap, q, d, H, I, J, K, r, L, N, O, s, P, Q, aq int32
	var f, R, S, T, k, U, V, ar, t, u, W, b, X, Y, as, v int32
	var at, l, au, n, av, Z, o, aw, w, e, aa, ab, ac, ad, x, ae int32
	var af, ag, y, ah, ai, ax, g, aj, ak, ay int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if z != 0 {
		goto f
	}
	A = 2732
g:
	c = *(*int32)(unsafe.Add(a, uint32(p+A)))
	if c == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[0]))
		return al
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if B != 0 {
		goto h
	}
	C = -1
i:
	D = C + l1
	if z != 0 {
		goto j
	}
	E = 8
k:
	F = *(*int32)(unsafe.Add(a, uint32(p+E)))
	if uint32(c) <= uint32(F) {
		S = F
		goto l
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto m
	}
	R = c - c
n:
	S = c + R
l:
	if D < 1 {
		b = c
		goto e
	}
	T = D
	k = c
o:
	U = 10
	V = Fn9533(m, k, U)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ar == U {
		goto p
	}
	t = 0
q:
	if t == 0 {
		b = k
		goto e
	}
	u = t + 1
	if uint32(S) < uint32(u) {
		b = k
		goto e
	}
	W = T + -1
	if W != 0 {
		T = W
		k = u
		goto o
	}
	b = u
e:
	X = 10
	Y = Fn9533(m, b, X)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if as == X {
		goto r
	}
	v = 0
s:
	if v != 0 {
		ak = v
		goto t
	}
	if b&3 == 0 {
		e = b
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 0 {
		goto u
	}
	aj = b - b
v:
	ak = b + aj
t:
	ay = Fn3308(m, b, ak-b, 0, 16913575, 0)
	a = m.M
	return ay
f:
	A = 16
	goto g
h:
	C = 0 - B
	goto i
j:
	E = 20
	goto k
c:
	R = f - c
	goto n
a:
	H = d + -5
	I = d + -4
w:
	J = 4
	K = H + J
	r = I + J
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = r
		goto w
	}
	O = K
	s = r
x:
	P = 1
	Q = O + P
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		O = Q
		s = s + P
		goto x
	}
	f = Q
	goto c
m:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ao == 0 {
		f = i
		goto c
	}
	G = 3
	j = c + G
	if j&G == 0 {
		d = j
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap == 0 {
		f = j
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		f = q
		goto c
	}
	d = q
	goto a
p:
	t = V
	goto q
r:
	v = Y
	goto s
d:
	aj = g - b
	goto v
b:
	aa = e + -5
	ab = e + -4
y:
	ac = 4
	ad = aa + ac
	x = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = x
		goto y
	}
	ag = ad
	y = x
z:
	ah = 1
	ai = ag + ah
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ax != 0 {
		ag = ai
		y = y + ah
		goto z
	}
	g = ai
	goto d
u:
	l = b + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		g = l
		goto d
	}
	n = b + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av == 0 {
		g = n
		goto d
	}
	Z = 3
	o = b + Z
	if o&Z == 0 {
		e = o
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		g = o
		goto d
	}
	w = b + 4
	if w&3 != 0 {
		g = w
		goto d
	}
	e = w
	goto b
}
func Fn118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn4454(m, S, 16920993, g)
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
	c = Fn3308(m, b, E, 1, F, F)
	a = m.M
	if c == 0 {
		l = h
		goto c
	}
	G = l0 + 20
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	H = Fn1701(m, aa, c)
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
	Fn2323(m, c)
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
	Fn2323(m, c)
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
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ai, 16875858)
	a = m.M
	q = ah
e:
	l = q
	goto c
m:
	d = Fn5197(m, ag, 28)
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
func Fn167(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 717 {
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
	P = Fn64(m, l0)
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
	if S != 49 {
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
	V = Fn64(m, l0)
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
	if Y != 716 {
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn200(m *base.Module, l0 int32) {
	a := m.M
	var w, c, g, h, b, d, i, j, x, k, l, n, o, y, z, p int32
	var A, q, r, s, B, C, D, t, E, F, f, G, H, e, u, I int32
	var J, v, K int32
	w = m.G0
	c = w - 16
	m.G0 = c
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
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
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z != 0 {
		goto d
	}
	p = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn165(m, l0)
	a = m.M
	if q == 0 {
		goto e
	}
	r = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s == 4000 {
		goto h
	}
	B = Fn5331(m)
	a = m.M
	C = Fn4006(m, B, 1)
	a = m.M
	if C == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if D != 0 {
		e = 0
		goto a
	}
	t = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = Fn70(m, l0, 698)
	a = m.M
	if F == 0 {
		goto f
	}
	f = Fn74(m, l0)
	a = m.M
	if f == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G == 0 {
		e = f
		goto a
	}
	H = Fn4469(m)
	a = m.M
	if H == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	e = 0
a:
	u = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + -1
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = q
d:
	v = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + -1
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, y, 16891482)
	a = m.M
	goto c
g:
	d = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = 8192
	if uint32(i+j) < uint32(d) {
		o = 0
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if x != 0 {
		l = 1
		n = i
		goto l
	}
	Fn4007(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = base.B2i32(uint32(d) <= uint32(k+j))
	n = k
l:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(d))
k:
	m.G0 = d
	if o == 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	goto j
}
func Fn218(m *base.Module, l0 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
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
	Y = Fn5331(m)
	a = m.M
	Z = Fn4006(m, Y, 1)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	Fn95(m, l0)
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
	ac = Fn64(m, l0)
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
	ap = Fn5331(m)
	a = m.M
	aq = Fn4006(m, ap, 1)
	a = m.M
	if aq == 0 {
		goto p
	}
o:
	Fn95(m, l0)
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
	at = Fn64(m, l0)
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
	aG = Fn5331(m)
	a = m.M
	aH = Fn4006(m, aG, 1)
	a = m.M
	if aH == 0 {
		goto s
	}
r:
	Fn95(m, l0)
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
	aK = Fn64(m, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, W, 16891482)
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
	Fn4007(m, e)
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
	ah = Fn70(m, l0, 527)
	a = m.M
	if ah == 0 {
		goto w
	}
	n = Fn76(m, l0)
	a = m.M
	if n == 0 {
		b = g
		goto a
	}
	H = 20
	ai = *(*int32)(unsafe.Add(a, uint32(n+H)))
	aj = *(*int32)(unsafe.Add(a, uint32(n+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	o = Fn3767(m, ag, af, ai, aj, ak)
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
	am = Fn4469(m)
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
	ay = Fn70(m, l0, 528)
	a = m.M
	if ay == 0 {
		goto y
	}
	q = Fn76(m, l0)
	a = m.M
	if q == 0 {
		c = h
		goto b
	}
	N = 20
	az = *(*int32)(unsafe.Add(a, uint32(q+N)))
	aA = *(*int32)(unsafe.Add(a, uint32(q+24)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	r = Fn3768(m, ax, aw, az, aA, aB)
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
	aD = Fn4469(m)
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
	aP = Fn70(m, l0, 529)
	a = m.M
	if aP == 0 {
		goto A
	}
	t = Fn76(m, l0)
	a = m.M
	if t == 0 {
		d = i
		goto c
	}
	S = 20
	aQ = *(*int32)(unsafe.Add(a, uint32(t+S)))
	aR = *(*int32)(unsafe.Add(a, uint32(t+24)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	u = Fn3769(m, aO, aN, aQ, aR, aS)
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
	aU = Fn4469(m)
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
func Fn248(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	P = Fn64(m, l0)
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
	V = Fn64(m, l0)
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn250(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, i, t, j, k, l, n, u, v, o, e, p int32
	var w, q, x, r, d, s, y int32
	f = l0 + 88
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
	if g == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto d
	}
	Fn5245(m, 16794901, 17018182)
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
	p = Fn226(m, l0)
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
	q = Fn225(m, l0)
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
	r = Fn287(m, l0)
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
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, u, 16891482)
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
	Fn4007(m, b)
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
func Fn258(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, e, q, r, O, s, t, u, v, P, w, Q, x, i int32
	var R, S, T, j, U, y, V, z, A, c, B, C, W, f, X, Y int32
	var D, k, Z, E, aa, ab, d, F, l, n, G, ac, g, ad, ae, af int32
	var H, I, ag, J, ah, K, ai, L, h, N, aj int32
	_, _ = Z, ag
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto f
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		h = w
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != R {
		j = i
		goto g
	}
	S = Fn64(m, l0)
	a = m.M
	if S < 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = T
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(U+j<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if V != 16 {
		z = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	z = y
i:
	A = z
j:
	if A == 0 {
		goto k
	}
	c = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = 16862359
	W = m.G0
	f = W - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == c {
		goto l
	}
	Y = Fn4469(m)
	a = m.M
	if Y != 0 {
		goto e
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	k = 0
	Z = Fn89(m, l0, B, k, k, k, -1, C, c)
	a = m.M
e:
	m.G0 = f + 16
	J = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if K == J {
		L = J
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ai
n:
	if L == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
a:
	N = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + -1
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, P, 16891482)
	a = m.M
	goto d
f:
	e = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = 8192
	if uint32(q+r) < uint32(e) {
		v = 0
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if O != 0 {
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
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	h = w
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto j
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if E != 0 {
		d = E
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+(D+-1)<<2)))
	d = ab
q:
	F = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if F != -1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != G {
		goto s
	}
	g = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	af = *(*int32)(unsafe.Add(a, uint32(d+20)))
	H = ad + 1
	if H != 0 {
		goto t
	}
	I = -1
u:
	ag = Fn89(m, l0, B, ae, g, af, I, C, c)
	a = m.M
	goto e
r:
	g = F + 1
	goto b
s:
	if G == 0 {
		g = n - 0
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+2708)))
	g = n - ac
	goto b
t:
	I = H
	goto u
}
func Fn265(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 7 {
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
	P = Fn64(m, l0)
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
	if S != 9 {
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
	V = Fn64(m, l0)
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
	if Y != 23 {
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn274(m *base.Module, l0 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn5245(m, 16794901, 17018182)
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
	q = Fn244(m, l0)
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
	C = Fn64(m, l0)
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, y, 16891482)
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
	Fn4007(m, b)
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
func Fn282(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, e, l, n, c, f, o, p, F, q, r, s, t, G, u, H int32
	var v, g, I, J, K, h, L, b, N, O, w, x, P, Q, y, R int32
	var S, T, U, z, d, A, V, W, X, i, Y, B, Z, C, j, k int32
	var D, aa int32
	E = m.G0
	e = E - 16
	m.G0 = e
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto b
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
c:
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		k = u
		goto d
	}
	v = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(v)))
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
	b = *(*int32)(unsafe.Add(a, uint32(L+h<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 1 {
		z = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = Fn793(m, O)
	a = m.M
	if w != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	if d == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != V {
		i = A
		goto k
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = X
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z != 22 {
		C = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	C = B
m:
	j = C
n:
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	k = 19666912
d:
	D = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + -1
	m.G0 = e + 16
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, G, 16891482)
	a = m.M
	goto c
g:
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(f) {
		t = 0
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if F != 0 {
		r = 1
		s = o
		goto p
	}
	Fn4007(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(f) <= uint32(q+p))
	s = q
p:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(f))
o:
	m.G0 = f
	if t == 0 {
		goto c
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	k = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
e:
	d = z
	goto a
j:
	x = Fn75(m, l0, w)
	a = m.M
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = 20
	R = *(*int32)(unsafe.Add(a, uint32(b+y)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	U = Fn3795(m, x, 1, P, Q, R, S, T)
	a = m.M
	z = U
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto n
}
func Fn299(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 54 {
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
	P = Fn64(m, l0)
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
	if S != 11 {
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
	V = Fn64(m, l0)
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
	if Y != 26 {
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn301(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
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
	H = Fn64(m, l0)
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
	N = Fn64(m, l0)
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
	x = Fn793(m, R)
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
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, E, 16891482)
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
	Fn4007(m, c)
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
	y = Fn75(m, l0, x)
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
	X = Fn3795(m, y, 1, S, T, U, V, W)
	a = m.M
	A = X
	goto f
}
func Fn378(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 16 {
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
	P = Fn64(m, l0)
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
	if S != 35 {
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
	V = Fn64(m, l0)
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
	if Y != 17 {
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn392(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, c, k, l, b, d, n, o, C, p, q, r, s, D, t, E int32
	var u, e, F, G, H, f, I, v, J, w, g, x, K, L, N, h int32
	var O, y, P, z, i, j, A, Q int32
	B = m.G0
	c = B - 16
	m.G0 = c
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto a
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
b:
	t = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		j = t
		goto c
	}
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != F {
		f = e
		goto f
	}
	G = Fn64(m, l0)
	a = m.M
	if G < 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = H
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(I+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J != 4 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != K {
		h = x
		goto j
	}
	L = Fn64(m, l0)
	a = m.M
	if L < 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(O+h<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P != 5 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	j = 19666912
c:
	A = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + -1
	m.G0 = c + 16
	return j
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, D, 16891482)
	a = m.M
	goto b
e:
	d = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = 8192
	if uint32(n+o) < uint32(d) {
		s = 0
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		q = 1
		r = n
		goto o
	}
	Fn4007(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b+788)))
	q = base.B2i32(uint32(d) <= uint32(p+o))
	r = p
o:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(d))
n:
	m.G0 = d
	if s == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	j = t
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto m
}
func Fn405(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, i, j, b, d, k, l, y, n, o, p, q, z, r, A int32
	var s, e, B, C, D, f, E, t, F, u, g, v, h, w, G int32
	x = m.G0
	c = x - 16
	m.G0 = c
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto a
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
b:
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		h = r
		goto c
	}
	s = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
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
	t = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 698 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	u = t
h:
	g = u
i:
	if g == 0 {
		goto d
	}
	v = Fn261(m, l0)
	a = m.M
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = 19666912
c:
	w = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G + -1
	m.G0 = c + 16
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, z, 16891482)
	a = m.M
	goto b
e:
	d = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = 8192
	if uint32(k+l) < uint32(d) {
		q = 0
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		o = 1
		p = k
		goto k
	}
	Fn4007(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = base.B2i32(uint32(d) <= uint32(n+l))
	p = n
k:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(d))
j:
	m.G0 = d
	if q == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	h = r
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
}
func Fn406(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, G, q, r, s, t, H, I, u, c, v int32
	var J, K, L, f, N, w, O, x, g, P, y, z, Q, R, S, h int32
	var T, A, U, B, i, V, C, W, X, Y, j, Z, D, aa, E, k int32
	var e, F, ab int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if c != J {
		f = c
		goto f
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = L
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O != v {
		x = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	x = w
h:
	g = x
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto a
	}
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != Q {
		h = z
		goto j
	}
	R = Fn64(m, l0)
	a = m.M
	if R < 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U != y {
		B = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	B = A
l:
	i = B
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != W {
		j = C
		goto n
	}
	X = Fn64(m, l0)
	a = m.M
	if X < 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Y
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Z+j<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa != 11 {
		E = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	E = D
p:
	k = E
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	F = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, H, 16891482)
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
	G = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if G != 0 {
		r = 1
		s = o
		goto s
	}
	Fn4007(m, b)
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
func Fn415(m *base.Module, l0 int32) int32 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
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
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 23 {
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
	P = Fn64(m, l0)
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
	if S != 7 {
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
	V = Fn64(m, l0)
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
	if Y != 22 {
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
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16891482)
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
	Fn4007(m, b)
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
func Fn449(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, e, b, g, p, h, i, q, j, k, l, r, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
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
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, az, f, G, aA, H, d, z, A, B, C, I, J, K, aB, j int32
	var k, l, L, N, O, D, h, aC, E, P, Q, R, S, g, n, aD int32
	var o, aE, F, T, U, e, V, p, W, X, q, Y, Z, r, aa, ab int32
	var s, ac, ad, t, ae, af, aF, aG, ag, ah, ai, aj, i, aH, aI, ak int32
	var u, al, am, v, an, ao, w, ap, aq, x, ar, as, y, at, au, aJ int32
	var aK, av, aw, ax, ay int32
	var c int64
	_, _, _ = az, aB, aH
	b = Fn2580(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto t
	}
	az = Fn4493(m)
	a = m.M
u:
	if b == 0 {
		ay = 0
		goto m
	}
	aA = Fn9540(m, l0)
	a = m.M
	H = aA + 2
	d = Fn2579(m, H)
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
	Fn2582(m, V)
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
	Fn2323(m, p)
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
	Fn2323(m, q)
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
	Fn2323(m, r)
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
	Fn2323(m, s)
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
	Fn2323(m, t)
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
	Fn2582(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if ah == 0 {
		goto B
	}
	Fn2582(m, ah)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ai == 0 {
		goto C
	}
	Fn2582(m, ai)
	a = m.M
C:
	Fn2582(m, b)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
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
	aB = Fn4493(m)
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
	T = Fn2581(m, d, F)
	a = m.M
	if T != 0 {
		U = T
		goto q
	}
	Fn2582(m, d)
	a = m.M
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = e
	*(*int32)(unsafe.Add(a, uint32(b+2728))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	aj = 5
	i = Fn2579(m, 6)
	a = m.M
	if i != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aH = Fn4493(m)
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
	Fn2582(m, ak)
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
	Fn2323(m, u)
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
	Fn2323(m, v)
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
	Fn2323(m, w)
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
	Fn2323(m, x)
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
	Fn2323(m, y)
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
	Fn2582(m, av)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if aw == 0 {
		goto O
	}
	Fn2582(m, aw)
	a = m.M
O:
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ax == 0 {
		goto P
	}
	Fn2582(m, ax)
	a = m.M
P:
	Fn2582(m, b)
	a = m.M
	return 0
J:
	base.MemoryCopy(m, i, int32(16980459), aj)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aj))) = uint8(aI)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 46
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	ay = b
	goto m
}
func Fn539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 60)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16777680
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 56)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16943628
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 52)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17031053
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 44)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16980149
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 48)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16979947
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 4)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17003085
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, d, k, e, f, g, l, h, n, o, p, q, r, i int32
	_ = r
	j = m.G0
	c = 16
	b = j - c
	m.G0 = b
	d = Fn540(m, l0, l1, c)
	a = m.M
	if d != 19620436 {
		i = d
	} else {
		k = 0
		e = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = f
			if f != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		g = 4
		l = *(*int32)(unsafe.Add(a, uint32(l1+g)))
		h = 12
		n = *(*int32)(unsafe.Add(a, uint32(l+h)))
		o = *(*int32)(unsafe.Add(a, uint32(l0+g)))
		p = *(*int32)(unsafe.Add(a, uint32(o+h)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17021101
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		r = Fn4454(m, q, 17025835, b)
		a = m.M
		i = k
	}
	m.G0 = b + 16
	return i
}
func Fn549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 136)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16975358
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 116)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16984757
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 120)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 16984865
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, d, e, f, k, g, l, n, o, p, q, h int32
	_ = q
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn540(m, l0, l1, 12)
	a = m.M
	if c != 19620436 {
		h = c
	} else {
		j = 0
		d = *(*int32)(unsafe.Add(a, _consts[9]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[9])) = e
			if e != 0 {
			} else {
				Fn2323(m, 19620436)
				a = m.M
			}
		}
		f = 4
		k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		g = 12
		l = *(*int32)(unsafe.Add(a, uint32(k+g)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = 17031056
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 17025835, b)
		a = m.M
		h = j
	}
	m.G0 = b + 16
	return h
}
func Fn571(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == h {
		goto b
	}
	Fn4458(m, f, q, b)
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
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 17025241, c)
	a = m.M
	d = t
	goto a
}
func Fn572(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == h {
		goto b
	}
	Fn4458(m, f, q, b)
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
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 17025280, c)
	a = m.M
	d = t
	goto a
}
func Fn573(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == h {
		goto b
	}
	Fn4458(m, f, q, b)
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
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+40)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 17025086, c)
	a = m.M
	d = t
	goto a
}
func Fn574(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Fn3310(m, 16896653)
	a = m.M
	if b == h {
		goto b
	}
	Fn4458(m, f, q, b)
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
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4454(m, u, 17025319, c)
	a = m.M
	d = t
	goto a
}
func Fn593(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, D, E, F, d, o, p, e, q, h, i, G, H, r int32
	var b, s, t, u, v, j, w, I, x, J, c, y, K, f, z, A int32
	var B, C, g int32
	if l0 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if D != 0 {
		g = k
		goto a
	}
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn3310(m, 16896653)
	a = m.M
	if d == E {
		goto b
	}
	Fn4458(m, l, F, d)
	a = m.M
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
	return 0
a:
	return g
d:
	e = 0
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	if i == q {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = H + -1
	Fn2386(m, i)
	a = m.M
	b = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | I&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	x = s + 3824
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	c = b
h:
	if c == 0 {
		g = e
		goto a
	}
	y = 0
	K = Fn1710(m, c, l0)
	a = m.M
	if K < y {
		goto i
	}
	f = 19619644
j:
	if f != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = e
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
l:
	c = q
	goto h
f:
	r = Fn4588(m, 19608672)
	a = m.M
	if r == 0 {
		goto l
	}
	b = r
	goto g
k:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	g = c
	goto a
i:
	f = y
	goto j
}
func Fn606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, e, r, n, o, Q, R, s, S, t, T, u, U, v, g, w int32
	var x, p, V, b, q, W, X, Y, y, z, c, Z, A, B, aa, C int32
	var ab, D, E, ac, F, G, H, ad, f, I, J, K, h, i, j, L int32
	var k, l, N, O, d int32
	_ = ac
	P = m.G0
	e = P - 16
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19611248 {
		goto f
	}
	if r == 19614240 {
		goto f
	}
	n = Fn506(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if n != 0 {
		k = n
		l = 1
		goto g
	}
	o = 0
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if s == o {
		t = o
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = S
j:
	T = Fn4470(m, t, Q)
	a = m.M
	if T != 0 {
		goto k
	}
	d = -1
a:
	m.G0 = e + 16
	return d
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		d = l
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		d = l
		goto a
	}
	Fn2323(m, k)
	a = m.M
	d = l
	goto a
f:
	p = e + 12
	V = m.G0
	b = V - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19614240 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if W&536870912 != 0 {
		goto b
	}
	X = Fn2866(m, q, 19614240)
	a = m.M
	if X != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = -1
h:
	m.G0 = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		d = j
		goto a
	}
	k = L
	l = j
	goto g
k:
	u = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	v = U + 88
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if g == u {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	d = o
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Y != 19646544 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if y != -1 {
		H = y
		goto i
	}
l:
	z = Fn2347(m, l1)
	a = m.M
	if z != -1 {
		H = z
		goto i
	}
	c = Fn4477(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if Z == A {
		goto m
	}
	Fn4456(m, c)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = -1
	goto h
i:
	ad = Fn1934(m, l0, l1, H, b+12)
	a = m.M
	if ad != -3 {
		goto n
	}
	h = 0
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	j = i
	goto h
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B != 19614240 {
		goto o
	}
	D = 17017318
	E = A
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ac = Fn4454(m, E, D, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
o:
	aa = Fn2866(m, B, 19614240)
	a = m.M
	if aa != 0 {
		goto q
	}
	C = 17017359
r:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	D = C
	E = ab
	goto p
q:
	C = 17017318
	goto r
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		I = 0
		h = I
		i = I
		goto e
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		h = f
		i = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	h = f
	i = J
	goto e
}
func Fn607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, g, C, n, o, D, E, F, e, p, q, h, r, s, t, G int32
	var H, c, u, I, v, J, K, L, d, w, x, i, b, j, N, y int32
	var l, k, z, A, f int32
	B = m.G0
	g = B - 16
	m.G0 = g
	if l0 != 0 {
		goto f
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if o == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if D != 0 {
		goto a
	}
g:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == E {
		goto a
	}
	Fn4458(m, n, F, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	j = 0
	N = m.G0
	y = 16
	l = N - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	Fn4472(m, 17020426, j, j)
	a = m.M
	m.G0 = l + y
	f = j
b:
	m.G0 = g + 16
	return f
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		f = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		f = b
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		f = b
		goto b
	}
	Fn2323(m, k)
	a = m.M
	f = b
	goto b
f:
	h = g + 12
	if l1 != 0 {
		goto i
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if t == r {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if G != 0 {
		i = -1
		goto c
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, s, H, 16896653)
	a = m.M
	b = -1
e:
	if -1 < b {
		goto h
	}
	goto a
c:
	b = i
	goto e
i:
	c = Fn3310(m, l1)
	a = m.M
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		b = -1
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 19611248 {
		goto k
	}
	if u != 19614240 {
		goto l
	}
k:
	I = Fn1954(m, l0, c, h)
	a = m.M
	d = I
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		i = d
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		i = d
		goto c
	}
	Fn2323(m, c)
	a = m.M
	i = d
	goto c
l:
	v = Fn506(m, l0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		d = 1
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	L = Fn4474(m, K)
	a = m.M
	if L == 0 {
		d = -1
		goto d
	}
	Fn4479(m)
	a = m.M
	d = J
	goto d
}
func Fn694(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn674(m, l0, d)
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
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = Fn1228(m, s)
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
func Fn702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, o, e, K, x, p, L, c, i, N, O, P, j, k, y int32
	var z, A, q, g, B, h, C, Q, r, R, s, f, D, E, S, F int32
	var t, u, T, G, H, I, v, U, d, l, V, W, X, n, w int32
	J = m.G0
	b = J - 32
	m.G0 = b
	o = Fn2953(m, l0, 0)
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
	x = 17018115
	p = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	i = Fn5126(m, x, p)
	a = m.M
	if i < p {
		j = p
		goto a
	}
	if i != 0 {
		goto i
	}
	j = 19619644
a:
	m.G0 = c + 16
	w = j
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	switch e {
	case 0:
		t = 19697544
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
	f = Fn3297(m, e, s)
	a = m.M
	if f != 0 {
		goto o
	}
	u = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16983260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	G = 17018106
	H = 16
	I = b + H
	v = 0
	U = m.G0
	d = U - H
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	l = Fn5126(m, G, v)
	a = m.M
	if l < v {
		n = v
		goto c
	}
	if l != 0 {
		goto p
	}
	n = 19619644
c:
	m.G0 = d + 16
	w = n
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if i == 1 {
		O = Fn5127(m, c+8, c+4)
		a = m.M
		j = O
		goto a
	}
	P = Fn5128(m, c+8, c+4, 0, i)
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
	A = z*24 + 19724404
r:
	u = A
	goto f
q:
	A = z<<5 + 19723380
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
		W = Fn5127(m, d+8, d+4)
		a = m.M
		n = W
		goto c
	}
	X = Fn5128(m, d+8, d+4, 0, l)
	a = m.M
	n = X
	goto c
}
func Fn710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, c, n, d, e, f, g, h, i, o, p, q, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k == 0 {
		j = 19619644
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if 0 < l {
		goto c
	}
	b = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn2323(m, c)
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
	return 19619644
a:
	return j
c:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, q, 16923658)
	a = m.M
	j = p
	goto a
}
func Fn843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ak, c, o, al, f, g, C, D, E, F, am, G, H, an, I int32
	var J, ao, p, ap, aq, q, K, h, L, N, O, P, ar, Q, R, as int32
	var S, T, at, r, au, av, s, aw, d, j, t, ax, b, ay, U, V int32
	var az, aA, aB, aC, aD, W, u, aE, aF, aG, X, Y, Z, aH, aI, aJ int32
	var k, v, w, aa, ab, ac, x, y, ad, ae, z, l, af, ag, A, ah int32
	var ai, B, aj, e, n int32
	_ = aD
	i = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	o = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if uint32(l2+-1) < 3 {
		goto r
	}
	al = Fn4626(m, 16787775, l2, 1, 3)
	a = m.M
	if al == 0 {
		n = i
		goto b
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		d = o
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = c + 12
	if g == 19619644 {
		p = 1
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 19610276 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(F) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = am * (G - F&3)
	q = G
h:
	if q == 0 {
		n = i
		goto b
	}
	if l2 == 2 {
		d = o
		goto f
	}
	K = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = c + K
	if h == 19619644 {
		r = 1
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O != 19610276 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(P) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ar * (Q - P&3)
	s = Q
j:
	if s == 0 {
		n = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aw
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = m.G0
	b = ax - 64
	m.G0 = b
	ay = Fn517(m, f)
	a = m.M
	if ay != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if V == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(V+132)))
	if az != 0 {
		goto u
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = Fn4454(m, aC, 17023699, b)
	a = m.M
	e = aB
a:
	m.G0 = b + 64
	n = e
b:
	m.G0 = c + 16
	return n
k:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, D, aq, 16920040)
	a = m.M
	q = ap
	goto h
c:
	q = p
	goto h
g:
	H = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if H == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+132)))
	if an == 0 {
		goto k
	}
	I = Fn507(m, g, 0)
	a = m.M
	if I != -1 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if J == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ao != 0 {
		p = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	p = 1
	goto c
m:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, N, av, 16920040)
	a = m.M
	s = au
	goto j
d:
	s = r
	goto j
i:
	R = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if R == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(R+132)))
	if as == 0 {
		goto m
	}
	S = Fn507(m, h, 0)
	a = m.M
	if S != -1 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if T == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if at != 0 {
		r = 0
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	r = 1
	goto d
e:
	if j < d {
		x = j
		goto o
	}
	if d <= -1 {
		goto v
	}
	x = d
o:
	y = 0
	ad = t + j
	if y < ad {
		goto w
	}
	ae = y
x:
	if t < 0 {
		goto y
	}
	z = t
z:
	l = x - z
	if l < 0 {
		B = y
		goto p
	}
	if k != 0 {
		goto A
	}
	af = l + 1
	if af < l {
		goto B
	}
	ag = af
C:
	B = ag
p:
	aj = Fn1812(m, B)
	a = m.M
	if v != 0 {
		e = aj
		goto a
	}
	Fn519(m, b+16)
	a = m.M
	e = aj
	goto a
s:
	if f != 0 {
		goto D
	}
	Y = 1
	k = Y
	v = Y
	w = b + 63
	goto e
u:
	W = 0
	u = Fn507(m, f, W)
	a = m.M
	if u != -1 {
		goto E
	}
	aE = Fn4469(m)
	a = m.M
	if aE == 0 {
		goto q
	}
	e = W
	goto a
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(u)
	X = 1
	k = X
	v = X
	w = b + 63
	goto e
q:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aG, 17018645)
	a = m.M
	e = aF
	goto a
E:
	if uint32(u) < 256 {
		goto F
	}
	goto q
D:
	Z = 0
	aH = Fn524(m, f, b+16, Z)
	a = m.M
	if aH != 0 {
		e = Z
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = aI
	v = 0
	w = aJ
	goto e
v:
	aa = d + j
	ab = 0
	if ab < aa {
		goto G
	}
	ac = ab
H:
	x = ac
	goto o
G:
	ac = aa
	goto H
w:
	ae = ad
	goto x
y:
	z = ae
	goto z
A:
	A = 0
	ah = Fn653(m, l0+16+z, l, w, k, 2147483647, A)
	a = m.M
	if A < ah {
		goto I
	}
	ai = A
J:
	B = ai
	goto p
B:
	ag = 2147483647
	goto C
I:
	ai = ah
	goto J
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, b, g, F, G, c, n, o, p, q, H, r, s, I, t int32
	var u, J, h, K, L, i, v, d, w, x, y, z, N, A, B, O int32
	var C, D, P, j, Q, R, k, S, l, T, U, V, f int32
	e = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	F = Fn4626(m, 16874418, l2, 1, 3)
	a = m.M
	if F == 0 {
		f = e
		goto a
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = N * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn660(m, l0+16, T, 16874418, G, U, l, 1)
	a = m.M
	f = V
a:
	m.G0 = b + 16
	return f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, L, 16920040)
	a = m.M
	i = K
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if I == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if J != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, R, 16920040)
	a = m.M
	k = Q
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if O == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if P != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, b, g, H, I, c, n, o, p, q, J, r, s, K, t int32
	var u, L, h, N, O, i, v, d, w, x, y, z, P, A, B, Q int32
	var C, D, R, j, S, T, k, U, l, V, W, E, X, F, f int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	H = Fn4626(m, 16921543, l2, 1, 3)
	a = m.M
	if H == 0 {
		f = e
		goto a
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = P * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn652(m, l0+16, V, I, W, l, 1)
	a = m.M
	if E == -2 {
		F = 0
		goto n
	}
	X = Fn1812(m, E)
	a = m.M
	F = X
n:
	f = F
a:
	m.G0 = b + 16
	return f
i:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, O, 16920040)
	a = m.M
	i = N
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if K == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if L != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, T, 16920040)
	a = m.M
	k = S
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if Q == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, H, b, g, I, J, c, n, o, p, q, K, r, s, L, t int32
	var u, N, h, O, P, i, v, d, w, x, y, z, Q, A, B, R int32
	var C, D, S, j, T, U, k, V, l, W, X, E, Y, Z, aa, F int32
	var G, f int32
	e = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	I = Fn4626(m, 16781838, l2, 1, 3)
	a = m.M
	if I == 0 {
		f = e
		goto a
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn652(m, l0+16, W, J, X, l, 1)
	a = m.M
	switch E + 2 {
	case 0:
		F = 0
		goto n
	case 1:
		goto o
	default:
	}
	aa = Fn1812(m, E)
	a = m.M
	F = aa
n:
	G = F
p:
	f = G
a:
	m.G0 = b + 16
	return f
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, P, 16920040)
	a = m.M
	i = O
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if L == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, U, 16920040)
	a = m.M
	k = T
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if R == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
o:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Z, 16920436)
	a = m.M
	G = Y
	goto p
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, b, g, H, I, c, n, o, p, q, J, r, s, K, t int32
	var u, L, h, N, O, i, v, d, w, x, y, z, P, A, B, Q int32
	var C, D, R, j, S, T, k, U, l, V, W, E, X, F, f int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	H = Fn4626(m, 16921542, l2, 1, 3)
	a = m.M
	if H == 0 {
		f = e
		goto a
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = P * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn652(m, l0+16, V, I, W, l, -1)
	a = m.M
	if E == -2 {
		F = 0
		goto n
	}
	X = Fn1812(m, E)
	a = m.M
	F = X
n:
	f = F
a:
	m.G0 = b + 16
	return f
i:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, O, 16920040)
	a = m.M
	i = N
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if K == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if L != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, T, 16920040)
	a = m.M
	k = S
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if Q == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, H, b, g, I, J, c, n, o, p, q, K, r, s, L, t int32
	var u, N, h, O, P, i, v, d, w, x, y, z, Q, A, B, R int32
	var C, D, S, j, T, U, k, V, l, W, X, E, Y, Z, aa, F int32
	var G, f int32
	e = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	I = Fn4626(m, 16781793, l2, 1, 3)
	a = m.M
	if I == 0 {
		f = e
		goto a
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn652(m, l0+16, W, J, X, l, -1)
	a = m.M
	switch E + 2 {
	case 0:
		F = 0
		goto n
	case 1:
		goto o
	default:
	}
	aa = Fn1812(m, E)
	a = m.M
	F = aa
n:
	G = F
p:
	f = G
a:
	m.G0 = b + 16
	return f
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, P, 16920040)
	a = m.M
	i = O
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if L == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, U, 16920040)
	a = m.M
	k = T
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if R == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
o:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Z, 16920436)
	a = m.M
	G = Y
	goto p
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, b, g, F, G, c, n, o, p, q, H, r, s, I, t int32
	var u, J, h, K, L, i, v, d, w, x, y, z, N, A, B, O int32
	var C, D, P, j, Q, R, k, S, l, T, U, V, f int32
	e = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	F = Fn4626(m, 16874407, l2, 1, 3)
	a = m.M
	if F == 0 {
		f = e
		goto a
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 19619644 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19610276 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 19619644 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 19610276 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = N * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn660(m, l0+16, T, 16874407, G, U, l, -1)
	a = m.M
	f = V
a:
	m.G0 = b + 16
	return f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, o, L, 16920040)
	a = m.M
	i = K
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if I == 0 {
		goto i
	}
	t = Fn507(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if J != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4466(m, x, R, 16920040)
	a = m.M
	k = Q
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if O == 0 {
		goto k
	}
	C = Fn507(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if P != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, c, h, o, E, p, F, G, i, q, f, r, s, d int32
	var t, u, v, H, j, I, w, x, J, k, y, g, z, A, e, B int32
	var C, K, l int32
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if n < o {
		v = *(*int32)(unsafe.Add(a, uint32(l0+o)))
		if v != 0 {
			K = Fn898(m, c, v, l0, l1, l2)
			a = m.M
			l = K
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(h+12)))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
			j = 0
			I = *(*int32)(unsafe.Add(a, _consts[1]))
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
						Fn2323(m, g)
						a = m.M
					}
				}
			}
			e = Fn3324(m, 16868682, x)
			a = m.M
			if e == 0 {
			} else {
				Fn4458(m, c, I, e)
				a = m.M
				B = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < B {
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = C
					if C != 0 {
					} else {
						Fn2323(m, e)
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
		F = *(*int32)(unsafe.Add(a, _consts[1]))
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
					Fn2323(m, f)
					a = m.M
				}
			}
		}
		d = Fn3324(m, 16868682, b)
		a = m.M
		if d == 0 {
		} else {
			Fn4458(m, c, F, d)
			a = m.M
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
		m.G0 = i + 16
		l = n
	}
	m.G0 = b + 32
	return l
}
func Fn946(m *base.Module, l0 int32) int32 {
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
		Fn3245(m, o)
		a = m.M
		x = Fn3325(m, o, 16977882, b)
		a = m.M
		if -1 < x {
			y = Fn3264(m, e+12)
			a = m.M
			p = y
		} else {
			Fn3249(m, e+12)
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
		Fn3245(m, k)
		a = m.M
		u = Fn3325(m, k, 16978465, j)
		a = m.M
		if -1 < u {
			v = Fn3264(m, d+12)
			a = m.M
			f = v
		} else {
			Fn3249(m, d+12)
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
				Fn2323(m, c)
				a = m.M
				g = f
			}
		}
	}
	m.G0 = b + 32
	return g
}
func Fn1019(m *base.Module, l0 int32) int32 {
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
	Fn3245(m, i)
	a = m.M
	t = Fn3325(m, i, 16979549, h)
	a = m.M
	if -1 < t {
		goto d
	}
	Fn3249(m, c+12)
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
	Fn3245(m, k)
	a = m.M
	x = Fn3325(m, k, 16979474, b)
	a = m.M
	if -1 < x {
		goto g
	}
	Fn3249(m, d+12)
	a = m.M
	l = 0
h:
	m.G0 = d + 48
	n = l
	goto f
d:
	u = Fn3264(m, c+12)
	a = m.M
	j = u
	goto e
g:
	y = Fn3264(m, d+12)
	a = m.M
	l = y
	goto h
}
func Fn1052(m *base.Module, l0 int32) float64 {
	d := m.M
	var k, q, D, e, f, g, a, r, s, b, c, l, t, u, v, w float64
	var i, n, x, j, o, y, h, z float64
	var E, F, G, H int32
	var p, A, B, C int64
	_ = G
	k = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(k)<<1) {
		goto e
	}
	q = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto f
	}
e:
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	E = 0
	*(*int32)(unsafe.Add(d, _consts[17])) = E
	return math.Float64frombits(uint64(0x7ff0000000000000))
b:
	return z
f:
	e = base.F64_abs(k)
	f = base.F64_abs(q)
	G = base.B2i32(uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)))
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto h
	}
	g = f
i:
	p = base.I64_reinterpret_f64(g)
	A = int64(uint64(p) >> 52)
	if A == 2047 {
		y = g
		goto c
	}
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto j
	}
	a = e
k:
	if base.B2i32(p == 0) == 0 {
		goto l
	}
	h = a
a:
	if uint64(base.I64_reinterpret_f64(h)<<1) < 18437736874454810624 {
		goto m
	}
	*(*int32)(unsafe.Add(d, _consts[17])) = 68
	return h
g:
	D = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(d, _consts[17])) = F
	return math.Float64frombits(uint64(0x7ff0000000000000))
m:
	H = 0
	*(*int32)(unsafe.Add(d, _consts[17])) = H
	z = h
	goto b
c:
	h = y
	goto a
h:
	g = e
	goto i
j:
	a = f
	goto k
l:
	B = base.I64_reinterpret_f64(a)
	C = int64(uint64(B) >> 52)
	if C == 2047 {
		h = a
		goto a
	}
	if !(base.I32_wrap_i64(C)-base.I32_wrap_i64(A) < 65) {
		h = base.F64_add(e, f)
		goto a
	}
	if uint64(B) < 6908521828386340864 {
		goto n
	}
	r = float64(1.90109156629516e-211)
	b = base.F64_mul(g, r)
	c = base.F64_mul(a, r)
	l = float64(5.260135901548374e+210)
d:
	t = base.F64_mul(c, c)
	u = base.F64_mul(b, b)
	v = float64(1.34217729e+08)
	w = base.F64_mul(b, v)
	i = base.F64_add(w, base.F64_sub(b, w))
	n = base.F64_sub(b, i)
	x = base.F64_mul(c, v)
	j = base.F64_add(x, base.F64_sub(c, x))
	o = base.F64_sub(c, j)
	y = base.F64_mul(l, base.F64_sqrt(base.F64_add(t, base.F64_add(u, base.F64_add(base.F64_add(base.F64_mul(n, n), base.F64_add(base.F64_mul(base.F64_add(i, i), n), base.F64_sub(base.F64_mul(i, i), u))), base.F64_add(base.F64_mul(o, o), base.F64_add(base.F64_mul(base.F64_add(j, j), o), base.F64_sub(base.F64_mul(j, j), t))))))))
	goto c
n:
	if 2580562586483294207 < uint64(p) {
		b = g
		c = a
		l = float64(1)
		goto d
	}
	s = float64(5.260135901548374e+210)
	b = base.F64_mul(g, s)
	c = base.F64_mul(a, s)
	l = float64(1.90109156629516e-211)
	goto d
}
func Fn1117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, u, v, i, j, b, k, w, l, n, o, p int32
	var q, r, d, s, x, t, y int32
	e = 0
	f = 19581192
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[20]))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[21]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[21])) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
		if w&4 == 0 {
		} else {
			Fn2054(m, b, f)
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
		o = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, d, u, v, f, e, j, k, l, n, g, o, w, p, x int32
	var q, b, h, r, s, y, i int32
	if l2&-2 != 2 {
		return 19620436
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t != 19611248 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 19611248 {
		goto a
	}
	if d == 19614920 {
		goto a
	}
	if d == 19614240 {
		goto a
	}
	if d == 19581728 {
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
	Fn4503(m, 16937485, 4552)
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
	y = Fn2341(m, c, l1, l2)
	a = m.M
	i = y
	goto b
f:
	h = Fn2341(m, b, l1, l2)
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
	Fn2323(m, b)
	a = m.M
	return h
d:
	f = 0
	e = Fn2003(m, c, f)
	a = m.M
	if e == f {
		q = f
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, o, p, h, d, e, i, f, j, k, b int32
	_ = p
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 2 {
		h = l0 + 24
		d = *(*int32)(unsafe.Add(a, uint32(h)))
		e = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		if e == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = e
		f = 19619644
		if d == 0 {
			b = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < j {
				b = f
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				if k != 0 {
					b = f
				} else {
					Fn2323(m, d)
					a = m.M
					b = f
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = Fn4454(m, o, 16865273, c)
		a = m.M
		b = n
	}
	m.G0 = c + 16
	return b
}
func Fn1165(m *base.Module, l0 int32) {
	a := m.M
	var g, e, h, f, s, i, j, t, u, v, k, w, x, b, l, n int32
	var c, o, p, d, q, r, y, z int32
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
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
				Fn2323(m, b)
				a = m.M
			}
		}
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, e, a, o, d, f, g, c, i, h, j, p, q, k, r, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	a = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2+8)))
	f = l1 + 16
	g = o + a
a:
	c = 0
	i = Fn4625(m, f, a, l2, c, 19583156, 1, 2, c, c, e+8)
	b = m.M
	if i == c {
		l = c
		goto c
	}
	h = i
	j = g
d:
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	if j == 1 {
		k = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(h+4)))
	k = q
e:
	r = Fn1169(m, l0, p, k)
	b = m.M
	l = r
c:
	m.G0 = e + 16
	return l
b:
	d = l1 + 16
	if d == 0 {
		f = d
		g = a
		goto a
	}
	if 2 <= uint32(a+-1) {
		f = d
		g = a
		goto a
	}
	h = d
	j = a
	goto d
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, d, e int32
	var f int64
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
		return c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = f
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = f
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(d)
	if l1 == d {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 19731580
		return b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	return b
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, e, b, f, g int32
	if l1 == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, h, 16926497)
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
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, k, 16854765)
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
func Fn1261(m *base.Module, l0 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
func Fn1267(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, p, q, r, d, s, t, u, e, v, w int32
	var x, f, y, z, A, g, B, C, D, h, E, F, G, i, H, I int32
	var J, j, K, L int32
	k = l0 + 36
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 40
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
	r = l0 + 44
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
	u = l0 + 8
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 12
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
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	A = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = C
			if C != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	D = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			if F != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	G = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			if I != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	J = l0 + 24
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			if L != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1293(m *base.Module, l0 int32) {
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
	P = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
				Fn2323(m, f)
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
				Fn2323(m, g)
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
				Fn2323(m, h)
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
func Fn1306(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, p, q, r, d, s, t, u, e, v, w int32
	var x, f, y, z, A, g, B, C, D, h, E, F, G, i, H, I int32
	var J, j, K, L int32
	k = l0 + 36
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 40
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
	r = l0 + 52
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
	u = l0 + 8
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 12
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
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	A = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = C
			if C != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	D = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			if F != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	G = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			if I != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	J = l0 + 24
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			if L != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, d, p, G, h, q, r, f, s, H, I, t, J, u, K int32
	var v, L, N, O, w, e, x, y, z, A, n, P, b, i, Q, R int32
	var S, g, B, C, D, o, T, c, j, U, V, W, k, l int32
	E = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	p = 19714772
	G = m.G0
	h = G - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, _consts[4]))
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
	N = Fn510(m, L, p, h+12)
	a = m.M
	if N != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4462(m, O, p)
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
	y = 17018036
	z = 16
	A = d + z
	n = 0
	P = m.G0
	b = P - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	i = Fn5126(m, y, n)
	a = m.M
	if i < n {
		g = n
		goto a
	}
	if i != 0 {
		goto l
	}
	g = 19619644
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
	Fn2323(m, e)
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
	D = 17019514
	o = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	j = Fn5126(m, D, o)
	a = m.M
	if j < o {
		k = o
		goto c
	}
	if j != 0 {
		goto m
	}
	k = 19619644
c:
	m.G0 = c + 16
	l = k
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if i == 1 {
		R = Fn5127(m, b+8, b+4)
		a = m.M
		g = R
		goto a
	}
	S = Fn5128(m, b+8, b+4, 0, i)
	a = m.M
	g = S
	goto a
m:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	if j == 1 {
		V = Fn5127(m, c+8, c+4)
		a = m.M
		k = V
		goto c
	}
	W = Fn5128(m, c+8, c+4, 0, j)
	a = m.M
	k = W
	goto c
}
func Fn1349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, c, o, h, i, j, k, l, n, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
		goto c
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	c = l0 + 36
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if o == 5 {
		goto e
	}
	h = Fn4551(m, c, l1, l2)
	a = m.M
	if h == 0 {
		goto b
	}
	b = h
a:
	return b
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 1 {
		goto b
	}
	j = 3
	if i&j == j {
		goto b
	}
	k = Fn4562(m, c, l1, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	goto b
	goto b
}
func Fn1350(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, p, d, q, b, i, r, s, f, t, u, j, e, k, l, g int32
	var n, o, c int32
	h = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	q = Fn1351(m, l0, h, d+12)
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
	if b == 19619644 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if b != 0 {
		goto e
	}
	r = Fn888(m, i)
	a = m.M
	f = r
f:
	if f == 0 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, e)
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
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
e:
	s = Fn903(m, i, b)
	a = m.M
	f = s
	goto f
}
func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, h, e, C, D, E, F, i, G, H, I, J, j, k, f, K int32
	var L, l, N, n, O, o, b, p, P, Q, q, R, r, S, T, U int32
	var s, g, c, t, u, v, w, V, x, W, y, z, A, d int32
	B = m.G0
	h = 16
	e = B - h
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	switch C {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = l1
	f = D
e:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(f+34))) = uint8(K)
	L = Fn1351(m, f, k, e+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		n = l
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1370(m, N, l)
	a = m.M
	n = 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = Fn1371(m, O, n)
	a = m.M
	if o != 0 {
		b = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	b = 0
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto g
	}
	return 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+34))))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4467(m, I, 16879709)
	a = m.M
	b = H
	goto b
d:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4467(m, F, 17021110)
	a = m.M
	b = E
	goto b
h:
	if l1 == 0 {
		goto i
	}
	if l1 != 19619644 {
		j = l1
		goto j
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = J
j:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
	k = j
	f = i
	goto e
g:
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if q == p {
		r = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = R
k:
	S = Fn4470(m, r, P)
	a = m.M
	if S == 0 {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	s = U + 88
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	c = *(*int32)(unsafe.Add(a, uint32(g+36)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		d = c
		goto a
	}
	Fn2323(m, g)
	a = m.M
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 0
l:
	w = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if x == w {
		y = w
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = W
n:
	if y != 0 {
		return -1
	}
	z = 19619644
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < A {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = A + 1
	d = z
	goto a
}
func Fn1421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, B, b, d, f, p, q, j, g, k, r, s, e, t, u, v int32
	var w, x, c, y, l, C, n, D, o, z, A, h int32
	i = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	d = Fn3310(m, 16851753)
	a = m.M
	if d == i {
		c = i
		goto a
	}
	f = Fn3310(m, 16865454)
	a = m.M
	if f != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = i
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	j = 0
	if q == j {
		x = j
		goto d
	}
	c = j
a:
	if c != 0 {
		goto g
	}
	h = 0
b:
	m.G0 = b + 32
	return h
g:
	if l7 != 0 {
		goto h
	}
	y = 19571624
i:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l6
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b+l))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	C = m.G0
	n = C - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	o = Fn910(m, D, c, 16963144, b)
	a = m.M
	m.G0 = n + l
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		h = o
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = o
		goto b
	}
	Fn2323(m, c)
	a = m.M
	h = o
	goto b
d:
	Fn2323(m, d)
	a = m.M
	c = x
	goto a
f:
	g = Fn4799(m, d)
	a = m.M
	if g != 0 {
		goto j
	}
	e = 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = e
	goto d
j:
	k = Fn2349(m, g, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		e = k
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		e = k
		goto c
	}
	Fn2323(m, g)
	a = m.M
	e = k
	goto c
h:
	y = 19571608
	goto i
}
func Fn1507(m *base.Module, l0 int32) int32 {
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
	d = Fn989(m, j, t-j+-128)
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
	Fn3245(m, p)
	a = m.M
	C = Fn3325(m, p, 16979670, b)
	a = m.M
	if -1 < C {
		goto c
	}
	Fn3249(m, c+12)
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
	w = Fn989(m, l, v-l+-128)
	a = m.M
	f = w
	goto b
c:
	D = Fn3264(m, c+12)
	a = m.M
	q = D
	goto d
}
func Fn1551(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[4]))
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
	s = 19619644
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
	c = Fn4477(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1510(m, x&-2)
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
	Fn2323(m, c)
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
	Fn4456(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
h:
	s = f
	goto i
}
func Fn1599(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, Z, w, x, y, z, k, A, aa, B, ab, d, C, D, E int32
	var F, e, ac, c, G, ad, H, l, n, I, J, f, o, K, ae, L int32
	var p, q, N, O, g, P, af, Q, r, s, R, S, h, T, ag, U int32
	var t, u, V, W, i, j, X, Y int32
	v = 0
	b = Fn2863(m, 19606084, v)
	a = m.M
	if b == v {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if Z&64 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2323(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = m.G0
	c = ac - 16
	m.G0 = c
	G = 19702064
	ad = Fn2340(m, e, G, c+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		f = ad
		goto c
	}
	l = Fn2355(m, b, G, H)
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
	Fn2323(m, n)
	a = m.M
	f = l
c:
	o = -1
	if f < 0 {
		j = o
		goto d
	}
	K = 19702160
	ae = Fn2340(m, e, K, c+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		g = ae
		goto e
	}
	p = Fn2355(m, b, K, L)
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
	Fn2323(m, q)
	a = m.M
	g = p
e:
	if g < 0 {
		j = o
		goto d
	}
	P = 19702692
	af = Fn2340(m, e, P, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		h = af
		goto f
	}
	r = Fn2355(m, b, P, Q)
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
	Fn2323(m, s)
	a = m.M
	h = r
f:
	if h < 0 {
		j = o
		goto d
	}
	T = 19700160
	ag = Fn2340(m, e, T, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		i = ag
		goto g
	}
	t = Fn2355(m, b, T, U)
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
	Fn2323(m, u)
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
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn1608(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, Z, w, x, y, z, k, A, aa, B, ab, d, C, D, E int32
	var F, e, ac, c, G, ad, H, l, n, I, J, f, o, K, ae, L int32
	var p, q, N, O, g, P, af, Q, r, s, R, S, h, T, ag, U int32
	var t, u, V, W, i, j, X, Y int32
	v = 0
	b = Fn2863(m, 19606500, v)
	a = m.M
	if b == v {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if Z&64 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2323(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = m.G0
	c = ac - 16
	m.G0 = c
	G = 19702064
	ad = Fn2340(m, e, G, c+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		f = ad
		goto c
	}
	l = Fn2355(m, b, G, H)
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
	Fn2323(m, n)
	a = m.M
	f = l
c:
	o = -1
	if f < 0 {
		j = o
		goto d
	}
	K = 19702160
	ae = Fn2340(m, e, K, c+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		g = ae
		goto e
	}
	p = Fn2355(m, b, K, L)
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
	Fn2323(m, q)
	a = m.M
	g = p
e:
	if g < 0 {
		j = o
		goto d
	}
	P = 19702692
	af = Fn2340(m, e, P, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		h = af
		goto f
	}
	r = Fn2355(m, b, P, Q)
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
	Fn2323(m, s)
	a = m.M
	h = r
f:
	if h < 0 {
		j = o
		goto d
	}
	T = 19700160
	ag = Fn2340(m, e, T, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		i = ag
		goto g
	}
	t = Fn2355(m, b, T, U)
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
	Fn2323(m, u)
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
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn1652(m *base.Module, l0 int32) int32 {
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
		k = 19607328
		l = 0
		e = *(*int32)(unsafe.Add(a, _consts[28]))
		n = *(*int32)(unsafe.Add(a, _consts[29]))
		if e&4 == l {
			q = n
		} else {
			o = *(*int32)(unsafe.Add(a, _consts[30]))
			G = *(*int32)(unsafe.Add(a, uint32(o+16)))
			H = *(*int32)(unsafe.Add(a, uint32(o+12)))
			p = G + H
			q = n + p<<2 + (p+3)&-4 + 4
		}
		b = Fn4589(m, q, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != l))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = k
			r = *(*int32)(unsafe.Add(a, _consts[31]))
			if 1073741823 < r {
			} else {
				*(*int32)(unsafe.Add(a, _consts[31])) = r + 1
			}
			Fn2386(m, b)
			a = m.M
			I = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
			if I&4 == 0 {
			} else {
				Fn2054(m, b, k)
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
			t = *(*int32)(unsafe.Add(a, _consts[11]))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937568
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 23
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = Fn4459(m, D, E, 16855515, c)
	a = m.M
	m.G0 = c + j
	return 0
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, u, v, i, j, b, k, w, l, n, o, p int32
	var q, r, d, s, x, t, y int32
	e = 0
	f = 19607584
	c = *(*int32)(unsafe.Add(a, _consts[32]))
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[34]))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[35]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[35])) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
		if w&4 == 0 {
		} else {
			Fn2054(m, b, f)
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
		o = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, u, v, i, j, b, k, w, l, n, o, p int32
	var q, r, d, s, x, t, y int32
	e = 0
	f = 19607888
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[38]))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[39]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[39])) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
		if w&4 == 0 {
		} else {
			Fn2054(m, b, f)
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
		o = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn1663(m, l0)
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
	k = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, b)
	a = m.M
f:
	if s != 0 {
		r = s
		goto c
	}
	p = 0
	aj = *(*int32)(unsafe.Add(a, _consts[40]))
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if C == p {
		D = p
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = al
m:
	am = Fn4470(m, D, aj)
	a = m.M
	if am == 0 {
		r = p
		goto c
	}
	E = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, q)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	if I != 0 {
		goto n
	}
	ao = Fn888(m, J)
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
	n = *(*int32)(unsafe.Add(a, _consts[4]))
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
	c = Fn2348(m, b, l1)
	a = m.M
	if c != 0 {
		goto t
	}
	e = 0
	goto a
e:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, k, P, 16896653)
	a = m.M
	e = O
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	Q = Fn2373(m, c)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = Fn4459(m, k, U, 16904163, h)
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
	Fn2323(m, c)
	a = m.M
	e = l
	goto a
u:
	W = Fn910(m, k, c, j, j)
	a = m.M
	l = W
	goto v
s:
	d = Fn2348(m, b, l1)
	a = m.M
	if d != 0 {
		goto w
	}
	f = 0
	goto b
g:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, n, ab, 16896653)
	a = m.M
	f = aa
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	ac = Fn2373(m, d)
	a = m.M
	if ac != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn4459(m, n, ag, 16904163, i)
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
	Fn2323(m, d)
	a = m.M
	f = o
	goto b
x:
	ai = Fn910(m, n, d, 16963679, g)
	a = m.M
	o = ai
	goto y
n:
	ap = Fn903(m, J, I)
	a = m.M
	t = ap
	goto o
p:
	Fn4456(m, t)
	a = m.M
	goto q
}
func Fn1718(m *base.Module, l0 int32) int32 {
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
								Fn2323(m, c)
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
			Fn2582(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1574
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = Fn4459(m, t, u, 16855515, b)
	a = m.M
	m.G0 = b + g
	return -1
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn2344(m, r, s, 2)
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
	z = Fn2344(m, x, y, 0)
	a = m.M
	h = z
	goto a
}
func Fn1814(m *base.Module, l0 int32) int64 {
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
				w = Fn1805(m, l0, c+h, h, i, j, i)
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
			u = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4467(m, u, 16928100)
			a = m.M
			d = -1
		}
	} else {
		n = 0
		o = m.G0
		e = 16
		b = o - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937622
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1635
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = *(*int32)(unsafe.Add(a, _consts[10]))
		r = Fn4459(m, p, q, 16855515, b)
		a = m.M
		m.G0 = b + e
		d = -1
	}
	m.G0 = c + 16
	return d
}
func Fn1853(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = base.I32_wrap_i64(b)<<4 + 19674560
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
	o = Fn1858(m, l0, l1)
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if f == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = I + -1
	Fn2386(m, f)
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
	h = Fn1781(m, l)
	a = m.M
	if h != 0 {
		goto l
	}
	d = 0
	goto a
h:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = u + 1
m:
	Fn2386(m, c)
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
	L = Fn1857(m, l0, l1)
	a = m.M
	return L
e:
	K = Fn1857(m, l1, l0)
	a = m.M
	return K
f:
	z = o + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	return o
o:
	N = Fn1858(m, l0, l1)
	a = m.M
	return N
}
func Fn1856(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = base.I32_wrap_i64(b)<<4 + 19674560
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
	K = Fn1857(m, l1, l0)
	a = m.M
	return K
c:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto f
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if f == G {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = I + -1
	Fn2386(m, f)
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
	h = Fn1781(m, l)
	a = m.M
	if h != 0 {
		goto k
	}
	d = 0
	goto a
g:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = u + 1
l:
	Fn2386(m, c)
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
	L = Fn1858(m, l0, l1)
	a = m.M
	return L
e:
	o = Fn1858(m, l0, l1)
	a = m.M
	if o == 0 {
		return 0
	}
	z = o + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - A&3 | A&-8
	return o
n:
	N = Fn1857(m, l0, l1)
	a = m.M
	return N
}
func Fn1886(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19610276 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 19674560
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, u, 16845704)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2589(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = o + 1
m:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1899(m *base.Module, l0 int32) int32 {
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
	f = base.I32_wrap_i64(c)<<4 + 19674560
b:
	return f
e:
	n = 19674576
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(v|w) {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	I = 1
	J = 3
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = Fn1835(m, base.I64_extend_i32_s(ag*(I-v&J))+base.I64_extend_i32_s(ah*(I-w&J)))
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	if j == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43]))) = ae + -1
	Fn2386(m, j)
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
	l = Fn1781(m, t)
	a = m.M
	if l != 0 {
		goto n
	}
	f = 0
	goto b
j:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		af = Fn4493(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	F = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = F + 1
o:
	Fn2386(m, e)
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
	x = Fn1858(m, l0, n)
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
	ak = Fn1857(m, l0, n)
	a = m.M
	b = ak
	goto a
s:
	aj = Fn1857(m, n, l0)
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
	al = Fn1858(m, l0, n)
	a = m.M
	b = al
	goto a
q:
	an = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = 0 - base.I64_extend_i32_s(an*(1-y&3))
	if 1029 < uint64(d+5) {
		goto v
	}
	h = base.I32_wrap_i64(d)<<4 + 19674560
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
	Fn2323(m, b)
	a = m.M
d:
	return h
v:
	if uint64(d+-1073741824) < 18446744071562067969 {
		goto w
	}
	ao = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if p == ao {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43]))) = aq + -1
	Fn2386(m, p)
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
	r = Fn1781(m, A)
	a = m.M
	if r != 0 {
		goto B
	}
	h = 0
	goto c
x:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		ar = Fn4493(m)
		a = m.M
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = Q + 1
C:
	Fn2386(m, g)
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
func Fn1912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19610276 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 19674560
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, u, 16845704)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2589(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = o + 1
m:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, f, y, p, q, r, c, z, A, B, C, h, i, D, E int32
	var s, g, F, t, n, d, u, v, j, w, o, G, b, k, H, I int32
	var J, l int32
	_, _ = B, F
	x = m.G0
	e = x - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(f) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = f & 3
	q = y * (1 - p)
	if uint32(q+-1025) < 4294966266 {
		r = p
		goto c
	}
	j = q<<4 + 19674560
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	w = 17018132
	o = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	k = Fn5126(m, w, o)
	a = m.M
	if k < o {
		l = o
		goto b
	}
	if k != 0 {
		goto g
	}
	l = 19619644
b:
	m.G0 = b + 16
	m.G0 = e + 16
	return l
c:
	c = int32(uint32(f) >> 3)
	if c < 536870909 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, A, 16845704)
	a = m.M
	d = z
d:
	if d != 0 {
		goto i
	}
	j = 0
	goto a
f:
	r = f & 3
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = r | f&-8
	u = c << 2
	if u == 0 {
		j = d
		goto a
	}
	v = 12
	base.MemoryCopy(m, d+v, l0+v, u)
	j = d
	goto a
h:
	B = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto e
	}
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if i == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = E + -1
	Fn2386(m, i)
	a = m.M
	n = i
j:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = c<<3 | base.B2i32(c == 0)
	d = n
	goto d
e:
	if 1 < uint32(c) {
		goto k
	}
	s = 1
l:
	g = Fn2589(m, s<<2+12)
	a = m.M
	if g == 0 {
		F = Fn4493(m)
		a = m.M
		d = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = t + 1
m:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto j
k:
	s = c
	goto l
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if k == 1 {
		I = Fn5127(m, b+8, b+4)
		a = m.M
		l = I
		goto b
	}
	J = Fn5128(m, b+8, b+4, 0, k)
	a = m.M
	l = J
	goto b
}
func Fn1923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19610276 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 19674560
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, u, 16845704)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2589(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = o + 1
m:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1986(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, v, w, i, j, b, k, x, l, n, o, p int32
	var q, d, r, y, s, t, u, z int32
	e = 0
	f = 19611520
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	g = *(*int32)(unsafe.Add(a, _consts[48]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[49]))
		v = *(*int32)(unsafe.Add(a, uint32(h+16)))
		w = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = v + w
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4589(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[50]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[50])) = k + 1
		}
		Fn2386(m, b)
		a = m.M
		x = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
		if x&4 == 0 {
		} else {
			Fn2054(m, b, f)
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
		n = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2046(m *base.Module, l0 int32) int32 {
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
	p = Fn5319(m)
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
	H = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4466(m, H, af, 16896653)
	a = m.M
	b = ae
f:
	if b != 0 {
		goto n
	}
	n = 0
d:
	al = Fn4477(m)
	a = m.M
	S = Fn5319(m)
	a = m.M
	if S == 0 {
		goto a
	}
	i = Fn1956(m, S, 19698520)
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
	y = Fn1956(m, p, 19698520)
	a = m.M
	if y != 0 {
		j = y
		goto q
	}
	q = -1
	V = Fn4469(m)
	a = m.M
	if V != 0 {
		f = q
		goto c
	}
	z = 0
	r = Fn1692(m, z)
	a = m.M
	if r == z {
		f = q
		goto c
	}
	W = Fn1960(m, p, 19698520, r)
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
	Z = Fn1701(m, j, l0)
	a = m.M
	f = Z >> 31
c:
	u = f
	goto i
k:
	C = 17000612
	D = Fn9540(m, C)
	a = m.M
	if -1 < D {
		goto t
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, ab, 16876201)
	a = m.M
	F = aa
u:
	x = F
	goto e
t:
	E = 0
	ac = Fn3308(m, C, D, 1, E, E)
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
	Fn3245(m, P)
	a = m.M
	aj = Fn3325(m, P, 17017689, c)
	a = m.M
	if -1 < aj {
		goto v
	}
	Fn3249(m, e+12)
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
	Fn2323(m, b)
	a = m.M
	n = l
	goto d
b:
	b = h
	goto f
l:
	g = 0
	d = Fn1692(m, g)
	a = m.M
	if d == g {
		h = g
		goto b
	}
	k = Fn1709(m, d, l0)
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
	Fn2323(m, d)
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
	Fn2323(m, k)
	a = m.M
g:
	h = d
	goto b
v:
	ak = Fn3264(m, e+12)
	a = m.M
	l = ak
	goto w
y:
	x = n
	goto e
a:
	Fn4456(m, al)
	a = m.M
	goto y
p:
	aq = Fn1707(m, i, o+-1, o, 0)
	a = m.M
	goto a
}
func Fn2063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, s, f, g, t, h, u, i, j, v, k, c, l, n, o, p int32
	var q, b, r, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+444)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if h != -1 {
		o = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if i != -1 {
		o = i
		goto c
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if c == j {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	q = -3
e:
	b = *(*int32)(unsafe.Add(a, uint32(f+q<<2+4)))
	if b != 0 {
		goto f
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
d:
	return base.B2i32(g != 0)
c:
	p = Fn1930(m, t, l1, o)
	a = m.M
	if p != -1 {
		q = p
		goto e
	}
	d = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	d = b
	goto b
}
func Fn2064(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, u, j, v, k, w, e, x, l, f, n, y, o, g, d int32
	var z, A, p, q, r, s, h, t, B, b int32
	i = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if u == 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if j&4 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if w == 0 {
		goto d
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(c+444)))
	l = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if l < e {
		b = e
		goto a
	}
	f = k + 4
	n = l
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != 0 {
		goto f
	}
	o = n + -1
	if o == 0 {
		b = e
		goto a
	}
	f = f + 4
	n = o
	goto e
a:
	return b
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		b = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+8)))
	b = base.B2i32(B == 0)
	goto a
c:
	if j&16 == 0 {
		goto g
	}
	h = l0 + -12
	goto b
d:
	h = l0 + -12
	goto b
f:
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+144)))
	if d != 0 {
		goto h
	}
	s = 0
i:
	h = s
	goto b
h:
	if -1 < d {
		r = d
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	A = *(*int32)(unsafe.Add(a, uint32(g+20)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = p >> 31
	r = (z+A*(p^q-q)+3)&-4 + d
j:
	s = l0 + r
	goto i
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, e, c int32
	var p int64
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&32 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, i, 16779191)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	if uint32(l0) <= 7 {
		goto c
	}
	d = 16935245
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4454(m, n, d, b)
	a = m.M
	c = -1
	goto a
e:
	e = l1 + 16
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = p | int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)
	c = j
	goto a
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)+uint32(_consts[52])))
	if l != 0 {
		goto e
	}
	d = 16935095
	goto d
}
func Fn2073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, e, c int32
	var p int64
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&32 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, i, 16779191)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	if uint32(l0) <= 7 {
		goto c
	}
	d = 16935245
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4454(m, n, d, b)
	a = m.M
	c = -1
	goto a
e:
	e = l1 + 16
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = p & base.I64_rotl(int64(-2), base.I64_extend_i32_u(l0))
	c = j
	goto a
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)+uint32(_consts[52])))
	if l != 0 {
		goto e
	}
	d = 16935095
	goto d
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn4626(m, 16849342, l2, 1, 2)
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
	if q == 19614240 {
		goto p
	}
	ae = Fn2866(m, q, 19614240)
	a = m.M
	if ae == 0 {
		goto q
	}
p:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, af, 16855102)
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
	U = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, p)
	a = m.M
d:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	i = Fn903(m, aA, b)
	a = m.M
	if i == az {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4458(m, U, aB, i)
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
	Fn2323(m, i)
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
	if s == 19614240 {
		goto t
	}
	ap = Fn2866(m, s, 19614240)
	a = m.M
	if ap == 0 {
		goto u
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aq, 16855102)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	d = -1
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ah != 19646544 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if v != -1 {
		F = v
		goto k
	}
w:
	w = Fn2347(m, b)
	a = m.M
	if w != -1 {
		F = w
		goto k
	}
	g = Fn4477(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if ai == x {
		goto x
	}
	Fn4456(m, g)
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
	am = Fn1978(m, l0, b, F, c)
	a = m.M
	d = am
	goto a
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y != 19614240 {
		goto y
	}
	A = 17017318
	B = x
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	al = Fn4454(m, B, A, l)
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
	Fn2323(m, g)
	a = m.M
	goto f
y:
	aj = Fn2866(m, y, 19614240)
	a = m.M
	if aj != 0 {
		goto A
	}
	z = 17017359
B:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z
	B = ak
	goto z
A:
	z = 17017318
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	f = -1
	goto b
C:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if as != 19646544 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if H != -1 {
		S = H
		goto l
	}
D:
	I = Fn2347(m, b)
	a = m.M
	if I != -1 {
		S = I
		goto l
	}
	h = Fn4477(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	if at == J {
		goto E
	}
	Fn4456(m, h)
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
	ax = Fn1978(m, l0, b, S, e)
	a = m.M
	f = ax
	goto b
E:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K != 19614240 {
		goto F
	}
	N = 17017318
	O = J
G:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	aw = Fn4454(m, O, N, n)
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
	Fn2323(m, h)
	a = m.M
	goto g
F:
	au = Fn2866(m, K, 19614240)
	a = m.M
	if au != 0 {
		goto H
	}
	L = 17017359
I:
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	N = L
	O = av
	goto G
H:
	L = 17017318
	goto I
}
func Fn2111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, d, e, l, n, o, f, p, z, q, g, h, r, b int32
	var s, t, u, v, i, w, A, x, B, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c != 19614240 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto d
	}
	return l0
c:
	k = 19614240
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
	b = Fn2003(m, l0, base.B2i32(h != r))
	a = m.M
	if b == r {
		y = 0
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4625(m, l1, l2, d, l3, 19616332, 1, 2, d, d, h+8)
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
	g = Fn2347(m, e)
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
	q = Fn2125(m, l0, e, g)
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
	B = Fn2124(m, l0, r, e, g)
	a = m.M
	if B < s {
		c = s
		goto a
	}
	C = Fn1978(m, l0, e, g, f+12)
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
	E = Fn4469(m)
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
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4462(m, G, e)
	a = m.M
	c = F
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	c = b
	goto a
}
func Fn2247(m *base.Module, l0 int32) int32 {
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
	if e == 19619052 {
		goto b
	}
	n = 19619052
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
	Fn3245(m, t)
	a = m.M
	F = Fn3325(m, t, 16978191, b)
	a = m.M
	if -1 < F {
		goto h
	}
	Fn3249(m, c+12)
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
	Fn3245(m, x)
	a = m.M
	N = Fn3325(m, x, 16978537, w)
	a = m.M
	if -1 < N {
		goto k
	}
	Fn3249(m, d+12)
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
	G = Fn3264(m, c+12)
	a = m.M
	u = G
	goto i
k:
	O = Fn3264(m, d+12)
	a = m.M
	y = O
	goto l
}
func Fn2251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, r, f, g, s, t, u, h, v, I, w, i, j, k, x int32
	var l, n, y, z, A, o, B, J, C, p, q, D, K, L, E, N int32
	var F, O, P, Q, G, b, H, c int32
	d = 19620436
	if uint32(l2+-4) < 4294967294 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19618264 {
		goto f
	}
	r = 19618264
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != r {
		goto i
	}
	j = 1
d:
	if j == 0 {
		c = d
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19618264 {
		goto j
	}
	x = 19618264
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto k
	}
	n = k
l:
	if n != x {
		goto m
	}
	q = 1
e:
	if q == 0 {
		c = d
		goto a
	}
j:
	D = 12
	K = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if K != L {
		G = 0
		goto n
	}
	E = 8
	N = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	F = 4
	O = *(*int32)(unsafe.Add(a, uint32(N+F)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+F)))
	G = base.B2i32(O == Q)
n:
	if base.B2i32(l2 == 2)^G != 0 {
		goto o
	}
	b = 19571608
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	c = b
a:
	return c
b:
	j = i
	goto d
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if u < 1 {
		i = t
		goto b
	}
	h = f + 16
	v = u
q:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == r {
		goto r
	}
	w = v + -1
	if w == 0 {
		i = t
		goto b
	}
	h = h + 4
	v = w
	goto q
s:
	i = 0
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if s != 0 {
		g = s
		goto h
	}
	goto s
r:
	j = 1
	goto d
c:
	q = p
	goto e
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto c
	}
	o = l + 16
	B = A
t:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J == x {
		goto u
	}
	C = B + -1
	if C == 0 {
		p = z
		goto c
	}
	o = o + 4
	B = C
	goto t
v:
	p = 0
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto l
	}
	goto v
u:
	q = 1
	goto e
o:
	b = 19571624
	goto p
}
func Fn2331(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16937903
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	w = Fn9489(m, b, 17032171, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16935760
	x = Fn9489(m, b, 17032007, c+48)
	a = m.M
	y = Fn9475(m, b)
	a = m.M
	z = Fn9501(m, 16929485, 16, 1, b)
	a = m.M
	A = Fn9475(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16787451
	B = Fn9489(m, b, 16835000, c+16)
	a = m.M
	C = Fn9492(m, 10, b)
	a = m.M
	D = Fn9475(m, b)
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
	E = Fn9489(m, b, 17035940, c)
	a = m.M
i:
	H = Fn9475(m, b)
	a = m.M
	p = 16930281
	Fn5245(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = j
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(d+84)))
	F = Fn9480(m, b)
	a = m.M
	Fn5769(m, F, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	G = Fn9492(m, 10, b)
	a = m.M
	goto i
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, j, B, k, f, C, D, e, l, n, o, b, E, i, p int32
	var g, q, r, s, t, F, u, G, v, H, I, h, w, J, K, L int32
	var x, d, N, y, z int32
	if l2 != 0 {
		goto b
	}
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if j == A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if B == 0 {
		goto b
	}
	k = c + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	e = Fn3310(m, 16794517)
	a = m.M
	if e == C {
		goto c
	}
	Fn4458(m, c, D, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if f == 0 {
		goto a
	}
	o = c + 88
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
d:
	return -1
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(F+36)))
	if u == 0 {
		goto g
	}
	G = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	return G
a:
	goto d
f:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E == 0 {
		goto h
	}
	i = c + 88
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn1187(m, b, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	if g == p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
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
	goto a
g:
	v = Fn9540(m, l1)
	a = m.M
	if -1 < v {
		goto i
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, I, 16876201)
	a = m.M
	d = H
j:
	if d == 0 {
		return -1
	}
	N = Fn2355(m, l0, d, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	return N
i:
	h = 0
	w = Fn3308(m, l1, v, 1, h, h)
	a = m.M
	if w == h {
		x = h
		goto k
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	L = Fn3312(m, K, w, J)
	a = m.M
	x = L
k:
	d = x
	goto j
}
func Fn2464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cb, x, cc, cd, ce, a0, cf, aa, cg, l, c, ch, a1, B, n, b int32
	var ab, a2, au, av, ac, a3, a4, ad, p, C, a5, ae, aw, a6, af, ag int32
	var k, a7, ax, ah, D, a8, a9, ba, t, i, E, bb, bc, ay, bd, be int32
	var F, ai, y, z, az, aA, bf, aj, bg, bh, bi, bj, bk, bl, bm, ci int32
	var cj, bn, ck, bo, bp, bq, ak, f, q, br, bs, bt, r, s, G, H int32
	var aB, bu, bv, I, bw, A, bx, J, aC, cl, aD, aE, aF, by, K, u int32
	var cm, L, cn, N, bz, co, O, cp, aG, bA, bB, bC, v, al, cq, bD int32
	var aH, aI, P, aJ, cr, Q, bE, R, bF, S, aK, cs, aL, aM, aN, bG int32
	var T, w, ct, U, cu, V, bH, cv, W, cw, aO, bI, aP, bJ, bK, bL int32
	var bM, cx, d, g, e, h, j, X, aQ, bN, bO, bP, bQ, aR, am, bR int32
	var bS, bT, bU, an, ao, bV, ap, cy, bW, cz, bX, cA, cB, aS, aT, aU int32
	var aV, bY, cC, aW, bZ, aX, b0, b1, aq, o, cD, cE, b2, cF, cG, b3 int32
	var b4, aY, cH int32
	var cI, cJ, Y, b5, b6, ar, as, b7, b8, cK, cL, Z, b9, at, aZ, ca int64
	_ = cG
	cb = m.G0
	x = cb - 528
	m.G0 = x
	cc = *(*int32)(unsafe.Add(a, _consts[54]))
	if cc != 0 {
		goto p
	}
	Fn2428(m, 19626440)
	a = m.M
p:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[55]))
	if ce == cd {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	if l0 == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if a0 != 0 {
		goto q
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cf)
q:
	if a0^1 == 0 {
		goto d
	}
	aa = x + 16
	cg = m.G0
	l = cg - 160
	m.G0 = l
	if aa == 0 {
		goto g
	}
	if l0 == 0 {
		goto g
	}
	c = x + 526
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	if uint32(c) <= uint32(aa) {
		o = aa
		goto b
	}
	a1 = l + -1
	B = l0
	n = l1
	b = aa
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab == 0 {
		o = b
		goto b
	}
	a2 = B + 1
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
	b0 = a2
	b1 = n
	aq = av
u:
	if uint32(aq) < uint32(c) {
		B = b0
		n = b1
		b = aq
		goto r
	}
	o = aq
b:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cD)
g:
	m.G0 = l + 160
	cE = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cE)
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if b2 != 0 {
		goto v
	}
	cF = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cF)
v:
	if b2^1 == 0 {
		goto d
	}
	cG = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[57]))
	b4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b4 != 0 {
		goto w
	}
	aY = 990
x:
	m.T0[aY].(func(*base.Module, int32, int32))(m, 17032179, b3)
	a = m.M
	m.T0[aY].(func(*base.Module, int32, int32))(m, x+16, b3)
	a = m.M
	cH = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cH)
d:
	m.G0 = x + 528
	return
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ac == 0 {
		o = b
		goto b
	}
	a3 = B + 2
	switch ac + -32 {
	case 0, 11:
		goto y
	default:
		ad = a3
		p = 0
		C = ac
	}
z:
	if C == 45 {
		goto A
	}
	ae = ad
	aw = C
B:
	if aw != 48 {
		af = ae
		ag = aw
		k = 32
		goto C
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a6 == 0 {
		o = b
		goto b
	}
	af = ae + 1
	ag = a6
	k = 48
C:
	if uint32((ag+-49)&255) <= 8 {
		goto D
	}
	t = af
	i = 0
	E = ag
E:
	bb = E + -76
	switch (bb<<7 | int32(uint32(bb&254)>>1)) & 255 {
	case 0, 20, 23:
		goto F
	default:
		F = 100
		ai = t
		y = E
	case 16:
		goto G
	}
e:
	z = y & 255
	if z != 115 {
		goto H
	}
	az = n + 4
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA != 0 {
		goto I
	}
	d = b
	g = i
	e = b
	h = k
	j = az
a:
	X = d - e
	if uint32(X) < uint32(g) {
		goto J
	}
	aX = d
i:
	b0 = ai
	b1 = j
	aq = aX
	goto u
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == 0 {
		o = b
		goto b
	}
	ad = B + 3
	p = ac
	C = a4
	goto z
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 == 0 {
		o = b
		goto b
	}
	ae = ad + 1
	aw = a5
	goto B
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 == 0 {
		o = b
		goto b
	}
	ax = a7
	ah = af + 1
	D = (ag + -48) & 255
K:
	a8 = (ax + -48) & 255
	if !(uint32(a8) <= 9) {
		t = ah
		i = D
		E = ax
		goto E
	}
	if uint32(D) < 4194303 {
		goto L
	}
	a9 = D
M:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != 0 {
		ax = ba
		ah = ah + 1
		D = a9
		goto K
	}
	o = b
	goto b
L:
	a9 = D*10 + a8
	goto M
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay == 0 {
		o = b
		goto b
	}
	bd = t + 1
	if ay == 108 {
		goto N
	}
	F = E
	ai = bd
	y = ay
	goto e
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bc == 0 {
		o = b
		goto b
	}
	F = E
	ai = t + 1
	y = bc
	goto e
N:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		o = b
		goto b
	}
	F = 76
	ai = t + 2
	y = be
	goto e
H:
	switch z + -100 {
	case 0, 5:
		goto O
	default:
	case 12:
		goto P
	case 17, 20:
		goto Q
	}
	if uint32((y+-32)&255) <= 94 {
		goto R
	}
	aH = b
j:
	d = aH
	g = i
	e = b
	h = k
	j = n
	goto a
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bf == 0 {
		d = b
		g = i
		e = b
		h = k
		j = az
		goto a
	}
	aj = 0
	bg = bf
S:
	bh = b + aj
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bg)
	bi = 1
	bj = aj + bi
	if uint32(c) <= uint32(bh+bi) {
		goto T
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1+aj))))
	if bk&255 != 0 {
		aj = bj
		bg = bk
		goto S
	}
T:
	d = b + bj
	g = i
	e = b
	h = k
	j = az
	goto a
k:
	cx = 48
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cx)
	d = aP + 1
	g = bJ
	e = bK
	h = bL
	j = bM
	goto a
l:
	P = 0
	aJ = 1
	at = b9
U:
	aZ = 10
	ca = base.I64_div_u_s(at, aZ)
	cr = base.I32_wrap_i64(at-ca*aZ) | 48
	*(*uint8)(unsafe.Add(a, uint32(l+P))) = uint8(cr)
	Q = P + 1
	if uint64(at) < uint64(aZ) {
		goto V
	}
	if uint32(P) < 159 {
		P = Q
		aJ = aJ + 1
		at = ca
		goto U
	}
V:
	bE = P + 0
	if 158 < uint32(bE) {
		d = b
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if aI == 0 {
		R = b
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	R = b + 1
W:
	if uint32(c) <= uint32(R) {
		d = R
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if Q&3 == 0 {
		aN = R
		bG = Q
		goto X
	}
	bF = 0
	S = R
	aK = bF
Y:
	if uint32(c) <= uint32(S) {
		aL = S
		goto Z
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1+Q+aK))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cs)
	aL = S + 1
Z:
	aM = aK + -1
	if bF-aJ&3 != aM {
		S = aL
		aK = aM
		goto Y
	}
	aN = aL
	bG = Q + aM
X:
	if uint32(bE) < 3 {
		d = aN
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	T = aN
	w = bG + -4
aa:
	if uint32(c) <= uint32(T) {
		U = T
		goto ab
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+3))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ct)
	U = T + 1
ab:
	if uint32(c) <= uint32(U) {
		V = U
		goto ac
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+2))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cu)
	V = U + 1
ac:
	if uint32(c) <= uint32(V) {
		W = V
		goto ad
	}
	bH = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+bH))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cv)
	W = V + bH
ad:
	if uint32(c) <= uint32(W) {
		aO = W
		goto ae
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cw)
	aO = W + 1
ae:
	bI = 4
	if bI < w+bI {
		T = aO
		w = w + -4
		goto aa
	}
	d = aO
	g = i
	e = b
	h = k
	j = v
	goto a
O:
	bB = F + -76
	switch (bB<<7 | int32(uint32(bB&254)>>1)) & 255 {
	case 0:
		goto af
	default:
	}
	cL = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	v = n + 4
	Z = cL
ag:
	if -1 < Z {
		goto ah
	}
	aI = 45
	b9 = 0 - Z
	goto l
f:
	if ak != 0 {
		r = ak
		s = k
		goto m
	}
	switch z + -112 {
	case 0, 8:
		goto ai
	default:
		r = 0
		s = k
	}
m:
	if Y != 0 {
		goto aj
	}
	if p == 0 {
		G = f
		goto n
	}
	if uint32(c) <= uint32(f) {
		G = f
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	G = f + 1
n:
	if uint32(c) <= uint32(G) {
		d = G
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	aP = G
	bJ = r
	bK = f
	bL = s
	bM = q
	goto k
P:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cj)
	bn = b + 1
	if uint32(c) <= uint32(bn) {
		bo = bn
		goto ak
	}
	ck = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ck)
	bo = b + 2
ak:
	bp = i + -2
	if uint32(i) < uint32(bp) {
		goto al
	}
	bq = bp
am:
	ak = bq
	f = bo
	q = n + 4
	Y = base.I64_extend_i32_u(ci)
	goto f
Q:
	bl = F + -76
	switch (bl<<7 | int32(uint32(bl&254)>>1)) & 255 {
	case 0:
		goto an
	default:
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	ak = i
	f = b
	q = n + 4
	Y = cJ
	goto f
an:
	bm = (n + 7) & -8
	cI = *(*int64)(unsafe.Add(a, uint32(bm)))
	ak = i
	f = b
	q = bm + 8
	Y = cI
	goto f
al:
	bq = 0
	goto am
ai:
	if uint64(Y+-281474976710656) < 18446462603027808256 {
		goto ao
	}
	br = 12
ap:
	if z == 112 {
		goto aq
	}
	bs = 2
ar:
	if C == 45 {
		goto as
	}
	bt = 48
at:
	r = bs
	s = bt
	goto m
ao:
	br = 8
	goto ap
aq:
	bs = br
	goto ar
as:
	bt = k
	goto at
aj:
	b5 = 16
	if z == 112 {
		goto au
	}
	b6 = 10
av:
	if z == 120 {
		goto aw
	}
	ar = b6
ax:
	H = 0
	aB = 1
	as = Y
ay:
	b7 = base.I64_div_u_s(as, ar)
	b8 = as - b7*ar
	bu = base.I32_wrap_i64(b8)
	if uint64(b8) < 10 {
		goto az
	}
	bv = bu + 55
aA:
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(bv)
	I = H + 1
	if uint64(as) < uint64(ar) {
		goto aB
	}
	if uint32(H) < 159 {
		H = I
		aB = aB + 1
		as = b7
		goto ay
	}
aB:
	bw = H + 0
	if 158 < uint32(bw) {
		d = f
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if p == 0 {
		A = f
		goto o
	}
	if uint32(c) <= uint32(f) {
		A = f
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	A = f + 1
o:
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
		by = I
		goto aC
	}
	bx = 0
	J = A
	aC = bx
aD:
	if uint32(c) <= uint32(J) {
		aD = J
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1+I+aC))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cl)
	aD = J + 1
aE:
	aE = aC + -1
	if bx-aB&3 != aE {
		J = aD
		aC = aE
		goto aD
	}
	aF = aD
	by = I + aE
aC:
	if uint32(bw) < 3 {
		d = aF
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	K = aF
	u = by + -4
aF:
	if uint32(c) <= uint32(K) {
		L = K
		goto aG
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+3))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cm)
	L = K + 1
aG:
	if uint32(c) <= uint32(L) {
		N = L
		goto aH
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+2))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cn)
	N = L + 1
aH:
	if uint32(c) <= uint32(N) {
		O = N
		goto aI
	}
	bz = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+bz))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	O = N + bz
aI:
	if uint32(c) <= uint32(O) {
		aG = O
		goto aJ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cp)
	aG = O + 1
aJ:
	bA = 4
	if bA < u+bA {
		K = aG
		u = u + -4
		goto aF
	}
	d = aG
	g = r
	e = f
	h = s
	j = q
	goto a
au:
	b6 = b5
	goto av
aw:
	ar = b5
	goto ax
az:
	bv = bu | 48
	goto aA
af:
	bC = (n + 7) & -8
	cK = *(*int64)(unsafe.Add(a, uint32(bC)))
	v = bC + 8
	Z = cK
	goto ag
ah:
	if Z != 0 {
		aI = p
		b9 = Z
		goto l
	}
	if p == 0 {
		al = b
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	al = b + 1
aK:
	if uint32(al) < uint32(c) {
		aP = al
		bJ = i
		bK = b
		bL = k
		bM = v
		goto k
	}
	d = al
	g = i
	e = b
	h = k
	j = v
	goto a
R:
	cq = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cq)
	bD = b + 1
	if uint32(c) <= uint32(bD) {
		aH = bD
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(y)
	aH = b + 2
	goto j
J:
	aQ = g - X
	if uint32(c) <= uint32(d) {
		am = d
		goto aL
	}
	bN = -1
	bO = d ^ bN + c
	bP = aQ + bN
	if uint32(bO) < uint32(bP) {
		goto aM
	}
	bQ = bP
aN:
	aR = bQ + 1
	if aR == 0 {
		goto aO
	}
	base.MemoryFill(m, d, h, aR)
aO:
	am = d + aR
aL:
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
	bR = X & 3
	if 4294967292 < uint32(e-d) {
		aT = 1
		goto aP
	}
	bS = 0
	bT = -4
	bU = e + bT
	an = bS
aQ:
	ao = bU + g + an
	bV = 3
	ap = bU + X + an
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bV))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bV))) = uint8(cy)
	bW = 2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bW))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bW))) = uint8(cz)
	bX = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bX))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bX))) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cB)
	aS = an + -4
	if bS-X&bT != aS {
		an = aS
		goto aQ
	}
	if bR == 0 {
		goto aR
	}
	aT = 1 - aS
aP:
	aU = d - aT
	aV = e + (g - aT)
	bY = bR
aS:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cC)
	aW = -1
	bZ = bY + aW
	if bZ != 0 {
		aU = aU + aW
		aV = aV + aW
		bY = bZ
		goto aS
	}
aR:
	if aQ == 0 {
		goto c
	}
	base.MemoryFill(m, e, h, aQ)
	aX = am
	goto i
aM:
	bQ = bO
	goto aN
c:
	aX = am
	goto i
w:
	aY = b4
	goto x
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aZ != 0 {
		goto q
	}
	cb = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cb)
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
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cA)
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
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if b1 != 0 {
		goto w
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cD)
w:
	if b1^1 == 0 {
		goto d
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[57]))
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if b2 != 0 {
		goto x
	}
	b3 = 990
y:
	m.T0[b3].(func(*base.Module, int32, int32))(m, t+16, cF)
	a = m.M
	cG = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(cG)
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
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, b, d, j, k, l, e, f, n, o int32
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g == c {
		n = *(*int32)(unsafe.Add(a, _consts[53]))
		o = Fn9480(m, n)
		a = m.M
		Fn5228(m, o, 1, 16935860, 16965743, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if 2147483635 < uint32(l1) {
			f = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, l1+12)
			a = m.M
			if b == 0 {
				f = c
			} else {
				d = 8
				*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((l1^base.I32_rotr(l1, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(l1, d)
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
				k = -515
				*(*uint16)(unsafe.Add(a, uint32(b+5))) = uint16(k)
				*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(j)
				l = -3
				*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(l)
				e = b + d
				if l1 == 0 {
				} else {
					if l1 == 0 {
					} else {
						base.MemoryFill(m, e, int32(205), l1)
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e+l1))) = -33686019
				f = e
			}
		}
		return f
	}
}
func Fn2651(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2671(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, u, v, j, k, b, l, w, n, x, o int32
	var p, q, r, d, s, y, t, z int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = 19633888
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if c&4 == e {
		k = h
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[62]))
		u = *(*int32)(unsafe.Add(a, uint32(i+16)))
		v = *(*int32)(unsafe.Add(a, uint32(i+12)))
		j = u + v
		k = h + j<<2 + (j+3)&-4 + 4
	}
	b = Fn4589(m, k, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = g
		l = *(*int32)(unsafe.Add(a, _consts[63]))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, _consts[63])) = l + 1
		}
		Fn2386(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
		if w&4 == 0 {
		} else {
			Fn2054(m, b, g)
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
		o = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, p, e, f, g, l, b, h, d, n, o, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = 3
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = c + p&j<<(uint(k)%32)
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	if f != 19635428 {
		d = e
		n = f
		goto d
	}
c:
	g = e
a:
	l = g + 8
	if uint32(c+j<<(uint(k)%32)) < uint32(l) {
		goto e
	}
	b = l
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		g = b
		goto a
	}
	if h == 19635428 {
		g = b
		goto a
	}
	d = b
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 19635428
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i + o
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = (d-c)>>3 + 1
	return n
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, r, 16793901)
	a = m.M
	return q
e:
	b = c
	goto f
}
func Fn2698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, v, b, w, T, x, U, V, W, y, z, A, B, C, i, X int32
	var Y, c, j, k, Z, D, aa, E, ab, F, G, H, ac, e, g, l int32
	var ad, I, ae, h, n, J, K, L, f, o, N, O, af, p, q, r int32
	var s, ag, P, d, Q, ah, t, R, ai, u int32
	S = m.G0
	v = 16
	b = S - v
	m.G0 = b
	w = 8
	T = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if (T+x)*5 < U*3 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = Fn2658(m, l0, (V+x)<<1)
	a = m.M
	if W != 0 {
		u = -1
		goto c
	}
e:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
f:
	z = b + 12
	A = b + 8
	B = 4
	C = b + B
	i = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if i == 19614240 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if X&536870912 != 0 {
		goto b
	}
	Y = Fn2866(m, i, 19614240)
	a = m.M
	if Y != 0 {
		goto b
	}
	Q = 0
g:
	if Q == 0 {
		u = y
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
h:
	ai = Fn2657(m, l0, t, ah)
	a = m.M
	if ai == 0 {
		goto f
	}
	u = -1
c:
	m.G0 = b + 16
	return u
b:
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if j == 0 {
		goto i
	}
	k = 0
	if c < k {
		d = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Z <= c {
		d = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	E = j + 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E+ab<<(uint(F)%32)+c))))
	H = *(*int32)(unsafe.Add(a, uint32(int32(int64(D)+int64(int32(1)<<(uint(aa)%32)))+G<<3+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(E+G<<(uint(F)%32))))
	p = H + 12
	q = c
	r = ac
	s = H
d:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q + 1
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = s
j:
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = r
k:
	P = 1
	if b == 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	d = P
a:
	Q = d
	goto g
i:
	e = 0
	if c < e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if l <= c {
		d = e
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	I = int32(int64(g)+int64(int32(1)<<(uint(ad)%32))) + 20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if ae == 0 {
		goto l
	}
	h = I + c<<3
	n = c
m:
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if J != 0 {
		goto n
	}
	K = n + 1
	if l != K {
		h = h + 8
		n = K
		goto m
	}
	d = e
	goto a
l:
	f = I + c*12
	o = c
o:
	N = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if N != 0 {
		goto p
	}
	O = o + 1
	if l != O {
		f = f + 12
		o = O
		goto o
	}
	d = e
	goto a
n:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L + 12
	q = n
	r = J
	s = L
	goto d
p:
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	p = f
	q = o
	r = N
	s = af
	goto d
}
func Fn2767(m *base.Module, l0 int32) {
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
		F = *(*int32)(unsafe.Add(a, _consts[11]))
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
						Fn2323(m, c)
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
		P = *(*int32)(unsafe.Add(a, _consts[11]))
		x = P + 3824
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = Q + -1
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	y = R + 3752
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
	}
	Fn2592(m, l0+(s<<17>>31-base.B2i32(s&24 != 0))<<3)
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, c, f, u, l, n, d, g, o, p, q, j, v, b, i int32
	var w, x, y, e, r, s, h int32
	var z int64
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	f = Fn3310(m, 16938693)
	a = m.M
	if f != 0 {
		u = Fn4799(m, f)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = n
			if n != 0 {
			} else {
				Fn2323(m, f)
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
		g = Fn2348(m, d, 16901677)
		a = m.M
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
		if g == 0 {
			h = k
		} else {
			z = *(*int64)(unsafe.Add(a, uint32(l0+8)))
			*(*int64)(unsafe.Add(a, uint32(c)+4)) = z
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			q = 17018005
			j = 0
			v = m.G0
			b = v - 16
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
			i = Fn5126(m, q, j)
			a = m.M
			if i < j {
				e = j
			} else {
				if i != 0 {
					w = *(*int32)(unsafe.Add(a, uint32(b)+12))
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
					if i != 1 {
						y = Fn5128(m, b+8, b+4, 0, i)
						a = m.M
						e = y
					} else {
						x = Fn5127(m, b+8, b+4)
						a = m.M
						e = x
					}
				} else {
					e = 19619644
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
					Fn2323(m, g)
					a = m.M
					h = e
				}
			}
		}
	}
	m.G0 = c + 16
	return h
}
func Fn2852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, e, p, q, c int32
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if h < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, i, 16893359)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	if uint32(l0) <= 7 {
		goto c
	}
	d = 16935272
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4454(m, n, d, b)
	a = m.M
	c = -1
	goto a
e:
	e = l1 + 204
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = p & base.I32_rotl(int32(-2), l0)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	c = j
	goto a
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)+uint32(_consts[64])))
	if l != 0 {
		goto e
	}
	d = 16935125
	goto d
}
func Fn2900(m *base.Module, l0 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16787291
			i = Fn4454(m, c, 16783658, b+32)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
			h = Fn4454(m, c, 17004149, b+16)
			a = m.M
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16787291
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		e = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[65])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		f = *(*int32)(unsafe.Add(a, _consts[10]))
		g = Fn4454(m, f, 17008072, b)
		a = m.M
	}
	m.G0 = b + 48
	return
}
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, I, J, K, p, h, q, r, L, s, t, i, j, k, N int32
	var b, l, O, P, Q, u, v, c, R, w, x, S, y, T, z, A int32
	var U, B, C, D, V, d, E, F, G, f, g, n, W, o int32
	_ = U
	H = m.G0
	e = H - 16
	m.G0 = e
	if l0 != 19638356 {
		goto g
	}
	o = 19731580
d:
	m.G0 = e + 16
	return o
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if I&2 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	p = K + -1
	h = J + p*28
	q = h + 91548
	if 10 < uint32(p) {
		goto i
	}
	r = h + 97240
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	if L == l0 {
		goto k
	}
	s = r
l:
	t = s + 16
m:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	j = 19703960
	k = e + 12
	N = m.G0
	b = N - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(i+4)))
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
e:
	m.G0 = b + 16
	if n != 0 {
		goto n
	}
	o = 19731580
	goto d
h:
	t = l0 + 132
	goto m
i:
	r = q
	goto j
k:
	s = q
	goto l
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = W
	goto d
a:
	Q = *(*int32)(unsafe.Add(a, _consts[67]))
	if Q != 19646544 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[68]))
	if u != -1 {
		D = u
		goto f
	}
o:
	v = Fn2347(m, j)
	a = m.M
	if v != -1 {
		D = v
		goto f
	}
	c = Fn4477(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == w {
		goto p
	}
	Fn4456(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto e
f:
	V = Fn1934(m, i, j, D, b+12)
	a = m.M
	if V != -3 {
		goto q
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	n = g
	goto e
p:
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if x != 19614240 {
		goto r
	}
	z = 17017318
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4454(m, A, z, b)
	a = m.M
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
	goto b
r:
	S = Fn2866(m, x, 19614240)
	a = m.M
	if S != 0 {
		goto t
	}
	y = 17017359
u:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y
	A = T
	goto s
t:
	y = 17017318
	goto u
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		E = 0
		f = E
		g = E
		goto c
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		f = d
		g = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	f = d
	g = F
	goto c
}
func Fn3028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, l, f, b, g, d, n, h, i, c int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(j+104)))
	if e == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4467(m, l, 16942832)
		a = m.M
		return k
	}
	f = l0 + e
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < g {
		c = 19619644
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g + 1
	return 19619644
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d < 1 {
		goto c
	}
	if 1073741823 < uint32(d) {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	return n
c:
	h = 19619644
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < i {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = i + 1
	c = h
	goto a
}
func Fn3046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, B, o, p, C, D, b, k, E, q, F, r, G int32
	var g, h, H, I, e, J, s, i, t, u, d, K, v, w, l, n int32
	var x, f, j int32
	_, _, _ = D, J, K
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19637168 {
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16900653)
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
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16835006
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		D = Fn4454(m, C, 16914567, c)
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
	E = *(*int32)(unsafe.Add(a, _consts[4]))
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
	f = b<<4 + 19674560
a:
	j = f
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto g
	}
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if h == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = I + -1
	Fn2386(m, h)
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
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	K = Fn4493(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		J = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = s + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = w + 1
l:
	Fn2386(m, d)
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
func Fn3061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, f, p, q, g, d, r, h, s, i, j int32
	var t, u, c int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 19637168 {
		e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if e == 0 {
			g = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			if g != 0 {
				c = g
			} else {
				d = 0
				r = *(*int32)(unsafe.Add(a, _consts[4]))
				h = *(*int32)(unsafe.Add(a, uint32(r+88)))
				if h == d {
					i = d
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(h+4)))
					i = s
				}
				if i != 0 {
					c = d
				} else {
					j = 0
					t = *(*int32)(unsafe.Add(a, _consts[23]))
					u = *(*int32)(unsafe.Add(a, _consts[4]))
					Fn4458(m, u, t, j)
					a = m.M
					c = j
				}
			}
		} else {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16835006
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			p = *(*int32)(unsafe.Add(a, _consts[1]))
			q = Fn4454(m, p, 16914567, b)
			a = m.M
			c = f
		}
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, o, 16900653)
		a = m.M
		c = n
	}
	m.G0 = b + 16
	return c
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, G, q, b, H, h, r, I, J, K, L, e, N, g, s, t int32
	var c, d, O, P, u, Q, R, S, T, U, V, v, w, i, x, y int32
	var z, j, k, W, X, A, B, f, C, D, l, E, F, n, Y, Z int32
	var aa, o int32
	p = 0
	G = m.G0
	q = 16
	b = G - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	H = m.G0
	h = H - q
	m.G0 = h
	r = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&r != 0 {
		goto c
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, L, 16900653)
	a = m.M
	f = K
a:
	m.G0 = h + 16
	if f == 0 {
		o = p
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 19619644 {
		l = C
		goto d
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	l = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 19619644 {
		n = E
		goto e
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	n = F
e:
	if n|l != 0 {
		goto f
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, Z, 16922645)
	a = m.M
	o = Y
b:
	m.G0 = b + 16
	return o
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	N = Fn4626(m, 16940790, e, 1, 2)
	a = m.M
	if N == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	s = e & 3
	if uint32(e) < 4 {
		x = 0
		y = b
		goto g
	}
	t = 0
	c = l1 + 28
	d = b
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	u = 4
	Q = *(*int32)(unsafe.Add(a, uint32(d+u)))
	R = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	v = 16
	w = d + v
	i = t + u
	if e&2147483644 != i {
		t = i
		c = c + v
		d = w
		goto h
	}
	if s == 0 {
		f = g
		goto a
	}
	x = i
	y = w
g:
	z = s
	j = x<<2 + l1 + 16
	k = y
i:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		j = j + A
		k = k + A
		goto i
	}
	f = g
	goto a
f:
	aa = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, n)
	a = m.M
	o = aa
	goto b
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, o, p, f, d int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 19637168 {
		e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if e == 1 {
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, c)
			a = m.M
			if p < c {
				f = c
			} else {
				f = 19619644
			}
			d = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[1]))
			n = Fn4454(m, l, 16914567, b)
			a = m.M
			d = k
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, j, 16900653)
		a = m.M
		d = i
	}
	m.G0 = b + 16
	return d
}
func Fn3093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, f, p, q, g, d, r, h, s, i, j int32
	var c int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 19637168 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, o, 16900653)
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16835006
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4454(m, p, 16914567, b)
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
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
	j = 19571624
f:
	c = j
	goto a
e:
	j = 19571608
	goto f
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, z, A, B, o, p, C, D, b, k, E, q, F, r, G int32
	var g, h, H, I, e, J, s, i, t, u, d, K, v, w, l, n int32
	var x, f, j int32
	_, _, _ = D, J, K
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 19637168 {
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, B, 16900653)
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
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16835006
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
		C = *(*int32)(unsafe.Add(a, _consts[1]))
		D = Fn4454(m, C, 16914567, c)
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
	E = *(*int32)(unsafe.Add(a, _consts[4]))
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
	f = b<<4 + 19674560
a:
	j = f
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto g
	}
	G = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if h == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = I + -1
	Fn2386(m, h)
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
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	K = Fn4493(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		J = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = s + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = w + 1
l:
	Fn2386(m, d)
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
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, d, n, o, p, e, q, r, f, s, g, t int32
	var h, c int32
	_ = p
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19637168 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, l, 16900653)
	a = m.M
	c = k
a:
	m.G0 = b + 16
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = Fn4454(m, o, 16914567, b)
		a = m.M
		c = n
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	r = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, e)
	a = m.M
	if r != -1 {
		goto c
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == f {
		h = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
d:
	if h != 0 {
		c = e
		goto a
	}
c:
	c = 19619644
	goto a
}
func Fn3138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, c, d, g, h, w, x, i, j, b, k, y, l, n, o int32
	var p, q, r, e, s, z, t, u, A int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		w = *(*int32)(unsafe.Add(a, uint32(h+16)))
		x = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = w + x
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
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if y&4 == 0 {
		} else {
			Fn2054(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
		}
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		s = b + -4
		z = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(t)
		*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		u = o + 3824
		A = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = A + t
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
	}
	return b
}
func Fn3139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, c, d, g, h, w, x, i, j, b, k, y, l, n, o int32
	var p, q, r, e, s, z, t, u, A int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		w = *(*int32)(unsafe.Add(a, uint32(h+16)))
		x = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = w + x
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
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if y&4 == 0 {
		} else {
			Fn2054(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
		}
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[11]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		s = b + -4
		z = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(t)
		*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		u = o + 3824
		A = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = A + t
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
	}
	return b
}
func Fn3189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	n = Fn2065(m, l0, l1, l2)
	a = m.M
	b = n
a:
	return b
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	n = Fn2065(m, l0, l1, l2)
	a = m.M
	b = n
a:
	return b
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, g, b, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var h, i, j, k, l, n, c, o, p, e, J, q, K, r, s, L int32
	var N, t, O, u, P, f, d int32
	_, _, _ = z, C, G
	v = m.G0
	g = 16
	b = v - g
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4454(m, y, 16951253, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
f:
	if l2 < 0 {
		goto g
	}
	if l2 <= l3 {
		goto h
	}
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Fn4454(m, B, 16788629, A)
	a = m.M
	d = -1
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(l3 <= D) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = Fn4454(m, F, 16789592, E)
		a = m.M
		d = -1
		goto a
	}
	if l2 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l3 != H {
		goto b
	}
	I = Fn3254(m, l0, l1)
	a = m.M
	f = I
c:
	d = f
	goto a
b:
	if l3 == l2 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if h&64 != 0 {
		n = 127
		goto i
	}
	i = 2
	j = int32(uint32(h)>>(uint(i)%32)) & 7
	if j == i {
		goto j
	}
	k = 1114111
k:
	if j == 1 {
		goto l
	}
	l = k
m:
	n = l
i:
	c = l3 - l2
	o = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(n) <= uint32(p) {
		q = p
		goto n
	}
	e = Fn3319(m, l1, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(J) < uint32(e) {
		s = e
		goto o
	}
	q = e
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= K-r {
		t = r
		goto e
	}
	s = q
o:
	L = Fn3247(m, l0, c, s)
	a = m.M
	if 0 <= L {
		goto p
	}
	f = -1
	goto c
d:
	f = 0
	goto c
j:
	k = 65535
	goto k
l:
	l = 255
	goto m
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, O, t, l1, l2, c)
	a = m.M
	u = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + c
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = N
	goto e
}
func Fn3264(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, i, j, k, A, B, l, n, o, b, C, g, p, q, r int32
	var h, s, D, t, u, v, e, w, x, y, d, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		goto e
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
	return 19697544
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if A != k {
		return c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if B != f {
		goto f
	}
	b = c
g:
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch C {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = b
	}
a:
	z = d
j:
	return z
f:
	l = Fn3296(m, c, f)
	a = m.M
	if l != 0 {
		b = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return 0
d:
	Fn2323(m, b)
	a = m.M
	d = y
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h&28 == 4 {
		goto k
	}
	z = b
	goto j
h:
	g = 19697544
	if b == g {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		d = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = 19697544
	if q == 0 {
		y = r
		goto d
	}
	d = r
	goto a
k:
	if h&32 == 0 {
		goto l
	}
	if h&64 != 0 {
		goto m
	}
	s = 28
n:
	t = b + s
o:
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	v = u & 255
	if u < 0 {
		goto p
	}
	e = v*24 + 19724404
q:
	if b == e {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = e
		goto a
	}
	y = e
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(b+28)))
	t = D
	goto o
m:
	s = 20
	goto n
p:
	e = v<<5 + 19723380
	goto q
}
func Fn3267(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	b = 1
	if 5759 < l0 {
		goto d
	}
	c = l0 + -9
	if 23 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&16252959 == 0 {
		goto c
	}
	a = b
a:
	return a
b:
	a = 0
	goto a
c:
	if l0 == 133 {
		a = b
		goto a
	}
	if l0 == 160 {
		a = b
		goto a
	}
	goto b
d:
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if l0 == 5760 {
		a = b
		goto a
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				q = Fn3465(m, l0, l1, l2)
				a = m.M
				c = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
				n = 0
				o = *(*int32)(unsafe.Add(a, _consts[1]))
				p = Fn4454(m, o, 16951421, b+16)
				a = m.M
				c = n
			}
		} else {
			j = Fn3465(m, l0, 0, l2)
			a = m.M
			c = j
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		i = Fn4454(m, h, 16951421, b)
		a = m.M
		c = g
	}
	m.G0 = b + 32
	return c
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				q = Fn3469(m, l0, l1, l2)
				a = m.M
				c = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
				n = 0
				o = *(*int32)(unsafe.Add(a, _consts[1]))
				p = Fn4454(m, o, 16951421, b+16)
				a = m.M
				c = n
			}
		} else {
			j = Fn3469(m, l0, 0, l2)
			a = m.M
			c = j
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		i = Fn4454(m, h, 16951421, b)
		a = m.M
		c = g
	}
	m.G0 = b + 32
	return c
}
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, c, f, j, k, l, n, o, b, g, h, p, d int32
	_ = o
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if j&e != 0 {
		b = Fn2328(m, 19648292)
		a = m.M
		if b != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
			}
			h = 8
			*(*int32)(unsafe.Add(a, uint32(b+h))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
			p = *(*int32)(unsafe.Add(a, uint32(l1+h)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = p
			d = b
		} else {
			d = 0
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(f+12)))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		o = Fn4454(m, n, 16833750, c)
		a = m.M
		d = l
	}
	m.G0 = c + 16
	return d
}
func Fn3611(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, A, 16884362)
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
	L = Fn3136(m, b, K)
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
	N = Fn3257(m, b, 17031433, 3)
	a = m.M
	if N < 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(O+o)))
	Q = Fn3136(m, b, P)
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
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if n == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = D + -1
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
	F = Fn3247(m, c, e, 127)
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
	Fn2323(m, g)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	if G != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = c
	b = 0
	goto a
l:
	q = Fn2579(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto m
	}
	E = Fn4493(m)
	a = m.M
	b = E
	goto a
f:
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(I)
	b = c
	goto a
n:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto a
b:
	T = Fn3264(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	if U != 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = b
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
	Fn2323(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if R != 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = b
r:
	return 0
g:
	goto r
q:
	Fn2582(m, b)
	a = m.M
	goto g
o:
	Fn2582(m, b)
	a = m.M
	goto p
}
func Fn3624(m *base.Module, l0 int32) {
	a := m.M
	var b, g, l, n, o, p, h, d, i, j, q, k, r, e, c, s int32
	var f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if -1 < l {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if n&2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(b+180)))
	h = p + -1
	d = o + h*28
	i = d + 91548
	if 10 < uint32(h) {
		goto c
	}
	j = d + 97240
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	if q == b {
		goto e
	}
	k = j
f:
	e = k + 24
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != l0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 19619644
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c
i:
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
j:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
b:
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(g+104)))
	e = b + r
	goto g
c:
	j = i
	goto d
e:
	k = i
	goto f
}
func Fn3635(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, c, h, i, q, d, j, r, s, f, k, l, t, e, n int32
	var u, v, o, g int32
	p = m.G0
	b = p - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	Fn3245(m, j)
	a = m.M
	r = Fn3325(m, j, 16978890, i)
	a = m.M
	if -1 < r {
		goto d
	}
	Fn3249(m, d+12)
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
	Fn2323(m, c)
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
	Fn3245(m, n)
	a = m.M
	u = Fn3325(m, n, 16979374, b)
	a = m.M
	if -1 < u {
		goto f
	}
	Fn3249(m, e+12)
	a = m.M
	o = 0
g:
	m.G0 = e + 48
	g = o
	goto a
d:
	s = Fn3264(m, d+12)
	a = m.M
	f = s
	goto e
f:
	v = Fn3264(m, e+12)
	a = m.M
	o = v
	goto g
}
func Fn3636(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn2333(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3646(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, c, v, w, k, b, x, y, z, e, l, f, g, n, o, p int32
	var h, q, A, r, i, j, s, B, C, t, D, d int32
	_, _, _ = v, z, C
	u = m.G0
	c = u - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	v = 0
	w = m.G0
	k = 16
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 968
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = Fn4459(m, x, y, 16855515, b)
	a = m.M
	m.G0 = b + k
	d = -1
a:
	m.G0 = c + 16
	return d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19649256 {
		goto b
	}
	l = 19649256
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto f
	}
	g = e
g:
	if g != l {
		goto h
	}
	j = 1
d:
	if j != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19649712 {
		goto b
	}
	if s != 19649924 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		C = Fn4454(m, B, 16954535, c)
		a = m.M
		d = -1
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t != 19619644 {
		goto i
	}
	d = 1
	goto a
c:
	j = i
	goto d
f:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p < 1 {
		i = o
		goto c
	}
	h = f + 16
	q = p
j:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == l {
		goto k
	}
	r = q + -1
	if r == 0 {
		i = o
		goto c
	}
	h = h + 4
	q = r
	goto j
l:
	i = 0
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if n != 0 {
		g = n
		goto g
	}
	goto l
k:
	j = 1
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	d = base.B2i32(D == 0)
	goto a
}
func Fn3660(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn571(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3661(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn572(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3662(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn574(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3664(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn573(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3670(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn577(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3671(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, k, l, g, e, h, b, n, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19649712 {
		goto e
	}
	if f != 19649924 {
		goto f
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 19619644 {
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
	n = Fn578(m, b)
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
	Fn2323(m, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, l, 16801931)
	a = m.M
	return k
}
func Fn3686(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, p, q, i, f, j, c, b, r, s, k, l, g, n int32
	var o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19649712 {
		goto g
	}
	if h != 19649924 {
		goto h
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 19619644 {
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
	b = Fn509(m, c)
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
	Fn2323(m, c)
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
	q = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4467(m, q, 16801931)
	a = m.M
	return p
i:
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == 19610276 {
		g = b
		goto d
	}
	s = Fn1783(m, b)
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
	Fn2323(m, b)
	a = m.M
f:
	g = s
	goto d
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, i, r, d, j, s, t, b, u, k, e, h, l, n, c int32
	var o, p, f int32
	q = m.G0
	g = q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	i = *(*int32)(unsafe.Add(a, _consts[74]))
	r = m.G0
	d = r - 48
	m.G0 = d
	j = d + 12
	Fn3245(m, j)
	a = m.M
	s = Fn3325(m, j, l2, l3)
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
		u = *(*int32)(unsafe.Add(a, _consts[75]))
		if i != 0 {
			k = i
		} else {
			k = u
		}
		e = Fn3700(m, b, k, l1, l0, 0)
		a = m.M
		if e != 0 {
			h = 0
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
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16882712)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16882671)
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
	y = Fn4493(m)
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
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, t, 16882521)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16882475)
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
	y = Fn4493(m)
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
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, J, e, f, K, L, p, q, i, d, r, s, t, u, v int32
	var j, w, N, x, O, b, g, y, z, P, Q, h, A, R, S, T int32
	var B, k, C, l, D, E, U, n, F, G, H, c int32
	o = -1
	if l3 != 0 {
		goto g
	}
	b = 19731580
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
	z = Fn9540(m, y)
	a = m.M
	if -1 < z {
		goto i
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, Q, 16876201)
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
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(l3) {
		goto l
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	e = J + l3<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if f == I {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = L + -1
	Fn2386(m, f)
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
	s = *(*int32)(unsafe.Add(a, _consts[11]))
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
	q = Fn4493(m)
	a = m.M
	if q != 0 {
		d = q
		goto n
	}
	goto f
e:
	p = Fn4590(m, 19637168, l3)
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
	Fn2323(m, b)
	a = m.M
	c = H
	goto a
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0+580)))
	n = Fn2355(m, l1, U, b)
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
	A = Fn3308(m, y, z, 1, h, h)
	a = m.M
	if A == h {
		B = h
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = Fn3312(m, S, A, R)
	a = m.M
	B = T
q:
	k = B
	goto j
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, j, k, e, l, n, f, o, p, b int32
	_ = p
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	d = Fn614(m, i, l1, h)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		j = *(*int32)(unsafe.Add(a, uint32(l0+480)))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		e = Fn614(m, k, l1, j)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			l = *(*int32)(unsafe.Add(a, uint32(l0+124)))
			n = *(*int32)(unsafe.Add(a, _consts[4]))
			f = Fn614(m, n, l1, l)
			a = m.M
			switch f + 1 {
			case 0:
				b = f
			case 1:
				*(*int32)(unsafe.Add(a, uint32(c))) = l1
				o = *(*int32)(unsafe.Add(a, _consts[1]))
				p = Fn4454(m, o, 16958820, c)
				a = m.M
				b = -1
			default:
				*(*int32)(unsafe.Add(a, uint32(l2))) = 3
				b = 0
			}
		default:
			*(*int32)(unsafe.Add(a, uint32(l2))) = 2
			b = 0
		}
	default:
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		b = 0
	}
	m.G0 = c + 16
	return b
}
func Fn3911(m *base.Module, l0 int32) int32 {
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
	r = 16943626
	s = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	if s&64 == c {
		d = c
		goto b
	}
	G = Fn9540(m, r)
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
	I = Fn9530(m, u, r, t)
	a = m.M
	d = base.B2i32(I == 0)
b:
	if d == 0 {
		goto i
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = Fn4454(m, J, 16810086, v)
	a = m.M
	p = v
c:
	m.G0 = b + 16
	return p
i:
	e = 16896318
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if w&64 == f {
		g = f
		goto d
	}
	L = Fn9540(m, e)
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
	O = Fn9530(m, y, e, x)
	a = m.M
	g = base.B2i32(O == 0)
d:
	if g != 0 {
		o = e
		goto a
	}
	h = 16885565
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z&64 == i {
		j = i
		goto e
	}
	P = Fn9540(m, h)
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
	R = Fn9530(m, B, h, A)
	a = m.M
	j = base.B2i32(R == 0)
e:
	if j != 0 {
		o = h
		goto a
	}
	k = 16891682
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if C&64 == l {
		n = l
		goto f
	}
	S = Fn9540(m, k)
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
	U = Fn9530(m, E, k, D)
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
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn4454(m, W, 16791590, b)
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
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn4625(m, l1, l2, b, l3, 19653516, 2, 3, b, b, d+4)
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
		h = 19619644
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = o
e:
	p = Fn554(m, n, l, h, 17019590)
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
func Fn4095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, x, j, k, y, z, l, b, n, A, o, p, q, B int32
	var C, D, E, r, c, s, t, d, u, F, f, G, H, e, v, w int32
	if l0 == 19619644 {
		f = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 19610276 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(i) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x * (j - i&3)
	return j
f:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn3310(m, 16920040)
	a = m.M
	if e == G {
		goto b
	}
	Fn4458(m, g, H, e)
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
a:
	return f
e:
	k = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if k == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+132)))
	if y == 0 {
		goto f
	}
	z = m.G0
	l = z - 16
	m.G0 = l
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	d = -1
c:
	m.G0 = l + 16
	if d != -1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if u == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if F != 0 {
		f = 0
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 1
	goto a
i:
	n = Fn1792(m, b)
	a = m.M
	if n != -1 {
		c = n
		goto h
	}
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == A {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto d
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	D = Fn4470(m, q, C)
	a = m.M
	if D == B {
		goto d
	}
	Fn4460(m, o)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E&3 == 2 {
		goto j
	}
	r = 2147483647
k:
	c = r
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = c
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		d = c
		goto c
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto c
d:
	c = -1
	goto h
j:
	r = -2147483648
	goto k
}
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4236(m, I, 19619644, 1)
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
	ad = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[77]))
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
	W = Fn4148(m, d, V+1)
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
	Y = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[77]))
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
	R = Fn4148(m, c, Q+1)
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
	L = Fn4234(m, K, e)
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
	Fn2323(m, e)
	a = m.M
e:
	j = L
	goto g
i:
	G = h
	goto j
}
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = 19699668
	O = m.G0
	c = O - 16
	m.G0 = c
	s = -1
	P = Fn1954(m, i, r, c+12)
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
	j = Fn1812(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = s
		goto a
	}
	v = -1
	Q = Fn1964(m, i, r, j)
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
	V = Fn4148(m, d, U+1)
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
	J = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, _consts[78])) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, 19699668)
	a = m.M
e:
	m.G0 = e + 16
	return I
c:
	Fn2323(m, A)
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
	R = Fn1790(m, t)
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
func Fn4232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, K, L, d, u, i, v, N, w, O, x, P, j, y, Q int32
	var k, l, z, R, S, e, A, n, T, o, p, U, f, V, W, g int32
	var X, B, b, q, C, Y, Z, D, aa, ab, ac, ad, ae, E, F, G int32
	var H, r, I, af, J, ag, ah, s, c int32
	h = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 26 {
		c = h
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != 2 {
		c = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = 16882162
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if v&64 == i {
		j = i
		goto e
	}
	N = Fn9540(m, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if N != w {
		j = i
		goto e
	}
	if v&32 == 0 {
		goto j
	}
	x = d + 20
k:
	P = Fn9530(m, x, u, w)
	a = m.M
	j = base.B2i32(P == 0)
e:
	if j == 0 {
		c = h
		goto a
	}
	y = l0 + 52
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	k = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if k+-1 < 0 {
		goto c
	}
	l = k<<2 + -4
	z = k
l:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	e = *(*int32)(unsafe.Add(a, uint32(S+l)))
	A = 16792353
	n = 16797582
	if e == 0 {
		f = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if T != 19576388 {
		f = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if p == 0 {
		goto m
	}
	U = Fn9534(m, A, p)
	a = m.M
	if U != 0 {
		goto f
	}
	g = o
g:
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X == 1 {
		goto n
	}
	B = z + -1
	if B < 1 {
		goto c
	}
	l = l + -4
	z = B
	goto l
a:
	return c
j:
	O = *(*int32)(unsafe.Add(a, uint32(d+28)))
	x = O
	goto k
c:
	c = 0
	goto a
n:
	b = *(*int32)(unsafe.Add(a, uint32(g+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C == 19634640 {
		goto o
	}
	Y = Fn2866(m, C, 19634640)
	a = m.M
	if Y == 0 {
		goto p
	}
o:
	Z = Fn2691(m, b, q)
	a = m.M
	s = Z
h:
	if s == -1 {
		c = -1
		goto a
	}
	goto c
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, W, f)
	a = m.M
	g = V
	goto g
f:
	f = 16898171
	goto b
m:
	if A == p {
		g = o
		goto g
	}
	goto f
p:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D == 19635216 {
		goto q
	}
	aa = Fn2866(m, D, 19635216)
	a = m.M
	if aa == 0 {
		goto i
	}
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 1 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 19635216 {
		goto d
	}
	ad = Fn4594(m, b)
	a = m.M
	if ad != 0 {
		goto d
	}
	ae = Fn4594(m, q)
	a = m.M
	if ae == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = b + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
d:
	ah = Fn2691(m, b, q)
	a = m.M
	s = ah
	goto h
i:
	Fn4503(m, 16937459, 3121)
	a = m.M
	s = -1
	goto h
}
func Fn4300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, i, r, s, j, k, W, X, t, b, u, v, w, x, y, z int32
	var A, B, p, C, Y, D, Z, l, n, E, q, e, F, aa, g, G int32
	var f, H, ab, c, ac, I, J, K, h, L, N, O, P, Q, R, ad int32
	var ae, d, o, S, T int32
	var U, af, ag int64
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = V
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(i+136)))
	if r != 0 {
		E = r
		goto d
	}
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if k == s {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = X + -1
	Fn2386(m, k)
	a = m.M
	b = k
g:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = U
	*(*int64)(unsafe.Add(a, uint32(b+8))) = U
	u = Fn4679(m)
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
	Fn2323(m, b)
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
	G = Fn2347(m, l0)
	a = m.M
	if G == -1 {
		d = F
		goto a
	}
	f = 0
	H = e + 8
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	c = Fn4671(m, ab, f, G, l0, l1, g+12)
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
	Fn2323(m, c)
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
	t = Fn4588(m, 19655200)
	a = m.M
	if t == 0 {
		l = s
		goto b
	}
	b = t
	goto g
h:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2323(m, o)
	a = m.M
c:
	return 0
k:
	h = Fn4588(m, 19657632)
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
	Fn2323(m, c)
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
	Fn4583(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(e+P)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + base.B2i32(ae != R)
	d = h
	goto a
}
func Fn4309(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
func Fn4316(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, y, f, n, z, A, q, B, c, C, b, D, E, F, G int32
	var g, H, I, J, e, K, r, s, h, L, o, t, N, u, O, i int32
	var P, Q, j, v, w, k, R, S, p int32
	var l int64
	x = m.G0
	d = x - 16
	m.G0 = d
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	if n == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = A + -1
	c = n
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(C)
	b = c
i:
	if b == 0 {
		p = 0
		goto d
	}
	D = Fn3257(m, b, 16865642, 6)
	a = m.M
	if D < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if E == 0 {
		goto j
	}
	F = Fn3257(m, b, 16927513, 5)
	a = m.M
	if F < 0 {
		goto a
	}
j:
	G = Fn3257(m, b, 16980085, 5)
	a = m.M
	if G < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != 0 {
		goto k
	}
	H = Fn3257(m, b, 16979853, 6)
	a = m.M
	h = H
b:
	if h < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	L = m.G0
	o = L - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	t = b + 20
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn3325(m, b, 16978946, d)
	a = m.M
	if -1 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N
l:
	m.G0 = o + 16
	if u < 0 {
		goto a
	}
	O = Fn3264(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	if P != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[71]))) = b
n:
	p = O
d:
	m.G0 = d + 16
	return p
g:
	q = Fn2579(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto h
	}
	B = Fn4493(m)
	a = m.M
	b = B
	goto i
a:
	if b == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	if R != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))) = b
p:
	p = 0
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if I == 19610276 {
		J = Fn1829(m, b, g, 10, 0)
		a = m.M
		h = J
		goto b
	}
	e = Fn2334(m, g)
	a = m.M
	if e == 0 {
		h = -1
		goto b
	}
	K = Fn3254(m, b, e)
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
	h = K
	goto b
m:
	Fn2582(m, b)
	a = m.M
	goto n
e:
	goto p
o:
	Fn2582(m, b)
	a = m.M
	goto e
}
func Fn4318(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4379(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5082(m, k)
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
	if n == 19619644 {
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
	Fn5083(m, p)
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
	Fn2323(m, f)
	a = m.M
i:
	Fn2578(m, c)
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
	g = Fn3324(m, 16939174, b)
	a = m.M
	if g == H {
		goto b
	}
	Fn4368(m, l0, H, 0, g)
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
	Fn2323(m, g)
	a = m.M
b:
	m.G0 = q + 16
w:
	j = -1
	goto a
}
func Fn4421(m *base.Module, l0 int32) {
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
				Fn2578(m, h)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
			}
			Fn4422(m, b)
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
				Fn2578(m, k)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
			}
			Fn4422(m, c)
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
	Fn2578(m, l0)
	a = m.M
	return
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, k, l, I, c, d, J, K, n, b, o, p, q, r, s int32
	var h, t, L, u, N, e, v, O, w, P, Q, R, x, S, T, U int32
	var y, i, V, z, f, A, B, W, X, C, g, D, E, F, j int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 1 {
		H = *(*int32)(unsafe.Add(a, _consts[24]))
		Fn4467(m, H, 16884551)
		a = m.M
		return -1
	}
	k = l0 + 28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		v = l
		goto c
	}
	I = 0
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if d == I {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = K + -1
	Fn2386(m, d)
	a = m.M
	b = d
f:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	t = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | L&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	u = p + 3824
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	e = b
g:
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	if e != 0 {
		v = e
		goto c
	}
	w = 16806200
h:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	x = R + 88
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	Fn4467(m, Q, w)
	a = m.M
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	y = U + 88
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(i+32))) = uint8(V)
	z = i + 28
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if f == 0 {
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
	Fn2323(m, f)
	a = m.M
a:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	C = X + 88
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	if g == W {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	F = -1
	if l3 == 0 {
		j = F
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = -7
	j = F
d:
	return j
c:
	O = Fn2031(m, v, l1, l2)
	a = m.M
	if -1 < O {
		j = 0
		goto d
	}
	w = 16797178
	goto h
e:
	n = Fn4588(m, 19611248)
	a = m.M
	if n != 0 {
		b = n
		goto f
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto g
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, e, f, B, C, k, b, l, n, o, p, q, h, r, D, s int32
	var E, g, i, d, t, F, G, u, H, c, I, v, w, x, J, j int32
	var y, z int32
	if l3 != 0 {
		i = l3
		d = 0
		goto b
	}
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	if f == A {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = C + -1
	Fn2386(m, f)
	a = m.M
	b = f
g:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	r = b + -4
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | D&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	s = n + 3824
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	g = b
h:
	if g != 0 {
		i = g
		d = g
		goto b
	}
	return 0
b:
	if l1 == 0 {
		goto c
	}
	t = Fn9540(m, l1)
	a = m.M
	if -1 < t {
		goto i
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, G, 16876201)
	a = m.M
	c = F
j:
	if c != 0 {
		goto k
	}
	j = 0
d:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	return j
f:
	k = Fn4588(m, 19611248)
	a = m.M
	if k != 0 {
		b = k
		goto g
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto h
c:
	J = Fn4508(m, l0, l2, i)
	a = m.M
	j = J
	goto d
k:
	I = Fn2031(m, i, 16943370, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	x = 0
	if I < x {
		j = x
		goto d
	}
	goto c
i:
	u = 0
	H = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	c = H
	goto j
}
func Fn4512(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, l, n, f, g, o, p, h, q, b, i, j, r, s, t int32
	var u, v, w, k, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19947584 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	f = 16814332
	g = Fn9540(m, f)
	a = m.M
	if -1 < g {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, p, 16876201)
	a = m.M
	b = o
d:
	if b == 0 {
		c = d
		goto a
	}
	Fn4458(m, e, n, b)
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
	Fn2323(m, b)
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
	w = Fn4513(m, e, r, s, t, u, v)
	a = m.M
	if w < 0 {
		goto e
	}
	k = 19619644
f:
	c = k
	goto a
c:
	h = 0
	q = Fn3308(m, f, g, 1, h, h)
	a = m.M
	b = q
	goto d
e:
	k = 0
	goto f
}
func Fn4524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, y, r, z, A, ah, ai, B, C, k, aj, ak, D, E, s, F int32
	var e, al, G, am, f, H, t, an, I, u, v, ao, l, ap, J, aq int32
	var g, K, L, h, n, N, O, P, w, Q, ar, as, R, S, at, i int32
	var au, av, aw, ax, ay, d, o, T, az, U, p, V, W, aA, b, X int32
	var Y, Z, c, j, aa, ab, aB, aC, aD, ac, ad, ae, af, ag, x int32
	_, _ = ak, aB
	q = 0
	y = *(*int32)(unsafe.Add(a, _consts[83]))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r == q {
		goto m
	}
	z = r + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto n
	}
m:
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4467(m, ah, 16841522)
	a = m.M
	s = -1
g:
	if -1 < s {
		x = q
		goto h
	}
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	al = *(*int32)(unsafe.Add(a, _consts[4]))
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
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = Fn4006(m, v, 2)
	a = m.M
	if ao == u {
		goto q
	}
	l = v + 88
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	aq = *(*int32)(unsafe.Add(a, _consts[84]))
	g = Fn3310(m, 16900528)
	a = m.M
	if g == J {
		goto d
	}
	Fn4458(m, v, aq, g)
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
	Fn2323(m, g)
	a = m.M
d:
	h = 0
	Fn4471(m, 16900479, h)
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
	Fn2323(m, n)
	a = m.M
	o = 0
e:
	if o == 0 {
		x = H
		goto h
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn2323(m, p)
	a = m.M
f:
	aA = m.G0
	b = aA - 32
	m.G0 = b
	X = Fn4520(m, l1, l2, 0)
	a = m.M
	if X != 0 {
		c = X
		goto i
	}
	Y = 19619644
	Z = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < Z {
		c = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = Z + 1
	c = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = Fn5125(m, 17010724, b)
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
	ai = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn5068(m, A+5576)
	a = m.M
	if y != 0 {
		goto s
	}
	B = ai
t:
	C = 0
	k = Fn3704(m, r, B, l0, l1, l2, l6, q, C, C)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = Fn5071(m, aj+5576)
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
	Fn2323(m, k)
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
	ay = Fn2866(m, i, e)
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
	as = Fn4470(m, f, ar)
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
	Fn2323(m, ag)
	a = m.M
	goto b
r:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, aC, aD, j)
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
	Fn2323(m, c)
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
func Fn4561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, e, G, H, p, b, q, r, s, t, h, u, I int32
	var v, J, i, w, x, f, g, K, L, y, c, z, A, B, C, j int32
	var D, N, E, O, k int32
	var F int64
	l = Fn2576(m, 1, 848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+3804))) = l
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792600
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	n = 0
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if e == o {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = H + -1
	Fn2386(m, e)
	a = m.M
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | I&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	v = q + 3824
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	i = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1+3816))) = i
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792600
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
e:
	i = o
	goto c
a:
	p = Fn4588(m, 19608672)
	a = m.M
	if p == 0 {
		goto e
	}
	b = p
	goto b
d:
	w = 0
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if g == x {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = L + -1
	Fn2386(m, g)
	a = m.M
	c = g
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	D = c + -4
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | N&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+8))) = w
	E = z + 3824
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	k = c
h:
	*(*int32)(unsafe.Add(a, uint32(l1+3820))) = k
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792600
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
j:
	k = x
	goto h
f:
	y = Fn4588(m, 19608672)
	a = m.M
	if y == 0 {
		goto j
	}
	c = y
	goto g
i:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
}
func Fn4588(m *base.Module, l0 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(g) <= uint32(f^2147483647) {
		goto f
	}
	I = Fn1228(m, r)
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
	Fn2386(m, b)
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
	h = Fn2589(m, f+g)
	a = m.M
	if h == 0 {
		J = Fn1228(m, r)
		a = m.M
		b = J
		goto b
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	s = h + f
	*(*int64)(unsafe.Add(a, uint32(s+-8))) = F
	i = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn4632(m *base.Module) {
	a := m.M
	var e, b, f, g, h, d, o, i, c, j, k, p, l int32
	var n int64
	e = *(*int32)(unsafe.Add(a, _consts[85]))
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
							Fn2323(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	return
}
func Fn4712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ag, b, ah, p, y, ai, aj, ak, al, h, am, k, z, A, d int32
	var e, an, ao, B, ap, aq, ar, as, at, au, C, D, q, E, F, G int32
	var r, s, av, aw, H, I, i, J, t, ax, u, ay, c, l, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, az, n, Y, aA, Z int32
	var aa, aB, aC, ab, f, ac, j, v, ad, o, ae, af, w, g int32
	x = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	ah = m.G0
	p = ah - 16
	m.G0 = p
	y = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&y != 0 {
		goto h
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, al, 16900653)
	a = m.M
	i = ak
c:
	m.G0 = p + 16
	if i == 0 {
		g = x
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ax != 0 {
		goto i
	}
	j = 1
d:
	switch j {
	default:
		g = J
	case 1:
		goto j
	case 2:
		goto k
	}
a:
	m.G0 = b + 32
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	am = Fn4626(m, 16794836, h, 1, 2)
	a = m.M
	if am == 0 {
		i = 0
		goto c
	}
	k = 1
	if h < k {
		i = k
		goto c
	}
	z = h & 3
	if uint32(h) < 4 {
		E = 0
		F = b
		goto l
	}
	A = 0
	d = l1 + 28
	e = b
m:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	B = 4
	ap = *(*int32)(unsafe.Add(a, uint32(e+B)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	as = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	C = 16
	D = e + C
	q = A + B
	if h&2147483644 != q {
		A = q
		d = d + C
		e = D
		goto m
	}
	if z == 0 {
		i = k
		goto c
	}
	E = q
	F = D
l:
	G = z
	r = E<<2 + l1 + 16
	s = F
n:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		r = r + H
		s = s + H
		goto n
	}
	i = k
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	g = w
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto o
	}
	g = 19619644
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad < 1073741824 {
		af = ad
		w = v
		goto e
	}
	g = v
	goto a
i:
	u = Fn2347(m, t)
	a = m.M
	if u == -1 {
		j = 0
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = ay
	l = 0
p:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K != 19658056 {
		goto q
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	O = L << (uint(int32(uint32(u)>>(uint(l)%32))) % 32)
	if N&O == 0 {
		f = L
		goto b
	}
	P = c + base.I32_popcnt(N&int32(int64(O)+int64(int32(-1))))<<3
	Q = *(*int32)(unsafe.Add(a, uint32(P+20)))
	R = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if R == 0 {
		ac = Q
		goto f
	}
	S = 0
	T = Fn2344(m, t, R, 2)
	a = m.M
	if T < S {
		f = S
		goto b
	}
	U = 1
	if T == U {
		ab = Q
		goto g
	}
	f = U
b:
	j = f
	goto d
f:
	c = ac
	l = l + 5
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab
	f = 2
	goto b
q:
	if K != 19657844 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(u)>>(uint(l)%32))&31<<2+8)))
	if V != 0 {
		ac = V
		goto f
	}
	j = 1
	goto d
r:
	W = 1
	X = c + 8
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az < W {
		f = W
		goto b
	}
	n = c + 20
	Y = 0
s:
	aA = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	Z = Fn2344(m, t, aA, 2)
	a = m.M
	if 0 <= Z {
		goto t
	}
	j = 0
	goto d
u:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = aC
	goto g
t:
	if Z == 1 {
		goto u
	}
	aa = Y + 2
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if aa < aB {
		n = n + 8
		Y = aa
		goto s
	}
	f = 1
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= ae {
		g = o
		goto a
	}
	af = ae
	w = o
	goto e
}
func Fn4752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, O, P, Q, d, r, s, j, R, k, S, t, u, e, f, T int32
	var U, v, c, w, x, y, z, l, A, V, B, W, n, b, X, C int32
	var Y, Z, D, aa, E, o, ab, ac, p, F, ad, ae, G, H, af, I int32
	var J, ag, ah, K, g, L, N, q, h int32
	i = -1
	if l2 == 0 {
		h = i
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if O == 0 {
		goto i
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	d = Fn3310(m, 16802336)
	a = m.M
	if d == P {
		goto b
	}
	Fn4458(m, l0, Q, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	return -1
a:
	return h
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = R + 3852
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S != 0 {
		goto f
	}
	t = 0
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if f == u {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = U + -1
	Fn2386(m, f)
	a = m.M
	c = f
k:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = c + -4
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | V&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	B = w + 3824
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	n = c
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n == 0 {
		h = i
		goto a
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j < X {
		goto m
	}
	C = 19619644
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&33554432 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = D + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	E = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if aa <= o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = o + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ab+o<<2))) = C
	p = 0
g:
	if 0 <= p {
		goto f
	}
	h = i
	goto a
q:
	n = u
	goto l
j:
	v = Fn4588(m, 19608672)
	a = m.M
	if v == 0 {
		goto q
	}
	c = v
	goto k
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&2 != 0 {
		goto s
	}
	if l1 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
c:
	Fn4503(m, 16937432, 480)
	a = m.M
	q = -1
h:
	h = q
	goto a
n:
	Fn4503(m, 16937432, 569)
	a = m.M
	p = -1
	goto g
p:
	ac = Fn1700(m, b, C)
	a = m.M
	p = ac
	goto g
s:
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(j) < uint32(af) {
		goto t
	}
	if l1 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, l1)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, ag, 16906114)
	a = m.M
	q = -1
	goto h
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = ah + j<<2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l1
	if g == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	q = 0
	goto h
}
func Fn4754(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, i, v, w, x, b, j, k, d, y, c, z, f, A, B, l int32
	var g, C, D, n, o, E, p, q, F, G, r, e, s, t, h int32
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if v == u {
		goto g
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Fn3310(m, 16802287)
	a = m.M
	if b == w {
		goto a
	}
	Fn4458(m, i, x, b)
	a = m.M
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
	return -1
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1 <= d {
		goto h
	}
	f = 16781823
c:
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	B = Fn9480(m, A)
	a = m.M
	Fn5228(m, B, 1, 16895336, f, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < l {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = l + 1
j:
	g = 19619644
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&2 != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = o
	if o != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	Fn4503(m, 16937432, 480)
	a = m.M
	h = -1
e:
	return h
h:
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	c = *(*int32)(unsafe.Add(a, uint32(y+3852)))
	if c == 0 {
		f = 16996728
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d < z {
		goto i
	}
	f = 16988559
	goto c
k:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(d) < uint32(E) {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < p {
		goto f
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	if q != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn4467(m, F, 16906114)
	a = m.M
	h = -1
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = G + d<<2
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	if e == 0 {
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
	h = 0
	goto e
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, G, k, b, l, n, o, H, I, J, p, K, L, N, O int32
	var g, c, q, r, s, t, u, h, v, d, P, w, Q, R, e, x int32
	var y, z, A, B, i, C, D, S, E, F int32
	_ = O
	j = l0 + 80
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	G = m.G0
	k = 16
	b = G - k
	m.G0 = b
	l = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	o = *(*int32)(unsafe.Add(a, uint32(f+l)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if H&k == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if I&16 == 0 {
		goto d
	}
	if f != l1 {
		goto g
	}
	g = 0
e:
	m.G0 = b + 16
	if g != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = l2
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 1 {
		goto f
	}
	h = t + 16
	v = u
i:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if P != 19578504 {
		goto b
	}
	w = d + 80
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = Fn3442(m, Q, l1)
	a = m.M
	if R != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 1 {
		goto b
	}
	i = A + 16
	C = B
k:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 19578504 {
		goto l
	}
	Fn4848(m, D, l1, l2)
	a = m.M
l:
	E = C + -1
	if E != 0 {
		i = i + 4
		C = E
		goto k
	}
b:
	F = v + -1
	if F != 0 {
		h = h + 4
		v = F
		goto i
	}
f:
	return
d:
	p = 12
	K = *(*int32)(unsafe.Add(a, uint32(n+p)))
	L = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn4454(m, N, 16831626, b)
	a = m.M
	g = -1
	goto e
g:
	J = Fn3443(m, f, l1)
	a = m.M
	g = J
	goto e
}
func Fn4855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, f, j, k, l, n, o, p, c int32
	g = -1
	b = Fn2348(m, l1, 16898845)
	a = m.M
	if b == 0 {
		c = g
		goto a
	}
	d = Fn2348(m, l1, 16864036)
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
	Fn2323(m, p)
	a = m.M
	c = o
	goto a
d:
	f = Fn4853(m, l0, b, d, 3)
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
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, r, c, d, s, b, t, u, v, w, x, y, z, A, B, j int32
	var h, e, C, f, k, D, g, E, l, n, F int32
	var o, G, H, p, I, J, q int64
	i = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	d = c + 16
	s = m.G0
	b = s - 80
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if t == i {
		goto e
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
f:
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	if x == 0 {
		goto g
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
a:
	m.G0 = b + 80
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B == 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
b:
	m.G0 = c + 32
	return
e:
	u = 0
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(v)
	Fn5269(m, b+64, 19665168)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == u {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	goto a
g:
	Fn5188(m, b+24, l1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if y == 0 {
		Fn5217(m, d, b+24, 0)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	Fn5217(m, d, b+24, b+8)
	a = m.M
	goto a
h:
	if l3 == 0 {
		n = i
		goto c
	}
	j = 12
	h = c + j
	e = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	k = Fn5822(m, l3, f+j, h, e, e, 2)
	a = m.M
	if k == e {
		goto i
	}
	if h == 0 {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	g = e
d:
	m.G0 = f + 16
	if g != 0 {
		n = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16877282
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == -2 {
		goto j
	}
	l = 16929571
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2578(m, F)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = D
	goto d
j:
	l = 16878254
	goto k
}
func Fn4982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, l, n, o, c, p, q, r, g, s, t, u, f int32
	var v, h, w, i, x, y, z, d int32
	_, _ = r, z
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G0
	e = k - 16
	m.G0 = e
	l = Fn1789(m, l1, e+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		c = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, o, 16788227)
	a = m.M
	c = -1
b:
	m.G0 = e + 16
	if c == -1 {
		goto c
	}
	if uint32(c) < 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = Fn4454(m, q, 17018688, b+16)
	a = m.M
	d = p
a:
	m.G0 = b + 32
	return d
c:
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if h == f {
		i = f
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = w
e:
	if i != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4454(m, y, 17018688, b)
	a = m.M
	d = x
	goto a
d:
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<2)+uint32(_consts[89])))
	if t == g {
		goto f
	}
	u = Fn4955(m, c)
	a = m.M
	if u < 0 {
		d = g
		goto a
	}
f:
	d = 19619644
	goto a
}
func Fn4996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, A, B, l, b, n, o, p, q, r, i, s, C, t int32
	var D, c, j, k, u, E, g, F, v, w, x, y, z, h int32
	e = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if f == e {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = B + -1
	Fn2386(m, f)
	a = m.M
	b = f
f:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	s = b + -4
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | C&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	t = o + 3824
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	c = b
g:
	if c == 0 {
		h = e
		goto a
	}
	j = d + 114036
	k = -64
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	g = Fn1784(m, u)
	a = m.M
	F = Fn2031(m, c, E, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	if -1 < F {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		h = e
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		h = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
a:
	return h
e:
	l = Fn4588(m, 19611248)
	a = m.M
	if l != 0 {
		b = l
		goto f
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto g
d:
	h = c
	goto a
b:
	z = k + 4
	if z != 0 {
		j = j + 1
		k = z
		goto h
	}
	goto d
	goto d
}
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, f, d, g, n, h, i, j, k, e int32
	b = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	f = Fn1784(m, l0)
	a = m.M
	if f == b {
		e = b
		goto a
	}
	d = Fn1784(m, l1)
	a = m.M
	if d == 0 {
		goto b
	}
	g = Fn1784(m, l2)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	n = Fn2804(m, c+4, 3)
	a = m.M
	e = n
a:
	m.G0 = c + 16
	return e
b:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if d == 0 {
		e = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		e = b
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = b
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = b
	goto a
}
func Fn5002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, o, c, p, d, q, r, s, D, t, E, e, u, k, v int32
	var F, f, G, w, g, x, h, i, H, j, l, y, z, n, A, I int32
	var J, B int32
	_, _, _ = E, G, H
	C = m.G0
	b = C - 16
	m.G0 = b
	o = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	p = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l1 < q {
		goto d
	}
	r = l1
e:
	s = r + q
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = Fn2580(m, s, D)
	a = m.M
	if t != 0 {
		h = t
		i = s
		goto a
	}
	E = Fn4493(m)
	a = m.M
	j = -1
b:
	if j == -1 {
		B = -1
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y <= c {
		goto g
	}
	z = c
	n = l + c<<2
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = -111
	A = z + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if A < I {
		z = A
		n = n + 4
		goto h
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l+l1<<2))) = J
	B = 0
f:
	m.G0 = b + 16
	return B
i:
	H = Fn4493(m)
	a = m.M
	j = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	j = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l1 < e {
		h = d
		i = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = u * e
	v = e << 1
	if l1 < v {
		f = v
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = F + l1
j:
	if -1 < k {
		goto k
	}
	G = Fn4493(m)
	a = m.M
	j = -1
	goto b
d:
	r = 0
	goto e
k:
	w = f * u
	g = Fn2581(m, d, w)
	a = m.M
	if g == 0 {
		goto i
	}
	x = w - k
	if x == 0 {
		h = g
		i = f
		goto a
	}
	base.MemoryFill(m, g+k, int32(0), x)
	h = g
	i = f
	goto a
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = Fn2580(m, u, F)
	a = m.M
	if v != 0 {
		g = v
		h = u
		goto a
	}
	G = Fn4493(m)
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
	J = Fn4493(m)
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
	I = Fn4493(m)
	a = m.M
	i = -1
	goto b
e:
	t = 0
	goto f
i:
	y = e * w
	f = Fn2581(m, l, y)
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
func Fn5034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, G, h, i, H, j, b, k, l, c, I, n, J, K int32
	var o, L, p, N, q, O, r, P, s, Q, t, R, u, S, v, T int32
	var w, U, x, V, y, W, z, X, A, Y, B, C, f, D, g, Z int32
	var e int32
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = G & -2
	i = d + 12
	H = m.G0
	j = H - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(h+112)))
	if b != 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	C = k
d:
	m.G0 = j + 16
	if 0 <= C {
		goto e
	}
	e = -1
a:
	m.G0 = d + 16
	return e
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = f & 64
	if l1 == 0 {
		goto f
	}
	if D == 0 {
		goto g
	}
	e = 0
	goto a
c:
	l = 0
	c = 128
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&I != 0 {
		goto h
	}
	n = l
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&K != 0 {
		goto j
	}
	o = 0
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&L != 0 {
		goto l
	}
	p = 0
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&N != 0 {
		goto n
	}
	q = 0
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&O != 0 {
		goto p
	}
	r = 0
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&P != 0 {
		goto r
	}
	s = 0
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&Q != 0 {
		goto t
	}
	t = 0
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&R != 0 {
		goto v
	}
	u = 0
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&S != 0 {
		goto x
	}
	v = 0
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&T != 0 {
		goto z
	}
	w = 0
A:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&U != 0 {
		goto B
	}
	x = 0
C:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&V != 0 {
		goto D
	}
	y = 0
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&W != 0 {
		goto F
	}
	z = 0
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&X != 0 {
		goto H
	}
	A = 0
I:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&Y != 0 {
		goto J
	}
	B = 0
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = n | int32(uint32(J)>>7)&1 | o | p | q | r | s | t | u | v | w | x | y | z | A | B
	C = l
	goto d
h:
	n = 2
	goto i
j:
	o = 4
	goto k
l:
	p = 8
	goto m
n:
	q = 16
	goto o
p:
	r = 32
	goto q
r:
	s = 64
	goto s
t:
	t = 128
	goto u
v:
	u = 256
	goto w
x:
	v = 512
	goto y
z:
	w = 1024
	goto A
B:
	x = 2048
	goto C
D:
	y = 4096
	goto E
F:
	z = 8192
	goto G
H:
	A = 16384
	goto I
J:
	B = 32768
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	Z = Fn4953(m, h, 7, g)
	a = m.M
	e = Z
	goto a
f:
	if D != 0 {
		goto L
	}
	e = 0
	goto a
g:
	g = f | 64
	goto b
L:
	g = f & -65
	goto b
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 19619644
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
		Fn4467(m, w, 16990587)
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
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b, y, 19619644)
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
	Fn2323(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 19619644
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4552(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 19619644
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
		Fn4467(m, w, 16990587)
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
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, b, y, 19619644)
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
	Fn2323(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 19619644
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4552(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, r, e, s, f, c, g, t, u, h, v, i, j, k, b int32
	var w, x, l, y, z, A, B, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 19619644
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(s+56)))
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
	t = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = u & -2
	v = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if uint32(h+v<<1+128) <= uint32(t) {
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
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, x, 16990587)
		a = m.M
		return w
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(d+80)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = *(*int32)(unsafe.Add(a, uint32(d+72)))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, b, z, r)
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
	Fn2323(m, b)
	a = m.M
c:
	if B != 0 {
		goto g
	}
	p = 19619644
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4552(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, e, r, f, c, g, s, t, h, u, i, j, k, b, v int32
	var w, l, x, y, z, A, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 19619644
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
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
		Fn4467(m, w, 16990587)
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
	Fn2323(m, b)
	a = m.M
c:
	if A != 0 {
		goto g
	}
	p = 19619644
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4552(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, q, aA, I, J, K, L, i, k, N, r, s, aB, t, O int32
	var P, Q, c, j, g, R, S, u, aC, v, T, w, aD, aE, U, V int32
	var W, aF, aG, X, Y, Z, aH, aI, aa, x, ab, aJ, aK, ac, ad, y int32
	var aL, ae, af, aM, aN, ag, ah, z, aO, ai, aj, aP, aQ, ak, al, A int32
	var aR, B, am, aS, aT, an, d, b, ao, l, ap, aq, ar, aU, C, n int32
	var o, p, aV, as, D, E, aW, at, au, F, av, G, aX, aY, aw, f int32
	var e, ax, ay, az int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 0 {
		J = l0
		goto g
	}
	h = l0 + 1
	q = H
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[91]))))
	if aA&8 == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 0 {
		h = h + 1
		q = I
		goto h
	}
	J = h + 0
g:
	i = J
	k = 0
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N != 0 {
		goto j
	}
	c = i
	j = 0
k:
	switch l2 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 8:
		goto n
	case 16:
		goto o
	}
	if uint32(l2+-37) < 4294967261 {
		goto p
	}
	d = c
	b = l2
a:
	ao = d + -1
q:
	l = ao + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap == 48 {
		ao = l
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[92]))))
	if uint32(b) <= uint32(aq) {
		au = l
		F = 0
		goto r
	}
	ar = b << 2
	aU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	C = l
	n = aU
	o = 0
	p = aq
s:
	if n < 1 {
		goto t
	}
	D = p + o*b
u:
	E = C + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[92]))))
	if uint32(at) < uint32(b) {
		C = E
		n = n + -1
		o = D
		p = at
		goto s
	}
	au = E
	F = D
r:
	if l1 == 0 {
		f = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	e = F
c:
	if e < 0 {
		goto v
	}
	if k != 0 {
		goto w
	}
	ax = e
x:
	return ax
i:
	K = q & 255
	L = base.B2i32(K == 45)
	switch K + -43 {
	case 0, 2:
		i = h
		k = L
		goto e
	default:
	}
	i = h + -1
	k = L
	goto e
v:
	ay = -2147483648
	if k&base.B2i32(e == ay) != 0 {
		az = ay
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 68
	az = 2147483647
y:
	return az
j:
	r = i
	s = N
z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[91]))))
	if aB&8 == 0 {
		P = r
		Q = s
		goto A
	}
	t = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		r = t
		s = O
		goto z
	}
	P = t
	Q = 0
A:
	c = P
	j = base.B2i32(Q&255 == 48)
	goto k
b:
	e = f
	goto c
p:
	aw = 0
	if l1 == aw {
		f = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	goto c
m:
	al = 2
	if j == 0 {
		d = c
		b = al
		goto a
	}
	A = c + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aR|32 == 98 {
		goto B
	}
	d = A
	b = al
	goto a
n:
	ah = 8
	if j == 0 {
		d = c
		b = ah
		goto a
	}
	z = c + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aO|32 == 111 {
		goto C
	}
	d = z
	b = ah
	goto a
o:
	ad = 16
	if j == 0 {
		d = c
		b = ad
		goto a
	}
	y = c + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aL|32 == 120 {
		goto D
	}
	d = y
	b = ad
	goto a
l:
	if j == 0 {
		d = c
		b = 10
		goto a
	}
	g = c + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch R + -66 {
	case 0, 32:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		v = g
		goto f
	case 13, 45:
		goto F
	case 22, 54:
		goto G
	default:
	}
	if R != 48 {
		v = g
		goto f
	}
	S = g
H:
	u = S + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aC == 48 {
		S = u
		goto H
	}
	v = u
f:
	T = v + -1
I:
	w = T + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[91]))))
	if aE&8 != 0 {
		T = w
		goto I
	}
	U = 0
	if l1 == U {
		f = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	e = 0
	goto c
E:
	x = 2
	ab = c + x
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[92]))))
	if uint32(aK) < uint32(x) {
		d = ab
		b = x
		goto a
	}
	ac = 0
	if l1 == ac {
		f = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
F:
	Y = 8
	Z = c + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[92]))))
	if uint32(aI) < uint32(Y) {
		d = Z
		b = Y
		goto a
	}
	aa = 0
	if l1 == aa {
		f = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
G:
	V = 16
	W = c + 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[92]))))
	if uint32(aG) < uint32(V) {
		d = W
		b = V
		goto a
	}
	X = 0
	if l1 == X {
		f = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
D:
	ae = 16
	af = c + 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[92]))))
	if uint32(aN) < uint32(ae) {
		d = af
		b = ae
		goto a
	}
	ag = 0
	if l1 == ag {
		f = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	e = 0
	goto c
C:
	ai = 8
	aj = c + 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[92]))))
	if uint32(aQ) < uint32(ai) {
		d = aj
		b = ai
		goto a
	}
	ak = 0
	if l1 == ak {
		f = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	e = 0
	goto c
B:
	B = 2
	am = c + B
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[92]))))
	if uint32(aT) < uint32(B) {
		d = am
		b = B
		goto a
	}
	an = 0
	if l1 == an {
		f = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	e = 0
	goto c
d:
	if l1 == 0 {
		goto J
	}
	av = C + -1
K:
	G = av + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[92]))))
	if uint32(aY) < uint32(b) {
		av = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
J:
	*(*int32)(unsafe.Add(a, _consts[17])) = 68
	f = -1
	goto b
t:
	if n < 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[94])))
	if uint32(aV) < uint32(o) {
		goto d
	}
	as = p + o*b
	if uint32(as) < uint32(p) {
		goto d
	}
	D = as
	goto u
w:
	ax = 0 - e
	goto x
}
func Fn5154(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var R, b, S, h, v, T, w, x, U, d, V, i, W, X, y, z int32
	var Y, A, j, B, e, k, Z, C, aa, ab, D, ac, E, F, G, l int32
	var H, n, o, p, c, I int32
	var J, q, f, r, K, s, t, L, N, g, u, O, P, Q, ad int64
	_, _ = T, ab
	R = m.G0
	b = R - 32
	m.G0 = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S&15 != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto i
	}
	v = 10
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if h == 0 {
		goto k
	}
h:
	T = Fn9359(m, l0, 0)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if w != 0 {
		A = -3
		j = w
		goto l
	}
	if l1 < 0 {
		goto m
	}
	x = b + 8
	U = m.G0
	d = U - 16
	m.G0 = d
	V = Fn9177(m, 19551288, d)
	a = m.M
	if V != 0 {
		goto n
	}
	J = 9223372036854775807
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(q+9223372036) < 18446744073 {
		goto o
	}
	f = q>>63 ^ J
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = base.I64_extend_i32_s(i)
	if i < 1 {
		goto q
	}
	if f <= r^9223372036854775807 {
		goto a
	}
	s = J
d:
	*(*int64)(unsafe.Add(a, uint32(x))) = s
r:
	m.G0 = d + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if l1 < 1 {
		goto s
	}
	L = 9223372036854775807
	if t <= l1^L {
		goto b
	}
	g = L
e:
	u = 1000000000
	O = base.I64_div_s(g, u)
	P = g - O*u
	Q = P >> 63
	*(*int64)(unsafe.Add(a, uint32(b+16))) = Q + O
	ad = Q&u + P
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(ad)
	W = Fn9355(m, l0+24, l0, b+16)
	a = m.M
	y = W
t:
	if y != 0 {
		goto u
	}
	z = -3
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	A = z
	j = Y
l:
	if j < 1 {
		B = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = j + -1
	B = 0
w:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = e & 128
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = e & 15
	if C != 0 {
		goto x
	}
	n = 0
	o = 0
f:
	p = l0 + 4
y:
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == c {
		goto z
	}
	I = c
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if c != c {
		goto y
	}
	if C == 0 {
		goto g
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
g:
	if Z != 0 {
		goto B
	}
	if -1 < c {
		goto c
	}
B:
	Fn9345(m, p, 1, k^128)
	a = m.M
c:
	m.G0 = b + 32
	return B
i:
	v = h
	goto j
m:
	X = Fn9355(m, l0+24, l0, 0)
	a = m.M
	y = X
	goto t
n:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto r
o:
	f = q * 1000000000
	goto p
a:
	s = f + r
	goto d
q:
	if i == 0 {
		goto a
	}
	K = int64(-9223372036854775807 - 1)
	if f < K-r {
		s = K
		goto d
	}
	goto a
b:
	g = l1 + t
	goto e
s:
	if l1 == 0 {
		goto b
	}
	N = int64(-9223372036854775807 - 1)
	if t < N-l1 {
		g = N
		goto e
	}
	goto b
u:
	z = -2
	goto v
x:
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
	if aa == 19951440 {
		goto C
	}
	ab = Fn9334(m, 19951440)
	a = m.M
C:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[96]))
	if D&1073741823 != ac {
		goto c
	}
	if e&3 != 1 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E + -1
		goto c
	}
D:
	if k == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = l0 + 16
E:
	F = D << 1 & (e << 29) >> 31 & 2147483647
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	H = 19951440
	if l == 19951512 {
		n = F
		o = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l+-4))) = G
	n = F
	o = H
	goto f
z:
	I = n
	goto A
}
func Fn5161(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn9580(m, b)
	a = m.M
	c = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = c
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn9580(m, d)
	a = m.M
	e = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9580(m, f)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = g
	h = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn9580(m, h)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = i
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn9580(m, j)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, _consts[102])) = k
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn9580(m, l)
	a = m.M
	n = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn9580(m, o)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = p
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	Fn9580(m, q)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[105])) = 0
	return
}
func Fn5195(m *base.Module) int32 {
	a := m.M
	var c, b, k, l, g, n, o, e, f, z, A, p, d, q, r, s int32
	var t, h, u, B, v, C, i, w, j, x, D, E, y int32
	c = Fn2579(m, 12)
	a = m.M
	if c == 0 {
		goto b
	}
	b = Fn2579(m, 8208)
	a = m.M
	if b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
a:
	Fn2582(m, c)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = Fn1228(m, D)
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if f == o {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = A + -1
	Fn2386(m, f)
	a = m.M
	d = f
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2582(m, j)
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
	p = Fn4588(m, 19608672)
	a = m.M
	if p == 0 {
		goto i
	}
	d = p
	goto f
}
func Fn5293(m *base.Module, l0 int32) int64 {
	a := m.M
	var v, c, h, i, w, x, y, z, A, d, B, C, j, k, b, l int32
	var D, n, f, E, o, p, q, r, F, s, G, t, H, I int32
	var J, u, e, g int64
	_, _ = z, I
	v = m.G0
	c = v - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(i+132)))
	if w != 0 {
		goto f
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4454(m, y, 16831349, c)
	a = m.M
g:
	g = -1
b:
	m.G0 = c + 32
	return g
f:
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0 != 0 {
		goto h
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	e = -1
c:
	m.G0 = d + 16
	if e != -1 {
		goto i
	}
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if s == r {
		t = r
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = G
j:
	if t != 0 {
		g = -1
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn4454(m, H, 16959368, c+16)
	a = m.M
	goto g
i:
	if -1 < e {
		g = e
		goto b
	}
	goto k
h:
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
	e = -1
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(l) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(D * (1 - l&3))
	o = 0
m:
	if j != 0 {
		goto a
	}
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
	J = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto n
	}
	u = J
o:
	e = u
	goto c
l:
	n = 8
	f = 1
	E = Fn1805(m, b, d+n, n, f, f, f)
	a = m.M
	o = int32(uint32(E) >> 31)
	goto m
n:
	u = -1
	goto o
}
func Fn5315(m *base.Module, l0 int32) int32 {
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
	r = Fn5057(m, b, -1, 0)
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
	Fn5157(m, b, 1905, b)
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
	Fn5245(m, 16871547, 16930547)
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
func Fn5472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, d, k, l, e, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if h&4 == 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	return 0
a:
	return f
b:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l3
	n = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(n)
	f = 1
	goto a
d:
	if h&16 != 0 {
		c = -12
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(g+144)))
	if uint32(b) <= 32755 {
		goto f
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l5
	if l4 != 0 {
		goto g
	}
	i = -64
h:
	e = i
	goto b
g:
	i = -67
	goto h
c:
	d = 0
	if l4 == d {
		f = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	if k != 0 {
		f = d
		goto a
	}
	l = c + 12
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(l)
	e = 187
	goto b
f:
	if b != 0 {
		c = b
		goto c
	}
	if l4 != 0 {
		goto i
	}
	j = -65
j:
	e = j
	goto b
i:
	j = -68
	goto j
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, i, j, k, c, l, n, o, h, p, q int32
	d = -2
	e = l0 & d
	f = 4
	b = *(*int32)(unsafe.Add(a, uint32(e+f)))
	g = l1 & d
	i = *(*int32)(unsafe.Add(a, uint32(g+f)))
	if b != i {
		goto a
	}
	if b != 19603868 {
		goto c
	}
	c = 169
b:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(c)
	l = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(l)
	return
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	h = l2 + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p&7<<1)+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	return
c:
	if b != 19610276 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(j) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(k) {
		goto a
	}
	c = 170
	goto b
d:
	if b != 19646544 {
		goto a
	}
	if uint32(l3>>5+-4) <= 4294967293 {
		goto a
	}
	c = 171
	goto b
}
func Fn5483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, g, d, h, i, j, k, l, n, o, p, q, e, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	if b == 19600612 {
		goto a
	}
	if b != 19601172 {
		goto b
	}
a:
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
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
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	e = l1 + 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r&7<<1)+uint32(_consts[107]))))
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
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	d = base.B2i32(g != 0)
	goto d
f:
	if b != 19602304 {
		goto e
	}
	n = 202
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(o)
	return
}
func Fn5539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, d, l, b, c, v, w, n, x, y, o, e, p, z int32
	var q, A, r, B, f, C, g, s, t, D, E, F, u, h int32
	if l1 == 0 {
		return 1
	}
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < i {
		h = i
		goto a
	}
	k = j
	d = l1 + 8
	l = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = 16
	x = *(*int32)(unsafe.Add(a, uint32(b+n)))
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = 16942755
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if p&64 == e {
		f = e
		goto b
	}
	z = Fn9540(m, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != q {
		f = e
		goto b
	}
	if p&32 == 0 {
		goto e
	}
	r = c + 20
f:
	B = Fn9530(m, r, o, q)
	a = m.M
	f = base.B2i32(B == 0)
b:
	if f != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = C
d:
	s = 1
	t = l + s
	if t < g {
		k = g
		d = d + 4
		l = t
		goto c
	}
	h = s
a:
	return h
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, E, 16942714)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4518(m, F, y, w+u, x, v+u)
	a = m.M
	h = D
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = A
	goto f
}
func Fn5547(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 16942986
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(d+h)))
	if j&64 == f {
		g = f
		goto b
	}
	u = Fn9540(m, i)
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
	w = Fn9530(m, l, i, k)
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
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16902054)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	Fn4518(m, A, B, C+p, D, E+p)
	a = m.M
	b = y
a:
	return b
c:
	v = *(*int32)(unsafe.Add(a, uint32(d+28)))
	l = v
	goto d
}
func Fn5574(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, x, b, d, y, j, k, z, l, c, A, n, o, p, B, g int32
	var C, q, h, r, e, s, t, f, u, v, D, w int32
	_ = A
	i = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = *(*int32)(unsafe.Add(a, uint32(y+3840)))
	if j == i {
		w = i
	} else {
		k = d + 88
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = b + 12
		c = Fn3310(m, l0)
		a = m.M
		if c != 0 {
			A = Fn1954(m, j, c, l)
			a = m.M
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
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
		}
		p = *(*int32)(unsafe.Add(a, uint32(d+88)))
		if p == 0 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(p+4)))
			if B == 0 {
			} else {
				g = 0
				C = m.G0
				q = 16
				h = C - q
				m.G0 = h
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
				Fn4472(m, 17019680, g, g)
				a = m.M
				m.G0 = h + q
			}
		}
		r = d + 88
		e = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = z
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
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		w = D
	}
	m.G0 = b + 16
	return w
}
func Fn5588(m *base.Module) int32 {
	a := m.M
	var y, d, i, p, z, j, A, B, k, q, r, C, D, c, E, s int32
	var F, e, G, H, I, b, t, J, K, l, n, L, N, O, u, P int32
	var v, w, Q, R, f, x, S, T, U, o, V, W, g, X, Y, Z int32
	var h int32
	_, _, _, _, _ = A, N, P, V, Z
	y = m.G0
	d = y - 144
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(int32(42))
	i = 16
	p = d + i
	z = m.G0
	j = z - i
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	A = Fn9516(m, d+32, 99, 16850329, p)
	a = m.M
	m.G0 = j + i
	*(*int32)(unsafe.Add(a, uint32(d))) = 384
	B = m.G0
	k = B - 16
	m.G0 = k
	q = Fn9258(m, d+32, k+12, 19949976, 19949980, 1)
	a = m.M
	r = -1
	if q != r {
		C = *(*int32)(unsafe.Add(a, _consts[110]))
		D = Fn9234(m, q, C, 285216769)
		a = m.M
		c = D
	} else {
		*(*int32)(unsafe.Add(a, _consts[17])) = 44
		c = r
	}
	m.G0 = k + 16
	if c == -1 {
		h = -1
	} else {
		E = 0
		s = 16939967
		F = m.G0
		e = F - 32
		m.G0 = e
		G = int32(*(*int8)(unsafe.Add(a, _consts[111])))
		H = Fn9529(m, 16938844, G, 4)
		a = m.M
		if H != 0 {
			b = Fn9577(m, 1160)
			a = m.M
			if b != 0 {
				t = 0
				base.MemoryFill(m, b, t, int32(128))
				J = Fn9532(m, s, 43)
				a = m.M
				if J != 0 {
					n = t
				} else {
					K = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
					if K == 114 {
						l = 8
					} else {
						l = 4
					}
					*(*int32)(unsafe.Add(a, uint32(b))) = l
					n = l
				}
				L = Fn9532(m, s, 101)
				a = m.M
				if L == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
					N = Fn9165(m, c, 2, e+16)
					a = m.M
				}
				O = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
				if O != 97 {
					w = n
				} else {
					u = Fn9165(m, c, 3, 0)
					a = m.M
					if u&1 != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
						P = Fn9165(m, c, 4, e)
						a = m.M
					}
					v = n | 128
					*(*int32)(unsafe.Add(a, uint32(b))) = v
					w = v
				}
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
				if w&8 != 0 {
				} else {
					Q = Fn9266(m, c)
					a = m.M
					if Q == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
					}
				}
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4602
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4603
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4604
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4605
				R = Fn9506(m, b)
				a = m.M
				f = R
			} else {
				f = 0
			}
		} else {
			I = 0
			*(*int32)(unsafe.Add(a, _consts[17])) = 28
			f = I
		}
		m.G0 = e + 32
		*(*int32)(unsafe.Add(a, _consts[112])) = f
		if f != 0 {
			S = *(*int32)(unsafe.Add(a, _consts[113]))
			if S != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[113])) = 1
				T = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
				if T != 0 {
				} else {
					U = 1
					*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(U)
				}
				o = 19666336
				V = Fn9331(m, o)
				a = m.M
				W = Fn9332(m, o, 19551284)
				a = m.M
				if W != 0 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[115])) = o
				}
			}
			g = Fn2575(m, 1)
			a = m.M
			if g == 0 {
			} else {
				X = 0
				*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(X)
			}
			*(*int32)(unsafe.Add(a, _consts[116])) = g
			if g != 0 {
				h = E
			} else {
				Y = *(*int32)(unsafe.Add(a, _consts[112]))
				Z = Fn9472(m, Y)
				a = m.M
				h = -2
			}
		} else {
			Fn9293(m)
			a = m.M
			x = Fn9197(m, c)
			a = m.M
			if x != 0 {
				*(*int32)(unsafe.Add(a, _consts[17])) = x
			} else {
			}
			h = -1
		}
	}
	m.G0 = d + 144
	return h
}
func Fn5610(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, u, c, v, i, w, x, y, z, A, g, e, B, j, C, D int32
	var E, F, G, h, k, d, l, b, H, I, J, n, o, K, L, p int32
	var N, q, O, r, P, s, t int32
	_, _ = A, G
	f = 19948580
	u = m.G0
	c = u - 32
	m.G0 = c
	v = Fn2836(m, f)
	a = m.M
	i = Fn1956(m, v, 19716948)
	a = m.M
	if i != 0 {
		g = 0
		e = Fn1792(m, i)
		a = m.M
		if e < g {
			b = g
		} else {
			B = Fn2836(m, f)
			a = m.M
			j = Fn1956(m, B, 19716980)
			a = m.M
			if j != 0 {
				h = 0
				k = Fn1792(m, j)
				a = m.M
				if k < h {
					b = h
				} else {
					d = Fn4590(m, f, e)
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
				C = Fn4469(m)
				a = m.M
				if C != 0 {
					b = g
				} else {
					D = *(*int32)(unsafe.Add(a, _consts[117]))
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
					E = 0
					F = *(*int32)(unsafe.Add(a, _consts[1]))
					G = Fn4454(m, F, 16834592, c+16)
					a = m.M
					b = E
				}
			}
		}
	} else {
		w = Fn4469(m)
		a = m.M
		if w != 0 {
			b = 0
		} else {
			x = *(*int32)(unsafe.Add(a, _consts[117]))
			*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[1]))
			A = Fn4454(m, z, 16834592, c)
			a = m.M
			b = y
		}
	}
	m.G0 = c + 32
	if b != 0 {
		H = Fn1784(m, 3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+16))) = H
		I = Fn1784(m, 15)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+20))) = I
		J = Fn1784(m, 2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b+24))) = J
		n = 16870290
		o = Fn9540(m, n)
		a = m.M
		if -1 < o {
			p = 0
			N = Fn3308(m, n, o, 1, p, p)
			a = m.M
			q = N
		} else {
			K = 0
			L = *(*int32)(unsafe.Add(a, _consts[44]))
			Fn4467(m, L, 16876201)
			a = m.M
			q = K
		}
		*(*int32)(unsafe.Add(a, uint32(b+28))) = q
		O = Fn1784(m, 0)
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
						Fn2323(m, b)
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
func Fn5622(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, j, k, e, b, l, f, g, n, h, d int32
	_ = k
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if 639 < l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 640
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = Fn4454(m, j, 16925825, c)
	a = m.M
	d = -1
a:
	m.G0 = c + 16
	return d
b:
	e = -1
	b = Fn1784(m, l0)
	a = m.M
	if b == 0 {
		d = e
		goto a
	}
	l = Fn5601(m, 17, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	if l < 0 {
		d = e
		goto a
	}
	n = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))) = l0
	d = n
	goto a
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, n, L, h, o, d, t, u, v, p, N, w, q, O, c, P int32
	var x, Q, y, R, S, z, T, A, U, V, W, X, Y, Z, aa, b int32
	var B, ab, C, ac, D, ad, i, j, ae, af, f, ag, E, k, F, G int32
	var e, ah, H, I, r, s, J, g, l int32
	_, _ = ag, ah
	K = m.G0
	n = K - 16
	m.G0 = n
	if l3 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = L
c:
	d = 0
	t = Fn4625(m, l1, l2, d, l3, 19850036, d, d, d, d, n+12)
	a = m.M
	if t == d {
		l = d
		goto b
	}
	u = t
	v = o
f:
	p = 0
	if l2 == p-v {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	w = Fn2345(m, N)
	a = m.M
	if w < 0 {
		l = p
		goto b
	}
	if w == 0 {
		goto d
	}
	q = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	Q = Fn1939(m, x, c+4, c+12, c+8)
	a = m.M
	if Q == q {
		A = q
		goto g
	}
	y = 0
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+16)))
	z = y + base.B2i32(S&3 == 2)
	T = Fn1939(m, x, c+4, c+12, c+8)
	a = m.M
	if T != 0 {
		y = z
		goto h
	}
	A = z
g:
	U = *(*int32)(unsafe.Add(a, _consts[121]))
	V = Fn4720(m, U)
	a = m.M
	m.G0 = c + 16
	b = V + A
i:
	if b != -1 {
		goto j
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if C == B {
		D = B
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ac
k:
	if D != 0 {
		l = p
		goto b
	}
j:
	if 1029 < uint32(b+5) {
		goto l
	}
	g = b<<4 + 19674560
a:
	l = g
b:
	m.G0 = n + 16
	return l
e:
	h = 0
	if l1 == h {
		o = h
		goto c
	}
	if l2 == 0 {
		u = l1
		v = h
		goto f
	}
	o = h
	goto c
d:
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120])))
	Y = *(*int32)(unsafe.Add(a, _consts[121]))
	Z = Fn4720(m, Y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(X+8)))
	b = Z + aa
	goto i
l:
	if 2147483646 < uint32(b+1073741823) {
		goto m
	}
	ad = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	if j == ad {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43]))) = af + -1
	Fn2386(m, j)
	a = m.M
	k = j
o:
	F = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = b ^ F - F
	G = 8
	*(*int32)(unsafe.Add(a, uint32(k+G))) = int32(uint32(b)>>30)&2 | G
	g = k
	goto a
m:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto p
	}
	ah = Fn4493(m)
	a = m.M
	g = 0
	goto a
n:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		ag = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = E + 1
q:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto o
p:
	H = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = I + 1
r:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	r = e + 12
	s = b ^ H - H
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	J = int32(uint32(s) >> 30)
	if J != 0 {
		r = r + 4
		s = J
		goto s
	}
	g = e
	goto a
}
func Fn5719(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, af, g, ag, n, o, p, ah, i, ai, z, aj, ak, A, al, am int32
	var an, ao, ap, B, aq, ar, C, as, h, at, q, D int32
	var E, r, j, s, F, d, G, H, t, I, b, J, e, K, L, N int64
	var O, au, av, P, aw, ax, u, Q, R, S, T, U, V, v, W, X int64
	var Y, Z, w, c, aa, ab, ac, x, k, y, ad, l, ae int64
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if l1 < 1 {
		I = 0
		goto m
	}
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = Fn9177(m, 19551284, g)
	a = m.M
	if ag != 0 {
		d = 0
		goto d
	}
	E = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(r+9223372036) < 18446744073 {
		goto n
	}
	j = r>>63 ^ E
o:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = base.I64_extend_i32_s(n)
	if n < 1 {
		goto p
	}
	if j <= s^9223372036854775807 {
		goto e
	}
	d = E
d:
	if l1 < 1 {
		goto q
	}
	G = 9223372036854775807
	if d <= l1^G {
		goto f
	}
	t = G
j:
	m.G0 = g + 16
	I = t
m:
	b = l1
k:
	switch int32(1) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if b < 0 {
		goto u
	}
	U = 1000
	V = base.I64_div_u_s(b, U)
	c = V + base.I64_extend_i32_u(base.B2i32(b-V*U != 0))
a:
	o = Fn5057(m, l0, 0, 0)
	a = m.M
	if o != 0 {
		i = o
		goto g
	}
	if c == 0 {
		i = o
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, p)
	a = m.M
	if 0 <= c {
		goto v
	}
	ab = -1
w:
	ah = Fn5057(m, l0, ab, 4)
	a = m.M
	if p != 0 {
		goto x
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = r * 1000000000
	goto o
e:
	d = j + s
	goto d
p:
	if n == 0 {
		goto e
	}
	F = int64(-9223372036854775807 - 1)
	if j < F-s {
		d = F
		goto d
	}
	goto e
f:
	t = d + l1
	goto j
q:
	if l1 == 0 {
		goto f
	}
	H = int64(-9223372036854775807 - 1)
	if d < H-l1 {
		t = H
		goto j
	}
	goto f
l:
	return D
y:
	D = 0
	goto l
h:
	c = w
	goto a
r:
	if b < 0 {
		goto z
	}
	ax = base.I64_div_u_s(b, int64(1000))
	c = ax
	goto a
s:
	if b < 0 {
		goto A
	}
	O = 1000
	au = base.I64_div_u_s(b, O)
	av = base.I64_rem_u_s(b, O)
	c = au + base.I64_extend_i32_u(base.B2i32(av != 0))
	goto a
t:
	J = 1000
	e = base.I64_div_s(b, J)
	K = b - e*J
	L = K >> 63
	N = K ^ L - L
	if 500 < uint64(N) {
		goto B
	}
	if e&1 == 0 {
		w = e
		goto h
	}
	if N != 500 {
		w = e
		goto h
	}
B:
	if !(b < 0) {
		c = e + 1
		goto a
	}
	c = e + -1
	goto a
A:
	P = 0
	aw = base.I64_div_u_s(P-b, int64(1000))
	c = P - aw
	goto a
z:
	u = 0
	Q = u - b
	R = 1000
	S = base.I64_div_u_s(Q, R)
	if Q-S*R != u {
		goto C
	}
	T = u
D:
	c = T - S
	goto a
C:
	T = -1
	goto D
u:
	v = 0
	W = v - b
	X = 1000
	Y = base.I64_div_u_s(W, X)
	if W-Y*X != v {
		goto E
	}
	Z = v
F:
	w = Z - Y
	goto h
E:
	Z = -1
	goto F
g:
	if i != 2 {
		D = i
		goto l
	}
	ai = Fn5362(m)
	a = m.M
	if ai == 0 {
		goto b
	}
	z = f + 8
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = Fn5336(m)
	a = m.M
	if aj != ak {
		goto b
	}
	A = f + 12
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al & -3
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	an = Fn5362(m)
	a = m.M
	if an == 0 {
		goto b
	}
	ao = Fn5336(m)
	a = m.M
	if am != ao {
		goto b
	}
	ap = Fn7546(m, f)
	a = m.M
	if -1 < ap {
		goto b
	}
	B = f + 12
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aq | 2
	C = -1
G:
	if 0 <= C {
		goto H
	}
	return 2
v:
	if uint64(c+-9223372036854776) < 18428297329635842065 {
		goto I
	}
	aa = c * 1000
J:
	ab = aa
	goto w
I:
	aa = c>>63 ^ 9223372036854775807
	goto J
K:
	i = ah
	goto g
x:
	Fn5299(m, p)
	a = m.M
	goto K
H:
	if b < 1 {
		goto k
	}
	as = m.G0
	h = as - 16
	m.G0 = h
	at = Fn9177(m, 19551284, h)
	a = m.M
	if at != 0 {
		l = 0
		goto i
	}
	ac = 9223372036854775807
	x = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(x+9223372036) < 18446744073 {
		goto L
	}
	k = x>>63 ^ ac
M:
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = base.I64_extend_i32_s(q)
	if q < 1 {
		goto N
	}
	if k <= y^9223372036854775807 {
		goto c
	}
	l = ac
i:
	m.G0 = h + 16
	ae = I - l
	if -1 < ae {
		b = ae
		goto k
	}
	goto y
b:
	ar = Fn4663(m, f)
	a = m.M
	C = ar
	goto G
L:
	k = x * 1000000000
	goto M
c:
	l = k + y
	goto i
N:
	if q == 0 {
		goto c
	}
	ad = int64(-9223372036854775807 - 1)
	if k < ad-y {
		l = ad
		goto i
	}
	goto c
	goto c
}
func Fn5808(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, g, d, r, h, e, i, j, k, l, n, o, p, c, f int32
	if 7 < l0 {
		goto c
	}
	q = 0
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	g = b + l0<<2
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	if d == q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = r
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
	o = Fn2579(m, l&-8)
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
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	i = 3
	j = int32(int64(int32(4)<<(uint(l0)%32)) + int64(int32(24)))
	k = int32(uint32(j) >> (uint(i) % 32))
	if 288 < uint32((e-b+-6224)>>(uint(i)%32)+k) {
		l = j
		n = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = e + k<<3
	p = h
	c = e
	goto a
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, E, p, F, f, q, i, G, r, c, H, n, I, g, s int32
	var j, J, t, b, o, K, h, u, k, L, v, e, w, N, O, l int32
	var x, y, z, A, B, C int64
	_ = O
	D = m.G0
	d = D - 32
	m.G0 = d
	if l1 != 0 {
		goto h
	}
	if l2 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != -1 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	F = m.G0
	f = F - 32
	m.G0 = f
	switch p {
	case 0:
		c = 1
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	case 6, 7, 8:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
d:
	c = -1
a:
	m.G0 = f + 32
	if c == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c & 1
j:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		l = 0
		goto e
	}
h:
	n = 0
	I = m.G0
	g = I - 32
	m.G0 = g
	switch n {
	case 0:
		b = 1
		goto b
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 6, 7, 8:
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
f:
	b = -1
b:
	m.G0 = g + 32
	if b < 0 {
		goto i
	}
	if l1 != 0 {
		goto s
	}
	o = b | 1
t:
	if o == b {
		l = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	K = m.G0
	h = K - 32
	m.G0 = h
	switch int32(1) {
	case 0:
		e = 2
		goto c
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	case 6, 7, 8:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
g:
	e = -1
c:
	m.G0 = h + 32
	if -1 < e {
		l = n
		goto e
	}
i:
	w = 0
	N = *(*int32)(unsafe.Add(a, _consts[124]))
	O = Fn4495(m, N, w, w)
	a = m.M
	l = -1
e:
	m.G0 = d + 32
	return l
n:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	r = Fn9200(m, l0, G&4095)
	a = m.M
	if r != 0 {
		goto y
	}
	c = 0
	goto a
l:
	q = Fn9199(m, l0, f+8)
	a = m.M
	if q == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = q
	goto d
k:
	c = 0
	goto a
z:
	x = *(*int64)(unsafe.Add(a, uint32(f)+16))
	y = x & 64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if x&16386 == 0 {
		goto A
	}
	if y == 0 {
		goto B
	}
	c = i | 335544320
	goto a
A:
	if y == 0 {
		goto C
	}
	c = i | 268435456
	goto a
B:
	c = i | 67108864
	goto a
C:
	c = i | 134217728
	goto a
y:
	*(*int32)(unsafe.Add(a, _consts[17])) = r
	goto d
r:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	J = *(*int32)(unsafe.Add(a, 0))
	t = Fn9200(m, l0, J&4095)
	a = m.M
	if t != 0 {
		goto D
	}
	b = 0
	goto b
p:
	s = Fn9199(m, l0, g+8)
	a = m.M
	if s == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = s
	goto f
o:
	b = 0
	goto b
E:
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	A = z & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if z&16386 == 0 {
		goto F
	}
	if A == 0 {
		goto G
	}
	b = j | 335544320
	goto b
F:
	if A == 0 {
		goto H
	}
	b = j | 268435456
	goto b
G:
	b = j | 67108864
	goto b
H:
	b = j | 134217728
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[17])) = t
	goto f
s:
	o = b & 2147483646
	goto t
x:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn9200(m, l0, L&4095)
	a = m.M
	if v != 0 {
		goto I
	}
	e = 0
	goto c
v:
	u = Fn9199(m, l0, h+8)
	a = m.M
	if u == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = u
	goto g
u:
	e = 0
	goto c
J:
	B = *(*int64)(unsafe.Add(a, uint32(h)+16))
	C = B & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if B&16386 == 0 {
		goto K
	}
	if C == 0 {
		goto L
	}
	e = k | 335544320
	goto c
K:
	if C == 0 {
		goto M
	}
	e = k | 268435456
	goto c
L:
	e = k | 67108864
	goto c
M:
	e = k | 134217728
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[17])) = v
	goto g
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, o, E, p, F, f, q, j, G, r, c, H, s, I, g int32
	var t, k, J, u, b, n, K, h, v, l, L, w, e, i int32
	var x, y, z, A, B, C int64
	D = m.G0
	d = D - 32
	m.G0 = d
	if l1 != 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	o = -1
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != o {
		goto i
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	F = m.G0
	f = F - 32
	m.G0 = f
	switch p {
	case 0:
		c = 1
		goto a
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	case 6, 7, 8:
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
f:
	c = -1
a:
	m.G0 = f + 32
	if c == -1 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c & 1
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == 0 {
		goto e
	}
	i = 0
d:
	m.G0 = d + 32
	return i
e:
	s = 0
	I = m.G0
	g = I - 32
	m.G0 = g
	switch s {
	case 0:
		b = 1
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
g:
	b = -1
b:
	m.G0 = g + 32
	if 0 <= b {
		goto r
	}
	i = -1
	goto d
m:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	r = Fn9200(m, l0, G&4095)
	a = m.M
	if r != 0 {
		goto s
	}
	c = 0
	goto a
k:
	q = Fn9199(m, l0, f+8)
	a = m.M
	if q == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = q
	goto f
j:
	c = 0
	goto a
t:
	x = *(*int64)(unsafe.Add(a, uint32(f)+16))
	y = x & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if x&16386 == 0 {
		goto u
	}
	if y == 0 {
		goto v
	}
	c = j | 335544320
	goto a
u:
	if y == 0 {
		goto w
	}
	c = j | 268435456
	goto a
v:
	c = j | 67108864
	goto a
w:
	c = j | 134217728
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[17])) = r
	goto f
r:
	if l1 != 0 {
		goto x
	}
	n = b | 1
y:
	if n == b {
		i = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	K = m.G0
	h = K - 32
	m.G0 = h
	switch int32(1) {
	case 0:
		e = 2
		goto c
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	case 6, 7, 8:
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
h:
	e = -1
c:
	m.G0 = h + 32
	i = e >> 31
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	J = *(*int32)(unsafe.Add(a, 0))
	u = Fn9200(m, l0, J&4095)
	a = m.M
	if u != 0 {
		goto D
	}
	b = 0
	goto b
o:
	t = Fn9199(m, l0, g+8)
	a = m.M
	if t == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = t
	goto g
n:
	b = 0
	goto b
E:
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	A = z & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if z&16386 == 0 {
		goto F
	}
	if A == 0 {
		goto G
	}
	b = k | 335544320
	goto b
F:
	if A == 0 {
		goto H
	}
	b = k | 268435456
	goto b
G:
	b = k | 67108864
	goto b
H:
	b = k | 134217728
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[17])) = u
	goto g
x:
	n = b & 2147483646
	goto y
C:
	*(*int32)(unsafe.Add(a, _consts[17])) = 58
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Fn9200(m, l0, L&4095)
	a = m.M
	if w != 0 {
		goto I
	}
	e = 0
	goto c
A:
	v = Fn9199(m, l0, h+8)
	a = m.M
	if v == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = v
	goto h
z:
	e = 0
	goto c
J:
	B = *(*int64)(unsafe.Add(a, uint32(h)+16))
	C = B & 64
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if B&16386 == 0 {
		goto K
	}
	if C == 0 {
		goto L
	}
	e = l | 335544320
	goto c
K:
	if C == 0 {
		goto M
	}
	e = l | 268435456
	goto c
L:
	e = l | 67108864
	goto c
M:
	e = l | 134217728
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[17])) = w
	goto h
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		c = 16868017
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
	g = Fn4454(m, f, 16834682, a)
	b = m.M
f:
	m.G0 = a + 32
	return
a:
	h = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l2
	i = Fn4454(m, h, 16830555, a+16)
	b = m.M
	goto f
b:
	d = 16875404
	goto c
e:
	c = 16890529
	goto a
d:
	c = 16939073
	goto a
}
func Fn5964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, c, b, l, n, o, p, g, h, f, i, q, j, r, d int32
	var s int64
	e = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	b = Fn2882(m, e, 19855912, e, l0, e)
	a = m.M
	if b != 0 {
		goto d
	}
	d = -1
a:
	m.G0 = c + 16
	return d
d:
	l = Fn2836(m, b)
	a = m.M
	if l != 0 {
		goto b
	}
	n = Fn2928(m, b)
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
	Fn2323(m, b)
	a = m.M
	d = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2158
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto c
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = Fn2857(m, b)
	a = m.M
	p = Fn5134(m, l0, o, b)
	a = m.M
	g = p
	goto e
c:
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	r = Fn4358(m, j, 19617476, c)
	a = m.M
	d = r >> 31
	goto a
	goto c
}
func Fn5971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	p = Fn2866(m, d, 19619052)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4492(m)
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
func Fn5983(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var q, r, s, k, d, l, t, i, e, u, n, b, v, f, w, j int32
	var g, x, o, y, c, z, A, h, B, p, C int32
	var D, E int64
	_, _, _, _, _ = r, u, x, z, B
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	r = Fn5057(m, q, -1, 0)
	a = m.M
	s = 0
	k = *(*int32)(unsafe.Add(a, _consts[126]))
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
	i = *(*int32)(unsafe.Add(a, _consts[125]))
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
	Fn5083(m, i)
	a = m.M
f:
	return -14
c:
	b = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + f
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[125]))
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
	Fn5083(m, j)
	a = m.M
i:
	E = *(*int64)(unsafe.Add(a, uint32(b+28)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	y = 0
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	if c == y {
		goto j
	}
	z = Fn5057(m, c, -1, 0)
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
	Fn5083(m, c)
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
func Fn6072(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn1228(m, A)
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
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = Fn1228(m, D)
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
	H = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4467(m, H, 16809213)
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
		Fn2582(m, L)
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
	u = Fn2581(m, P, t)
	a = m.M
	if u != 0 {
		goto q
	}
h:
	Q = Fn4493(m)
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
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, D, q, j, k, E, F, d, r, s, t, u, l, v, G, b int32
	var H, g, h, I, J, e, K, w, i, x, y, c, L, z, A, n int32
	var o, B, f, C int32
	_, _ = K, L
	p = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1 <= D {
		goto c
	}
	b = 0
d:
	if 1029 < uint32(b+5) {
		goto e
	}
	f = b<<4 + 19674560
a:
	C = f
f:
	return C
c:
	q = 0
	j = q
	k = q
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if d != 0 {
		goto h
	}
	return 0
i:
	b = l
	goto d
h:
	r = Fn2344(m, d, l1, 2)
	a = m.M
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
	if r < 1 {
		goto j
	}
	l = j + 1
k:
	v = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if v < G {
		j = l
		k = v
		goto g
	}
	goto i
j:
	u = 0
	if r < u {
		C = u
		goto f
	}
	l = j
	goto k
e:
	if 2147483646 < uint32(b+1073741823) {
		goto l
	}
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if h == H {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = J + -1
	Fn2386(m, h)
	a = m.M
	i = h
n:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ x - x
	y = 8
	*(*int32)(unsafe.Add(a, uint32(i+y))) = int32(uint32(b)>>30)&2 | y
	f = i
	goto a
l:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto o
	}
	L = Fn4493(m)
	a = m.M
	f = 0
	goto a
m:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		K = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = w + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto n
o:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = A + 1
q:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	n = c + 12
	o = b ^ z - z
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = o & 1073741823
	B = int32(uint32(o) >> 30)
	if B != 0 {
		n = n + 4
		o = B
		goto r
	}
	f = c
	goto a
}
func Fn6104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, I, 16803842)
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
	q = 16893528
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn4454(m, O, q, f)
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
	t = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Y = Fn510(m, X, s, g+12)
	a = m.M
	if Y != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4462(m, Z, s)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	B = 17019514
	l = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	h = Fn5126(m, B, l)
	a = m.M
	if h < l {
		i = l
		goto a
	}
	if h != 0 {
		goto p
	}
	i = 19619644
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
	q = 16899772
	goto h
e:
	y = e + 16
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	C = 16866197
	D = 16
	E = d + D
	n = 0
	af = m.G0
	c = af - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	j = Fn5126(m, C, n)
	a = m.M
	if j < n {
		k = n
		goto b
	}
	if j != 0 {
		goto q
	}
	k = 19619644
b:
	m.G0 = c + 16
	o = k
	goto d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if h == 1 {
		ac = Fn5127(m, b+8, b+4)
		a = m.M
		i = ac
		goto a
	}
	ad = Fn5128(m, b+8, b+4, 0, h)
	a = m.M
	i = ad
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	if j == 1 {
		ah = Fn5127(m, c+8, c+4)
		a = m.M
		k = ah
		goto b
	}
	ai = Fn5128(m, c+8, c+4, 0, j)
	a = m.M
	k = ai
	goto b
}
func Fn6135(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6139(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	p = Fn2866(m, d, 19619052)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4492(m)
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
func Fn6178(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 != 19619644 {
		goto h
	}
	v = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(b))) = 16877264
	X = Fn4454(m, U, 16823403, b)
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
	aa = Fn6180(m, d, P, c, j)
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
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, Z, 16895087)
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
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, d, p, g, h, c, q, i, f, r, e, s, j, k, l int32
	var n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = Fn4799(m, 19697660)
	a = m.M
	if d != 0 {
		p = Fn2349(m, d, 19698456)
		a = m.M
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
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		e = Fn910(m, r, c, 16866103, b)
		a = m.M
		m.G0 = f + i
		if e == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, _consts[4]))
			Fn4458(m, s, c, e)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = k
				if k != 0 {
				} else {
					Fn2323(m, e)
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
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn6212(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19619052 {
		goto d
	}
	p = Fn2866(m, f, 19619052)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn6321(m *base.Module, l0 int32, l1 int32) int32 {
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
							Fn2323(m, d)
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
	return 19619644
}
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = Fn4625(m, l1, l2, d, l3, 19864240, 1, 3, d, d, i+4)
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
	Q = Fn2345(m, t)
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
	Fn5157(m, v, 2443, b+4)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T != 0 {
		p = 19619644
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
	h = Fn2580(m, e, 4)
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
	Fn2582(m, Y)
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
	p = 19619644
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
	ad = Fn4493(m)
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
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, x, c, y, f, z, n, o, g, p, q, A, h, B int32
	var r, C, D, E, F, i, s, G, t, u, H, I, J, d, v, K int32
	var L, N, O, P, e, j, Q, R, w, S, T, U int32
	_, _ = F, P
	k = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 19864356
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
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = Fn4454(m, E, 16899538, c)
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
	Q = Fn4626(m, 16867147, j, 0, 1)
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
	if K == 19611248 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16867147
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn4454(m, O, 16804505, d)
	a = m.M
	e = N
	goto b
g:
	if 1 <= w {
		goto m
	}
	S = Fn6379(m, l0, 0)
	a = m.M
	return S
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = R
	goto g
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = Fn6379(m, l0, T)
	a = m.M
	return U
}
func Fn6395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn4626(m, 16872682, l2, 1, 2147483647)
	a = m.M
	if w == 0 {
		h = j
		goto a
	}
c:
	l = 12
	x = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = Fn6392(m, x, y, c+l)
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
	C = Fn2907(m, B, 19864640)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b+p)))
	if D != 0 {
		goto e
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4467(m, F, 16923935)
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
	Fn2323(m, f)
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
		H = Fn4454(m, G, 17013915, d)
		a = m.M
		e = 0
		goto b
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = Fn777(m, I)
	a = m.M
	if i == k {
		e = k
		goto b
	}
	J = Fn788(m, i)
	a = m.M
	K = Fn6403(m, b, l1+n, J, r)
	a = m.M
	if K != 0 {
		Fn779(m, i)
		a = m.M
		e = k
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = Fn776(m, i, L)
	a = m.M
	e = N
	goto b
}
func Fn6404(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, g, h, i, F, G, r, b, s, t, u, v, w, l, x, H int32
	var y, I, n, e, o, c, J, K, L, N, z, p, A, O, P, q int32
	var j, Q, k, B, R, S, C, T, U, D, V, W, X, Y, f, d int32
	_, _ = P, X
	E = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	if i == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))) = G + -1
	Fn2386(m, i)
	a = m.M
	b = i
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	x = b + -4
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | H&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	y = t + 3824
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	n = b
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	e = -1
	if n == 0 {
		d = e
		goto a
	}
	o = 0
	c = Fn2882(m, o, 19864960, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	if c == 0 {
		d = e
		goto a
	}
	J = Fn2836(m, c)
	a = m.M
	if J != 0 {
		goto c
	}
	K = Fn2928(m, c)
	a = m.M
	if 0 <= K {
		goto c
	}
	z = -1
h:
	if z < 0 {
		d = e
		goto a
	}
	p = 0
	A = Fn2882(m, p, 19864980, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = A
	if A == 0 {
		d = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if O == 4 {
		goto i
	}
	P = Fn5066(m, 19949528, 2469, 0)
	a = m.M
i:
	q = 0
	j = Fn4508(m, 16838070, q, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = j
	if j == q {
		d = e
		goto a
	}
	Q = m.G0
	k = Q - 16
	m.G0 = k
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 19619052 {
		goto d
	}
	R = Fn2866(m, B, 19619052)
	a = m.M
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, S, 16899825)
	a = m.M
	f = -1
b:
	m.G0 = k + 16
	d = f >> 31
a:
	return d
e:
	r = Fn4588(m, 19611248)
	a = m.M
	if r != 0 {
		b = r
		goto f
	}
	Fn1928(m, 19614452)
	a = m.M
	n = 0
	goto g
c:
	L = Fn2857(m, c)
	a = m.M
	N = Fn5134(m, l0, L, c)
	a = m.M
	z = N
	goto h
d:
	if j != 0 {
		goto j
	}
	C = -1
	T = Fn4469(m)
	a = m.M
	if T != 0 {
		f = C
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, U, 16965334)
	a = m.M
	f = C
	goto b
j:
	D = Fn2277(m, l0)
	a = m.M
	if D == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[10]))
		W = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = W
		X = Fn4454(m, V, 16940840, k)
		a = m.M
		f = -1
		goto b
	}
	Y = Fn2031(m, D, 16838532, j)
	a = m.M
	f = Y
	goto b
}
func Fn6405(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, k, r, c, d, l, f, s, n, o, p, g, t, h, i int32
	var u, q, v, w, C, D, E, F, x, y, z, j, A, B int32
	var G int64
	e = 17538640
	b = 19865456
	k = 16782443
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
func Fn6421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4467(m, u, 16845731)
	a = m.M
g:
	p = -1
h:
	return p
a:
	v = m.G0
	c = v - 16
	m.G0 = c
	h = Fn1789(m, b, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, x, 16876685)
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
	Fn2323(m, b)
	a = m.M
b:
	k = -1
	if h != k {
		goto j
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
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
	g = Fn509(m, l1)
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
func Fn6430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4467(m, D, 16845731)
	a = m.M
i:
	y = -1
j:
	return y
a:
	if b != 0 {
		goto k
	}
	Fn4503(m, 16937622, 763)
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
	Fn2323(m, b)
	a = m.M
d:
	u = -1
	if h != u {
		goto m
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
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
	l = Fn509(m, l1)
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
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, G, 16928100)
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
		I = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4467(m, I, 16788142)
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
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, K, 16876634)
	a = m.M
	goto b
}
func Fn6652(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19619052 {
		goto d
	}
	p = Fn2866(m, f, 19619052)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn6817(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, b, c, g, h, i, d, j, k, l, e, n, o int32
	_ = q
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19619052 {
		goto d
	}
	p = Fn2866(m, f, 19619052)
	a = m.M
	if p != 0 {
		goto d
	}
	q = Fn4492(m)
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
	Fn2323(m, c)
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
	Fn2323(m, d)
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
	Fn2323(m, e)
	a = m.M
c:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = r
	goto e
}
func Fn6827(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, b, d, l, e, c, f, g, n, o, p, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if i == 0 {
	} else {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[128]))
		if k == j {
		} else {
			b = 19876064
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
							Fn2323(m, c)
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
		*(*int32)(unsafe.Add(a, uint32(h+132))) = 2865
	}
	return
}
func Fn6835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, o, e, p, f, b, g, q, h, c, i, r, s, t, j, k int32
	var u, l, v, n, w int32
	_ = v
	d = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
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
	r = Fn6824(m, l0, b, c)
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
	v = Fn6824(m, l0, l1, l2)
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
func Fn6889(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 != 19619644 {
		goto f
	}
	s = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(c))) = 16892057
	T = Fn4454(m, Q, 16823403, c)
	a = m.M
	m.G0 = c + 16
	g = 0
c:
	m.G0 = h + 16
	return g
e:
	b = Fn3380(m, l1, h+12)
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
		ab = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ab, 16842662)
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
	g = 19619644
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
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = Fn1228(m, ag)
	a = m.M
	g = ah
	goto c
d:
	K = 0
	goto m
k:
	f = *(*int32)(unsafe.Add(a, uint32(q+384)))
	ac = Fn8866(m, b)
	a = m.M
	l = ac + 1
q:
	ad = *(*int32)(unsafe.Add(a, uint32(f+88)))
	E = *(*int32)(unsafe.Add(a, uint32(f+92)))
	if uint32(l) <= uint32(ad-E) {
		goto r
	}
	ae = Fn8878(m, f+80)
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
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn4625(m, l2, l3, d, l4, 19878920, r, r, d, d, c+12)
	a = m.M
	if s == d {
		j = d
		goto c
	}
	t = s
k:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn1806(m, N, c, 8, 31)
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
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, P, 16876547)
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
		j = 19619644
		goto c
	}
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto l
	}
	x = 16893528
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = Fn4454(m, V, x, i)
	a = m.M
	q = U
n:
	m.G0 = i + 16
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = Fn8936(m, y)
	a = m.M
	ah = Fn8938(m, y)
	a = m.M
	z = 16843160
	Y = m.G0
	A = Y - 32
	m.G0 = A
	Z = Fn9540(m, z)
	a = m.M
	e = Fn3307(m, z, Z)
	a = m.M
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b = Fn903(m, aa, e)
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
	Fn2323(m, e)
	a = m.M
g:
	if b == 0 {
		goto b
	}
	f = Fn1784(m, 41)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = Fn2355(m, b, 19709052, f)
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
	Fn2323(m, f)
	a = m.M
h:
	if ab == -1 {
		goto a
	}
	g = Fn1786(m, ag)
	a = m.M
	if g == 0 {
		goto a
	}
	ac = Fn2354(m, b, 16851509, g)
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
	Fn2323(m, g)
	a = m.M
i:
	if ac == -1 {
		goto a
	}
	h = Fn1786(m, ah)
	a = m.M
	if h == 0 {
		goto a
	}
	ad = Fn2354(m, b, 16793765, h)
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
	Fn2323(m, h)
	a = m.M
j:
	if ad == -1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4462(m, ae, b)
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
	Fn2323(m, b)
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
	x = 16899772
	goto m
}
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = Fn4625(m, l2, l3, d, l4, 19879008, r, r, d, d, c+12)
	a = m.M
	if s == d {
		j = d
		goto c
	}
	t = s
k:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn1806(m, N, c, 8, 31)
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
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, P, 16876547)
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
		j = 19619644
		goto c
	}
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if S&2 != 0 {
		goto l
	}
	x = 16893528
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = Fn4454(m, V, x, i)
	a = m.M
	q = U
n:
	m.G0 = i + 16
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = Fn8936(m, y)
	a = m.M
	ah = Fn8938(m, y)
	a = m.M
	z = 16843160
	Y = m.G0
	A = Y - 32
	m.G0 = A
	Z = Fn9540(m, z)
	a = m.M
	e = Fn3307(m, z, Z)
	a = m.M
	if e == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q+4)))
	b = Fn903(m, aa, e)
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
	Fn2323(m, e)
	a = m.M
g:
	if b == 0 {
		goto b
	}
	f = Fn1784(m, 41)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = Fn2355(m, b, 19709052, f)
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
	Fn2323(m, f)
	a = m.M
h:
	if ab == -1 {
		goto a
	}
	g = Fn1786(m, ag)
	a = m.M
	if g == 0 {
		goto a
	}
	ac = Fn2354(m, b, 16851509, g)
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
	Fn2323(m, g)
	a = m.M
i:
	if ac == -1 {
		goto a
	}
	h = Fn1786(m, ah)
	a = m.M
	if h == 0 {
		goto a
	}
	ad = Fn2354(m, b, 16793765, h)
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
	Fn2323(m, h)
	a = m.M
j:
	if ad == -1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4462(m, ae, b)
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
	Fn2323(m, b)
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
	x = 16899772
	goto m
}
func Fn6955(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, F, c, s, G, H, t, j, u, k, I, v, l, J int32
	var g, n, K, o, w, L, x, N, e, p, O, y, P, d, z, Q int32
	var R, A, S, B, f, T, U, q, V, r, h, W, C, X, Y, Z int32
	var aa, ab, ac, i int32
	_, _ = X, ac
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	s = c + 12
	Fn3245(m, s)
	a = m.M
	G = Fn3325(m, s, 16978391, b)
	a = m.M
	if -1 < G {
		goto e
	}
	Fn3249(m, c+12)
	a = m.M
	t = 0
f:
	m.G0 = c + 48
	i = t
c:
	m.G0 = b + 48
	return i
d:
	j = Fn5319(m)
	a = m.M
	if j != 0 {
		goto g
	}
	p = 0
h:
	if p != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	y = b + 16
	P = m.G0
	d = P - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	z = d + 12
	Fn3245(m, z)
	a = m.M
	Q = Fn3325(m, z, 16978871, y)
	a = m.M
	if -1 < Q {
		goto j
	}
	Fn3249(m, d+12)
	a = m.M
	A = 0
k:
	m.G0 = d + 48
	S = Fn4477(m)
	a = m.M
	B = Fn5319(m)
	a = m.M
	if B == 0 {
		goto a
	}
	f = Fn1956(m, B, 19698520)
	a = m.M
	if f == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q+-1 < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+12)))
	r = q<<2 + V + -4
	h = q
l:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W == l0 {
		goto m
	}
	C = h + -1
	if C < 1 {
		goto a
	}
	r = r + -4
	h = C
	goto l
e:
	H = Fn3264(m, c+12)
	a = m.M
	t = H
	goto f
i:
	if 1 <= p {
		goto n
	}
	i = 0
	goto c
g:
	u = Fn1956(m, j, 19698520)
	a = m.M
	if u != 0 {
		g = u
		goto o
	}
	k = -1
	I = Fn4469(m)
	a = m.M
	if I != 0 {
		e = k
		goto b
	}
	v = 0
	l = Fn1692(m, v)
	a = m.M
	if l == v {
		e = k
		goto b
	}
	J = Fn1960(m, j, 19698520, l)
	a = m.M
	if J < 0 {
		e = k
		goto b
	}
	g = l
o:
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if n+-1 < 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	o = n<<2 + K + -4
	w = n
q:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == l0 {
		e = 1
		goto b
	}
	x = w + -1
	if 1 <= x {
		o = o + -4
		w = x
		goto q
	}
p:
	N = Fn1701(m, g, l0)
	a = m.M
	e = N >> 31
b:
	p = e
	goto h
j:
	R = Fn3264(m, d+12)
	a = m.M
	A = R
	goto k
r:
	i = A
	goto c
a:
	Fn4456(m, S)
	a = m.M
	goto r
m:
	X = Fn1707(m, f, h+-1, h, 0)
	a = m.M
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = Fn4454(m, ab, 16941751, b+32)
	a = m.M
	i = aa
	goto c
}
func Fn6959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, d, e, f int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[25]))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, _consts[25])) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 19619644
		e = *(*int32)(unsafe.Add(a, _consts[25]))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, _consts[25])) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 19619644
		f = *(*int32)(unsafe.Add(a, _consts[25]))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, _consts[25])) = f + 1
		}
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		*(*int32)(unsafe.Add(a, uint32(b+16))) = 19619644
	}
	return b
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, C, g, h, o, p, c, D, E, q, F, d, e, G, H, r int32
	var b, s, t, u, v, w, i, x, I, y, J, f, K, j, k, L int32
	var N, O, z, A, P, l, B int32
	_ = E
	if l2 == 2 {
		goto d
	}
	n = 2
	C = Fn4626(m, 16794619, l2, n, n)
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
	c = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	if c != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = Fn1228(m, D)
	a = m.M
	return 0
a:
	k = *(*int32)(unsafe.Add(a, uint32(j+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if L&32 != 0 {
		goto g
	}
	if k == 19614240 {
		goto h
	}
	N = Fn2866(m, k, 19614240)
	a = m.M
	if N == 0 {
		goto i
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, O, 16789825)
	a = m.M
	l = -1
b:
	if l < 0 {
		goto j
	}
	B = 19619644
k:
	return B
c:
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	if e == F {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = H + -1
	Fn2386(m, e)
	a = m.M
	b = e
m:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	x = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | I&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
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
	r = Fn4588(m, 19611248)
	a = m.M
	if r != 0 {
		b = r
		goto m
	}
	Fn1928(m, 19614452)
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
	P = Fn1946(m, j, h, g)
	a = m.M
	l = P
	goto b
i:
	Fn4503(m, 16937485, 2799)
	a = m.M
	l = -1
	goto b
j:
	B = 0
	goto k
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, J, l, K, n, b, g, L, o, N, O, c, e, p, P, q int32
	var r, Q, R, S, s, t, T, U, u, V, v, W, h, i, w, x int32
	var y, z, X, A, j, B, C, f, D, E, Y, d, F, G, H, I int32
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if l == k {
		n = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = K
g:
	if n != 0 {
		goto a
	}
	b = Fn3308(m, l1, l2, 0, 16795051, 0)
	a = m.M
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = 60
	N = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	O = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if L != O {
		goto h
	}
	c = g + 24
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto i
	}
	p = 19619644
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if P == p {
		f = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
b:
	f = 19619644
d:
	D = f
k:
	d = D
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if E != 0 {
		goto l
	}
	d = 0
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if r != 19575216 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if R != 19575216 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if S != 1 {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	T = Fn817(m, c, t+1)
	a = m.M
	if T < s {
		f = s
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(U+t+u))) = uint8(V)
	goto b
c:
	h = Fn1692(m, 2)
	a = m.M
	if h != 0 {
		goto n
	}
	D = 0
	goto k
m:
	if r != 19608672 {
		goto c
	}
	v = 0
	W = Fn1701(m, e, b)
	a = m.M
	if v <= W {
		goto b
	}
	f = v
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
o:
	x = h + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		A = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	A = X
p:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = b
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
	goto b
l:
	Y = Fn903(m, E, b)
	a = m.M
	d = Y
	goto e
}
func Fn7082(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7087(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, q, r, b, e, f, g, h, i, j, k, l, n, o, c int32
	_ = q
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619052 {
		goto b
	}
	p = Fn2866(m, d, 19619052)
	a = m.M
	if p != 0 {
		goto b
	}
	q = Fn4492(m)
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
func Fn7131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, K, L, i, N, e, r, O, P, s, j, Q, k, l, R int32
	var f, S, T, g, n, t, U, u, V, W, X, v, w, c, x, o int32
	var y, z, Y, Z, A, B, b, C, aa, p, D, h, ab, E, F, G int32
	var H, I, ac, J, ad int32
	_ = W
	d = 0
	q = 16937180
	if l1 == d {
		e = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K != 19576388 {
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
		P = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, P, 16923000)
		a = m.M
		return O
	}
	s = 16937180
	j = 16797582
	if l1 == 0 {
		f = j
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 19576388 {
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
	R = Fn9534(m, s, l)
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
	N = Fn9534(m, i, q)
	a = m.M
	e = base.B2i32(N == 0)
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 19619052 {
		goto f
	}
	V = Fn2866(m, u, 19619052)
	a = m.M
	if V != 0 {
		goto f
	}
	W = Fn4492(m)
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
	b = Fn4589(m, B, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != x))<<3)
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
	Fn2386(m, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aa&4 == 0 {
		goto g
	}
	Fn2054(m, b, c)
	a = m.M
g:
	if b != 0 {
		goto n
	}
	return 0
b:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, f)
	a = m.M
	g = S
	goto d
c:
	f = 16898171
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
	E = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4625(m, l1, l2, b, l3, 19882952, 1, 2, b, b, c+8)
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
	j = Fn2345(m, p)
	a = m.M
	if j < i {
		f = i
		goto b
	}
	k = j
e:
	q = Fn7147(m, l0, o, k)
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
func Fn7236(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7237(m *base.Module, l0 int32) {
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn7246(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn524(m, l1, b, g)
	a = m.M
	if p != 0 {
		j = g
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if q == 4 {
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			e = *(*int32)(unsafe.Add(a, uint32(t)))
			Fn519(m, b)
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
			i = 19950336
			v = Fn9512(m, i, f, 16933334, c)
			a = m.M
			m.G0 = c + f
			k = Fn9540(m, i)
			a = m.M
			if -1 < k {
				l = 0
				y = Fn3308(m, i, k, 1, l, l)
				a = m.M
				n = y
			} else {
				w = 0
				x = *(*int32)(unsafe.Add(a, _consts[44]))
				Fn4467(m, x, 16876201)
				a = m.M
				n = w
			}
			j = n
		} else {
			r = 0
			s = *(*int32)(unsafe.Add(a, _consts[124]))
			Fn4467(m, s, 16939550)
			a = m.M
			Fn519(m, b)
			a = m.M
			j = r
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
	} else {
		Fn519(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return j
}
func Fn7288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, e, l, c, h, n, o, d, f, i, j, b int32
	g = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	c = *(*int32)(unsafe.Add(a, uint32(l+804)))
	if c == g {
		n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		o = *(*int32)(unsafe.Add(a, uint32(n+36)))
		d = Fn888(m, o)
		a = m.M
		if d == 0 {
			b = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
			f = Fn920(m, 19712864, e+12, -2147483647, 0)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
				b = f
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
					b = f
				} else {
					Fn2323(m, d)
					a = m.M
					b = f
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if h <= 1073741823 {
			*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
			b = c
		} else {
			b = c
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn3245(m, o)
	a = m.M
	G = Fn3325(m, o, l3, l4)
	a = m.M
	if -1 < G {
		H = Fn3264(m, g+12)
		a = m.M
		e = H
	} else {
		Fn3249(m, g+12)
		a = m.M
		e = 0
	}
	m.G0 = g + 48
	if e == 0 {
		l = n
	} else {
		d = Fn903(m, l2, e)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			if q != 0 {
			} else {
				Fn2323(m, e)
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
			K = Fn2907(m, J, 19886096)
			a = m.M
			L = *(*int32)(unsafe.Add(a, uint32(K+12)))
			N = *(*int32)(unsafe.Add(a, uint32(L+r)))
			c = Fn4588(m, N)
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
				Fn4583(m, c)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
				v = *(*int32)(unsafe.Add(a, uint32(l1+76)))
				if v != 0 {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(b))) = u
					P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					Q = Fn920(m, 19707864, b, -2147483646, P)
					a = m.M
					h = Q
				} else {
					w = 0
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
					*(*int32)(unsafe.Add(a, uint32(b))) = u
					O = Fn920(m, 19707864, b, -2147483645, w)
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
							Fn2323(m, h)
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
						Fn2323(m, c)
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
					Fn2323(m, d)
					a = m.M
				}
			}
			if i == -1 {
				D = 0
			} else {
				D = 19619644
			}
			l = D
		}
	}
	m.G0 = j + 16
	return l
}
func Fn7325(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, w, d, h, x, X, i, Y, n, Z, y, z, o, A, B, aa int32
	var p, ab, C, ac, ad, ae, af, q, j, ag, ah, k, D, ai, E, F int32
	var G, r, aj, ak, s, al, H, am, an, I, J, K, ao, t, L, u int32
	var N, l, O, P, v, Q, e, ap, R, S, T, f, b, aq, g, ar int32
	var as, U, V, c int32
	_ = af
	W = m.G0
	w = 16
	d = W - w
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 19886096
	X = m.G0
	i = X - w
	m.G0 = i
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if Y&2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if n == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if Z == x {
		q = n
		goto e
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(h+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	o = y + 20
	A = z + -1
i:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if aa&2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ab == x {
		q = p
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		o = o + 4
		A = C
		goto i
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = Fn4454(m, ae, 16899538, i)
	a = m.M
	q = ad
e:
	m.G0 = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+48)))
	Fn4467(m, ah, 16997917)
	a = m.M
	c = 0
b:
	m.G0 = d + 16
	return c
j:
	k = 0
	D = d + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	switch ai + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(j+48)))
	Fn4467(m, al, 16985990)
	a = m.M
	b = -1
a:
	switch b + 1 {
	case 0:
		c = k
		goto b
	case 1:
		goto m
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, as, ar, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = k
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		c = k
		goto b
	}
	Fn2323(m, g)
	a = m.M
	c = k
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aq
	goto b
c:
	b = f
	goto a
g:
	ap = *(*int32)(unsafe.Add(a, uint32(j+44)))
	Fn4462(m, ap, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R <= 1073741823 {
		goto n
	}
	b = -1
	goto a
l:
	H = l0 + 58
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(an)
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if J != 0 {
		goto p
	}
	K = 19619644
q:
	ao = Fn1182(m, I, K)
	a = m.M
	if 0 <= ao {
		goto r
	}
	b = -1
	goto a
k:
	E = l0 + 44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		e = F
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j+44)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if r == 0 {
		goto s
	}
	if r != 19619644 {
		goto t
	}
s:
	aj = Fn888(m, G)
	a = m.M
	s = aj
u:
	if s != 0 {
		e = s
		goto g
	}
	b = -1
	goto a
t:
	ak = Fn903(m, G, r)
	a = m.M
	s = ak
	goto u
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	f = 0
	goto c
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	u = 1
	N = l0 + 28
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		f = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		f = u
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		f = u
		goto c
	}
	Fn2323(m, l)
	a = m.M
	b = 1
	goto a
p:
	K = J
	goto q
n:
	S = -1
	T = R + S
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = S
		goto c
	}
	Fn2323(m, e)
	a = m.M
	b = -1
	goto a
}
func Fn7373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn4625(m, l2, l3, b, l4, 19889016, b, b, b, b, c+4)
	a = m.M
	if f == b {
		j = b
		goto c
	}
	g = f
	h = e
d:
	if l3 == 0-h {
		i = 19619644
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
	r = Fn899(m, q, c+8, 2, 0)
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
func Fn7410(m *base.Module, l0 int32) {
	a := m.M
	var n, o, d, b, p, f, q, r, g, h, i, s, t, u, v, w int32
	var x, y, z, A, e, c, B, j int32
	var k, C, l int64
	_, _ = p, B
c:
	n = *(*int32)(unsafe.Add(a, _consts[129]))
	k = *(*int64)(unsafe.Add(a, _consts[130]))
	if 0 <= k {
		goto d
	}
	l = -1
e:
	o = Fn5057(m, n, l, 0)
	a = m.M
	if o != 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[129]))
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
	Fn5083(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[131]))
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
	Fn5083(m, e)
	a = m.M
k:
	return
l:
	Fn9225(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto a
f:
	q = *(*int32)(unsafe.Add(a, _consts[132]))
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	g = *(*int32)(unsafe.Add(a, _consts[134]))
	h = 2147483647
	if uint32(g) < uint32(h) {
		goto n
	}
	i = h
b:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = s
	t = Fn9189(m, q, r, i)
	a = m.M
	if -1 < t {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	if u == 27 {
		goto b
	}
o:
	v = *(*int32)(unsafe.Add(a, _consts[132]))
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	y = Fn5742(m, v, w, 0, x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	if z != 0 {
		goto l
	}
	if y != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[138]))
	if A != 0 {
		goto c
	}
	goto m
d:
	C = Fn5433(m, k)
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
func Fn7479(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn1789(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		c = o
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4467(m, q, 16788227)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	if c == -1 {
		e = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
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
			*(*int32)(unsafe.Add(a, _consts[17])) = 28
			f = 0
			v = *(*int32)(unsafe.Add(a, _consts[124]))
			w = Fn4495(m, v, f, f)
			a = m.M
			g = f
		}
	} else {
		if c&-5 != 0 {
			i = 28
		} else {
			i = 58
		}
		*(*int32)(unsafe.Add(a, _consts[17])) = i
		d = 0
		r = *(*int32)(unsafe.Add(a, _consts[124]))
		s = Fn4495(m, r, d, d)
		a = m.M
		g = d
	}
	m.G0 = h + 32
	return g
}
func Fn7484(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, r)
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
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	am = Fn5582(m, al, 16782998, 17018037, b)
	a = m.M
	m.G0 = t + J
	if am < 0 {
		o = aj
		goto b
	}
	g = I + 16
	K = Fn9533(m, g, 61)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	P = -1
m:
	if P != 0 {
		goto n
	}
	o = 19619644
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
	Fn2323(m, p)
	a = m.M
c:
	m.G0 = b + 16
	return o
j:
	c = Fn7427(m, l1)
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
	ah = Fn9540(m, d+16)
	a = m.M
	if ag == ah {
		goto q
	}
	F = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ai, 16888779)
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
	Fn2323(m, d)
	a = m.M
	f = 0
	goto a
o:
	V = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	if W == V {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	Z = Fn3356(m, c, X, Y)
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
	Fn2323(m, c)
	a = m.M
h:
	if j != 0 {
		d = j
		goto p
	}
	f = 0
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	if C != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
		ab = Fn3357(m, c, C, aa)
		a = m.M
		j = ab
		goto g
	}
	ac = Fn5310(m, e)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(ac+76)))
	ae = Fn3358(m, ad)
	a = m.M
	af = Fn3354(m, c, ae, 0)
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
	aq = *(*int32)(unsafe.Add(a, _consts[124]))
	ar = Fn4495(m, aq, y, y)
	a = m.M
	o = y
	goto b
l:
	Fn9261(m)
	a = m.M
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[143]))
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
	ao = Fn9542(m, g, i, u)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+u))))
	if ap != 61 {
		goto i
	}
	Fn9308(m, i, 0)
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
func Fn7497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, H, e, I, o, p, q, r, J, i, j, s, K, f int32
	var t, u, L, v, d, w, x, k, N, y, O, z, P, Q, A, b int32
	var l, R, S, B, C, T, g, D, E, h, U, V, W, X, n int32
	c = Fn509(m, l1)
	a = m.M
	if c == 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, c)
	a = m.M
e:
	if d != -1 {
		goto m
	}
j:
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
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
	b = Fn774(m, d, A)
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
	T = Fn5464(m, C, d, 1)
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
	Fn2323(m, g)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	if U != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = b
t:
	return 0
f:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Q, 16885024)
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
		H = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, H, 16928100)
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
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, L, 16800745)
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
	X = Fn776(m, b, W)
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
	Fn2582(m, b)
	a = m.M
	goto i
}
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn4625(m, l2, l3, d, l4, 19895448, d, d, d, d, i+12)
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
	q = Fn2345(m, H)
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
	b = Fn7527(m, l0, l1, l)
	a = m.M
	if b != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	J = Fn4474(m, I)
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
	P = *(*int32)(unsafe.Add(a, _consts[4]))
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
	E = 19571624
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	goto b
l:
	if g != 7 {
		goto t
	}
	e = 0
	goto a
m:
	K = Fn2902(m, l1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	c = Fn2349(m, b, N)
	a = m.M
	if c == 0 {
		goto b
	}
	s = Fn1790(m, c)
	a = m.M
	if s != -1 {
		goto u
	}
	O = Fn4469(m)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
	a = m.M
g:
	e = base.B2i32(s&61440 == 16384)
	goto a
n:
	Fn4479(m)
	a = m.M
	e = 0
	goto a
t:
	e = base.B2i32(g == 3)
	goto a
q:
	E = 19571608
	goto r
}
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn4625(m, l2, l3, d, l4, 19895520, d, d, d, d, i+12)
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
	q = Fn2345(m, H)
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
	b = Fn7527(m, l0, l1, l)
	a = m.M
	if b != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	J = Fn4474(m, I)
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
	P = *(*int32)(unsafe.Add(a, _consts[4]))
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
	E = 19571624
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
	Fn2323(m, b)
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
	Fn2323(m, c)
	a = m.M
	goto b
l:
	if g != 7 {
		goto t
	}
	e = 0
	goto a
m:
	K = Fn2902(m, l1)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	c = Fn2349(m, b, N)
	a = m.M
	if c == 0 {
		goto b
	}
	s = Fn1790(m, c)
	a = m.M
	if s != -1 {
		goto u
	}
	O = Fn4469(m)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
	a = m.M
g:
	e = base.B2i32(s&61440 == 32768)
	goto a
n:
	Fn4479(m)
	a = m.M
	e = 0
	goto a
t:
	e = base.B2i32(g == 4)
	goto a
q:
	E = 19571608
	goto r
}
func Fn7803(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if l1 != 19619644 {
		goto f
	}
	s = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838017
	Q = Fn4454(m, N, 16823403, c)
	a = m.M
	m.G0 = c + 16
	f = 0
d:
	m.G0 = g + 16
	return f
e:
	l = 0
	b = Fn3380(m, l1, g+12)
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
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Y, 16842662)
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
	aa = Fn9534(m, b, 16795051)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = Fn9534(m, b, 16892375)
	a = m.M
	if ab == 0 {
		goto a
	}
	ac = Fn9534(m, b, 16913575)
	a = m.M
	if ac == 0 {
		goto a
	}
	ad = Fn9534(m, b, 16913553)
	a = m.M
	if ad == 0 {
		goto a
	}
	ae = Fn9534(m, b, 16913536)
	a = m.M
	if ae == 0 {
		goto a
	}
	af = Fn9534(m, b, 16913571)
	a = m.M
	if af == 0 {
		goto a
	}
	ag = Fn9534(m, b, 16806747)
	a = m.M
	if ag == 0 {
		goto a
	}
	ah = Fn9534(m, b, 16895008)
	a = m.M
	if ah == 0 {
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	al = Fn1980(m, ak, b, ai)
	a = m.M
	q = al
k:
	m.G0 = k + 16
	if q != -1 {
		goto l
	}
	E = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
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
	H = 19571624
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
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Fn4454(m, am, 17026633, k)
	a = m.M
	q = -1
	goto k
n:
	H = 19571608
	goto o
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7904(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, l, f, c, g, h, n, o, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = Fn2340(m, l0, 19708364, b+12)
	a = m.M
	if e < 1 {
		i = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn2345(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if f < 1 {
		i = f
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, o, 16996673)
	a = m.M
	d = n
c:
	m.G0 = b + 16
	return d
a:
	if i != 0 {
		d = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
d:
	d = l0
	goto c
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn4625(m, l2, l3, b, l4, 19905260, 1, 2, b, b, e+8)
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
	t = Fn1789(m, r, c+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		h = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, v, 16788227)
	a = m.M
	h = -1
e:
	m.G0 = c + 16
	if h != -1 {
		goto f
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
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
	A = Fn1789(m, y, d+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		l = A
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, C, 16788227)
	a = m.M
	l = -1
h:
	m.G0 = d + 16
	if l != -1 {
		goto c
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4467(m, H, 16871537)
	a = m.M
a:
	m.G0 = e + 16
	return 0
}
func Fn7920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, f, c, g, h, n, o, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = Fn2340(m, l0, 19708364, b+12)
	a = m.M
	if e < 1 {
		i = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn2345(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if f < 1 {
		i = f
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, o, 16996673)
	a = m.M
	d = n
c:
	m.G0 = b + 16
	return d
a:
	if i != 0 {
		d = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
d:
	d = l0
	goto c
}
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, o)
	a = m.M
	ac = m.G0
	g = ac - 16
	m.G0 = g
	p = Fn9210(m, U, Q, l2&255, g+8)
	a = m.M
	if p == 0 {
		goto i
	}
	if p == 76 {
		goto j
	}
	G = p
k:
	*(*int32)(unsafe.Add(a, _consts[17])) = G
	l = -1
l:
	m.G0 = g + 16
	if o != 0 {
		goto m
	}
	Fn5245(m, 16932635, 17018182)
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
	Fn4503(m, 16937622, 1591)
	a = m.M
	u = -1
d:
	m.G0 = d + 16
	D = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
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
	x = Fn509(m, l1)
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
	Fn2323(m, c)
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
	Z = Fn1805(m, c, d+z, z, n, n, n)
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
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	if ae == 70 {
		b = 0
		goto f
	}
x:
	q = 0
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	ag = Fn4495(m, af, q, q)
	a = m.M
	return q
m:
	Fn5299(m, o)
	a = m.M
	goto t
v:
	J = 16
	goto w
f:
	if 1029 < uint64(b+5) {
		goto y
	}
	f = base.I32_wrap_i64(b)<<4 + 19674560
a:
	O = f
	goto c
y:
	if 2147483646 < uint64(b+1073741823) {
		goto z
	}
	ah = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	if i == ah {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = aj + -1
	Fn2386(m, i)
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
	k = Fn1781(m, s)
	a = m.M
	if k != 0 {
		goto E
	}
	f = 0
	goto a
A:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		ak = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	K = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = K + 1
F:
	Fn2386(m, e)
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
func Fn7981(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, z, A, b, B, g, C, D, E, F, G, c, p, H, q int32
	var e, k, d, I, J, r, l, n, s, t, K, o, u, v, w, x int32
	var L, h, y, i int32
	j = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, A, 16996673)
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
	Fn4467(m, D, 16883995)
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
	l = Fn770(m, r, b)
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
		d = E*24 + 19690980
		goto a
	}
l:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[44]))
		Fn4467(m, G, 16905618)
		a = m.M
		d = F
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	p = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = p + 1
n:
	Fn2386(m, c)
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
	q = Fn4493(m)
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
	L = Fn816(m, j, b)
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
	Fn2323(m, o)
	a = m.M
e:
	w = 0
	goto k
}
func Fn8011(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, Z, f, aa, v, w, o, ab, x, p, ac, ad, g, q, ae, y int32
	var z, A, af, b, B, C, ag, ah, ai, c, d, h, D, E, aj, i int32
	var F, G, H, I, ak, J, K, al, am, an, r int32
	var L, N, O, P, Q, R, s, S, ao, ap, T, t, aq, U, ar, V int64
	var as, W, X, at, k, j, l, u, e, Y int64
	_ = an
	n = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa == n {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if L == -1 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if N == L {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	P = 0
	v = l0 + 64
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	if Q < P {
		goto k
	}
	R = Q - O
l:
	s = O - N + R
	if s == 0 {
		goto e
	}
	S = 0
	ao = Fn8014(m, l0, S-s, 1)
	a = m.M
	if S <= ao {
		goto m
	}
	b = 0
a:
	m.G0 = f + 16
	if b == 0 {
		r = n
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ag == 0 {
		goto n
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if ar != -1 {
		goto o
	}
	V = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah == 0 {
		k = V
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if as == -1 {
		k = V
		goto d
	}
o:
	W = 0
	X = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if X < W {
		k = W
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	k = at - X
d:
	ai = m.G0
	c = ai - 32
	m.G0 = c
	j = -1
	d = Fn1811(m, k)
	a = m.M
	if d == 0 {
		e = j
		goto b
	}
	h = Fn1784(m, 1)
	a = m.M
	if h != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		e = j
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		e = j
		goto b
	}
	Fn2323(m, d)
	a = m.M
	e = j
b:
	m.G0 = c + 32
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = Y
	if e == Y {
		r = n
		goto f
	}
n:
	r = 19619644
f:
	return r
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 19619644
	goto a
e:
	o = l0 + 80
q:
	T = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	if T <= t {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = Fn8015(m, l0, ab+base.I32_wrap_i64(t), base.I32_wrap_i64(T-t))
	a = m.M
	switch x + 2 {
	case 0:
		goto r
	case 1:
		b = 0
		goto a
	default:
	}
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	U = aq + base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(v))) = U
	*(*int64)(unsafe.Add(a, uint32(o))) = U
	A = 0
	af = Fn7545(m)
	a = m.M
	if A <= af {
		goto q
	}
	b = A
	goto a
k:
	R = P
	goto l
m:
	w = l0 + 64
	ap = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ap - s
	goto e
r:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16880008
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[149]))
	g = Fn909(m, ad, 16852402, f)
	a = m.M
	if g == p {
		b = p
		goto a
	}
	q = 0
	ae = *(*int32)(unsafe.Add(a, _consts[149]))
	Fn4462(m, ae, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		b = q
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		b = q
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = q
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	i = Fn921(m, aj, 19720692, c+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	if i == 0 {
		e = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn7886(m, i, ak)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
j:
	u = -1
	if u < l {
		goto s
	}
	al = Fn4469(m)
	a = m.M
	if al != 0 {
		e = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	am = *(*int32)(unsafe.Add(a, _consts[124]))
	an = Fn4454(m, am, 16922022, c)
	a = m.M
	e = u
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = l
	e = l
	goto b
}
func Fn8031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, f, n, g, o, d, h, i, p, q, r, j, s, t, u int32
	var v, w, e, x, y, k, z, A, B, c int32
	_ = w
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if uint32(l2) < 2 {
		goto e
	}
	f = 0
	n = Fn4626(m, 16896780, l2, f, 1)
	a = m.M
	if n == f {
		c = f
		goto a
	}
e:
	if l2 < 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = m.G0
	d = o - 16
	m.G0 = d
	if g == 19619644 {
		e = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	i = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+132)))
	if p == 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	j = Fn507(m, g, r)
	a = m.M
	if j != -1 {
		goto f
	}
	s = Fn4469(m)
	a = m.M
	if s != 0 {
		e = q
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	e = 1
b:
	m.G0 = d + 16
	if e != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < x {
		goto g
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == y {
		goto h
	}
	Fn4467(m, k, 16930740)
	a = m.M
	c = 0
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn4454(m, v, 17024217, d)
	a = m.M
	e = u
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn8007(m, l0, A)
	a = m.M
	c = B
	goto a
h:
	Fn4467(m, k, 16798682)
	a = m.M
	c = 0
	goto a
}
func Fn8046(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4625(m, l1, l2, b, l3, 19910536, 1, 2, b, b, c+8)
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
	j = Fn2345(m, p)
	a = m.M
	if j < i {
		f = i
		goto b
	}
	k = j
e:
	q = Fn8061(m, l0, o, k)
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
func Fn8117(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var r, b, j, s, t, u, e, g, l, v, w, x, c, y, z, A int32
	var B, C, D, E, h, n, o, d, f, k, p, q, i int32
	_ = D
	r = m.G0
	b = r - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if l1 != 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	s = Fn920(m, 19720188, b+12, -2147483647, 0)
	a = m.M
	f = s
d:
	if f != 0 {
		goto e
	}
	i = -1
b:
	m.G0 = b + 16
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038680
	t = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == t {
		goto f
	}
	c = Fn2349(m, j, 19721116)
	a = m.M
	if c != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = e + 16
	f = d
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if v != 0 {
		d = 0
		goto a
	}
h:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4466(m, g, x, 16896653)
	a = m.M
	d = w
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	y = Fn2373(m, c)
	a = m.M
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn4459(m, g, C, 16904163, e)
	a = m.M
	h = B
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		d = h
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = h
	goto a
i:
	E = Fn910(m, g, c, 17019319, b)
	a = m.M
	h = E
	goto j
e:
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		i = k
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		i = k
		goto b
	}
	Fn2323(m, f)
	a = m.M
	i = k
	goto b
}
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8177(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8187(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8191(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8201(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8205(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8209(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8245(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8247(m *base.Module, l0 int32) int32 {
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
	if p != 19637168 {
		goto c
	}
	c = b
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn900(m, s, q, c, r)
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
a:
	return d
c:
	h = Fn590(m, b)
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
	if h == 0 {
		d = e
		goto a
	}
	c = h
	goto d
}
func Fn8249(m *base.Module, l0 int32) {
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
		v = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2323(m, d)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8286(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8324(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, o, i, t, u, v, d, p, R, l, S, w, x, T, U, V int32
	var W, y, q, X, Y, z, c, A, e, B, n, C, D, f, j, E int32
	var Z, aa, ab, F, ac, ad, ae, af, ag, g, G, H, I, J, h, K int32
	var ah, ai, r, aj, ak, L, N, b, s, O, P, k int32
	_, _ = W, ak
	Q = m.G0
	o = Q - 16
	m.G0 = o
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		v = l1
		goto g
	}
d:
	i = 0
	t = 1
	u = Fn4625(m, l1, l2, i, l3, 19917468, t, t, i, i, o+12)
	a = m.M
	if u == i {
		k = i
		goto c
	}
	v = u
g:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = m.G0
	l = R - 16
	m.G0 = l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if S&2 != 0 {
		goto h
	}
	x = 16893528
i:
	T = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = Fn4454(m, V, x, l)
	a = m.M
	y = U
j:
	m.G0 = l + 16
	q = *(*int32)(unsafe.Add(a, uint32(y+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = m.G0
	z = 16
	c = Y - z
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(q+z)))
	if A != 0 {
		f = A
		goto b
	}
	e = Fn4821(m, 16893288, 16890891)
	a = m.M
	if e != 0 {
		goto k
	}
	b = 0
a:
	m.G0 = c + 16
	if b != 0 {
		goto l
	}
	k = 0
c:
	m.G0 = o + 16
	return k
l:
	s = Fn8318(m, b, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		k = s
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		k = s
		goto c
	}
	Fn2323(m, b)
	a = m.M
	k = s
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(p+448)))
	if w != 0 {
		y = w
		goto j
	}
	x = 16899772
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	j = 0
	E = Fn899(m, f, c+8, 2, j)
	a = m.M
	if E != 0 {
		h = E
		goto m
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = Fn4474(m, aa)
	a = m.M
	if ab == Z {
		b = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F == 19646544 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if ac&268435456 == 0 {
		goto e
	}
	Fn4479(m)
	a = m.M
	ad = Fn3320(m, d)
	a = m.M
	g = ad
n:
	if g == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	G = 0
	H = Fn899(m, f, c+8, 2, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	if H == 0 {
		b = G
		goto a
	}
	h = H
m:
	K = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if K != ah {
		goto o
	}
	b = h
	goto a
k:
	B = q + 16
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	if n == 0 {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		f = e
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		f = e
		goto b
	}
	Fn2323(m, n)
	a = m.M
	f = e
	goto b
e:
	ae = Fn517(m, d)
	a = m.M
	if ae == 0 {
		b = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af == 19575216 {
		b = j
		goto a
	}
	Fn4479(m)
	a = m.M
	ag = Fn804(m, d)
	a = m.M
	g = ag
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[24]))
	ak = Fn4454(m, aj, 16826765, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		b = r
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		b = r
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = r
	goto a
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8431(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[17])) = o
	t = 8
	aa = m.G0
	j = aa - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	ab = Fn9374(m, j+t, b+t)
	a = m.M
	if ab != 0 {
		u = o
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, _consts[17]))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
l:
	ad = *(*int32)(unsafe.Add(a, _consts[124]))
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
	L = Fn4600(m, l1, l1+16, K, 16897073, i+12, 0)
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
	T = *(*int32)(unsafe.Add(a, _consts[44]))
	U = Fn4474(m, T)
	a = m.M
	if U == S {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[44]))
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
		Y = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn8481(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn4625(m, l1, l2, d, l3, 19921132, j, j, d, d, f+12)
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
	b = Fn4589(m, s, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != o))<<3)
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
	Fn2386(m, b)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if G&4 == 0 {
		goto c
	}
	Fn2054(m, b, c)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = b
	goto b
i:
	w = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, w, x, l, y, d, z, f, A, n, o, g, p, q, B int32
	var h, C, r, D, E, F, G, i, j, b, s, e, c, H, t, k int32
	_ = G
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u != 0 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if v == 0 {
		goto b
	}
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, x, 16803215)
	a = m.M
	return w
b:
	l = 19920880
	y = m.G0
	d = y - 16
	m.G0 = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if f == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if A == l {
		i = f
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto c
	}
	g = n + 20
	p = o + -1
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if B&2 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == l {
		i = h
		goto d
	}
e:
	r = p + -1
	if r != 0 {
		g = g + 4
		p = r
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn4454(m, F, 16899538, d)
	a = m.M
	i = E
d:
	m.G0 = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if b == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
	return b
a:
	return k
i:
	e = 0
	c = Fn2865(m, l0, e, e)
	a = m.M
	if c == e {
		k = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if H != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
k:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
j:
	k = c
	goto a
}
func Fn8497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8512(m *base.Module, l0 int32, l1 int32) int32 {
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
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		v = Fn910(m, u, h, 16863896, l)
		a = m.M
		m.G0 = e + d
		n = v
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19619644
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = g
		q = m.G0
		k = 16
		c = q - k
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		r = *(*int32)(unsafe.Add(a, _consts[4]))
		s = Fn910(m, r, h, 16866107, b)
		a = m.M
		m.G0 = c + k
		n = s
	}
	m.G0 = b + 32
	return n
}
func Fn8513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, l, c, g, h, n, b, i, j, k int32
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == l0 {
		c = 0
	} else {
		f = l0 + 8
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = l0
		*(*int32)(unsafe.Add(a, uint32(d))) = l0
		c = e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if n != 4268 {
		Fn1976(m, h)
		a = m.M
	} else {
		Fn1976(m, h)
		a = m.M
	}
	if c == 0 {
	} else {
		b = c
		for {
			i = *(*int32)(unsafe.Add(a, uint32(b+12)))
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = k
				if k != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			if i != 0 {
				b = i
				continue
			}
			break
			break
		}
	}
	return 19619644
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn4610(m, l1+16, K, l2, 0, 16966956, 19922280, e+12)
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
	b = Fn4589(m, u, (int32(uint32(h)>>14)&1+base.B2i32(h&24 != q))<<3)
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
	Fn2386(m, b)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if P&4 == 0 {
		goto c
	}
	Fn2054(m, b, c)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	return k
a:
	Fn4503(m, 16938006, 1435)
	a = m.M
	o = 0
	goto e
k:
	k = b
	goto b
j:
	y = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, b, l3, 19923132, i, i, b, b, g+12)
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
	v = Fn1789(m, t, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		d = v
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, x, 16788227)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if y == 0 {
		f = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	o = 1
	f = int32(uint32(z)>>(uint(o)%32)) & o
a:
	if f != 0 {
		goto g
	}
	r = 19571624
h:
	h = r
c:
	m.G0 = g + 16
	return h
f:
	e = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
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
	r = 19571608
	goto h
}
func Fn8544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, b, l3, 19923204, i, i, b, b, g+12)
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
	w = *(*int32)(unsafe.Add(a, _consts[44]))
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	f = int32(uint32(y)>>2) & 1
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn8545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, b, l3, 19923276, i, i, b, b, g+12)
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
	w = *(*int32)(unsafe.Add(a, _consts[44]))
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	f = int32(uint32(y)>>3) & 1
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn8546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, b, l3, 19923348, i, i, b, b, g+12)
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
	w = *(*int32)(unsafe.Add(a, _consts[44]))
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	f = int32(uint32(y)>>4) & 1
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn8547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, b, l3, 19923420, i, i, b, b, g+12)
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
	w = *(*int32)(unsafe.Add(a, _consts[44]))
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if x == 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	f = int32(uint32(y)>>5) & 1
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, c, l3, 19923492, i, i, c, c, g+12)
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
	t = Fn1789(m, r, e+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		b = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, v, 16788227)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[150]))))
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
	p = 19571624
h:
	h = p
c:
	m.G0 = g + 16
	return h
f:
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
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
	p = 19571608
	goto h
}
func Fn8558(m *base.Module, l0 int32) int32 {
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8559(m *base.Module, l0 int32) {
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, R, c, S, T, U, g, V, s, t, u, v, W, n, o int32
	var w, X, h, x, y, Y, z, i, A, B, C, Z, D, aa, E, p int32
	var b, F, ab, G, ac, H, ad, j, k, ae, af, e, ag, I, l, J int32
	var K, d, ah, L, N, q, r, O, f int32
	_, _ = ag, ah
	if uint32(l2+-1) < 2 {
		goto h
	}
	P = Fn4626(m, 16787837, l2, 1, 2)
	a = m.M
	if P == 0 {
		return 0
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= l2 {
		goto i
	}
	p = 0
c:
	b = Fn505(m, Q, p)
	a = m.M
	if b != -1 {
		goto d
	}
	F = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if G == F {
		H = F
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ac
j:
	if H == 0 {
		goto d
	}
	return 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn509(m, R)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	z = -1
m:
	i = z
f:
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
	if i != -1 {
		p = i
		goto c
	}
k:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
n:
	if E == 0 {
		goto o
	}
	return 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&1 == 0 {
		U = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4467(m, U, 16928100)
		a = m.M
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(g)) {
		V = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = V * (1 - g&3)
		goto f
	}
	s = 3
	t = int32(uint32(g) >> (uint(s) % 32))
	u = g & s
	v = t<<2 + c
	W = *(*int32)(unsafe.Add(a, uint32(v+8)))
	n = W
	o = v + 4
	w = t + -1
p:
	if 3 < uint32(n) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	h = X | n<<30
	x = w + -1
	if 0 < x {
		n = h
		o = o + -4
		w = x
		goto p
	}
	if h < 0 {
		goto q
	}
	i = h * (1 - u)
	goto f
b:
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn4467(m, Y, 16800745)
	a = m.M
	goto e
q:
	if uint32(u) < 2 {
		goto b
	}
	y = -2147483648
	if h == y {
		z = y
		goto m
	}
	goto b
o:
	p = -1
	goto c
d:
	if 1029 < uint32(b+5) {
		goto r
	}
	f = b<<4 + 19674560
a:
	return f
r:
	if 2147483646 < uint32(b+1073741823) {
		goto s
	}
	ad = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	if k == ad {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = af + -1
	Fn2386(m, k)
	a = m.M
	l = k
u:
	J = b >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(l+K))) = int32(uint32(b)>>30)&2 | K
	f = l
	goto a
s:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	ah = Fn4493(m)
	a = m.M
	f = 0
	goto a
t:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		ag = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = I + 1
w:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto u
v:
	L = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = N + 1
x:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	q = d + 12
	r = b ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	O = int32(uint32(r) >> 30)
	if O != 0 {
		q = q + 4
		r = O
		goto y
	}
	f = d
	goto a
}
func Fn8670(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4467(m, s, 16900702)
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
	d = Fn3334(m, v, b+8)
	a = m.M
	if d != 0 {
		goto f
	}
	f = 0
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	u = Fn4600(m, l1, l1+16, t, 16947242, c+12, 0)
	a = m.M
	i = u
	goto d
f:
	w = m.G0
	j = 16
	e = w - j
	m.G0 = e
	x = Fn5853(m, d, -1, e+12)
	a = m.M
	m.G0 = e + j
	y = Fn5848(m, x, b+4)
	a = m.M
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto b
	}
	z = Fn3305(m, k, -1)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2578(m, A)
	a = m.M
	l = z
g:
	Fn2582(m, d)
	a = m.M
	f = l
	goto a
b:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn4467(m, C, 16888883)
	a = m.M
	l = B
	goto g
}
func Fn8707(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, x, c, y, g, n, z, h, o, i, p, j, A, k, B int32
	var q, d, b, C, r, D, l, s, t, u, E, f, F, G, H, I int32
	var v int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != l0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch g + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		d = e
		goto a
	default:
	}
	if g == 666 {
		goto b
	}
	if g != 42 {
		d = e
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if -1 < h {
		i = h
		goto c
	}
	o = 0 - h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	i = o
c:
	if i == 2 {
		goto d
	}
	p = 42
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	if i != 2 {
		goto f
	}
	j = 0
	A = Fn8703(m, j, j, j)
	a = m.M
	q = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	Fn8727(m, c)
	a = m.M
	d = 0
a:
	if d != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C << (uint(r) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = D<<(uint(r)%32) + -2
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l+s))) = uint16(t)
	if l == t {
		goto i
	}
	base.MemoryFill(m, s, int32(0), l)
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = u
	v = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f = E * 12
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
h:
	return d
d:
	p = 57
	goto e
f:
	k = 0
	B = Fn8700(m, k, k, k)
	a = m.M
	q = B
	goto g
}
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, e, c, f, g, l, n, o, p, q, h, r, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	e = Fn8963(m, l0, j, b+8, l2, l3, base.B2i32(k == 0))
	a = m.M
	if e != 0 {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4458
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
			f = l0 + 164
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			l = *(*int32)(unsafe.Add(a, uint32(g)))
			n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, l2, b+12)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(f)))
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
			h = 0
			r = Fn8953(m, l0, o, c, l2, n, p, l3, base.B2i32(q == h), 1, h)
			a = m.M
			d = r
		} else {
			d = 0
		}
	}
	m.G0 = b + 16
	return d
}
func Fn8972(m *base.Module, l0 int32, l1 int32) {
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
		o = Fn9572(m, l, 16832426, b)
		a = m.M
		m.G0 = f + e
	}
	m.G0 = b + 48
	return
}
func Fn8992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, d, h, i, j, k, g, a, b, e int32
	f = 0
	d = 4479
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
	b = 4481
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
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+h<<1, l3, 19544764)
	c = m.M
	if j == 0 {
		goto c
	}
	a = 3
	b = 4480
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
func Fn8999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, g, h, i, j, k, b, c, f int32
	switch l1 + -15 {
	case 0:
		f = 3
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 10:
		b = 7
		c = 4486
		goto a
	}
	if l1 != 28 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k != 0 {
		goto b
	}
	return 59
c:
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = b
	goto c
b:
	b = -1
	c = 4481
	goto a
e:
	d = 3
	e = l4 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544772)
	a = m.M
	if h == 0 {
		goto f
	}
	b = d
	c = 4488
	goto a
d:
	b = 8
	c = 4487
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544779)
	a = m.M
	if j == 0 {
		goto b
	}
	b = d
	c = 4489
	goto a
}
func Fn9011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	switch l1 + -15 {
	case 0:
		b = 11
		goto a
	default:
	case 3:
		goto c
	case 12:
		goto d
	}
	if l1 != 28 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h == 0 {
		b = 59
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
a:
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 12
c:
	c = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544772)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
		return 11
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544779)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4503
	return 11
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	switch l1 + -15 {
	case 0:
		b = 11
		goto a
	default:
	case 3:
		goto c
	case 12:
		goto d
	}
	if l1 != 28 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h == 0 {
		b = 59
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
a:
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 12
c:
	c = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544772)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4509
		return 11
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19544779)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4510
	return 11
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, k, b, c, l, g, n, o, p, h, q, r, s, i, d, e int32
	var j int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(f) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = f
	c = k
b:
	if uint32(l4) <= uint32(c) {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0+372+l<<1))))
	if g != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+q))))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = p
	d = h + r + -3
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	j = e + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if uint32(d) < uint32(l2) {
		b = d
		c = j
		goto b
	}
a:
	return 0
c:
	if c != l4 {
		goto a
	}
	return 2
d:
	i = g
	d = b + 1
	e = c
	goto e
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, p, j, q, r, k, l, s, n, t int32
	var f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == l2 {
		goto a
	}
	b = g
b:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -1 < d {
		goto c
	}
	h = 2
	if l4-c < h {
		o = h
		goto d
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + e
	i = 192
	p = int32(uint32(d&i)>>6) | i
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + e
	q = d & 191
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = r + e
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	f = k
e:
	if f != l2 {
		b = f
		goto b
	}
a:
	o = 0
d:
	return o
c:
	if c == l4 {
		return 2
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + l
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + l
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = t
	goto e
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f, a, g, q, h, r, c, i, s, j, t, k, l, n int32
	var o, p int32
	d = 2
	e = l1 + d
	f = l2 - e + -2
	if f < d {
		p = 1
		goto b
	}
	a = e
	g = f
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if q != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+h))))
	c = r + -9
	if 26 < uint32(c) {
		goto d
	}
	i = int32(1) << (uint(c) % 32)
	if i&132499443 != 0 {
		goto a
	}
	if i&139264 != 0 {
		goto g
	}
	if c != 12 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if s != 9 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return 0
b:
	return p
h:
	p = n
	goto b
a:
	n = 1
	o = g + -2
	if n < o {
		a = a + 2
		g = o
		goto f
	}
	goto h
e:
	l = k & 255
	if l == 64 {
		goto a
	}
	if l != 36 {
		goto c
	}
	goto a
d:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = t
	goto e
g:
	j = base.I32_extend8_s(h)
	if j < 0 {
		k = j
		goto e
	}
	goto a
	goto a
}
func Fn9155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, q, c, r, s, d, i, t, j, u, k, l int32
	var n, o, p int32
	e = 2
	f = l1 + e
	g = l2 - f + -2
	if g < e {
		p = 1
		goto b
	}
	b = f
	h = g
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q != 0 {
		goto c
	}
	c = b + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+r))))
	d = s + -9
	if 26 < uint32(d) {
		goto d
	}
	i = int32(1) << (uint(d) % 32)
	if i&132499443 != 0 {
		goto a
	}
	if i&139264 != 0 {
		goto g
	}
	if d != 12 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 9 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 0
b:
	return p
h:
	p = n
	goto b
a:
	n = 1
	o = h + -2
	if n < o {
		b = b + 2
		h = o
		goto f
	}
	goto h
e:
	l = k & 255
	if l == 64 {
		goto a
	}
	if l != 36 {
		goto c
	}
	goto a
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = u
	goto e
g:
	j = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if j < 0 {
		k = j
		goto e
	}
	goto a
	goto a
}
func Fn9233(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9310(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, g, L, h, N, O, i, P, c, x, Q, y, R, S, T, z int32
	var A, U, B, V, n, W, b, o, p, am, an, C, q, X, j, d int32
	var D, Y, E, e, F, k, Z, aa, ab, ac, r, s, ad, ae, ao, af int32
	var ap, G, t, aq, f, l, ag, ah, u, ai, H, ar, as, aj, I, at int32
	var v, J, ak, al, w int32
	_ = at
	if l0&3 == 0 {
		c = l0
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 0 {
		goto l
	}
	o = l0
e:
	if o == l0 {
		goto m
	}
	p = o - l0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if am == 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, _consts[17])) = 28
	return -1
n:
	an = *(*int32)(unsafe.Add(a, _consts[143]))
	if an != -1 {
		goto o
	}
	Fn9262(m)
	a = m.M
o:
	C = 0
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	if q == C {
		w = C
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 0 {
		w = C
		goto c
	}
	j = q
	d = X
	D = q
p:
	if p != 0 {
		goto q
	}
	af = 0
r:
	if af != 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if ap != 61 {
		goto f
	}
	G = 0
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	if t == G {
		H = G
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[157]))
	f = G
	l = aq
	ag = t
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah != d {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	Fn9580(m, d)
	a = m.M
u:
	v = j
v:
	J = D + 4
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if ak != 0 {
		j = v
		d = ak
		D = J
		goto p
	}
	al = 0
	if J == v {
		w = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = al
c:
	return w
a:
	o = b
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = -2139062144
	if (16843008-x|x)&Q != Q {
		B = c
		goto h
	}
	y = c
	R = x
w:
	S = R ^ 1027423549
	T = -2139062144
	if (16843008-S|S)&T != T {
		B = y
		goto h
	}
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	U = -2139062144
	if (16843008-A|A)&U == U {
		y = z
		R = A
		goto w
	}
	B = z
h:
	V = B + -1
x:
	n = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		b = n
		goto a
	}
	if W != 61 {
		V = n
		goto x
	}
	b = n
	goto a
y:
	g = l0 + 1
	if g&3 != 0 {
		goto z
	}
	c = g
	goto b
l:
	if K != 61 {
		goto y
	}
	o = l0
	goto e
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		b = g
		goto a
	}
	if L == 61 {
		b = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		b = h
		goto a
	}
	if N == 61 {
		b = h
		goto a
	}
	O = 3
	i = l0 + O
	if i&O == 0 {
		c = i
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		b = i
		goto a
	}
	if P == 61 {
		b = i
		goto a
	}
	c = l0 + 4
	goto b
f:
	if D == j {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
A:
	v = j + 4
	goto v
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 0 {
		goto B
	}
	ad = d
	ae = 0
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = ae - ao
	goto r
B:
	E = l0 + 1
	e = d
	F = p + -1
	k = Y
D:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k&255 != Z {
		r = e
		s = k
		goto d
	}
	if Z == 0 {
		r = e
		s = k
		goto d
	}
	if F == 0 {
		r = e
		s = k
		goto d
	}
	aa = 1
	ab = e + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != 0 {
		E = E + aa
		e = ab
		F = F + -1
		k = ac
		goto D
	}
	r = ab
	s = 0
d:
	ad = r
	ae = s & 255
	goto C
g:
	if H == 0 {
		goto i
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[157]))
	aj = t << 2
	I = Fn9583(m, as, aj+4)
	a = m.M
	if I == ar {
		goto i
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[157])) = I
	*(*int32)(unsafe.Add(a, _consts[156])) = t + 1
	*(*int32)(unsafe.Add(a, uint32(I+aj))) = H
i:
	goto u
j:
	H = u
	goto g
t:
	if ah != 0 {
		u = f
		goto k
	}
	if f == 0 {
		u = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	u = 0
k:
	ai = ag + -1
	if ai != 0 {
		f = u
		l = l + 4
		ag = ai
		goto s
	}
	goto j
	goto j
}
func Fn9313(m *base.Module) {
	a := m.M
	var p, e, q, f, b, g, h, i, r, j, k, s, t, c, l, u int32
	var n, o, v, d, w int32
	_ = v
	p = 0
	e = *(*int32)(unsafe.Add(a, _consts[158]))
	if e == p {
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[159]))
		f = e
		b = q
		for {
			g = b + -1
			*(*int32)(unsafe.Add(a, _consts[159])) = g
			if b < 1 {
				n = f
			} else {
				h = b
				i = g
				for {
					r = 0
					j = *(*int32)(unsafe.Add(a, _consts[158]))
					k = 2
					s = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)+132)))
					t = *(*int32)(unsafe.Add(a, uint32(j+h<<(uint(k)%32))))
					m.T0[t].(func(*base.Module, int32))(m, s)
					a = m.M
					c = *(*int32)(unsafe.Add(a, _consts[159]))
					l = c + -1
					*(*int32)(unsafe.Add(a, _consts[159])) = l
					if r < c {
						h = c
						i = l
						continue
					}
					break
					break
				}
				u = *(*int32)(unsafe.Add(a, _consts[158]))
				n = u
			}
			o = 32
			v = 0
			*(*int32)(unsafe.Add(a, _consts[159])) = o
			d = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, _consts[158])) = d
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
	*(*uint8)(unsafe.Add(a, _consts[160])) = uint8(w)
	return
}
func Fn9337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, t, u, h, i, b, j, v, w, k, l, x, y int32
	var n, c, e, o, f, g, p, z int32
	_ = u
	q = *(*int32)(unsafe.Add(a, _consts[95]))
	if q == 19951440 {
		goto b
	}
	d = 19951440
	*(*int32)(unsafe.Add(a, _consts[95])) = d
	r = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = r
	*(*int32)(unsafe.Add(a, _consts[162])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[163])) = 16777216
	s = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[165])) = s
	*(*int32)(unsafe.Add(a, _consts[166])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[167])) = d
	*(*int32)(unsafe.Add(a, _consts[168])) = d
b:
	t = *(*int32)(unsafe.Add(a, _consts[169]))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = 19950368
c:
	u = Fn9368(m, 19950880, 0)
	a = m.M
	if l1 != 0 {
		goto d
	}
	h = 4601
e:
	i = *(*int32)(unsafe.Add(a, _consts[170]))
	b = i
f:
	j = b << 2
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	if v != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))) = h
	w = 0
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	l = w
h:
	x = 19950880
	y = *(*int32)(unsafe.Add(a, _consts[172]))
i:
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	e = c & 2147483647
	if e == 1 {
		goto j
	}
	o = c + -1
k:
	if e == 2147483647 {
		goto l
	}
	f = o
m:
	g = *(*int32)(unsafe.Add(a, _consts[173]))
	if g == c {
		goto n
	}
	p = g
o:
	*(*int32)(unsafe.Add(a, _consts[173])) = p
	z = *(*int32)(unsafe.Add(a, _consts[174]))
	if g != c {
		goto i
	}
	if f != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	if -1 < c {
		goto a
	}
p:
	Fn9345(m, x, e, y^128)
	a = m.M
a:
	return l
d:
	h = l1
	goto e
q:
	l = 6
	goto h
g:
	k = (b + 1) & 127
	if k != i {
		b = k
		goto f
	}
	goto q
j:
	o = n
	goto k
l:
	f = n
	goto m
n:
	p = f
	goto o
}
func Fn9444(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.M
	var a, d, e int64
	var c, f int32
	var g float64
	a = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(a)>>52)) & 2047
	f = c + -1023
	if uint32(c) < 1075 {
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(l1))) = l0
	if a&4503599627370495 == 0 {
		goto c
	}
	if f == 1024 {
		g = l0
		goto a
	}
c:
	return base.F64_reinterpret_i64(a & int64(-9223372036854775807-1))
a:
	return g
b:
	if !(1022 < uint32(c)) {
		*(*int64)(unsafe.Add(b, uint32(l1))) = a & int64(-9223372036854775807-1)
		return l0
	}
	d = base.I64_extend_i32_u(f)
	if a<<(uint(d)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(b, uint32(l1))) = l0
		return base.F64_reinterpret_i64(a & int64(-9223372036854775807-1))
	}
	e = int64(-4503599627370496) >> (uint(d) % 64) & a
	*(*int64)(unsafe.Add(b, uint32(l1))) = e
	g = base.F64_sub(l0, base.F64_reinterpret_i64(e))
	goto a
}
func Fn9448(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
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
func Fn9472(m *base.Module, l0 int32) int32 {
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
	G = Fn9475(m, l0)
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
	Fn9345(m, n, A, A)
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
	O = 19951732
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
	P = *(*int32)(unsafe.Add(a, _consts[175]))
	if P != l0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[175])) = i
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn9581(m, Q)
	a = m.M
	Fn9581(m, l0)
	a = m.M
i:
	return I | G
d:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == 19951440 {
		goto p
	}
	F = Fn9334(m, 19951440)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn9346(m, b, w, 1)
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
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	if L == 19951440 {
		goto B
	}
	N = Fn9334(m, 19951440)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, _consts[176])) = h
	goto c
}
func Fn9495(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, H, I, J, K, L, j, b, k, p, q, e, r, s, c, t int32
	var l, u, v, f, w, g, x, N, O, P, Q, y, z, A, B, C int32
	var D, R, n, d, E, F int32
	var G, h, i int64
	_ = L
	o = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H < 0 {
		x = o
		goto d
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if J == 19951440 {
		goto e
	}
	L = Fn9334(m, 19951440)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if K&-1073741825 == j {
		g = I
		goto a
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto f
	}
	p = j
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if k == 0 {
		g = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	r = j | 1073741824
	if e != 0 {
		goto h
	}
	s = r
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if e == 0 {
		g = q
		goto a
	}
	c = e
j:
	if c&1073741824 != 0 {
		v = c
		goto k
	}
	t = c | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == c {
		goto l
	}
	u = l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l != c {
		goto n
	}
	v = t
k:
	Fn9346(m, b, v, 1)
	a = m.M
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto o
	}
	w = r
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if f != 0 {
		c = f
		goto j
	}
	g = 1
a:
	x = base.B2i32(g == 0)
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O&128 == 0 {
		z = o
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == Q {
		goto r
	}
	y = 2
s:
	z = y
q:
	G = 0
	h = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, G, z)
	a = m.M
	if h < G {
		i = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto t
	}
	C = A
	D = 4
u:
	R = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	i = h + base.I64_extend_i32_s(R-C)
b:
	if x != 0 {
		goto c
	}
	n = l0 + 68
v:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == d {
		goto w
	}
	E = d
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if d != d {
		goto v
	}
	if d&1073741824 == 0 {
		goto c
	}
	F = 1
	Fn9345(m, n, F, F)
	a = m.M
c:
	if i < 2147483648 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 61
	return -1
f:
	p = k
	goto g
h:
	s = e
	goto i
l:
	u = t
	goto m
o:
	w = f
	goto p
r:
	y = 1
	goto s
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == 0 {
		i = h
		goto b
	}
	C = B
	D = 20
	goto u
w:
	E = 0
	goto x
y:
	return base.I32_wrap_i64(i)
}
func Fn9527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, a, e, d, f, c, g, l, h, n, o, p, q, r, s, i int32
	var j int32
	var t int64
	k = m.G0
	a = k - 192
	m.G0 = a
	e = 128
	base.MemoryFill(m, a, int32(0), e)
	d = a + e | 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 4612
	f = l0 + -4
	for {
		c = f + 4
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		if g != 0 {
			l = Fn9552(m, 19570480, g)
			b = m.M
			h = base.B2i32(l != 0)
		} else {
			h = 0
		}
		if h != 0 {
			f = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(n - o)
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = p
	t = Fn9522(m, a, l2, 1, 4294967295)
	b = m.M
	if l1 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(a)+4))
		r = *(*int32)(unsafe.Add(b, uint32(a)+40))
		s = *(*int32)(unsafe.Add(b, uint32(a)+104))
		i = q - r + s
		if i != 0 {
			j = c + i<<2
		} else {
			j = l0
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = j
	}
	m.G0 = a + 192
	return base.I32_wrap_i64(t)
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, a, e, d, f, c, g, l, h, n, o, p, q, r, s, i int32
	var j int32
	var t int64
	k = m.G0
	a = k - 192
	m.G0 = a
	e = 128
	base.MemoryFill(m, a, int32(0), e)
	d = a + e | 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 4612
	f = l0 + -4
	for {
		c = f + 4
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		if g != 0 {
			l = Fn9552(m, 19570480, g)
			b = m.M
			h = base.B2i32(l != 0)
		} else {
			h = 0
		}
		if h != 0 {
			f = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(n - o)
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = p
	t = Fn9522(m, a, l2, 1, 2147483648)
	b = m.M
	if l1 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(a)+4))
		r = *(*int32)(unsafe.Add(b, uint32(a)+40))
		s = *(*int32)(unsafe.Add(b, uint32(a)+104))
		i = q - r + s
		if i != 0 {
			j = c + i<<2
		} else {
			j = l0
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = j
	}
	m.G0 = a + 192
	return base.I32_wrap_i64(t)
}
func Fn9540(m *base.Module, l0 int32) int32 {
	b := m.M
	var u, d, v, e, w, j, f, x, g, a, k, l, n, o, h, p int32
	var q, r, i, s, t, y, c int32
	if l0&3 == 0 {
		a = l0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto c
	}
	return l0 - l0
b:
	return c - l0
a:
	k = a + -5
	l = a + -4
d:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto d
	}
	r = o
	i = h
e:
	s = 1
	t = r + s
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if y != 0 {
		r = t
		i = i + s
		goto e
	}
	c = t
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if w == 0 {
		c = e
		goto b
	}
	j = 3
	f = l0 + j
	if f&j == 0 {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
	goto a
}
