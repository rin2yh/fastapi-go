//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p52"
	"unsafe"
)

func Fn133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, V, W, t, X, u, e, Y, f, h, z, A, v, n, Z int32
	var b, aa, o, ab, p, ac, B, q, ad, w, g, C, D, E, F, x int32
	var G, H, I, y, J, K, ae, i, L, N, c, af, ag, O, P, Q int32
	var R, S, ah, ai, aj, ak, al, j, r, T, U, am, k, l int32
	_, _, _ = W, X, Y
	d = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if 1 <= d {
		goto g
	}
	U = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn5197(m, am, 12)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = U
	*(*int32)(unsafe.Add(a, uint32(k+4))) = l1
i:
	l = k
c:
	return l
g:
	s = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(d) < 1073741825 {
		goto j
	}
	W = Fn4493(m)
	a = m.M
	f = 0
d:
	if f == 0 {
		return 0
	}
	h = 0
	z = l0 + 72
	A = d
	v = f + 8
	n = h
k:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	b = *(*int32)(unsafe.Add(a, uint32(Z+n+4)))
	if b&3 == 0 {
		g = b
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto l
	}
	L = b - b
m:
	N = 0
	c = Fn3308(m, b, L, 1, N, N)
	a = m.M
	if c == 0 {
		l = h
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+8)))
	O = Fn1701(m, ag, c)
	a = m.M
	if O < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if -1 < O {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		l = h
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		l = h
		goto c
	}
	Fn2323(m, c)
	a = m.M
	return 0
j:
	if d != 0 {
		goto o
	}
	t = 0
p:
	if !(uint32(t) < 4294967284) {
		X = Fn4493(m)
		a = m.M
		f = 0
		goto d
	}
	u = t + 12
	e = Fn5197(m, V, u)
	a = m.M
	if e != 0 {
		goto q
	}
	Y = Fn4493(m)
	a = m.M
	f = 0
	goto d
o:
	t = d<<2 + -4
	goto p
q:
	if u == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), u)
r:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = e
	goto d
s:
	U = f
	goto h
b:
	L = i - b
	goto m
a:
	C = g + -5
	D = g + -4
t:
	E = 4
	F = C + E
	x = D + E
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = x
		goto t
	}
	I = F
	y = x
u:
	J = 1
	K = I + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ae != 0 {
		I = K
		y = y + J
		goto u
	}
	i = K
	goto b
l:
	o = b + 1
	if o&3 == 0 {
		g = o
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		i = o
		goto b
	}
	p = b + 2
	if p&3 == 0 {
		g = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		i = p
		goto b
	}
	B = 3
	q = b + B
	if q&B == 0 {
		g = q
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad == 0 {
		i = q
		goto b
	}
	w = b + 4
	if w&3 != 0 {
		i = w
		goto b
	}
	g = w
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if c != 0 {
		goto v
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, al, 16892382)
	a = m.M
	r = ak
f:
	if r == 0 {
		l = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	T = A + -1
	if T != 0 {
		A = T
		v = v + 4
		n = n + 8
		goto k
	}
	goto s
v:
	j = Fn5197(m, aj, 12)
	a = m.M
	if j == 0 {
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ai
	r = j
	goto f
}
func Fn146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, f, s, t, u, v, b, w, P, Q, x, R, S, y, T int32
	var U, z, V, W, g, k, A, B, C, l, D, X, Y, n, E, F int32
	var G, h, c, H, Z, i, aa, ab, I, o, ac, J, ad, ae, d, K int32
	var p, q, L, af, j, ag, ah, ai, N, O, aj int32
	_, _ = ac, aj
	r = 16789375
	e = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if e == 0 {
		h = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 1 {
		h = r
		goto b
	}
	s = f & 3
	t = 0
	if uint32(f) < 4 {
		A = t
		B = t
		goto d
	}
	u = 0
	v = u
	b = e + 20
	w = u
e:
	P = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		goto f
	}
	x = 1
g:
	R = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		goto h
	}
	y = 1
i:
	T = *(*int32)(unsafe.Add(a, uint32(b+-4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		goto j
	}
	z = 1
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		goto l
	}
	g = 1
m:
	k = w + 4
	if f&2147483644 != k {
		v = g
		b = b + 16
		w = k
		goto e
	}
	if s == 0 {
		F = g
		goto n
	}
	A = g
	B = k
d:
	C = A
	l = B<<2 + e + 8
	D = s
o:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto p
	}
	n = 1
q:
	E = D + -1
	if E != 0 {
		C = n
		l = l + 4
		D = E
		goto o
	}
	F = n
n:
	if F != 0 {
		goto r
	}
	G = 16789375
s:
	h = G
b:
	c = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = m.G0
	i = Z - 16
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa == c {
		goto t
	}
	ab = Fn4469(m)
	a = m.M
	if ab != 0 {
		goto c
	}
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	o = 0
	ac = Fn89(m, l0, H, o, o, o, -1, h, c)
	a = m.M
c:
	m.G0 = i + 16
	return 0
f:
	x = v
	goto g
h:
	y = x
	goto i
j:
	z = y
	goto k
l:
	g = z
	goto m
p:
	n = C
	goto q
r:
	G = 16880095
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if J != 0 {
		d = J
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(I+-1)<<2)))
	d = ae
v:
	K = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if K != -1 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != L {
		goto x
	}
	j = 0
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+20)))
	N = ag + 1
	if N != 0 {
		goto y
	}
	O = -1
z:
	aj = Fn89(m, l0, H, ah, j, ai, O, h, c)
	a = m.M
	goto c
w:
	j = K + 1
	goto a
x:
	if L == 0 {
		j = q - 0
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(p+2708)))
	j = q - af
	goto a
y:
	O = N
	goto z
}
func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, k, d, g, l, n, A, h, o, B, C, D, E, p, F, G int32
	var H, I, i, f, q, r, J, s, K, L, b, t, N, O, u, v int32
	var w, x, y, P, Q, R, S, T, U, V, c, j, e int32
	_ = E
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = d + 8
	n = d + 12
	A = m.G0
	h = A - k
	m.G0 = h
	if l != 0 {
		goto f
	}
	Fn4503(m, 16937540, 1352)
	a = m.M
c:
	i = -1
d:
	m.G0 = h + 16
	if i != -1 {
		goto g
	}
	e = 0
a:
	m.G0 = d + 16
	return e
g:
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	if r < 1 {
		s = f
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+r<<6+2776)))
	s = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn440(m, l0, s, K, L, l1)
	a = m.M
	if b == 0 {
		e = f
		goto a
	}
	t = l0 + 20
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(N+8)))
	u = Fn1701(m, O, b)
	a = m.M
	if u < 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if -1 < u {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		e = f
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = f
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if B&8 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(h))) = C
		D = *(*int32)(unsafe.Add(a, _consts[2]))
		E = Fn4454(m, D, 16920993, h)
		a = m.M
		goto c
	}
	p = g + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if n != 0 {
		F = *(*int32)(unsafe.Add(a, uint32(g+8)))
		*(*int32)(unsafe.Add(a, uint32(n))) = F
		i = 0
		goto d
	}
	G = Fn9540(m, p)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if G == H {
		i = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, I, 16888779)
	a = m.M
	goto c
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if b != 0 {
		goto j
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, V, 16791637)
	a = m.M
	j = U
e:
	e = j
	goto a
j:
	c = Fn5197(m, T, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+32))) = S
	*(*int32)(unsafe.Add(a, uint32(c+28))) = R
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = P
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	j = c
	goto e
}
func Fn336(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, d, h, u, v, ab, w, x, y, z, ac, ad, A, B, C int32
	var D, ae, af, e, ag, i, ah, ai, aj, ak, E, al, am, F, j, an int32
	var k, G, ao, ap, aq, l, ar, as, b, H, at, I, J, au, av, aw int32
	var n, ax, K, ay, L, N, az, O, aA, P, aB, Q, aC, R, S, aD int32
	var aE, f, aF, o, aG, aH, aI, aJ, T, aK, aL, U, p, aM, q, V int32
	var aN, aO, aP, r, aQ, aR, c, W, aS, aT, aU, X, aV, Y, aW, Z int32
	var g, aa, aX int32
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d != 0 {
		goto k
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		goto c
	}
	A = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto l
	}
	ae = Fn5331(m)
	a = m.M
	af = Fn4006(m, ae, 1)
	a = m.M
	if af == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	e = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag != 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ah {
		goto g
	}
	ai = Fn64(m, l0)
	a = m.M
	if -1 < ai {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = e
a:
	H = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = at + -1
	if b == 0 {
		goto h
	}
	I = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != au {
		n = J
		goto o
	}
	av = Fn64(m, l0)
	a = m.M
	if av < 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aw
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ax+n<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != I {
		L = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	L = K
q:
	N = L
r:
	if N == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az == 0 {
		g = b
		goto d
	}
	O = 0
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if P == O {
		Q = O
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aB
s:
	if Q == 0 {
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	g = 0
d:
	aa = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + -1
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ac, 16891482)
	a = m.M
	goto f
k:
	h = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(d+788)))
	v = 8192
	if uint32(u+v) < uint32(h) {
		z = 0
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if ab != 0 {
		x = 1
		y = u
		goto u
	}
	Fn4007(m, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = base.B2i32(uint32(h) <= uint32(w+v))
	y = w
u:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(h))
t:
	m.G0 = h
	if z == 0 {
		goto f
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto c
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S == 4000 {
		goto v
	}
	aD = Fn5331(m)
	a = m.M
	aE = Fn4006(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	f = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aG {
		goto i
	}
	aH = Fn64(m, l0)
	a = m.M
	if -1 < aH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
b:
	W = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + -1
	if c == 0 {
		goto j
	}
	aT = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aT == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		g = c
		goto d
	}
	X = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if Y == X {
		Z = X
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aW
y:
	if Z == 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E+16)))
	am = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = Fn74(m, l0)
	a = m.M
	if F == 0 {
		goto z
	}
	j = Fn76(m, l0)
	a = m.M
	if j == 0 {
		b = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = 0
	G = 20
	ao = *(*int32)(unsafe.Add(a, uint32(j+G)))
	ap = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	l = Fn3802(m, an, k, k, am, al, ao, ap, aq)
	a = m.M
	if l == k {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		b = l
		goto a
	}
A:
	as = Fn4469(m)
	a = m.M
	if as == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj != 0 {
		b = e
		goto a
	}
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = e
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto c
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ+o<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = Fn74(m, l0)
	a = m.M
	if U == 0 {
		goto B
	}
	p = Fn76(m, l0)
	a = m.M
	if p == 0 {
		c = f
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U+4)))
	q = 0
	V = 20
	aN = *(*int32)(unsafe.Add(a, uint32(p+V)))
	aO = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	r = Fn3802(m, aM, q, q, aL, aK, aN, aO, aP)
	a = m.M
	if r == q {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		c = r
		goto b
	}
C:
	aR = Fn4469(m)
	a = m.M
	if aR == 0 {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		c = f
		goto b
	}
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	c = f
	goto b
}
func Fn354(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, d, f, s, t, Z, u, v, w, x, aa, ab, y, g, z int32
	var A, ac, ad, h, ae, i, af, ag, ah, ai, B, aj, ak, al, am, an int32
	var ao, j, C, ap, aq, ar, k, as, at, b, D, au, av, E, aw, F int32
	var ax, ay, az, l, aA, G, aB, H, I, J, K, aC, aD, aE, L, n int32
	var N, aF, O, aG, aH, o, aI, aJ, aK, c, P, aL, Q, R, aM, aN int32
	var aO, p, aP, S, aQ, T, U, aR, V, aS, W, aT, X, e, Y, aU int32
	q = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 4000 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	if d != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		goto b
	}
	y = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
	if A == 4000 {
		goto n
	}
	ac = Fn5331(m)
	a = m.M
	ad = Fn4006(m, ac, 1)
	a = m.M
	if ad == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	h = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		b = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != af {
		goto k
	}
	ag = Fn64(m, l0)
	a = m.M
	if -1 < ag {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	b = 0
a:
	D = l0 + 88
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = au + -1
	if b != 0 {
		e = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	av = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if av != 0 {
		goto b
	}
	E = Fn225(m, l0)
	a = m.M
	if E != 0 {
		e = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != ax {
		l = F
		goto q
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aA+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if aB != 7 {
		H = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	H = G
s:
	I = H
t:
	if I == 0 {
		goto f
	}
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto u
	}
	aC = Fn5331(m)
	a = m.M
	aD = Fn4006(m, aC, 1)
	a = m.M
	if aD == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		goto d
	}
	L = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	N = Fn224(m, l0)
	a = m.M
	if N != 0 {
		c = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		goto d
	}
	O = Fn225(m, l0)
	a = m.M
	if O != 0 {
		c = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto d
	}
	aH = Fn70(m, l0, 7)
	a = m.M
	if aH == 0 {
		goto g
	}
	o = Fn354(m, l0)
	a = m.M
	if o == 0 {
		goto g
	}
	aI = Fn70(m, l0, 8)
	a = m.M
	if aI == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		c = o
		goto e
	}
	aK = Fn4469(m)
	a = m.M
	if aK == 0 {
		c = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	c = 0
e:
	P = l0 + 88
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + -1
	if c == 0 {
		goto f
	}
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R != aM {
		p = R
		goto w
	}
	aN = Fn64(m, l0)
	a = m.M
	if aN < 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aO
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aP+p<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aQ != Q {
		T = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	T = S
y:
	U = T
z:
	if U == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		e = c
		goto c
	}
	V = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	W = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if W == V {
		X = V
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aT
A:
	if X == 0 {
		e = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	e = 0
c:
	Y = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + -1
	return e
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aa, 16891482)
	a = m.M
	goto j
m:
	f = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = 8192
	if uint32(s+t) < uint32(f) {
		x = 0
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if Z != 0 {
		v = 1
		w = s
		goto C
	}
	Fn4007(m, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d+788)))
	v = base.B2i32(uint32(f) <= uint32(u+t))
	w = u
C:
	x = v & base.B2i32(uint32(w+-16384) <= uint32(f))
B:
	m.G0 = f
	if x == 0 {
		goto j
	}
	goto i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+i<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(B+12)))
	al = Fn70(m, l0, 9)
	a = m.M
	if al == 0 {
		goto h
	}
	am = Fn307(m, l0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto h
	}
	ao = Fn70(m, l0, 10)
	a = m.M
	if ao == 0 {
		goto h
	}
	j = Fn76(m, l0)
	a = m.M
	if j == 0 {
		b = h
		goto a
	}
	C = 20
	ap = *(*int32)(unsafe.Add(a, uint32(j+C)))
	aq = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	k = Fn3796(m, am, 1, ak, aj, ap, aq, ar)
	a = m.M
	if k == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if as == 0 {
		b = k
		goto a
	}
D:
	at = Fn4469(m)
	a = m.M
	if at == 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah != 0 {
		b = h
		goto a
	}
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto z
}
func Fn502(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, f, g, p, q, r, c, h, i, d, j, k, s, l int32
	var t, u, v, w, x, y, z, e int32
	_, _ = w, z
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		e = -1
		goto b
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == q {
		goto a
	}
	Fn4458(m, f, r, c)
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
	Fn2323(m, c)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 32
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		s = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		e = s
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = Fn4454(m, v, 16879382, b+16)
		a = m.M
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4454(m, y, 17020088, b)
	a = m.M
	goto a
}
func Fn507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, e, b, al, am, an, l, ao, D, E, F, G, ap, w, x, H int32
	var aq, n, I, J, ar, K, o, as, p, L, f, y, d, at, N, z int32
	var A, au, q, av, O, aw, g, P, Q, h, r, R, S, T, B, U int32
	var ax, ay, V, W, az, i, aA, aB, aC, aD, aE, c, s, X, Y, t int32
	var Z, aa, aF, ab, aG, aH, ac, aI, C, ad, u, ae, af, j, ag, ah int32
	var k, ai, aj, v int32
	ak = m.G0
	e = ak - 16
	m.G0 = e
	b = Fn509(m, l0)
	a = m.M
	if b != 0 {
		goto n
	}
	v = -1
d:
	m.G0 = e + 16
	return v
n:
	if b != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
	a = m.M
k:
	K = -1
p:
	o = K
l:
	if o != -1 {
		k = o
		goto m
	}
	as = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if L == as {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if f == 0 {
		goto b
	}
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == y {
		c = y
		goto a
	}
	if d == 0 {
		c = y
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+4)))
	N = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if N&67108864 == 0 {
		goto q
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	au = Fn4006(m, A, 2)
	a = m.M
	if au == z {
		goto r
	}
	q = A + 88
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	g = Fn3310(m, 16900528)
	a = m.M
	if g == O {
		goto e
	}
	Fn4458(m, A, aw, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	h = 0
	Fn4471(m, 16900479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if r == h {
		c = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		c = h
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		c = h
		goto a
	}
	Fn2323(m, r)
	a = m.M
	s = 0
f:
	if s == 0 {
		goto b
	}
	X = 0
	Y = p + 88
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if t == X {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto g
	}
	Fn2323(m, t)
	a = m.M
g:
	if l1 != 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aF&3 == 2 {
		goto t
	}
	ab = 2147483647
u:
	k = ab
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		v = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		v = k
		goto d
	}
	Fn2323(m, b)
	a = m.M
	v = k
	goto d
o:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, an, 16928100)
		a = m.M
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(l)) {
		ao = *(*int32)(unsafe.Add(a, uint32(b+12)))
		o = ao * (1 - l&3)
		goto l
	}
	D = 3
	E = int32(uint32(l) >> (uint(D) % 32))
	F = l & D
	G = E<<2 + b
	ap = *(*int32)(unsafe.Add(a, uint32(G+8)))
	w = ap
	x = G + 4
	H = E + -1
v:
	if 3 < uint32(w) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	n = aq | w<<30
	I = H + -1
	if 0 < I {
		w = n
		x = x + -4
		H = I
		goto v
	}
	if n < 0 {
		goto w
	}
	o = n * (1 - F)
	goto l
h:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ar, 16800745)
	a = m.M
	goto k
w:
	if uint32(F) < 2 {
		goto h
	}
	J = -2147483648
	if n == J {
		K = J
		goto p
	}
	goto h
b:
	k = -1
	goto m
a:
	s = c
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if az&64 != 0 {
		goto x
	}
	i = f
y:
	aA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+84)))
	if -1 < aB {
		goto c
	}
	if -1 < N {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if aC&1073741824 == 0 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if aD&64 == 0 {
		goto c
	}
	aE = Fn2866(m, i, d)
	a = m.M
	s = aE
	goto f
r:
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if T < 1 {
		c = z
		goto a
	}
	B = d + 16
	U = T
z:
	ax = *(*int32)(unsafe.Add(a, uint32(B)))
	ay = Fn4470(m, f, ax)
	a = m.M
	if ay != 0 {
		goto A
	}
	V = U + -1
	if V == 0 {
		c = z
		goto a
	}
	B = B + 4
	U = V
	goto z
A:
	s = 1
	goto f
c:
	c = base.B2i32(i == d)
	goto a
x:
	i = W
	goto y
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	ac = 0
	aI = m.G0
	C = aI - 16
	m.G0 = C
	ad = p + 88
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	if u == ac {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto i
	}
	Fn2323(m, u)
	a = m.M
i:
	j = Fn3324(m, 16846570, e)
	a = m.M
	if j == 0 {
		goto j
	}
	Fn4458(m, p, l1, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	m.G0 = C + 16
	goto b
t:
	ab = -2147483648
	goto u
}
func Fn581(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, f, g, p, q, r, c, h, i, d, j, k, s, l int32
	var t, u, v, w, x, y, z, e int32
	_, _ = w, z
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		e = -1
		goto b
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == q {
		goto a
	}
	Fn4458(m, f, r, c)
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
	Fn2323(m, c)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 32
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		s = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		e = s
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = Fn4454(m, v, 16912317, b+16)
		a = m.M
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4454(m, y, 17020088, b)
	a = m.M
	goto a
}
func Fn582(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, f, g, p, q, r, c, h, i, d, j, k, s, l int32
	var t, u, v, w, x, y, z, e int32
	_, _ = w, z
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		e = -1
		goto b
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == q {
		goto a
	}
	Fn4458(m, f, r, c)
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
	Fn2323(m, c)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 32
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		s = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		e = s
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = Fn4454(m, v, 16912317, b+16)
		a = m.M
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4454(m, y, 17020088, b)
	a = m.M
	goto a
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, f, E, o, p, F, G, H, e, q, r, s, i, I, j, c int32
	var d, g, t, k, u, l, v, w, x, y, z, A, b, J, n, B int32
	var C, K, L, N, h int32
	_ = N
	D = m.G0
	f = D - 16
	m.G0 = f
	if l0 != 0 {
		goto g
	}
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if F != 0 {
		goto a
	}
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == G {
		goto a
	}
	Fn4458(m, o, H, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	h = -1
c:
	m.G0 = f + 16
	return h
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if i == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I == 0 {
		goto d
	}
	j = 0
	c = Fn1812(m, l1)
	a = m.M
	if c == j {
		b = j
		goto b
	}
	d = Fn1812(m, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto i
	}
	if 1073741823 < g {
		b = j
		goto b
	}
	t = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	k = 0
	if t == k {
		z = c
		A = k
		goto e
	}
	b = k
b:
	if b == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	n = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l3)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		h = n
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		h = n
		goto c
	}
	Fn2323(m, b)
	a = m.M
	h = n
	goto c
d:
	K = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn4454(m, L, 16789975, f)
	a = m.M
	goto a
e:
	Fn2323(m, z)
	a = m.M
	b = A
	goto b
i:
	if 1073741823 < g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
k:
	l = Fn2745(m, c, d, 19619644)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		b = l
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		b = l
		goto b
	}
	z = d
	A = l
	goto e
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, f, E, o, p, F, G, H, e, q, r, s, i, I, j, c int32
	var d, g, t, k, u, l, v, w, x, y, z, A, b, J, n, B int32
	var C, K, L, N, h int32
	_ = N
	D = m.G0
	f = D - 16
	m.G0 = f
	if l0 != 0 {
		goto g
	}
	E = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if F != 0 {
		goto a
	}
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	e = Fn3310(m, 16896653)
	a = m.M
	if e == G {
		goto a
	}
	Fn4458(m, o, H, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	h = -1
c:
	m.G0 = f + 16
	return h
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if i == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I == 0 {
		goto d
	}
	j = 0
	c = Fn1812(m, l1)
	a = m.M
	if c == j {
		b = j
		goto b
	}
	d = Fn1812(m, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto i
	}
	if 1073741823 < g {
		b = j
		goto b
	}
	t = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	k = 0
	if t == k {
		z = c
		A = k
		goto e
	}
	b = k
b:
	if b == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	n = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		h = n
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		h = n
		goto c
	}
	Fn2323(m, b)
	a = m.M
	h = n
	goto c
d:
	K = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn4454(m, L, 16855244, f)
	a = m.M
	goto a
e:
	Fn2323(m, z)
	a = m.M
	b = A
	goto b
i:
	if 1073741823 < g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
k:
	l = Fn2745(m, c, d, 19619644)
	a = m.M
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		b = l
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		b = l
		goto b
	}
	z = d
	A = l
	goto e
}
func Fn601(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, f, g, p, q, r, c, h, i, d, j, k, s, l int32
	var t, u, v, w, x, y, z, e int32
	_, _ = w, z
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		e = -1
		goto b
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == q {
		goto a
	}
	Fn4458(m, f, r, c)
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
	Fn2323(m, c)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 32
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		s = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		e = s
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		w = Fn4454(m, v, 16879382, b+16)
		a = m.M
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4454(m, y, 17020088, b)
	a = m.M
	goto a
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, U, V, W, f, s, t, u, X, Y, v, Z, b, w int32
	var aa, c, l, ab, ac, ad, x, y, d, ae, z, A, af, B, ag, C int32
	var D, ah, E, F, G, ai, g, H, I, J, h, i, n, K, o, aj int32
	var ak, L, al, N, am, O, an, P, j, Q, R, e, S, T, k int32
	_ = ah
	if l1 != 0 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if U != 0 {
		k = -1
		goto a
	}
k:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == V {
		goto b
	}
	Fn4458(m, q, W, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	return -1
a:
	return k
j:
	u = Fn9540(m, l1)
	a = m.M
	if -1 < u {
		goto l
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Y, 16876201)
	a = m.M
	b = X
m:
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 19611248 {
		goto n
	}
	if w != 19614240 {
		goto o
	}
n:
	aa = m.G0
	c = aa - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19614240 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if ab&536870912 != 0 {
		goto c
	}
	ac = Fn2866(m, l, 19614240)
	a = m.M
	if ac != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	n = -1
h:
	m.G0 = c + 16
	e = n
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		k = e
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		k = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	k = e
	goto a
l:
	v = 0
	Z = Fn3308(m, l1, u, 1, v, v)
	a = m.M
	b = Z
	goto m
o:
	K = Fn506(m, l0, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	if K == 0 {
		goto p
	}
	e = 1
	goto d
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ad != 19646544 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != -1 {
		G = x
		goto i
	}
q:
	y = Fn2347(m, b)
	a = m.M
	if y != -1 {
		G = y
		goto i
	}
	d = Fn4477(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae == z {
		goto r
	}
	Fn4456(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	n = -1
	goto h
i:
	ai = Fn1934(m, l0, b, G, c+12)
	a = m.M
	if ai != -3 {
		goto s
	}
	h = 0
	i = -1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	n = i
	goto h
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 19614240 {
		goto t
	}
	C = 17017318
	D = z
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	ah = Fn4454(m, D, C, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
	goto e
t:
	af = Fn2866(m, A, 19614240)
	a = m.M
	if af != 0 {
		goto v
	}
	B = 17017359
w:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	C = B
	D = ag
	goto u
v:
	B = 17017318
	goto w
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		H = 0
		h = H
		i = H
		goto f
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		h = g
		i = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	h = g
	i = I
	goto f
p:
	o = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if L == o {
		N = o
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = al
x:
	am = Fn4470(m, N, aj)
	a = m.M
	if am == 0 {
		e = -1
		goto d
	}
	O = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	P = an + 88
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if j == O {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	e = o
	goto d
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, v, e, j, k, b, c, l, d, w, x, n, y, z, o, A int32
	var B, f, C, D, g, p, q, h, r, i, E, F, s, t int32
	if l2 < 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	e = l2 + -1
	if e == 0 {
		goto a
	}
	j = 3
	k = e & j
	if uint32(l2+-2) < uint32(j) {
		p = 0
		goto b
	}
	b = 0
c:
	c = l0 + b
	l = 1
	d = l1 + b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(x)
	n = 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(z)
	o = 3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(B)
	f = 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(D)
	g = b + f
	if e&-4 != g {
		b = g
		goto c
	}
	if k == 0 {
		goto a
	}
	p = g
b:
	q = p + 1
	h = l0 + q
	r = k
	i = l1 + q
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	s = 1
	t = r + -1
	if t != 0 {
		h = h + s
		r = t
		i = i + s
		goto d
	}
a:
	return
}
func Fn704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, k, f, R, B, t, S, c, l, T, U, V, n, h, C int32
	var D, E, u, i, F, j, G, W, v, X, w, g, H, I, Y, J int32
	var x, y, Z, K, L, N, z, aa, d, o, ab, ac, ad, p, ae, O int32
	var P, A, af, e, q, ag, ah, ai, r, s int32
	Q = m.G0
	b = Q - 48
	m.G0 = b
	k = Fn2953(m, l0, 0)
	a = m.M
	if k != 0 {
		goto h
	}
	s = 0
a:
	m.G0 = b + 48
	return s
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	B = 17018115
	t = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	l = Fn5126(m, B, t)
	a = m.M
	if l < t {
		n = t
		goto b
	}
	if l != 0 {
		goto j
	}
	n = 19619644
b:
	m.G0 = c + 16
	s = n
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 2 < l1 {
		goto k
	}
	switch f {
	case 0:
		x = 19697544
		goto c
	case 1:
		goto l
	default:
	}
	u = h + f
	i = h
m:
	F = 127
	if uint32(u) <= uint32(i) {
		w = F
		goto f
	}
	if i&3 == 0 {
		goto n
	}
	v = i
o:
	X = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -1 < X {
		i = v + 1
		goto m
	}
p:
	w = 255
f:
	g = Fn3297(m, f, w)
	a = m.M
	if g != 0 {
		goto q
	}
	y = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16983260
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	K = 17018106
	L = 16
	N = b + L
	z = 0
	aa = m.G0
	d = aa - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	o = Fn5126(m, K, z)
	a = m.M
	if o < z {
		p = z
		goto d
	}
	if o != 0 {
		goto r
	}
	p = 19619644
d:
	m.G0 = d + 16
	s = p
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if l == 1 {
		U = Fn5127(m, c+8, c+4)
		a = m.M
		n = U
		goto b
	}
	V = Fn5128(m, c+8, c+4, 0, l)
	a = m.M
	n = V
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	O = 17018122
	P = b + 32
	A = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	q = Fn5126(m, O, A)
	a = m.M
	if q < A {
		r = A
		goto e
	}
	if q != 0 {
		goto s
	}
	r = 19619644
e:
	m.G0 = e + 16
	s = r
	goto a
c:
	y = x
	goto g
l:
	C = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	D = C & 255
	if C < 0 {
		goto t
	}
	E = D*24 + 19724404
u:
	y = E
	goto g
t:
	E = D<<5 + 19723380
	goto u
n:
	j = i
v:
	G = j + 4
	if uint32(u) < uint32(G) {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W&-2139062144 == 0 {
		j = G
		goto v
	}
	goto p
w:
	if j == u {
		w = F
		goto f
	}
	v = j
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if H&32 == 0 {
		goto x
	}
	if H&64 != 0 {
		goto y
	}
	I = 28
z:
	J = g + I
A:
	if f == 0 {
		x = g
		goto c
	}
	base.MemoryCopy(m, J, h, f)
	x = g
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g+28)))
	J = Y
	goto A
y:
	I = 20
	goto z
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	if o == 1 {
		ac = Fn5127(m, d+8, d+4)
		a = m.M
		p = ac
		goto d
	}
	ad = Fn5128(m, d+8, d+4, 0, o)
	a = m.M
	p = ad
	goto d
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	if q == 1 {
		ah = Fn5127(m, e+8, e+4)
		a = m.M
		r = ah
		goto e
	}
	ai = Fn5128(m, e+8, e+4, 0, q)
	a = m.M
	r = ai
	goto e
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, b, k, A, l, B, C, n, D, E, F, G, o, H, I int32
	var i, p, c, e, q, r, J, K, s, L, t, N, u, O, v, P int32
	var w, Q, x, R, f, S, T, U, V, y, W, X, j, g, Y, Z int32
	var d int64
	_ = I
	h = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l2 == 2 {
		goto c
	}
	k = 2
	A = Fn4626(m, 16811237, l2, k, k)
	a = m.M
	if A == 0 {
		g = h
		goto a
	}
c:
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn524(m, B, b+48, l)
	a = m.M
	if C != 0 {
		g = l
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = Fn524(m, D, b, n)
	a = m.M
	if E != 0 {
		g = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+56)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F == G {
		goto d
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn4454(m, H, 16874607, o)
	a = m.M
	j = o
b:
	g = j
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto e
	}
	Fn519(m, b+48)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto f
	}
	Fn519(m, b)
	a = m.M
f:
	m.G0 = b + 96
	return g
d:
	i = Fn777(m, 256)
	a = m.M
	if i == 0 {
		j = 0
		goto b
	}
	p = Fn788(m, i)
	a = m.M
	c = 7
g:
	e = p + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	q = -1
	r = -7
	J = c + r
	K = c + q
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(K)
	s = -2
	L = c + s
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(L)
	t = -3
	N = c + t
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(N)
	u = -4
	O = c + u
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(O)
	v = -5
	P = c + v
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(P)
	w = -6
	Q = c + w
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(J)
	if base.B2i32(c == 255) == 0 {
		c = c + 8
		goto g
	}
	x = b + 56
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R < 1 {
		goto h
	}
	f = 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(b+48)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+f))))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+f))))
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(V)
	y = f + 1
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < W {
		f = y
		goto i
	}
h:
	X = Fn823(m, i)
	a = m.M
	j = X
	goto b
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, z, b, k, A, l, B, C, n, D, E, F, G, o, H, I int32
	var i, p, c, e, q, r, J, K, s, L, t, N, u, O, v, P int32
	var w, Q, x, R, f, S, T, U, V, y, W, X, j, g, Y, Z int32
	var d int64
	_ = I
	h = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l2 == 2 {
		goto c
	}
	k = 2
	A = Fn4626(m, 16811237, l2, k, k)
	a = m.M
	if A == 0 {
		g = h
		goto a
	}
c:
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn524(m, B, b+48, l)
	a = m.M
	if C != 0 {
		g = l
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = Fn524(m, D, b, n)
	a = m.M
	if E != 0 {
		g = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+56)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F == G {
		goto d
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn4454(m, H, 16874607, o)
	a = m.M
	j = o
b:
	g = j
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto e
	}
	Fn519(m, b+48)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto f
	}
	Fn519(m, b)
	a = m.M
f:
	m.G0 = b + 96
	return g
d:
	i = Fn777(m, 256)
	a = m.M
	if i == 0 {
		j = 0
		goto b
	}
	p = Fn788(m, i)
	a = m.M
	c = 7
g:
	e = p + c
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	q = -1
	r = -7
	J = c + r
	K = c + q
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(K)
	s = -2
	L = c + s
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(L)
	t = -3
	N = c + t
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(N)
	u = -4
	O = c + u
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(O)
	v = -5
	P = c + v
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(P)
	w = -6
	Q = c + w
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(J)
	if base.B2i32(c == 255) == 0 {
		c = c + 8
		goto g
	}
	x = b + 56
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R < 1 {
		goto h
	}
	f = 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(b+48)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+f))))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+f))))
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(V)
	y = f + 1
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < W {
		f = y
		goto i
	}
h:
	X = Fn823(m, i)
	a = m.M
	j = X
	goto b
}
func Fn867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, H, b, I, g, c, h, J, r, s, t, x, y, z, A, B int32
	var u, p, d, K, L, N, O, P, e, C, Q, D, k, v, i, R int32
	var E, S, T, U, V, W, f, F, X, G, l, w, j, n, Y int32
	var o int64
	q = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	I = Fn524(m, l1, b, q)
	a = m.M
	if I != 0 {
		n = q
		goto c
	}
	g = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h < 1 {
		goto d
	}
	if c < h {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 0
	if h == r {
		u = r
		goto g
	}
	s = g
	t = J
	x = h
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if y != z {
		goto i
	}
	A = 1
	B = x + -1
	if B != 0 {
		s = s + A
		t = t + A
		x = B
		goto h
	}
	u = r
g:
	if u != 0 {
		goto d
	}
	p = g + h
	d = c - h
	if -1 < d {
		goto j
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, L, 16883995)
	a = m.M
	i = K
a:
	n = i
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto k
	}
	Fn519(m, b)
	a = m.M
k:
	m.G0 = b + 48
	return n
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 19575216 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E <= 1073741823 {
		goto m
	}
	n = l0
	goto c
i:
	u = y - z
	goto g
j:
	if p == 0 {
		goto n
	}
	if d == 1 {
		N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		i = N*24 + 19690980
		goto a
	}
n:
	if d == 0 {
		i = 19690960
		goto a
	}
	if !(uint32(d) < 2147483631) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, P, 16905618)
		a = m.M
		i = O
		goto a
	}
	e = Fn2589(m, d+17)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = C + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+16))) = uint8(Q)
	k = e
q:
	if p == 0 {
		v = k
		goto e
	}
	if d == 0 {
		v = k
		goto e
	}
	base.MemoryCopy(m, k+16, p, d)
	i = k
	goto a
e:
	i = v
	goto a
o:
	D = Fn4493(m)
	a = m.M
	if D != 0 {
		k = D
		goto q
	}
	v = 0
	goto e
l:
	if -1 < c {
		goto r
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, T, 16883995)
	a = m.M
	j = S
b:
	n = j
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	n = l0
	goto c
r:
	if g == 0 {
		goto s
	}
	if c == 1 {
		U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		j = U*24 + 19690980
		goto b
	}
s:
	if c == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, W, 16905618)
		a = m.M
		j = V
		goto b
	}
	f = Fn2589(m, c+17)
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	F = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = F + 1
u:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c+16))) = uint8(X)
	l = f
v:
	if g == 0 {
		w = l
		goto f
	}
	if c == 0 {
		w = l
		goto f
	}
	base.MemoryCopy(m, l+16, g, c)
	j = l
	goto b
f:
	j = w
	goto b
t:
	G = Fn4493(m)
	a = m.M
	if G != 0 {
		l = G
		goto v
	}
	w = 0
	goto f
}
func Fn868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, G, b, H, d, c, h, I, q, r, s, w, x, y, z, A int32
	var t, e, J, K, L, N, O, f, B, P, C, k, u, i, Q, D int32
	var R, S, T, U, V, g, E, W, F, l, v, j, n, X int32
	var o int64
	p = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	H = Fn524(m, l1, b, p)
	a = m.M
	if H != 0 {
		n = p
		goto c
	}
	d = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h < 1 {
		goto d
	}
	if c < h {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	q = 0
	if h == q {
		t = q
		goto g
	}
	r = d + c - h
	s = I
	w = h
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != y {
		goto i
	}
	z = 1
	A = w + -1
	if A != 0 {
		r = r + z
		s = s + z
		w = A
		goto h
	}
	t = q
g:
	if t != 0 {
		goto d
	}
	e = c - h
	if -1 < e {
		goto j
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, K, 16883995)
	a = m.M
	i = J
a:
	n = i
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto k
	}
	Fn519(m, b)
	a = m.M
k:
	m.G0 = b + 48
	return n
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 19575216 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D <= 1073741823 {
		goto m
	}
	n = l0
	goto c
i:
	t = x - y
	goto g
j:
	if d == 0 {
		goto n
	}
	if e == 1 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		i = L*24 + 19690980
		goto a
	}
n:
	if e == 0 {
		i = 19690960
		goto a
	}
	if !(uint32(e) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, O, 16905618)
		a = m.M
		i = N
		goto a
	}
	f = Fn2589(m, e+17)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = B + 1
p:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+16))) = uint8(P)
	k = f
q:
	if d == 0 {
		u = k
		goto e
	}
	if e == 0 {
		u = k
		goto e
	}
	base.MemoryCopy(m, k+16, d, e)
	i = k
	goto a
e:
	i = u
	goto a
o:
	C = Fn4493(m)
	a = m.M
	if C != 0 {
		k = C
		goto q
	}
	u = 0
	goto e
l:
	if -1 < c {
		goto r
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, S, 16883995)
	a = m.M
	j = R
b:
	n = j
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	n = l0
	goto c
r:
	if d == 0 {
		goto s
	}
	if c == 1 {
		T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		j = T*24 + 19690980
		goto b
	}
s:
	if c == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(c) < 2147483631) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, V, 16905618)
		a = m.M
		j = U
		goto b
	}
	g = Fn2589(m, c+17)
	a = m.M
	if g == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = E + 1
u:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+16))) = uint8(W)
	l = g
v:
	if d == 0 {
		v = l
		goto f
	}
	if c == 0 {
		v = l
		goto f
	}
	base.MemoryCopy(m, l+16, d, c)
	j = l
	goto b
f:
	j = v
	goto b
t:
	F = Fn4493(m)
	a = m.M
	if F != 0 {
		l = F
		goto v
	}
	v = 0
	goto f
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, W, b, X, h, v, Y, Z, aa, ab, ac, i, o, ad, p, w int32
	var ae, af, ag, ah, f, ai, j, x, y, d, e, aj, ak, z, al, am int32
	var an, ao, ap, aq, A, B, q, C, D, E, r, s, ar, as, F, G int32
	var g, k, H, I, t, J, K, at, au, L, N, c, O, av, P, Q int32
	var R, S, T, u, U, aw, V, ax, l int32
	_ = ac
	n = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l2 == n {
		goto f
	}
	X = m.G0
	h = X - 16
	m.G0 = h
	v = 1
	if l2 == 0 {
		i = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 19611248 {
		goto g
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	i = 0
b:
	m.G0 = h + 16
	if i == 0 {
		l = n
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = 0
	ad = m.G0
	p = ad - 16
	m.G0 = p
	w = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&w != 0 {
		goto h
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ah, 16900653)
	a = m.M
	g = ag
a:
	m.G0 = p + 16
	if g == 0 {
		l = o
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 19576648
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	if t&4 == I {
		N = J
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	at = *(*int32)(unsafe.Add(a, uint32(K+16)))
	au = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = at + au
	N = J + L<<2 + (L+3)&-4 + 4
i:
	c = Fn4589(m, N, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != I))<<3)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = O + 1
j:
	Fn2386(m, c)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if av&4 == 0 {
		goto d
	}
	Fn2054(m, c, H)
	a = m.M
d:
	if c == 0 {
		l = o
		goto c
	}
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
e:
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	U = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aw&3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	V = Q + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	l = c
c:
	m.G0 = b + 16
	return l
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		i = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16868539
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = Fn4454(m, ab, 16804505, h)
	a = m.M
	i = aa
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ai = Fn4626(m, 16868539, f, o, 1)
	a = m.M
	if ai == 0 {
		g = 0
		goto a
	}
	j = 1
	if f < j {
		g = j
		goto a
	}
	x = f & 3
	if uint32(f) < 4 {
		C = 0
		D = b
		goto k
	}
	y = 0
	d = l1 + 28
	e = b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	z = 4
	al = *(*int32)(unsafe.Add(a, uint32(e+z)))
	am = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	A = 16
	B = e + A
	q = y + z
	if f&2147483644 != q {
		y = q
		d = d + A
		e = B
		goto l
	}
	if x == 0 {
		g = j
		goto a
	}
	C = q
	D = B
k:
	E = x
	r = C<<2 + l1 + 16
	s = D
m:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	F = 4
	G = E + -1
	if G != 0 {
		E = G
		r = r + F
		s = s + F
		goto m
	}
	g = j
	goto a
}
func Fn1081(m *base.Module, l0 int32) {
	a := m.M
	var g, h, e, C, i, j, k, l, D, E, n, F, G, b, o, p int32
	var c, q, r, d, s, t, H, u, v, f, w, I, x, J, y, K int32
	var L, z, N, O, A, B int32
	g = 0
	h = -4
	e = l0 + h
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	i = C & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	n = E + 3824
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F + -1
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == g {
	} else {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(H+84)))
	v = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		w = -4
		I = *(*int32)(unsafe.Add(a, uint32(l0+w)))
		x = I & w
		*(*int32)(unsafe.Add(a, uint32(x))) = f
		J = 0
		*(*int32)(unsafe.Add(a, uint32(v))) = J
		y = f + 4
		K = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(y))) = K&3 | x
		L = *(*int32)(unsafe.Add(a, _consts[17]))
		z = L + 3824
		N = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	}
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	A = O + 3752
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
	}
	Fn2592(m, l0+(u<<17>>31-base.B2i32(u&24 != 0))<<3)
	a = m.M
	return
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, b, i, e, p, f, q, r, j, s, t, u, k, v, c int32
	var w, g, l, n, d int32
	_ = u
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h < i {
		k = 0
		v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		c = Fn1086(m, l0, k, v)
		a = m.M
		if c == k {
			d = h
		} else {
			w = *(*int32)(unsafe.Add(a, _consts[5]))
			g = Fn890(m, w, c, l1+20, i+-1, l2)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < l {
				d = g
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = n
				if n != 0 {
					d = g
				} else {
					Fn2323(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		e = 0
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if f == e {
			j = e
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(f+4)))
			r = *(*int32)(unsafe.Add(a, uint32(q+84)))
			j = r << 3 >> 31 & f
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		t = *(*int32)(unsafe.Add(a, uint32(s+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		u = Fn4454(m, p, 16788696, b)
		a = m.M
		d = e
	}
	m.G0 = b + 16
	return d
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, h, C, aq, c, D, j, ar, as, E, t, F, G, H, I int32
	var at, J, au, u, av, aw, K, ax, L, ay, az, aA, aB, v, aC, N int32
	var k, aD, aE, O, w, P, d, f, aF, aG, l, n, aH, aI, Q, R int32
	var x, i, S, T, o, U, V, p, aJ, aK, y, W, X, Y, Z, aa int32
	var ab, z, ac, aL, ad, aM, ae, e, af, ag, aN, b, aO, q, aP, aQ int32
	var aR, aS, aT, ah, aU, ai, aV, aW, aj, aX, aY, ak, al, am, A, aZ int32
	var B, an, ao, ap, g int32
	_, _, _, _, _ = as, aB, aE, aT, aX
	r = 0
	s = m.G0
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	C = l2 & 2147483647
	aq = m.G0
	c = aq - 48
	m.G0 = c
	if C != 0 {
		goto k
	}
	D = -1
	j = Fn2339(m, l0)
	a = m.M
	if j == 0 {
		d = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = Fn4454(m, ar, 16788749, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		d = D
		goto a
	}
	t = -1
	F = E + t
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		d = t
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = t
a:
	m.G0 = c + 48
	if d != 0 {
		g = r
		goto b
	}
	f = C + -1
	if f != 0 {
		goto l
	}
	e = 19731580
c:
	if e == 0 {
		g = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(af) <= uint32(s) {
		goto d
	}
	if uint32(s) < uint32(af+-16384) {
		goto d
	}
	ag = 16796784
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(b) < uint32(aO) {
		goto m
	}
	q = h + 44
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if aP != 0 {
		ai = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	aR = base.I32_div_s(aQ-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	aT = Fn4459(m, h, aS, 16832682, b+16)
	a = m.M
	ah = -1
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + ah
	ai = ah
n:
	m.G0 = b + 112
	if ai != 0 {
		goto o
	}
d:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if ak != 0 {
		goto p
	}
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = r
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	A = 0
	if am == A {
		ap = A
		goto e
	}
	g = A
b:
	m.G0 = s
	return g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H == I {
		goto f
	}
	at = Fn2866(m, H, I)
	a = m.M
	if at != 0 {
		goto f
	}
	J = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u == J {
		K = J
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	K = aw << 3 >> 31 & u
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = 12
	ay = *(*int32)(unsafe.Add(a, uint32(ax+L)))
	az = *(*int32)(unsafe.Add(a, uint32(G+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+L)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aB = Fn4454(m, au, 16798936, c+32)
	a = m.M
	d = -1
	goto a
f:
	v = 0
	if l3 == v {
		d = v
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if aC == 0 {
		d = v
		goto a
	}
	N = -1
	k = Fn2339(m, l0)
	a = m.M
	if k == 0 {
		d = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn4454(m, aD, 16804475, c+16)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		d = N
		goto a
	}
	w = -1
	P = O + w
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		d = w
		goto a
	}
	Fn2323(m, k)
	a = m.M
	d = w
	goto a
l:
	if -1 < f {
		goto r
	}
	Fn4503(m, 16937735, 40)
	a = m.M
g:
	ae = 0
s:
	e = ae
	goto c
h:
	S = 0
	T = f
	o = S
	U = S
t:
	V = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1+4+o)))
	if U&V != 0 {
		y = V
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	y = int32(uint32(aK&64) >> 6)
u:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
v:
	*(*int32)(unsafe.Add(a, uint32(i+o+16))) = p
	X = T + -1
	if X != 0 {
		T = X
		o = o + 4
		U = y
		goto t
	}
	if y == 0 {
		ae = i
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+3836)))
	aa = Z + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = i + -8
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	ac = i + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab | aL&3
	ad = Y + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	e = i
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	i = x
	goto h
r:
	if 20 < uint32(f) {
		goto w
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	l = aG + f<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	if n == aF {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = aI + -1
	Fn2386(m, n)
	a = m.M
	x = n
	goto i
x:
	R = Fn4493(m)
	a = m.M
	if R != 0 {
		i = R
		goto h
	}
	goto g
j:
	Q = Fn4590(m, 19637168, f)
	a = m.M
	if Q != 0 {
		x = Q
		goto i
	}
	goto g
w:
	if 536870907 < uint32(f) {
		goto x
	}
	goto j
e:
	Fn2323(m, e)
	a = m.M
	g = ap
	goto b
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, aZ, e)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		g = B
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		g = B
		goto b
	}
	ap = B
	goto e
m:
	aV = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	aW = base.I32_div_s(aV-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aj = b + 32
	aX = Fn9512(m, aj, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, g, c, h, d, i, j, k, e, f, l, n, q, b int32
	if l1 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, o, 16926528)
	a = m.M
c:
	b = -1
a:
	return b
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p != 19851308 {
		goto d
	}
	g = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	d = 0
	if c == d {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		b = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		b = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
d:
	if l1 != 19619644 {
		goto f
	}
	k = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto g
	}
	return 0
f:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, q, 16895681)
	a = m.M
	goto c
g:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		b = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		b = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	return 0
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, p, q, y, z, A, e, r, B, C, D int32
	var E, F, f, G, H, I, g, s, J, K, L, N, O, h, t, i int32
	var u, j, v, w, x, b int32
	_, _ = F, O
	if l2 != 0 {
		goto e
	}
	k = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	d = 0
	if c == d {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = d
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		x = c
		goto d
	}
	b = d
a:
	return b
d:
	Fn2323(m, x)
	a = m.M
	b = 0
	goto a
e:
	p = -1
	q = l0 + 4
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	A = m.G0
	e = A - 16
	m.G0 = e
	r = 1
	if l2 == 0 {
		f = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if B == 19611248 {
		goto g
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f == 0 {
		b = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	I = m.G0
	g = I - 16
	m.G0 = g
	s = 1
	if l2 == 0 {
		h = s
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if J == 19611248 {
		goto h
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	h = 0
c:
	m.G0 = g + 16
	if h == 0 {
		b = p
		goto a
	}
	t = l0 + 12
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
i:
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	j = 0
	if i == j {
		b = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		b = j
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		b = j
		goto a
	}
	x = i
	goto d
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if C == 0 {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = Fn4454(m, E, 16804505, e)
	a = m.M
	f = D
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if K == 0 {
		h = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = Fn4454(m, N, 16804505, g)
	a = m.M
	h = L
	goto c
}
func Fn1277(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var y, f, z, A, B, g, C, D, E, h, F, G, H, i, I, J int32
	var K, j, L, N, O, k, P, Q int32
	l = l0 + 36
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
	p = l0 + 40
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
	s = l0 + 44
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
	v = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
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
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	B = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			if D != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	E = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	H = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			if J != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	K = l0 + 28
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			if N != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	O = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Q
			if Q != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1284(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var y, f, z, A, B, g, C, D, E, h, F, G, H, i, I, J int32
	var K, j, L, N, O, k, P, Q int32
	l = l0 + 36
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
	p = l0 + 40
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
	s = l0 + 44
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
	v = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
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
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	B = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			if D != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	E = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	H = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			if J != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	K = l0 + 28
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			if N != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	O = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Q
			if Q != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1297(m *base.Module, l0 int32) {
	a := m.M
	var k, l, j, R, n, o, p, q, S, T, r, U, V, s, b, t int32
	var u, v, c, w, x, y, d, z, A, B, e, C, D, E, f, F int32
	var G, H, g, I, J, K, h, L, N, O, i, P, Q, W, X int32
	k = 0
	l = -4
	j = l0 + l
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	n = R & l
	o = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	q = p + 4
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S&3 | n
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	r = T + 3824
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V & 1
	s = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	if b == k {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	v = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	y = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	B = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = D
			if D != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	E = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			if G != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	H = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = J
			if J != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	K = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = N
			if N != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	O = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Q
			if Q != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+160)))
	m.T0[X].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, W, e, b, X, r, s, t, u, j, v, Y, w, Z, x, aa int32
	var ab, y, ac, d, ad, f, g, ae, af, z, c, A, k, B, C, D int32
	var h, ag, ah, l, E, F, G, H, I, J, n, K, ai, L, aj, i int32
	var N, O, P, o, Q, R, p, S, ak, al, am, T, U, V int32
	q = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	b = Fn2863(m, 19600108, q)
	a = m.M
	if b == q {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if X&64 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = b + -4
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | Y&3
	w = r + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
c:
	if b == 0 {
		goto a
	}
	x = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&x != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	y = 1
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	ad = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if g == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = af + -1
	Fn2386(m, g)
	a = m.M
	c = g
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	A = y
	k = c + 16
	B = 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C + 4
	D = 1
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if B&D != 0 {
		l = D
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+85))))
	l = int32(uint32(ah&64) >> 6)
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	F = A + -1
	if F != 0 {
		A = F
		k = k + 4
		B = l
		goto h
	}
	if l == 0 {
		i = c
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	n = c + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = n
	K = c + -4
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ai&3
	L = G + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	i = c
d:
	m.G0 = d + 16
	if i != 0 {
		o = i
		goto b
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
k:
	m.G0 = e + 16
	return V
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
l:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	R = 8
	*(*int32)(unsafe.Add(a, uint32(b+R))) = l0
	p = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(S+85))))
	if ak&R == p {
		T = p
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(S+28)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	T = am
m:
	if T != 0 {
		goto n
	}
	U = p
o:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	V = b
	goto k
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		o = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + 1
	o = l1
	goto b
p:
	i = 0
	goto d
f:
	z = Fn4590(m, 19637168, y)
	a = m.M
	if z != 0 {
		c = z
		goto g
	}
	goto p
n:
	U = 461
	goto o
}
func Fn1408(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, L, N, O, p, e, q, b, r, f, s, t, u, v, i int32
	var w, g, h, P, Q, x, y, j, z, A, R, S, B, C, c, D int32
	var T, d, E, F, G, H, I, k, J, U, K, V, l int32
	n = 0
	o = l0 + 32
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L == n {
		goto f
	}
	i = 0
b:
	if i != 0 {
		l = n
		goto c
	}
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if h == w {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = Q + -1
	Fn2386(m, h)
	a = m.M
	d = h
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
i:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	J = d + -4
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | U&3
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	K = F + 3824
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	l = d
c:
	return l
f:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(N)
	O = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(p+132)))
	if e == O {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = e
j:
	b = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if b == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
l:
	f = Fn903(m, b, l0)
	a = m.M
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
	if f != 0 {
		goto m
	}
	i = 1
	goto b
a:
	i = 0
	goto b
m:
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
g:
	x = 19602304
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	if j&4 == y {
		C = z
		goto n
	}
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	R = *(*int32)(unsafe.Add(a, uint32(A+16)))
	S = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = R + S
	C = z + B<<2 + (B+3)&-4 + 4
n:
	c = Fn4589(m, C, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != y))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = D + 1
o:
	Fn2386(m, c)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if T&4 == 0 {
		goto e
	}
	Fn2054(m, c, x)
	a = m.M
e:
	if c == 0 {
		l = w
		goto c
	}
	d = c
	goto h
}
func Fn1432(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, p, E, F, G, H, I, q, J, K, i, d, g, r, s int32
	var j, h, k, t, u, e, v, w, x, y, z, b, l, A, L, n int32
	var N, o, B, C, f int32
	_ = I
	D = m.G0
	c = D - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if E&16 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn4454(m, H, 17024690, c)
	a = m.M
	f = G
a:
	m.G0 = c + 32
	return f
f:
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	if q != 0 {
		J = *(*int32)(unsafe.Add(a, _consts[30]))
		K = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, J)
		a = m.M
		f = K
		goto a
	}
	i = 0
	d = Fn3310(m, 16851753)
	a = m.M
	if d == i {
		b = i
		goto b
	}
	g = Fn3310(m, 16865454)
	a = m.M
	if g != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		b = i
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	j = 0
	if s == j {
		z = j
		goto d
	}
	b = j
b:
	if b == 0 {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16938474
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	l = 16
	A = c + l
	L = m.G0
	n = L - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn910(m, N, b, 16823176, A)
	a = m.M
	m.G0 = n + l
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		f = o
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		f = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = o
	goto a
d:
	Fn2323(m, d)
	a = m.M
	b = z
	goto b
g:
	h = Fn4799(m, d)
	a = m.M
	if h != 0 {
		goto h
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		b = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		b = e
		goto b
	}
	z = e
	goto d
h:
	k = Fn2349(m, h, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		e = k
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		e = k
		goto c
	}
	Fn2323(m, h)
	a = m.M
	e = k
	goto c
}
func Fn1646(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, d, i, j, A, B, k, l, b, n, C, o, p, q, e int32
	var r, D, s, t, E, c, F, u, v, w, x, y, G, z, H, f int32
	g = 0
	h = 19606964
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	if d&4 == g {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[33]))
	A = *(*int32)(unsafe.Add(a, uint32(j+16)))
	B = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = A + B
	l = i + k<<2 + (k+3)&-4 + 4
c:
	b = Fn4589(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = n + 1
d:
	Fn2386(m, b)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if C&4 == 0 {
		goto b
	}
	Fn2054(m, b, h)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q + 1
g:
	e = 0
	r = b + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	if uint32(l2) < 4 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 17027706)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		f = e
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		f = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	c = b + -8
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		goto i
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = b
	goto a
i:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	y = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | G&3
	z = u + 3824
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	goto j
}
func Fn1686(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1687(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, d, f, N, O, e, c, P, u, v, Q, R, o, w, j, S int32
	var p, x, y, q, z, T, U, V, A, B, W, r, k, C, X, b int32
	var s, D, Y, Z, aa, E, ab, g, F, ac, ad, G, t, H, h, ae int32
	var i, I, af, ag, l, J, K, n int32
	L = m.G0
	d = L - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if N != 19608144 {
		goto g
	}
	O = m.G0
	e = O - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if P != 19608144 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(u+788)))
	if uint32(v) <= uint32(e) {
		o = c
		goto d
	}
	if uint32(e) < uint32(v+-16384) {
		o = c
		goto d
	}
	Q = Fn4010(m, u, 16786071)
	a = m.M
	if Q != 0 {
		b = 0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = R
d:
	w = 0
	j = Fn1679(m, o)
	a = m.M
	if j == w {
		b = w
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	p = Fn3330(m, 16946424, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		b = p
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		b = p
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = p
a:
	m.G0 = e + 16
	t = b
i:
	if t != 0 {
		h = t
		goto b
	}
	n = 0
c:
	m.G0 = d + 32
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ae = m.G0
	i = ae - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	I = i + 12
	Fn3245(m, I)
	a = m.M
	af = Fn3325(m, I, 16980062, d)
	a = m.M
	if -1 < af {
		goto j
	}
	Fn3249(m, i+12)
	a = m.M
	l = 0
k:
	m.G0 = i + 48
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		n = l
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		n = l
		goto c
	}
	Fn2323(m, h)
	a = m.M
	n = l
	goto c
e:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	h = f
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if s == 0 {
		goto e
	}
	D = 4
	Y = *(*int32)(unsafe.Add(a, uint32(s+D)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&D == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aa < 1 {
		goto e
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	E = d + 16
	ab = m.G0
	g = ab - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	F = g + 12
	Fn3245(m, F)
	a = m.M
	ac = Fn3325(m, F, 17000558, E)
	a = m.M
	if -1 < ac {
		goto m
	}
	Fn3249(m, g+12)
	a = m.M
	G = 0
n:
	m.G0 = g + 48
	t = G
	goto i
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q == 0 {
		goto f
	}
	z = 4
	T = *(*int32)(unsafe.Add(a, uint32(q+z)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&z == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if V < 1 {
		goto f
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A <= 1073741823 {
		goto p
	}
	b = c
	goto a
f:
	B = 0
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = Fn3433(m, c, 46, B, W, 1)
	a = m.M
	if r == -2 {
		b = B
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < r {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	b = k
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	b = c
	goto a
q:
	X = Fn3456(m, k, 0, r)
	a = m.M
	b = X
	goto a
m:
	ad = Fn3264(m, g+12)
	a = m.M
	G = ad
	goto n
j:
	ag = Fn3264(m, i+12)
	a = m.M
	l = ag
	goto k
}
func Fn1734(m *base.Module, l0 int32) {
	a := m.M
	var i, d, j, e, D, k, l, E, F, G, n, H, I, o, f, g int32
	var p, J, b, q, r, s, K, t, L, c, u, N, O, v, w, h int32
	var x, P, y, Q, z, R, S, A, T, U, B, C int32
	i = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto b
	}
	j = -4
	e = l0 + j
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	k = D & j
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	l = d + 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E&3 | k
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	n = G + 3824
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + -1
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I & 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f+-1 < 0 {
		t = o
		goto d
	}
	g = f<<2 + -4
	p = f
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(J+g)))
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	s = p + -1
	if 0 < s {
		g = g + -4
		p = s
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = K
d:
	Fn2582(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L != 19608672 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	if !(79 < uint32(u)) {
		N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = N
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = u + 1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = l0
		return
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(O+84)))
	w = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == 0 {
		goto g
	}
	x = -4
	P = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	y = P & x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	z = h + 4
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R&3 | y
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	A = S + 3824
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = T + -1
g:
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	B = U + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
h:
	Fn2592(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	return
}
func Fn1770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, J, l, h, n, u, K, c, o, v, p, q, w, x, y, z int32
	var A, d, B, L, b, N, i, j, O, P, f, Q, C, k, D, E int32
	var e, R, F, G, r, s, H, g, I int32
	_, _ = Q, R
	t = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 0 {
		goto d
	}
	b = 0
e:
	if 1029 < uint32(b+5) {
		goto f
	}
	g = b<<4 + 19674560
a:
	I = g
g:
	return I
d:
	l = 0
	h = l
	n = l
	u = l
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(K+n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		p = o
		goto i
	}
	v = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	p = v
i:
	if c != l1 {
		goto j
	}
	q = h + 1
	if 1073741823 < p {
		d = q
		goto b
	}
	w = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		d = q
		goto b
	}
	Fn2323(m, c)
	a = m.M
	d = q
b:
	B = u + 1
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(B) < uint32(L) {
		h = d
		n = n + 4
		u = B
		goto h
	}
	b = d
	goto e
j:
	x = Fn2344(m, c, l1, 2)
	a = m.M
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
	if !(x < 1) {
		d = h + 1
		goto b
	}
	A = 0
	if x < A {
		I = A
		goto g
	}
	d = h
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto k
	}
	N = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if j == N {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = P + -1
	Fn2386(m, j)
	a = m.M
	k = j
m:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = b ^ D - D
	E = 8
	*(*int32)(unsafe.Add(a, uint32(k+E))) = int32(uint32(b)>>30)&2 | E
	g = k
	goto a
k:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	R = Fn4493(m)
	a = m.M
	g = 0
	goto a
l:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		Q = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = C + 1
o:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto m
n:
	F = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = G + 1
p:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	r = e + 12
	s = b ^ F - F
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	H = int32(uint32(s) >> 30)
	if H != 0 {
		r = r + 4
		s = H
		goto q
	}
	g = e
	goto a
}
func Fn1793(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, h, b, q, r, s, t, u, v, i, c, w, x, d, j int32
	var e, k, f, y, l, n, z, g int32
	_, _ = o, s
	if l0 != 0 {
		goto c
	}
	o = 0
	p = m.G0
	h = 16
	b = p - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 763
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn4459(m, q, r, 16855515, b)
	a = m.M
	m.G0 = b + h
a:
	g = -1
b:
	return g
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16928100)
		a = m.M
		goto a
	}
	i = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if !(uint32(i) < uint32(c&-5)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return w * (1 - c&3)
	}
	if c&3 == 2 {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, x, 16788142)
		a = m.M
		goto a
	}
	d = int32(uint32(c) >> 3)
	j = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+8)))
	if uint32(c) < 16 {
		g = j
		goto b
	}
	e = d<<2 + l0 + 4
	k = d + -1
	f = j
d:
	if 3 < uint32(f) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y | f<<30
	n = k + -1
	if 0 < n {
		e = e + -4
		k = n
		f = l
		goto d
	}
	g = l
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, z, 16876634)
	a = m.M
	goto a
}
func Fn1794(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, g, b, q, r, s, t, u, v, h, c, w, x, d, i int32
	var e, j, f, y, z, k, l, n int32
	_, _ = o, s
	if l0 == 0 {
		o = 0
		p = m.G0
		g = 16
		b = p - g
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937622
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 816
		q = *(*int32)(unsafe.Add(a, _consts[5]))
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		s = Fn4459(m, q, r, 16855515, b)
		a = m.M
		m.G0 = b + g
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, v, 16928100)
		a = m.M
		return -1
	}
	h = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if !(uint32(h) < uint32(c&-5)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return w * (1 - c&3)
	}
	if c&3 == 2 {
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, x, 16800790)
		a = m.M
		return -1
	}
	d = int32(uint32(c) >> 3)
	i = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+8)))
	if uint32(c) < 16 {
		n = i
		goto a
	}
	e = d<<2 + l0 + 4
	j = d + -1
	f = i
c:
	if uint32(f) < 4 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, y, 16800863)
	a = m.M
	return -1
a:
	return n
b:
	n = k
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	k = z | f<<30
	l = j + -1
	if 0 < l {
		e = e + -4
		j = l
		f = k
		goto c
	}
	goto b
	goto b
}
func Fn1803(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, h, i, j, k, t, u, v, d, w, l, e, n, f, x int32
	var o, p, y, z, A, q, B, C, D, b, r, E, g int32
	_ = u
	if l0 == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(c) {
		g = l0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = s * (1 - c&3)
	if 1029 < uint32(h+5) {
		g = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[39]))
	if k == 0 {
		d = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	u = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = v
d:
	if d&4 == 0 {
		goto e
	}
	w = Fn4585(m, l0)
	a = m.M
	if w == 0 {
		goto c
	}
	l = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	n = -4
	f = l0 + n
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	o = x & n
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y&3 | o
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	q = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C & 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
a:
	g = h<<4 + 19674560
b:
	return g
e:
	if 15 < uint32(d) {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if !(99 < uint32(r)) {
		E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = r + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l0
		goto a
	}
f:
	Fn2592(m, l0)
	a = m.M
	goto a
}
func Fn1968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, j, e, f, k, l, n, g, o, u, p, h, i, v, w int32
	var x, q, b, y, z, A, d, B, r, C, s, D int32
	_, _ = w, A
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if t&32 != 0 {
		goto c
	}
	if c == 19614240 {
		goto d
	}
	j = 19614240
	e = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if e != 0 {
		goto e
	}
	f = c
f:
	if f != j {
		goto g
	}
	i = 1
b:
	if i == 0 {
		goto h
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, v, 16789825)
	a = m.M
	return -1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B != 19614452 {
		goto i
	}
	if 1073741823 < d {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
k:
	C = Fn1961(m, l0, l1, l3, l2)
	a = m.M
	return C
h:
	w = 0
	x = m.G0
	q = 16
	b = x - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2852
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4459(m, y, z, 16855515, b)
	a = m.M
	m.G0 = b + q
	return -1
a:
	i = h
	goto b
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if n < 1 {
		h = l
		goto a
	}
	g = e + 16
	o = n
l:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == j {
		goto m
	}
	p = o + -1
	if p == 0 {
		h = l
		goto a
	}
	g = g + 4
	o = p
	goto l
n:
	h = 0
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if k != 0 {
		f = k
		goto f
	}
	goto n
m:
	i = 1
	goto b
i:
	if 1073741823 < d {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
o:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
p:
	D = Fn1962(m, l0, l1, l3, l2)
	a = m.M
	return D
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, K, s, b, L, o, t, N, O, P, Q, h, R, j, u, v int32
	var c, d, S, T, w, U, V, W, X, Y, Z, x, y, p, z, A int32
	var B, q, r, aa, ab, C, D, i, e, E, ac, ad, k, F, l, G int32
	var H, ae, af, f, ag, ah, ai, aj, ak, I, J, al, g int32
	n = 0
	K = m.G0
	s = 16
	b = K - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	L = m.G0
	o = L - s
	m.G0 = o
	t = 4
	N = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&t != 0 {
		goto e
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Q, 16900653)
	a = m.M
	i = P
b:
	m.G0 = o + 16
	if i != 0 {
		goto f
	}
	g = -1
a:
	m.G0 = b + 16
	return g
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		f = n
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if E == 19611248 {
		goto g
	}
	if E != 19614240 {
		goto h
	}
g:
	ac = Fn1983(m, l0, e, 1, 0)
	a = m.M
	f = ac
c:
	if l2 == 0 {
		g = f
		goto a
	}
	if f != 0 {
		g = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&32 != 0 {
		goto i
	}
	Fn4503(m, 16938006, 1642)
	a = m.M
	J = 0
j:
	if J == 0 {
		g = -1
		goto a
	}
	al = Fn1983(m, l0, l2, 1, 0)
	a = m.M
	g = al
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	R = Fn4626(m, l3, h, n, 1)
	a = m.M
	if R == 0 {
		i = 0
		goto b
	}
	j = 1
	if h < j {
		i = j
		goto b
	}
	u = h & 3
	if uint32(h) < 4 {
		z = 0
		A = b
		goto k
	}
	v = 0
	c = l1 + 28
	d = b
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(d+w)))
	V = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	x = 16
	y = d + x
	p = v + w
	if h&2147483644 != p {
		v = p
		c = c + x
		d = y
		goto l
	}
	if u == 0 {
		i = j
		goto b
	}
	z = p
	A = y
k:
	B = u
	q = z<<2 + l1 + 16
	r = A
m:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	C = 4
	D = B + -1
	if D != 0 {
		B = D
		q = q + C
		r = r + C
		goto m
	}
	i = j
	goto b
h:
	ad = m.G0
	k = ad - 16
	m.G0 = k
	F = Fn2340(m, e, 19715004, k+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	m.G0 = k + 16
	if !(0 <= F) {
		g = -1
		goto a
	}
	if F != 0 {
		ae = Fn1983(m, l0, e, 1, 0)
		a = m.M
		f = ae
		goto c
	}
	af = Fn1997(m, l0, e, 1)
	a = m.M
	f = af
	goto c
i:
	ai = Fn1937(m, l2)
	a = m.M
	if ai != 0 {
		I = 1
		goto n
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ak, 16814689)
	a = m.M
	I = aj
n:
	J = I
	goto j
}
func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, x, y, k, l, b, n, z, o, p, e int32
	var A, B, C, q, D, r, s, t, u, f, v, E, w, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		g = 19612156
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[41]))
		i = *(*int32)(unsafe.Add(a, _consts[42]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[43]))
			x = *(*int32)(unsafe.Add(a, uint32(j+16)))
			y = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = x + y
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4589(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[44]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[44])) = n + 1
			}
			Fn2386(m, b)
			a = m.M
			z = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
			if z&4 == 0 {
			} else {
				Fn2054(m, b, g)
				a = m.M
			}
		}
		if b != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
			}
			p = 8
			*(*int32)(unsafe.Add(a, uint32(b+p))) = c
			e = *(*int32)(unsafe.Add(a, uint32(c+p)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = e
			*(*int32)(unsafe.Add(a, uint32(b+12))) = e
			A = *(*int32)(unsafe.Add(a, uint32(c+28)))
			if A != 0 {
				q = e
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+24)))
				C = *(*int32)(unsafe.Add(a, uint32(B+16)))
				q = C
			}
			D = 0
			r = *(*int32)(unsafe.Add(a, _consts[17]))
			s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
			t = s + 4
			u = *(*int32)(unsafe.Add(a, uint32(t)))
			f = b + -8
			*(*int32)(unsafe.Add(a, uint32(u))) = f
			v = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = u | E&3
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			*(*int32)(unsafe.Add(a, uint32(b+16))) = q + -1
			w = r + 3824
			F = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			*(*int32)(unsafe.Add(a, uint32(t))) = f
			return b
		}
		return 0
	}
	return 19619644
}
func Fn2108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, x, y, k, l, b, n, z, o, p, e int32
	var A, B, C, q, D, r, s, t, u, f, v, E, w, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		g = 19612580
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[45]))
		i = *(*int32)(unsafe.Add(a, _consts[46]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[47]))
			x = *(*int32)(unsafe.Add(a, uint32(j+16)))
			y = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = x + y
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4589(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[48]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[48])) = n + 1
			}
			Fn2386(m, b)
			a = m.M
			z = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
			if z&4 == 0 {
			} else {
				Fn2054(m, b, g)
				a = m.M
			}
		}
		if b != 0 {
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
			}
			p = 8
			*(*int32)(unsafe.Add(a, uint32(b+p))) = c
			e = *(*int32)(unsafe.Add(a, uint32(c+p)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = e
			*(*int32)(unsafe.Add(a, uint32(b+12))) = e
			A = *(*int32)(unsafe.Add(a, uint32(c+28)))
			if A != 0 {
				q = e
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(c+24)))
				C = *(*int32)(unsafe.Add(a, uint32(B+16)))
				q = C
			}
			D = 0
			r = *(*int32)(unsafe.Add(a, _consts[17]))
			s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
			t = s + 4
			u = *(*int32)(unsafe.Add(a, uint32(t)))
			f = b + -8
			*(*int32)(unsafe.Add(a, uint32(u))) = f
			v = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = u | E&3
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			*(*int32)(unsafe.Add(a, uint32(b+16))) = q + -1
			w = r + 3824
			F = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(f))) = s
			*(*int32)(unsafe.Add(a, uint32(t))) = f
			return b
		}
		return 0
	}
	return 19619644
}
func Fn2113(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, w, i, j, x, y, z, k, A, B, b, l, n int32
	var C, D, o, p, q, c, r, f, s, t, u, E, F int32
	var v int64
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		i = w & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		x = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | i
		y = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = y
		z = *(*int32)(unsafe.Add(a, _consts[17]))
		k = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = B & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+56)))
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
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn2582(m, D)
	a = m.M
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = v
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = v
	o = l0 + 32
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if p == q {
	} else {
		c = p
		for {
			r = *(*int32)(unsafe.Add(a, uint32(c+8)))
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			s = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < s {
			} else {
				t = s + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = t
				if t != 0 {
				} else {
					Fn2323(m, f)
					a = m.M
				}
			}
			Fn2582(m, c)
			a = m.M
			if r != 0 {
				c = r
				continue
			}
			break
			break
		}
	}
	u = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2118(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, j, k, y, z, l, n, b, o, A, e, p, c, q int32
	var f, B, C, r, s, t, u, v, g, w, D, x, E int32
	h = 0
	i = 19615168
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if d&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[52]))
		y = *(*int32)(unsafe.Add(a, uint32(k+16)))
		z = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = y + z
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4589(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[53]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[53])) = o + 1
		}
		Fn2386(m, b)
		a = m.M
		A = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
		if A&4 == 0 {
		} else {
			Fn2054(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 2
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b+28))) = e
		p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if p == e {
			f = e
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
				f = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = f
		B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b+16))) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(b+20))) = C
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, _consts[17]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = g
		w = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | D&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
		x = s + 3824
		E = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
	}
	return b
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, h, an, ao, g, ap, l, D, aq, E, F, r, n, i, ar int32
	var G, H, I, J, j, as, at, au, s, av, t, K, L, aw, N, O int32
	var u, ax, k, ay, v, o, az, w, aA, P, Q, R, b, S, aB, aC int32
	var T, U, aD, V, aE, aF, W, X, aG, Y, aH, x, Z, aa, y, ab int32
	var d, aI, p, aJ, z, A, ac, e, B, ad, ae, C, af, ag, c, aK int32
	var ah, ai, aL, aj, aM, ak, al, aN, aO, aP, f int32
	_ = ar
	q = 0
	am = m.G0
	h = am - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if an == q {
		goto c
	}
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ap == l {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	r = D
	n = int32(1) << (uint(D) % 32)
l:
	if 28 < uint32(r) {
		goto m
	}
	i = Fn2579(m, int32(4)<<(uint(r)%32))
	a = m.M
	if i != 0 {
		goto n
	}
m:
	ar = Fn4493(m)
	a = m.M
	k = -1
d:
	m.G0 = g + 16
	if k < 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = *(*int32)(unsafe.Add(a, uint32(ay+k<<2)))
	if v == 0 {
		goto c
	}
	o = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if az == o {
		y = o
		goto e
	}
	w = Fn2125(m, l0, l1, l3)
	a = m.M
	if -1 < w {
		goto o
	}
	aA = Fn4469(m)
	a = m.M
	if aA != 0 {
		goto p
	}
	P = 0
q:
	ab = P
r:
	if ab < 0 {
		f = o
		goto b
	}
	d = h + 12
	aI = m.G0
	p = aI - 16
	m.G0 = p
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aJ != 0 {
		goto s
	}
	z = 0
	if d == z {
		c = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = z
a:
	m.G0 = p + 16
	if c == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = aK
b:
	m.G0 = h + 16
	return f
c:
	ai = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if aj == ai {
		ak = ai
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = aM
u:
	if ak != 0 {
		f = q
		goto b
	}
	if l2 == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 1073741823 {
		goto w
	}
	f = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	u = Fn1934(m, l0, l1, l3, g+12)
	a = m.M
	if u != -1 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O+16)))
	k = ax
	goto d
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	F = int32(1) << (uint(E) % 32)
	if aq == F {
		O = l
		goto f
	}
	r = E
	n = F
	goto l
n:
	G = 1
	if G < n {
		goto y
	}
	H = G
z:
	I = H << 2
	if I == 0 {
		goto A
	}
	base.MemoryFill(m, i, int32(0), I)
A:
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto g
	}
	j = J
B:
	as = *(*int32)(unsafe.Add(a, uint32(j+4)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = Fn1934(m, l0, at, as, g+8)
	a = m.M
	if s != -1 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(au+16)))
	t = av
D:
	if -1 < t {
		goto E
	}
	Fn2582(m, i)
	a = m.M
	k = -1
	goto d
y:
	H = n
	goto z
g:
	L = l0 + 40
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn2582(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = N
	O = N
	goto f
C:
	t = s | s>>31
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(i+t<<2))) = j
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if K != 0 {
		j = K
		goto B
	}
	goto g
x:
	k = u | u>>31
	goto d
e:
	ab = y
	goto r
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if v != 0 {
		b = v
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+w<<2)))
	if R == 0 {
		y = o
		goto e
	}
	b = R
F:
	*(*int32)(unsafe.Add(a, uint32(Q+w<<2))) = 0
	S = l0 + 32
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB != b {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
h:
	V = l0 + 36
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if aE != b {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
i:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	Y = l0 + 52
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	if aa != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	Fn2582(m, b)
	a = m.M
	y = 0
	goto e
p:
	P = -1
	goto q
G:
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if T == 0 {
		goto h
	}
	U = 8
	aD = *(*int32)(unsafe.Add(a, uint32(b+U)))
	*(*int32)(unsafe.Add(a, uint32(T+U))) = aD
	goto h
H:
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if W == 0 {
		goto i
	}
	X = 12
	aG = *(*int32)(unsafe.Add(a, uint32(b+X)))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = aG
	goto i
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah <= 1073741823 {
		goto I
	}
	f = l2
	goto b
s:
	A = Fn1934(m, l0, l1, l3, p+12)
	a = m.M
	if A != -3 {
		goto J
	}
	ac = -1
	if d == 0 {
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = ac
	goto a
J:
	if A == -1 {
		goto K
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if e != 0 {
		goto L
	}
K:
	B = 0
	if d == B {
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = B
	goto a
L:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ad == 0 {
		goto M
	}
	Fn1942(m, ad, 2, l0, l1, 0)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
N:
	Fn1972(m, l0, l3, A, e)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		c = 1
		goto a
	}
	C = 1
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		c = C
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		c = C
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = C
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 1
	f = l2
	goto b
v:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[9]))
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, aP, aO, l1)
	a = m.M
	f = aN
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	f = l2
	goto b
}
func Fn2152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, j, k, y, z, l, n, b, o, A, e, p, c, q int32
	var f, B, C, r, s, t, u, v, g, w, D, x, E int32
	h = 0
	i = 19615168
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	j = *(*int32)(unsafe.Add(a, _consts[51]))
	if d&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[52]))
		y = *(*int32)(unsafe.Add(a, uint32(k+16)))
		z = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = y + z
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4589(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[53]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[53])) = o + 1
		}
		Fn2386(m, b)
		a = m.M
		A = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
		if A&4 == 0 {
		} else {
			Fn2054(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 3
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b+28))) = e
		p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if p == e {
			f = e
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
				f = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = f
		B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b+16))) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(b+20))) = C
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, _consts[17]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = g
		w = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | D&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
		x = s + 3824
		E = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
	}
	return b
}
func Fn2175(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, n, o, p, q, r, s, t, u, v, h, i, j, w int32
	var d, x, y, e, k, l, c int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n <= g {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if o&1 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if q&1 == 0 {
		goto e
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, s, 16795957)
	a = m.M
	return r
a:
	return c
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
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
	Fn2323(m, b)
	a = m.M
	c = e
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(b+60)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = v + u*g
	i = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if i == 0 {
		d = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w + j
b:
	if d == 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn2176(m, b, d, x)
	a = m.M
	return y
}
func Fn2182(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, e, f, g, b, h, x, i, j, k, l, d, y, n, o, p int32
	var q, z, r, A, B, s, C, D, t, c, u, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w != 0 {
	} else {
		e = l0 + 20
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		if f&1 != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = f | 1
			g = 12
			b = *(*int32)(unsafe.Add(a, uint32(l0+g)))
			h = b + g
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			i = x + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				j = b + 8
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				if k&1 != 0 {
				} else {
					l = -4
					d = b + l
					y = *(*int32)(unsafe.Add(a, uint32(d)))
					n = y & l
					o = b + -8
					p = *(*int32)(unsafe.Add(a, uint32(o)))
					*(*int32)(unsafe.Add(a, uint32(n))) = p
					q = p + 4
					z = *(*int32)(unsafe.Add(a, uint32(q)))
					*(*int32)(unsafe.Add(a, uint32(q))) = z&3 | n
					r = 1
					*(*int32)(unsafe.Add(a, uint32(j))) = k | r
					A = 0
					*(*int32)(unsafe.Add(a, uint32(o))) = A
					B = *(*int32)(unsafe.Add(a, _consts[17]))
					s = B + 3824
					C = *(*int32)(unsafe.Add(a, uint32(s)))
					*(*int32)(unsafe.Add(a, uint32(s))) = C + -1
					D = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = D & r
					Fn519(m, b+16)
					a = m.M
				}
			}
		}
		t = l0 + 12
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
	}
	return 0
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, g, w, k, l, x, N, f, n, o, y, O, P, Q, z, R int32
	var S, T, U, V, p, W, q, X, c, A, Y, Z, aa, r, ab, ac int32
	var s, B, i, C, D, h, E, F, ad, d, G, ae, b, j, af, t int32
	var H, ag, ah, ai, I, J, u, K, aj, ak, e, v int32
	_, _, _, _, _, _ = Q, U, ag, ah, aj, ak
	L = m.G0
	g = L - 16
	m.G0 = g
	w = 8
	k = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	l = *(*int32)(unsafe.Add(a, uint32(k+w)))
	if l&1 != 0 {
		goto h
	}
	x = 0
	N = m.G0
	f = N - 32
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if x < y {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = Fn4459(m, n, P, 16868682, f)
	a = m.M
	p = x
d:
	m.G0 = f + 32
	v = p
e:
	m.G0 = g + 16
	return v
h:
	if l&32 != 0 {
		q = 0
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = W
j:
	X = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if l&2 == X {
		goto k
	}
	Y = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, q, l1, l2)
	a = m.M
	d = Y
l:
	G = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if d != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if af != 0 {
		e = 0
		goto a
	}
n:
	t = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ag = Fn4459(m, c, H, 16854222, b+16)
	a = m.M
	e = t
a:
	m.G0 = b + 64
	v = e
	goto e
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		U = Fn4459(m, n, T, 16868682, f+16)
		a = m.M
		p = S
		goto d
	}
	V = Fn898(m, n, z, l0, l1, l2)
	a = m.M
	p = V
	goto d
k:
	if l2 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	r = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = m.G0
	s = ac - 16
	m.G0 = s
	B = c + 88
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	if i == r {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	h = Fn3324(m, 16804505, g)
	a = m.M
	if h == 0 {
		goto c
	}
	Fn4458(m, c, ab, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	m.G0 = s + 16
	v = r
	goto e
f:
	ad = m.T0[A].(func(*base.Module, int32, int32) int32)(m, q, l1)
	a = m.M
	d = ad
	goto l
m:
	if j == 0 {
		e = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ai == 0 {
		e = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	u = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	aj = Fn4489(m, c, K, 16794399, b+48)
	a = m.M
	e = u
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ah = Fn4459(m, c, H, 16854176, b)
	a = m.M
	e = t
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	ak = Fn4489(m, c, K, 16794356, b+32)
	a = m.M
	e = u
	goto a
}
func Fn2292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, h, e, i, j, k, d, q, r, f, l, n, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = Fn2340(m, l0, 19713196, b+12)
	a = m.M
	if g < 1 {
		c = g
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = Fn2345(m, p)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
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
		if h < 1 {
			c = h
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			k = Fn2340(m, l0, 19718204, b+8)
			a = m.M
			if k < 1 {
				c = k
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				q = *(*int32)(unsafe.Add(a, uint32(d+4)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&16 != 0 {
					*(*int32)(unsafe.Add(a, uint32(l1))) = d
					c = 1
				} else {
					f = 0
					l = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < l {
						c = f
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = n
						if n != 0 {
							c = f
						} else {
							Fn2323(m, d)
							a = m.M
							c = f
						}
					}
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2293(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, J, K, W, L, b, X, o, Y, N, d, w, p, x, y, z int32
	var q, O, h, i, P, Z, r, aa, Q, A, R, S, B, ab, e, ac int32
	var ad, C, ae, c, af, j, ag, s, ah, ai, k, T, D, E, t, U int32
	var F, G, H, u, V, l, n, f, g, I int32
	_, _ = ad, ai
	v = 0
	if l0 == v {
		I = v
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if J != 0 {
		goto h
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return I
i:
	W = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	if W != 0 {
		I = v
		goto c
	}
	L = 0
	b = Fn3334(m, l0, L)
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
h:
	K = *(*int32)(unsafe.Add(a, uint32(J+8)))
	goto i
j:
	X = Fn9555(m, b)
	a = m.M
	o = b + X<<2
k:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if Y == 47 {
		d = o
		goto l
	}
	N = o + -4
	if uint32(b) <= uint32(N) {
		o = N
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	f = L
	g = 0
a:
	Fn2582(m, b)
	a = m.M
	Fn2582(m, g)
	a = m.M
	I = f
	goto c
m:
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p == 0 {
		h = w
		i = p
		goto d
	}
	if p != w {
		h = w
		i = p
		goto d
	}
	x = d + 8
	y = 17088144
n:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	if q == 0 {
		h = z
		i = q
		goto d
	}
	O = 4
	if q == z {
		x = x + O
		y = y + O
		goto n
	}
	h = z
	i = q
d:
	if base.B2i32(h < i)-base.B2i32(i < h) != 0 {
		R = d
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Z = Fn9555(m, b)
	a = m.M
	r = b + Z<<2
o:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if aa == 47 {
		A = r
		goto p
	}
	Q = r + -4
	if uint32(b) <= uint32(Q) {
		r = Q
		goto o
	}
	A = 0
p:
	if A != 0 {
		R = A
		goto f
	}
	f = P
	g = 0
	goto a
f:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	if B == 0 {
		f = S
		g = 0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		T = 0
		D = B
		goto g
	}
	e = Fn2579(m, 16384)
	a = m.M
	if e != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn1228(m, ac)
	a = m.M
	f = -1
	g = 0
	goto a
r:
	f = 0
	g = e
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	if t == 0 {
		l = E
		n = t
		goto e
	}
	if t != E {
		l = E
		n = t
		goto e
	}
	U = 4
	F = D + U
	G = b + U
s:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	if u == 0 {
		l = H
		n = u
		goto e
	}
	V = 4
	if u == H {
		F = F + V
		G = G + V
		goto s
	}
	l = H
	n = u
e:
	f = base.B2i32(base.B2i32(l < n)-base.B2i32(n < l) == 0)
	g = T
	goto a
q:
	C = 4096
	ae = m.G0
	c = ae - 4128
	m.G0 = c
	af = Fn9264(m, c+16, C)
	a = m.M
	if af != 0 {
		goto t
	}
	k = 0
b:
	m.G0 = c + 4128
	if k == 0 {
		goto r
	}
	T = e
	D = e
	goto g
t:
	j = 0
	ag = Fn5822(m, c+16, c+4124, c+12, j, j, 2)
	a = m.M
	if ag != 0 {
		k = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	if s == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint32(ah) < uint32(C)) {
		Fn2578(m, s)
		a = m.M
		k = j
		goto b
	}
	ai = Fn9557(m, e, s, C)
	a = m.M
	Fn2578(m, s)
	a = m.M
	k = e
	goto b
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, i, e, y, h, j, k, l, q, n, r, b, z, A, B, c int32
	var C, D, E, s, F, G, o, f, g, H, t, I, J, K, L, u int32
	var N, v, O, w, d, p int32
	_ = F
	x = m.G0
	i = x - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	j = l1 + 16
	k = y + e
b:
	l = 0
	q = Fn4625(m, j, e, l2, l, 19619296, 1, 2, l, l, i+8)
	a = m.M
	if q != 0 {
		n = q
		r = k
		goto c
	}
	p = -1
d:
	m.G0 = i + 16
	return p
c:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto f
	}
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 19619644 {
		goto g
	}
	s = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17028426
	*(*int32)(unsafe.Add(a, uint32(c))) = 16899927
	F = Fn4454(m, C, 16823403, c)
	a = m.M
	m.G0 = c + 16
	p = -1
	goto d
e:
	h = l1 + 16
	if h == 0 {
		j = h
		k = e
		goto b
	}
	if 2 <= uint32(e+-1) {
		j = h
		k = e
		goto b
	}
	n = h
	r = e
	goto c
f:
	if r == 1 {
		o = 19619644
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = G
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = -1
	H = Fn1964(m, f, 19702160, b)
	a = m.M
	if H != 0 {
		d = g
		goto a
	}
	if o != 0 {
		goto j
	}
	t = 19619644
k:
	I = Fn1964(m, f, 19700160, t)
	a = m.M
	if I != 0 {
		d = g
		goto a
	}
	J = Fn1964(m, f, 19702504, 19619644)
	a = m.M
	if J != 0 {
		d = g
		goto a
	}
	K = Fn1964(m, f, 19701812, 19619644)
	a = m.M
	if K != 0 {
		d = g
		goto a
	}
	L = Fn1964(m, f, 19703684, 19619644)
	a = m.M
	if L != 0 {
		d = g
		goto a
	}
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N != 19646544 {
		d = u
		goto a
	}
	v = l0 + 20
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	Fn2264(m, O)
	a = m.M
	d = u
a:
	p = d
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	s = E
	goto h
j:
	t = o
	goto k
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var u, v, d, e int32
	_, _ = o, s
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	if g != 0 {
		goto d
	}
	Fn2428(m, 19626440)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[59]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i != 0 {
		goto e
	}
	Fn2428(m, 19626400)
	a = m.M
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k == j {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	if n < l {
		goto a
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = c + 1
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if p < c {
		goto b
	}
a:
	Fn2429(m, 17032033, l1, l2)
	a = m.M
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	if r == q {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, t)
	a = m.M
c:
	m.G0 = b + 16
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if v != 0 {
		goto c
	}
	d = 28
	if l0 == d {
		goto g
	}
	e = 48
h:
	*(*int32)(unsafe.Add(a, _consts[66])) = e
	goto c
g:
	e = d
	goto h
}
func Fn2433(m *base.Module, l0 int32) {
	a := m.M
	var y, aV, V, i, W, aW, X, aX, Y, aY, aZ, Z, aa, a0, k, z int32
	var ab, ac, ad, ae, af, v, a1, ag, a2, ah, a3, a4, l, j, f, A int32
	var ai, a5, a6, a7, n, aj, a8, b, g, ak, al, am, an, w, a9, o int32
	var p, ao, ap, aq, ar, as, B, C, q, at, D, au, E, av, F, aw int32
	var c, ax, ay, G, H, ba, e, az, bb, aA, I, aB, h, aC, aD, aE int32
	var aF, x, bc, r, s, aG, aH, aI, aJ, aK, J, K, t, aL, L, N int32
	var aM, aN, O, d, aO, aP, u, P, Q, aQ, aR, R, bd, aS, be, bf int32
	var aT, aU, bg, bh, S, T, U, bi int32
	y = l0 + 14
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aV&1 == 0 {
		goto g
	}
	V = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = i + 176
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	Y = X * aX
	*(*int32)(unsafe.Add(a, uint32(W))) = aW - Y
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aZ = aY & 254
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aZ)
	Z = i + 1600
	aa = 73
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if a0&4 != 0 {
		v = aa
		goto c
	}
	k = X + 3
	z = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto h
	}
	ab = 1
	if 7 < uint32(k) {
		goto i
	}
	ac = ab
j:
	v = ac
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	ag = a1 + 176
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + Y
	ah = l0 + 14
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a4 = a3 | 1
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	l = i + v*12
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A+48))) = j
k:
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = A
l:
	ai = i + 1604
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if l0 != a5 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l0 != a7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	n = *(*int32)(unsafe.Add(a, uint32(i+1608)))
	if 512 < uint32(n) {
		goto a
	}
	aj = n + 3
	a8 = *(*int32)(unsafe.Add(a, uint32(f+aj&-4+196)))
	if j != 0 {
		goto n
	}
	b = 17089152
o:
	if a8 == b {
		goto a
	}
	g = int32(uint32(aj) >> 2)
	if uint32(n) < 5 {
		q = 0
		goto p
	}
	if 16 < uint32(n) {
		goto q
	}
	an = (g + 1) & 14
r:
	w = i + 1588
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = a9 + 3
	p = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto t
	}
	ao = 1
	if 7 < uint32(o) {
		goto u
	}
	ap = ao
v:
	B = ap
d:
	if uint32(w) <= uint32(f+712) {
		goto w
	}
	if an == B {
		w = w + -12
		goto s
	}
w:
	if uint32(p) < uint32(g) {
		goto x
	}
	C = g
y:
	if uint32(g) < uint32(C) {
		goto a
	}
	q = C
p:
	at = g - q
	D = (at + 1) & 7
	if D == 0 {
		F = q
		goto z
	}
	au = D
	E = q<<2 + f + 196
A:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	av = au + -1
	if av != 0 {
		au = av
		E = E + 4
		goto A
	}
	F = q + D
z:
	if uint32(at) < 7 {
		goto a
	}
	aw = g - F + 1
	c = f + F<<2
B:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	ax = aw + -8
	if ax != 0 {
		aw = ax
		c = c + 32
		goto B
	}
a:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = ay
	G = l + 716
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = H
	if H == ay {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	*(*int32)(unsafe.Add(a, uint32(H+48))) = l0
	ba = *(*int32)(unsafe.Add(a, uint32(l+720)))
	u = ba
b:
	P = base.B2i32(u == 32776)
	Q = l0 + 14
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if P == aQ&1 {
		S = Q
		T = P
		U = aQ
		goto e
	}
	aR = Q
	R = P
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aS = bd + 176
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	aT = be * bf
	if R != 0 {
		goto E
	}
	aU = 0 - aT
F:
	bg = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	S = aR
	T = R
	U = bh
e:
	bi = U&254 | T
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bi)
g:
	return
h:
	if 32771 < uint32(k) {
		v = aa
		goto c
	}
	if uint32(k) < 68 {
		goto G
	}
	ad = z
H:
	ae = ad + -1
	af = base.I32_clz(ae)
	v = int32(uint32(ae)>>(uint(29-af)%32))&3 - af<<2 + 121
	goto c
i:
	ac = (z + ab) & 14
	goto j
G:
	ad = (z + 3) & 60
	goto H
n:
	b = j
	goto o
q:
	if uint32(n) < 65 {
		goto I
	}
	ak = g
J:
	al = ak + -1
	am = base.I32_clz(al)
	an = int32(uint32(al)>>(uint(29-am)%32))&3 - am<<2 + 121
	goto r
I:
	ak = (g + 3) & 60
	goto J
t:
	if uint32(o) <= 32771 {
		goto K
	}
	B = 73
	goto d
u:
	ap = (p + ao) & 14
	goto v
K:
	if uint32(o) < 68 {
		goto L
	}
	aq = p
M:
	ar = aq + -1
	as = base.I32_clz(ar)
	B = int32(uint32(ar)>>(uint(29-as)%32))&3 - as<<2 + 121
	goto d
L:
	aq = (p + 3) & 60
	goto M
x:
	C = p + 1
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(l+712))) = l0
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 512 < uint32(e) {
		u = e
		goto b
	}
	az = e + 3
	bb = *(*int32)(unsafe.Add(a, uint32(f+az&-4+196)))
	if bb != l0 {
		goto N
	}
	aA = 0
	I = l0 + 14
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aB&1 != 0 {
		aR = I
		R = aA
		goto D
	}
	S = I
	T = aA
	U = aB
	goto e
N:
	h = int32(uint32(az) >> 2)
	if uint32(e) < 5 {
		t = 0
		goto O
	}
	if 16 < uint32(e) {
		goto P
	}
	aF = (h + 1) & 14
Q:
	x = l + 700
R:
	bc = *(*int32)(unsafe.Add(a, uint32(x+8)))
	r = bc + 3
	s = int32(uint32(r) >> 2)
	if 19 < uint32(r) {
		goto S
	}
	aG = 1
	if 7 < uint32(r) {
		goto T
	}
	aH = aG
U:
	J = aH
f:
	if uint32(x) <= uint32(f+712) {
		goto V
	}
	if aF == J {
		x = x + -12
		goto R
	}
V:
	if uint32(s) < uint32(h) {
		goto W
	}
	K = h
X:
	if uint32(h) < uint32(K) {
		u = e
		goto b
	}
	t = K
O:
	aL = h - t
	L = (aL + 1) & 7
	if L == 0 {
		O = t
		goto Y
	}
	N = t<<2 + f + 196
	aM = L
Z:
	*(*int32)(unsafe.Add(a, uint32(N))) = l0
	aN = aM + -1
	if aN != 0 {
		N = N + 4
		aM = aN
		goto Z
	}
	O = t + L
Y:
	if uint32(aL) < 7 {
		u = e
		goto b
	}
	d = f + O<<2
	aO = h - O + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d+224))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+220))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+216))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+212))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+208))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+204))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+200))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+196))) = l0
	aP = aO + -8
	if aP != 0 {
		d = d + 32
		aO = aP
		goto aa
	}
	u = e
	goto b
P:
	if uint32(e) < 65 {
		goto ab
	}
	aC = h
ac:
	aD = aC + -1
	aE = base.I32_clz(aD)
	aF = int32(uint32(aD)>>(uint(29-aE)%32))&3 - aE<<2 + 121
	goto Q
ab:
	aC = (h + 3) & 60
	goto ac
S:
	if uint32(r) <= 32771 {
		goto ad
	}
	J = 73
	goto f
T:
	aH = (s + aG) & 14
	goto U
ad:
	if uint32(r) < 68 {
		goto ae
	}
	aI = s
af:
	aJ = aI + -1
	aK = base.I32_clz(aJ)
	J = int32(uint32(aJ)>>(uint(29-aK)%32))&3 - aK<<2 + 121
	goto f
ae:
	aI = (s + 3) & 60
	goto af
W:
	K = s + 1
	goto X
E:
	aU = aT
	goto F
}
func Fn2446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, c, d, n, f, o, i, j, p, k, q, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l1 == 0 {
		goto c
	}
	g = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto d
	}
	h = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if e != 0 {
		return 0
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if c|d != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n != l0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
i:
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
k:
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + i
	j = b + 4
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p + i
	if l1 != 0 {
		goto l
	}
	return 1
d:
	h = e
	goto e
a:
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	l = k
	goto a
g:
	f = 0
	if l1 == f {
		l = f
		goto a
	}
	k = f
	goto b
f:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = 19624704
	k = 1
	goto b
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, k, l, n, e, o, g, p, h, q, A, r, B, s, t, u int32
	var b, v, w, x, c, i, C, j, y, d, z int32
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(f)
	if 1 < uint32(l2) {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	e = base.MemorySize(m) * 65536
b:
	if e == -1 {
		goto h
	}
	o = e
i:
	d = o
a:
	*(*int32)(unsafe.Add(a, uint32(l7))) = d
	if d != 0 {
		goto j
	}
	z = 48
k:
	return z
f:
	g = base.MemorySize(m) * 65536
	if 4294967293 < uint32(g+-1) {
		d = f
		goto a
	}
	p = l2 + -1
	h = p + g
	q = base.I32_popcnt(l2)
	if 1 < uint32(q) {
		goto l
	}
	r = h & (0 - l2)
m:
	B = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if s != 0 {
		goto n
	}
	t = 4096
o:
	if s != 0 {
		goto p
	}
	u = -4096
q:
	b = (l1 + (g ^ -1) + r + t) & u
	if b != 0 {
		goto r
	}
	c = base.MemorySize(m) * 65536
c:
	if 4294967293 < uint32(c+-1) {
		d = B
		goto a
	}
	i = p + c
	if 1 < uint32(q) {
		goto s
	}
	j = i & (0 - l2)
t:
	if uint32(c+b) < uint32(j+l1) {
		goto u
	}
	y = j
v:
	d = y
	goto a
g:
	k = 65536
	l = base.I32_div_u_s(l1, k)
	if l1-l*k != 0 {
		goto d
	}
	if l1 <= -1 {
		goto d
	}
	n = base.MemoryGrow(m, l)
	a = m.M
	if n != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	e = -1
	goto b
d:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e = n * 65536
	goto b
h:
	o = 0
	goto i
l:
	A = base.I32_rem_u_s(h, l2)
	r = h - A
	goto m
n:
	t = 65536
	goto o
p:
	u = -65536
	goto q
r:
	v = 65536
	w = base.I32_div_u_s(b, v)
	if b-w*v != 0 {
		goto e
	}
	if b <= -1 {
		goto e
	}
	x = base.MemoryGrow(m, w)
	a = m.M
	if x != -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	c = -1
	goto c
e:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c = x * 65536
	goto c
s:
	C = base.I32_rem_u_s(i, l2)
	j = i - C
	goto t
u:
	y = 0
	goto v
j:
	z = 0
	goto k
}
func Fn2570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, f, l, n, o, p, q, d, r, g, h, i, c, b, s int32
	var j int32
	var t, u, v, w, x, y int64
	_, _, _, _, _ = k, l, q, r, s
	k = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(f)
	if e != 0 {
		l = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	switch l0 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	q = 968
	d = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	r = base.B2i32(d == 1)
	if d == 1 {
		goto i
	}
	g = d
j:
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(g)
	if d == 1 {
		goto b
	}
	h = 19666136
	i = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if i&1 == 0 {
		goto c
	}
	c = i
k:
	if c&2 == 0 {
		goto l
	}
	Fn5157(m, h, 1905, h)
	a = m.M
b:
	return
d:
	f = e
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[69])) = p
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[70])) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[71])) = y
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[72])) = o
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[73])) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[74])) = w
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[75])) = n
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[76])) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[77])) = u
	goto a
i:
	g = 0
	goto j
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
l:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	s = base.B2i32(b == c&255)
	if b == c&255 {
		goto n
	}
	j = b
o:
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(j)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto k
	}
	goto m
n:
	j = 0
	goto o
}
func Fn2588(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, s, i, d, e, j, k, t, u, l, n, o int32
	var p, q, v, w, r int32
	f = l0 + 41380
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	if g == f {
	} else {
		b = g
		for {
			h = b + 8
			c = *(*int32)(unsafe.Add(a, uint32(h)))
			s = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if s <= c {
				l = *(*int32)(unsafe.Add(a, uint32(b)))
				n = 4
				o = b + n
				p = *(*int32)(unsafe.Add(a, uint32(o)))
				*(*int32)(unsafe.Add(a, uint32(l+n))) = p
				*(*int32)(unsafe.Add(a, uint32(p))) = l
				q = 0
				*(*int32)(unsafe.Add(a, uint32(o))) = q
				*(*int32)(unsafe.Add(a, uint32(b))) = q
				v = *(*int32)(unsafe.Add(a, _consts[74]))
				w = *(*int32)(unsafe.Add(a, _consts[72]))
				m.T0[w].(func(*base.Module, int32, int32))(m, v, b)
				a = m.M
			} else {
				i = 1
				*(*int32)(unsafe.Add(a, uint32(h))) = c + i
				d = *(*int32)(unsafe.Add(a, uint32(b+c<<4+16)))
				if d&i == 0 {
					t = *(*int32)(unsafe.Add(a, _consts[74]))
					u = *(*int32)(unsafe.Add(a, _consts[72]))
					m.T0[u].(func(*base.Module, int32, int32))(m, t, d)
					a = m.M
				} else {
					e = d + -1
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
			}
			r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
			if r != f {
				b = r
				continue
			}
			break
			break
		}
	}
	return
}
func Fn2656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, g, h, v, w, i, b, x, j, y, z, k, d, l int32
	var n, A, o, p, q, f, r, s, B, e int32
	_ = A
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u != 19646544 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != -1 {
		s = g
		goto c
	}
d:
	h = Fn2347(m, l1)
	a = m.M
	if h != -1 {
		s = h
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	i = w + 88
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if x == j {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	k = z + 88
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	if d == y {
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
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		e = -1
		goto b
	}
	f = -1
	r = q + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		e = f
		goto b
	}
	Fn2323(m, l1)
	a = m.M
	e = f
b:
	m.G0 = c + 16
	return e
c:
	B = Fn2657(m, l0, l1, s)
	a = m.M
	e = B
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	A = Fn4454(m, j, 17017394, c)
	a = m.M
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
func Fn2690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, y, j, k, z, A, B, l, C, ag, D, n, o, ah, d, ai int32
	var E, F, b, aj, G, ak, H, p, I, J, K, al, e, q, L, r int32
	var s, N, O, P, t, Q, am, R, u, v, an, ao, ap, aq, S, T int32
	var U, V, w, W, ar, X, as, at, f, au, Y, Z, c, av, aa, aw int32
	var ab, x, ac, ad, ae, ax, g, ay, az, af, h, aA, aB, aC int32
	_, _, _, _ = ak, aw, ay, aC
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19634640 {
		goto k
	}
	y = 19634640
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != y {
		goto n
	}
	o = 1
f:
	if o == 0 {
		goto o
	}
k:
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ai != 19646544 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if E != -1 {
		J = E
		goto g
	}
p:
	F = Fn2347(m, l1)
	a = m.M
	if F != -1 {
		J = F
		goto g
	}
	b = Fn4477(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if aj == G {
		goto q
	}
	Fn4456(m, b)
	a = m.M
	e = -1
a:
	m.G0 = d + 16
	return e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19635216 {
		goto r
	}
	L = 19635216
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto s
	}
	s = q
t:
	if s != L {
		goto u
	}
	v = 1
h:
	if v == 0 {
		goto i
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 1 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao != 19635216 {
		goto c
	}
	ap = Fn4594(m, l0)
	a = m.M
	if ap != 0 {
		goto c
	}
	aq = Fn4594(m, l1)
	a = m.M
	if aq == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = l0 + -4
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ar&3
	X = S + 3824
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
c:
	at = m.G0
	f = at - 16
	m.G0 = f
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if au != 19646544 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Y != -1 {
		ad = Y
		goto j
	}
v:
	Z = Fn2347(m, l1)
	a = m.M
	if Z != -1 {
		ad = Z
		goto j
	}
	c = Fn4477(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if av == aa {
		goto w
	}
	Fn4456(m, c)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	return g
d:
	o = n
	goto f
l:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if B < 1 {
		n = A
		goto d
	}
	l = j + 16
	C = B
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag == y {
		goto y
	}
	D = C + -1
	if D == 0 {
		n = A
		goto d
	}
	l = l + 4
	C = D
	goto x
z:
	n = 0
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if z != 0 {
		k = z
		goto m
	}
	goto z
y:
	o = 1
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
A:
	al = Fn2657(m, l0, l1, J)
	a = m.M
	e = al
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	ak = Fn4454(m, G, 17017394, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		e = -1
		goto a
	}
	p = -1
	I = H + p
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		e = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = p
	goto a
i:
	ay = 0
	az = m.G0
	af = 16
	h = az - af
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 16937459
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3121
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4459(m, aA, aB, 16855515, h)
	a = m.M
	m.G0 = h + af
	return -1
e:
	v = u
	goto h
s:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if P < 1 {
		u = O
		goto e
	}
	t = r + 16
	Q = P
B:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == L {
		goto C
	}
	R = Q + -1
	if R == 0 {
		u = O
		goto e
	}
	t = t + 4
	Q = R
	goto B
D:
	u = 0
	goto e
u:
	N = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if N != 0 {
		s = N
		goto t
	}
	goto D
C:
	v = 1
	goto h
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
E:
	ax = Fn2657(m, l0, l1, ad)
	a = m.M
	g = ax
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aw = Fn4454(m, aa, 17017394, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		g = -1
		goto b
	}
	x = -1
	ac = ab + x
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = x
		goto b
	}
	Fn2323(m, c)
	a = m.M
	g = x
	goto b
}
func Fn2694(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, g, h, r, s, t, i, u, D, v, j, k, E, F, w int32
	var b, G, H, I, x, d, y, z, J, l, n, o, A, c, p, e int32
	var B, C, K, L int32
	_, _ = E, I
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19634640 {
		goto d
	}
	q = 19634640
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto e
	}
	h = f
f:
	if h != q {
		goto g
	}
	k = 1
b:
	if k == 0 {
		E = 0
		F = m.G0
		w = 16
		b = F - w
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937459
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3162
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = *(*int32)(unsafe.Add(a, _consts[6]))
		I = Fn4459(m, G, H, 16855515, b)
		a = m.M
		m.G0 = b + w
		return 0
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = 3
	J = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = d + J&y<<(uint(z)%32)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto i
	}
	if n != 19635428 {
		e = l
		B = n
		goto j
	}
i:
	o = l
c:
	A = o + 8
	if uint32(d+y<<(uint(z)%32)) < uint32(A) {
		goto k
	}
	c = A
l:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		o = c
		goto c
	}
	if p == 19635428 {
		o = c
		goto c
	}
	e = c
	B = p
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = 19635428
	C = -1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = x + C
	*(*int32)(unsafe.Add(a, uint32(e+4))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = (e-d)>>3 + 1
	return B
a:
	k = j
	goto b
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if t < 1 {
		j = s
		goto a
	}
	i = g + 16
	u = t
m:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == q {
		goto n
	}
	v = u + -1
	if v == 0 {
		j = s
		goto a
	}
	i = i + 4
	u = v
	goto m
o:
	j = 0
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if r != 0 {
		h = r
		goto f
	}
	goto o
n:
	k = 1
	goto b
h:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, L, 16793901)
	a = m.M
	return K
k:
	c = d
	goto l
}
func Fn2699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, F, e, G, k, l, d, H, n, I, o, g, p, q int32
	var r, J, f, s, t, u, v, w, x, y, z, A, B, h, K, C int32
	var L, D, E, i int32
	_ = I
	c = Fn591(m, l1)
	a = m.M
	if c == 0 {
		return -1
	}
	j = Fn592(m, c)
	a = m.M
	if j == 0 {
		goto c
	}
	b = j
h:
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G != 19646544 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		q = k
		goto d
	}
i:
	l = Fn2347(m, b)
	a = m.M
	if l != -1 {
		q = l
		goto d
	}
	d = Fn4477(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if H == n {
		goto j
	}
	Fn4456(m, d)
	a = m.M
	f = -1
a:
	m.G0 = e + 16
	if f == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		i = u
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		i = u
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return -1
b:
	return i
c:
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
	h = 0
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if C == h {
		D = h
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = L
l:
	if D != 0 {
		goto m
	}
	E = h
n:
	i = E
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	z = Fn592(m, c)
	a = m.M
	if z != 0 {
		b = z
		goto h
	}
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
o:
	J = Fn2657(m, l0, b, q)
	a = m.M
	f = J
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	I = Fn4454(m, n, 17017394, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = -1
		goto a
	}
	g = -1
	p = o + g
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		f = g
		goto a
	}
	Fn2323(m, d)
	a = m.M
	f = g
	goto a
m:
	E = -1
	goto n
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, A, e, f, B, C, D, g, E, ah, F, h, i, G, H, j int32
	var k, I, J, K, l, L, ai, N, n, o, c, O, p, q, P, Q int32
	var R, r, S, aj, T, s, t, U, V, u, v, W, X, Y, w, Z int32
	var ak, aa, x, y, d, ab, ac, ad, ae, z, af, al, ag, am int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 19634640 {
		goto b
	}
	if b == 19635216 {
		goto b
	}
	A = 19634640
	e = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if e != 0 {
		goto k
	}
	f = b
l:
	if f != A {
		goto m
	}
	i = 1
g:
	if i != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = 19635216
	j = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if j != 0 {
		goto n
	}
	k = G
o:
	if k != H {
		goto p
	}
	o = 1
h:
	if o == 0 {
		return 19620436
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19634640 {
		goto a
	}
	if c == 19635216 {
		goto a
	}
	O = 19634640
	p = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if p != 0 {
		goto q
	}
	q = c
r:
	if q != O {
		goto s
	}
	t = 1
i:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = 19635216
	u = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if u != 0 {
		goto t
	}
	v = U
u:
	if v != V {
		goto v
	}
	y = 1
j:
	if y != 0 {
		goto a
	}
	return 19620436
c:
	i = h
	goto g
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if D < 1 {
		h = C
		goto c
	}
	g = e + 16
	E = D
w:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == A {
		goto x
	}
	F = E + -1
	if F == 0 {
		h = C
		goto c
	}
	g = g + 4
	E = F
	goto w
y:
	h = 0
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if B != 0 {
		f = B
		goto l
	}
	goto y
x:
	i = 1
	goto g
d:
	o = n
	goto h
n:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if K < 1 {
		n = J
		goto d
	}
	l = j + 16
	L = K
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai == H {
		goto A
	}
	N = L + -1
	if N == 0 {
		n = J
		goto d
	}
	l = l + 4
	L = N
	goto z
B:
	n = 0
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if I != 0 {
		k = I
		goto o
	}
	goto B
A:
	o = 1
	goto h
a:
	d = Fn2703(m, l0, l1)
	a = m.M
	if d != 0 {
		goto C
	}
	return 0
e:
	t = s
	goto i
q:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if R < 1 {
		s = Q
		goto e
	}
	r = p + 16
	S = R
D:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == O {
		goto E
	}
	T = S + -1
	if T == 0 {
		s = Q
		goto e
	}
	r = r + 4
	S = T
	goto D
F:
	s = 0
	goto e
s:
	P = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if P != 0 {
		q = P
		goto r
	}
	goto F
E:
	t = 1
	goto i
f:
	y = x
	goto j
t:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if Y < 1 {
		x = X
		goto f
	}
	w = u + 16
	Z = Y
G:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == V {
		goto H
	}
	aa = Z + -1
	if aa == 0 {
		x = X
		goto f
	}
	w = w + 4
	Z = aa
	goto G
I:
	x = 0
	goto f
v:
	W = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if W != 0 {
		v = W
		goto u
	}
	goto I
H:
	y = 1
	goto j
C:
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	af = d + -4
	al = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | al&3
	ag = ab + 3824
	am = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	return d
}
func Fn2717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, t, u, v, l, w, N, x, n, o, y, c, g int32
	var p, z, A, B, C, O, P, D, E, Q, R, F, q, r, S, d int32
	var T, G, h, U, V, b, s, W, H, I, X, J, K, L, f int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 19634640 {
		c = e
		goto d
	}
	if e == 19635216 {
		c = e
		goto d
	}
	i = 19634640
	j = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if j != 0 {
		goto f
	}
	k = e
g:
	if k != i {
		goto h
	}
	o = 1
e:
	if o != 0 {
		goto i
	}
	y = 19635216
j:
	c = y
d:
	g = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	z = 1
	A = int32(uint32(p)>>14)&z + base.B2i32(p&24 != g)
	B = 3
	C = A << (uint(B) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	D = (O + P*z + B) & -4
	if p&4 == g {
		q = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Q = *(*int32)(unsafe.Add(a, uint32(E+16)))
	R = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = Q + R
	q = D + F<<2 + (F+3)&-4 + 4
k:
	r = Fn2589(m, q+C)
	a = m.M
	if r != 0 {
		goto l
	}
	S = Fn4493(m)
	a = m.M
	b = S
m:
	if b == 0 {
		f = g
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = s
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	W = Fn2697(m, b, l0)
	a = m.M
	if -1 < W {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		f = s
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		goto b
	}
	f = s
a:
	return f
c:
	o = n
	goto e
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if v < 1 {
		n = u
		goto c
	}
	l = j + 16
	w = v
o:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == i {
		goto p
	}
	x = w + -1
	if x == 0 {
		n = u
		goto c
	}
	l = l + 4
	w = x
	goto o
q:
	n = 0
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if t != 0 {
		k = t
		goto g
	}
	goto q
p:
	o = 1
	goto e
i:
	y = i
	goto j
l:
	if A == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
r:
	d = r + C
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if T&64 == 0 {
		goto s
	}
	Fn4586(m, d)
	a = m.M
s:
	G = q + -8
	if G == 0 {
		goto t
	}
	base.MemoryFill(m, d+8, int32(0), G)
t:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if U != 0 {
		goto u
	}
	if 1073741823 < h {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
v:
	Fn2386(m, d)
	a = m.M
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if V&4 == 0 {
		goto x
	}
	Fn2054(m, d, c)
	a = m.M
x:
	b = d
	goto m
u:
	if 1073741823 < h {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
y:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	goto w
b:
	Fn2323(m, b)
	a = m.M
	f = 0
	goto a
n:
	X = Fn2711(m, b, l1)
	a = m.M
	if X == 0 {
		return b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		f = J
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		f = J
		goto a
	}
	goto b
	goto b
}
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, u, g, v, h, o, p, w, q, x, y, r, i, b, j, s int32
	var t, d, k, l, c, e, z, A, f int32
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n != 19619644 {
		goto g
	}
	h = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	o = h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 19619644 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o >> 31 & 2147483647
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != 19619644 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x>>31 ^ 2147483647
m:
	i = 0
b:
	if !(0 <= i) {
		return -1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if -1 < j {
		goto n
	}
	s = j + l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if -1 < s {
		goto c
	}
	t = b >> 31
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
c:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if -1 < d {
		goto p
	}
	k = d + l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if -1 < k {
		c = k
		goto d
	}
	l = b >> 31
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	c = l
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if -1 < b {
		goto r
	}
	if c < e {
		goto s
	}
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = f
	return 0
e:
	i = r
	goto b
g:
	u = Fn4095(m, n, l4)
	a = m.M
	if u == 0 {
		r = -1
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g == -2147483648 {
		h = -2147483647
		goto h
	}
	if g != 0 {
		o = g
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, v, 16851345)
	a = m.M
	i = -1
	goto b
f:
	r = -1
	goto e
j:
	w = Fn4095(m, p, l2)
	a = m.M
	if w == 0 {
		goto f
	}
	goto k
l:
	y = Fn4095(m, q, l3)
	a = m.M
	if y != 0 {
		goto m
	}
	goto f
n:
	if j < l1 {
		goto c
	}
	t = b>>31 + l1
	goto o
p:
	if d < l1 {
		c = d
		goto d
	}
	l = b>>31 + l1
	goto q
r:
	if e < c {
		goto t
	}
	f = 0
	goto a
s:
	z = base.I32_div_s(e+(c^-1), 0-b)
	f = z + 1
	goto a
t:
	A = base.I32_div_s(c+(e^-1), b)
	f = A + 1
	goto a
}
func Fn2760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, e, u, v, l, n, c, w, i, x, o, p, y, q int32
	var r, z, A, B, s, j, C, d, g, D, E, F, h, f int32
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	e = Fn509(m, l1)
	a = m.M
	if e != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(e+4)))
		if u != 19610276 {
			v = Fn1783(m, e)
			a = m.M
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
			c = v
		} else {
			c = e
		}
	} else {
		c = 0
	}
	if c == 0 {
		f = k
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c+8)))
		if w&3 != 2 {
			y = Fn2752(m, l0, c, b+28, b+24, b+20)
			a = m.M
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
			if y == -1 {
				f = k
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(b)+28))
				*(*int32)(unsafe.Add(a, uint32(b))) = z
				A = *(*int32)(unsafe.Add(a, uint32(b)+24))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
				B = *(*int32)(unsafe.Add(a, uint32(b)+20))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
				s = 17018087
				j = 0
				C = m.G0
				d = C - 16
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d))) = b
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
				g = Fn5126(m, s, j)
				a = m.M
				if g < j {
					h = j
				} else {
					if g != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
						if g != 1 {
							F = Fn5128(m, d+8, d+4, 0, g)
							a = m.M
							h = F
						} else {
							E = Fn5127(m, d+8, d+4)
							a = m.M
							h = E
						}
					} else {
						h = 19619644
					}
				}
				m.G0 = d + 16
				f = h
			}
		} else {
			i = 0
			x = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4467(m, x, 16885273)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < o {
				f = i
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = p
				if p != 0 {
					f = i
				} else {
					Fn2323(m, c)
					a = m.M
					f = i
				}
			}
		}
	}
	m.G0 = b + 32
	return f
}
func Fn2795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, o, p, e, f, q, r, g, b, s, t, u, v, h, i int32
	var w, j, c, k, l int32
	_, _ = q, u
	d = 4
	n = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if o&d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 1 {
		goto e
	}
d:
	if l2 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, l2)
	a = m.M
a:
	q = 0
	r = m.G0
	g = 16
	b = r - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 123
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4459(m, s, t, 16855515, b)
	a = m.M
	m.G0 = b + g
	return -1
e:
	if l1 < 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < v {
		goto g
	}
f:
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto b
	}
	Fn2323(m, l2)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4467(m, w, 16906149)
	a = m.M
	return -1
g:
	j = l0 + l1<<2 + 16
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l2
	if c == 0 {
		goto c
	}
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
	return 0
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, F, b, as, j, at, k, au, G, l, av, v, c, H, I, J int32
	var K, w, L, N, O, x, P, Q, aw, f, n, R, y, d, z, g int32
	var S, T, U, V, o, p, W, X, ax, Y, Z, q, ay, r, aa, h int32
	var ab, ac, ad, A, e, B, i, ae, af, ag, ah, s, t, ai, aj, az int32
	var aA, ak, aB, C, aC, aD, al, aE, aF, aG, u, am, D, an, ao, aH int32
	var aI, ap, aJ, aq, E int32
	if l1 == 0 {
		goto a
	}
	ar = Fn9540(m, l0)
	a = m.M
	F = Fn9531(m, l0, 46, ar+1)
	a = m.M
	if F != 0 {
		goto i
	}
	b = l0
j:
	if b&3 == 0 {
		c = b
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto k
	}
	n = b - b
l:
	if n != 0 {
		goto m
	}
	Y = 0
n:
	if Y != 0 {
		goto a
	}
	Z = 40
	q = l1 + n
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay != Z {
		goto a
	}
	r = 0
	aa = Z
o:
	h = q + r
	ab = aa & 255
	switch ab {
	case 0:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto d
	case 10:
		goto p
	default:
	}
	if ab != 41 {
		goto d
	}
	ac = 17038668
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad != 0 {
		goto q
	}
	ai = ac
	aj = 0
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj-az != 0 {
		goto d
	}
	if h != -6 {
		goto s
	}
a:
	am = 19619644
	D = l2&-65 + -4
	if 36 < uint32(D) {
		E = am
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(73015558161))>>(uint(base.I64_extend_i32_u(D))%64)))&1 == 0 {
		E = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[80])))
	ao = Fn9540(m, an)
	a = m.M
	if -1 < ao {
		goto t
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aI, 16876201)
	a = m.M
	aq = aH
u:
	return aq
e:
	return E
i:
	b = F + 1
	goto j
c:
	n = f - b
	goto l
b:
	H = c + -5
	I = c + -4
v:
	J = 4
	K = H + J
	w = I + J
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = w
		goto v
	}
	O = K
	x = w
w:
	P = 1
	Q = O + P
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw != 0 {
		O = Q
		x = x + P
		goto w
	}
	f = Q
	goto c
k:
	j = b + 1
	if j&3 == 0 {
		c = j
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at == 0 {
		f = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		c = k
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if au == 0 {
		f = k
		goto c
	}
	G = 3
	l = b + G
	if l&G == 0 {
		c = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av == 0 {
		f = l
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		f = v
		goto c
	}
	c = v
	goto b
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto x
	}
	W = b
	X = 0
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = X - ax
	goto n
x:
	y = l1 + 1
	d = b
	z = n + -1
	g = R
z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g&255 != S {
		o = d
		p = g
		goto f
	}
	if S == 0 {
		o = d
		p = g
		goto f
	}
	if z == 0 {
		o = d
		p = g
		goto f
	}
	T = 1
	U = d + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V != 0 {
		y = y + T
		d = U
		z = z + -1
		g = V
		goto z
	}
	o = U
	p = 0
f:
	W = o
	X = p & 255
	goto y
s:
	C = r + 1
	if -1 < C {
		goto A
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aD, 16884045)
	a = m.M
	u = aC
g:
	E = u
	goto e
d:
	ak = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak))))
	r = r + ak
	aa = aB
	goto o
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if aA == 10 {
		goto a
	}
	goto d
q:
	A = h + 1
	e = ac
	B = 5
	i = ad
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i&255 != ae {
		s = e
		t = i
		goto h
	}
	if ae == 0 {
		s = e
		t = i
		goto h
	}
	if B == 0 {
		s = e
		t = i
		goto h
	}
	af = 1
	ag = e + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != 0 {
		A = A + af
		e = ag
		B = B + -1
		i = ah
		goto B
	}
	s = ag
	t = 0
h:
	ai = s
	aj = t & 255
	goto r
A:
	if q != 0 {
		al = 0
		aE = Fn3308(m, q, C, 1, al, al)
		a = m.M
		u = aE
		goto g
	}
	if C == 0 {
		u = 19697544
		goto g
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aG, 16884097)
	a = m.M
	u = aF
	goto g
t:
	ap = 0
	aJ = Fn3308(m, an, ao, 1, ap, ap)
	a = m.M
	aq = aJ
	goto u
}
func Fn2870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, B, i, e, p, b, c, C, D, f, q, j, E, F, G, H int32
	var I, d, J, K, L, N, k, r, s, t, O, l, u, P, v, Q int32
	var n, g, w, R, x, S, y, h, z, T, A int32
	_ = H
	o = 4
	B = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	i = B & -2
	e = *(*int32)(unsafe.Add(a, uint32(i+o)))
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	b = *(*int32)(unsafe.Add(a, uint32(e+192)))
	c = p + (b^int32(uint32(l0)>>3))&4095*12
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if C != b {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	if D != l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	if f != 0 {
		goto i
	}
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = O & -2
	if l != 0 {
		goto j
	}
	return 0
c:
	if b != 0 {
		d = b
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e+206))))
	if 999 < uint32(E) {
		d = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if F != 19646544 {
		d = b
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 100 < G {
		d = b
		goto b
	}
	H = Fn2851(m, p, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+192)))
	d = I
b:
	J = Fn2871(m, e, l0, l1)
	a = m.M
	if -1 < J {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(q < 1073741824) {
		j = f | 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	j = f
	goto d
k:
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K != 19646544 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 100 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = N & -2
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = l0
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
a:
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u+86))))
	if P&2 != 0 {
		return 1
	}
	v = *(*int32)(unsafe.Add(a, uint32(u+136)))
	if v == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	n = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l, i, Q)
	a = m.M
	if n != 0 {
		goto m
	}
	return -1
f:
	y = l1 + 4
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if h&z != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	A = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	return 1
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if g&w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	x = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(1073741823 < S) | n
	goto f
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, c, I, J, g, p, j, K, L, N, O, P, d, Q int32
	var R, S, T, k, q, r, s, t, u, U, V, W, v, w, X, l int32
	var x, Y, n, h, y, Z, z, A, B, aa, ab, C, ac, D, ad, E int32
	var ae, F, i, G, H, af, e int32
	_, _ = O, U
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	b = *(*int32)(unsafe.Add(a, uint32(f+192)))
	c = o + (b^int32(uint32(l1)>>3))&4095*12
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	if I != b {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	if J != l1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	if g != 0 {
		goto i
	}
	j = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
g:
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u != t {
		goto j
	}
	if l3 == 0 {
		e = -1
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, W, V, l1)
	a = m.M
	return -1
e:
	if b != 0 {
		d = b
		goto c
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+206))))
	if 999 < uint32(K) {
		d = b
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L != 19646544 {
		d = b
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < N {
		d = b
		goto c
	}
	O = Fn2851(m, o, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f+192)))
	d = P
c:
	Q = Fn2871(m, f, l1, l2)
	a = m.M
	if -1 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(p < 1073741824) {
		j = g | 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	j = g
	goto f
k:
	if d == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 19646544 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < S {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = T & -2
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	goto g
a:
	return e
j:
	v = u & -2
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w+86))))
	if X&2 != 0 {
		e = t
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(w+136)))
	if x == l {
		e = l
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, l0, Y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	if h&y != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	if n != 0 {
		goto m
	}
	A = -1
	if l3 != 0 {
		e = A
		goto a
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if C == B {
		D = B
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ac
n:
	ad = Fn4470(m, D, aa)
	a = m.M
	if ad == 0 {
		e = A
		goto a
	}
	E = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	F = ae + 88
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if i == E {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	return -1
m:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(1073741823 < af) | n
	e = l
	goto a
}
func Fn2906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, d, q, h, i, e, j, k, r, f, s, l, t, u int32
	var v, w, b, n, g int32
	_ = w
	o = m.G0
	c = o - 16
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if p&2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if q == l1 {
		b = d
		goto b
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i < 2 {
		goto a
	}
	e = h + 20
	j = i + -1
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if r&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(k+448)))
	if f == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if s == l1 {
		b = f
		goto b
	}
c:
	l = j + -1
	if l != 0 {
		e = e + 4
		j = l
		goto f
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = Fn4454(m, v, 16899538, c)
	a = m.M
	g = u
d:
	m.G0 = c + 16
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	g = b
	goto d
}
func Fn2938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, g, k, u, l, n, o, c, h, v, f int32
	var w, i, j, p, q, x, y int32
	_ = y
	r = m.G0
	b = r - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	if s != 0 {
		goto c
	}
	l = b + 16
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == n {
		goto a
	}
	c = o
	h = b + 16
e:
	if uint32(c) <= 19639200 {
		j = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = c
f:
	w = *(*int32)(unsafe.Add(a, uint32(f+-24)))
	if w != v {
		j = f
		goto b
	}
	i = f + -28
	if 19639200 < uint32(i) {
		f = i
		goto f
	}
	j = i
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	p = h + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		c = q
		h = p
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	y = Fn2995(m, l0, l1, b+8)
	a = m.M
a:
	m.G0 = b + 64
	return
c:
	d = b + 16
	e = 19639200
g:
	t = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if t != l1 {
		g = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	g = d + 4
h:
	k = e + 28
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u != 0 {
		d = g
		e = k
		goto g
	}
	l = g
	goto d
}
func Fn2940(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, u, e, d, f, g, v, h, i, j, k, b, l, n int32
	var o, c, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if r == 0 {
	} else {
		Fn2854(m, l0)
		a = m.M
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if s&2 == 0 {
		i = l0 + 132
	} else {
		t = *(*int32)(unsafe.Add(a, _consts[17]))
		u = *(*int32)(unsafe.Add(a, uint32(l0+180)))
		e = u + -1
		d = t + e*28
		f = d + 91548
		if 10 < uint32(e) {
			g = f
		} else {
			g = d + 97240
		}
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
		if v == l0 {
			h = f
		} else {
			h = g
		}
		i = h + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
	} else {
		Fn1976(m, j)
		a = m.M
	}
	k = l0 + 448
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
	o = l0 + 172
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
	return 0
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, B, e, f, C, r, j, s, t, k, D, c, u, E, F, v int32
	var G, l, g, H, b, h, I, n, w, J, K, L, x, y, o, z int32
	var N, O, d, p, i, P, A int32
	_, _, _, _ = J, K, N, O
	q = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	j = Fn2874(m, C, l0, e+12, r)
	a = m.M
	if j < q {
		p = q
		goto b
	}
	if j != 0 {
		goto e
	}
	s = 4
f:
	t = l1 + s
	if j != 0 {
		goto g
	}
	k = l2 + 2147483647
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = D & -2
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if E&8 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(c+F)))
	if v != 0 {
		goto j
	}
i:
	G = Fn889(m, f, c, t, k&2147483647, 0)
	a = m.M
	p = G
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	A = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	m.G0 = e + 16
	return p
e:
	s = 0
	goto f
g:
	k = l2
	goto h
j:
	l = 0
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, k, l)
	a = m.M
	H = m.G0
	b = H - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != 0 {
		d = 0
		goto a
	}
l:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	J = Fn4459(m, f, w, 16854222, b+16)
	a = m.M
	d = n
a:
	m.G0 = b + 64
	p = d
	goto b
k:
	if h == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 0 {
		d = g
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
	Fn2323(m, g)
	a = m.M
d:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	N = Fn4489(m, f, z, 16794399, b+48)
	a = m.M
	d = o
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	K = Fn4459(m, f, w, 16854176, b)
	a = m.M
	d = n
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	O = Fn4489(m, f, z, 16794356, b+32)
	a = m.M
	d = o
	goto a
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, e, E, q, F, c, k, G, r, H, s, t, u, v, l, w int32
	var I, J, x, K, n, f, L, b, g, N, o, y, O, P, Q, z int32
	var A, p, B, R, S, d, h, i, T, C, j int32
	_, _, _, _ = O, P, R, S
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	q = Fn2874(m, E, l1, e+12, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = F & -2
	if c != 0 {
		goto d
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == k {
		s = k
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
e:
	if s != 0 {
		goto f
	}
	t = 19620436
g:
	j = t
b:
	m.G0 = e + 16
	return j
d:
	if q != 0 {
		goto h
	}
	u = 4
i:
	v = l2 + u
	if q != 0 {
		goto j
	}
	l = l3 + 2147483647
k:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if I&8 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+28)))
	x = *(*int32)(unsafe.Add(a, uint32(c+J)))
	if x != 0 {
		goto m
	}
l:
	K = Fn889(m, l0, c, v, l&3, 0)
	a = m.M
	h = K
n:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i&1 != 0 {
		j = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	C = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		j = h
		goto b
	}
	Fn2323(m, i)
	a = m.M
	j = h
	goto b
f:
	t = k
	goto g
h:
	u = 0
	goto i
j:
	l = l3
	goto k
m:
	n = 0
	f = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, v, l, n)
	a = m.M
	L = m.G0
	b = L - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if f != 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if N != 0 {
		d = 0
		goto a
	}
p:
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	O = Fn4459(m, l0, y, 16854222, b+16)
	a = m.M
	d = o
a:
	m.G0 = b + 64
	h = d
	goto n
o:
	if g == 0 {
		d = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if Q == 0 {
		d = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	R = Fn4489(m, l0, B, 16794399, b+48)
	a = m.M
	d = p
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	P = Fn4459(m, l0, y, 16854176, b)
	a = m.M
	d = o
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	S = Fn4489(m, l0, B, 16794356, b+32)
	a = m.M
	d = p
	goto a
}
func Fn3119(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, h, j, f, b, l, n, A, o, p, B, q, C, i, c, r int32
	var D, k, s, t, E, F, G, H, u, I, J, K, g, v, w, d int32
	var x, y, e int32
	_ = K
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	j = -1
	f = Fn2970(m, 19701716, h+12, 1)
	a = m.M
	if f == 0 {
		e = j
		goto a
	}
	b = Fn509(m, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	if b == 0 {
		e = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if A&3 != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, B, 16984429)
	a = m.M
	e = j
a:
	m.G0 = h + 16
	return e
g:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	C = m.G0
	i = C - 16
	m.G0 = i
	c = Fn509(m, b)
	a = m.M
	if c != 0 {
		goto h
	}
	d = -1
c:
	m.G0 = i + 16
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		e = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		e = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = d
	goto a
h:
	r = Fn1792(m, c)
	a = m.M
	if r != -1 {
		g = r
		goto f
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if s == D {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn4470(m, t, F)
	a = m.M
	if G == E {
		goto b
	}
	Fn4460(m, k)
	a = m.M
	if q != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if H&3 == 2 {
		goto j
	}
	u = 2147483647
k:
	g = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		d = g
		goto c
	}
	Fn2323(m, c)
	a = m.M
	d = g
	goto c
b:
	g = -1
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = Fn4459(m, k, q, 16846570, i)
	a = m.M
	goto b
j:
	u = -2147483648
	goto k
}
func Fn3190(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	Fn2068(m, l0)
	a = m.M
	return 0
}
func Fn3200(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	Fn2068(m, l0)
	a = m.M
	return 0
}
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, j, d, k, e, c, l, n, o, f, p, g, q, r, D, E int32
	var s, t, b, u, F, v, w, x, y, z, h, A, G, B, H, i int32
	C = m.G0
	j = 16
	d = C - j
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = l1 + j
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if k == 1 {
		o = e
		goto d
	}
a:
	c = 0
	l = 1
	n = Fn4625(m, e, k, l2, c, 19645204, l, l, c, c, d+12)
	a = m.M
	if n == c {
		i = c
		goto b
	}
	o = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&4 == p {
		t = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	D = *(*int32)(unsafe.Add(a, uint32(r+16)))
	E = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = D + E
	t = q + s<<2 + (s+3)&-4 + 4
e:
	b = Fn4589(m, t, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
f:
	Fn2386(m, b)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if F&4 == 0 {
		goto c
	}
	Fn2054(m, b, l0)
	a = m.M
c:
	if b != 0 {
		goto g
	}
	i = 0
b:
	m.G0 = d + 16
	return i
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
h:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | G&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	B = w + 3824
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	i = b
	goto b
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, j, d, k, e, c, l, n, o, f, p, g, q, r, D, E int32
	var s, t, b, u, F, v, w, x, y, z, h, A, G, B, H, i int32
	C = m.G0
	j = 16
	d = C - j
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = l1 + j
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if k == 1 {
		o = e
		goto d
	}
a:
	c = 0
	l = 1
	n = Fn4625(m, e, k, l2, c, 19645404, l, l, c, c, d+12)
	a = m.M
	if n == c {
		i = c
		goto b
	}
	o = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&4 == p {
		t = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	D = *(*int32)(unsafe.Add(a, uint32(r+16)))
	E = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = D + E
	t = q + s<<2 + (s+3)&-4 + 4
e:
	b = Fn4589(m, t, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
f:
	Fn2386(m, b)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if F&4 == 0 {
		goto c
	}
	Fn2054(m, b, l0)
	a = m.M
c:
	if b != 0 {
		goto g
	}
	i = 0
b:
	m.G0 = d + 16
	return i
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
h:
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | G&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	B = w + 3824
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	i = b
	goto b
}
func Fn3295(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, f, g, h, e, i, r, j, k, l, c, n, o, p, b int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch q {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = l0
	}
a:
	return b
b:
	Fn2323(m, l0)
	a = m.M
	b = p
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e&28 == 4 {
		goto e
	}
	return l0
c:
	d = 19697544
	if l0 == d {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		b = d
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = 19697544
	if g == 0 {
		p = h
		goto b
	}
	b = h
	goto a
e:
	if e&32 == 0 {
		goto f
	}
	if e&64 != 0 {
		goto g
	}
	i = 28
h:
	j = l0 + i
i:
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	l = k & 255
	if k < 0 {
		goto j
	}
	c = l*24 + 19724404
k:
	if l0 == c {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		b = c
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o != 0 {
		b = c
		goto a
	}
	p = c
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	j = r
	goto i
g:
	i = 20
	goto h
j:
	c = l<<5 + 19723380
	goto k
}
func Fn3320(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, K, L, q, g, N, O, P, d, r, s, t, u, v, e int32
	var w, l, x, y, z, n, h, i, j, k, f, Q, R, S, b, T int32
	var A, B, U, V, o, W, X, Y, Z, c, C, D, aa, E, p, F int32
	var ab, G, H int32
	_, _ = K, P
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		K = 0
		L = m.G0
		q = 16
		g = L - q
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g))) = 16937790
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2441
		N = *(*int32)(unsafe.Add(a, _consts[5]))
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		P = Fn4459(m, N, O, 16855515, g)
		a = m.M
		m.G0 = g + q
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&64 != 0 {
		e = 127
		goto c
	}
	s = 2
	t = int32(uint32(r)>>(uint(s)%32)) & 7
	if t == s {
		goto d
	}
	u = 1114111
e:
	if t == 1 {
		goto f
	}
	v = u
g:
	e = v
c:
	if d != 0 {
		goto h
	}
	c = 19697544
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	u = 65535
	goto e
f:
	v = 255
	goto g
i:
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C&32 == 0 {
		goto j
	}
	if C&64 != 0 {
		goto k
	}
	D = 28
l:
	E = c + D
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto n
	}
	if p&64 != 0 {
		goto o
	}
	F = 28
p:
	G = l0 + F
q:
	H = int32(uint32(p)>>2) & 7 * d
	if H == 0 {
		goto r
	}
	base.MemoryCopy(m, E, G, H)
r:
	return c
h:
	if 128 <= uint32(e) {
		goto s
	}
	w = 1
	h = 20
	i = w
	j = 0
	k = 64
	f = w
b:
	if -1 < d {
		goto t
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, R, 16782917)
	a = m.M
	c = Q
	goto a
u:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Z, 16782867)
	a = m.M
	c = Y
	goto a
s:
	l = 28
	if !(256 <= uint32(e)) {
		x = 1
		y = 0
		h = l
		i = x
		j = y
		k = y
		f = x
		goto b
	}
	if !(65536 <= uint32(e)) {
		z = 0
		h = l
		i = z
		j = 1
		k = z
		f = 2
		goto b
	}
	if 1114112 <= uint32(e) {
		goto u
	}
	n = 0
	h = l
	i = n
	j = n
	k = n
	f = 4
	goto b
t:
	if !(uint32(d) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		S = Fn4493(m)
		a = m.M
		c = S
		goto a
	}
	b = Fn2589(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		T = Fn4493(m)
		a = m.M
		c = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = A + 1
v:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	B = b + 16
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U&-256 | f<<2 | k | 32
	if !(127 < uint32(e)) {
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+d))) = uint8(V)
		c = b
		goto a
	}
	o = b + 28
	if i != 0 {
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(o+d))) = uint8(W)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		X = 0
		*(*uint16)(unsafe.Add(a, uint32(o+d<<1))) = uint16(X)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+d<<2))) = 0
	c = b
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	E = aa
	goto m
k:
	D = 20
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = ab
	goto q
o:
	F = 20
	goto p
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aa, c, ab, l, ac, ad, ae, d, af, ag, ah, x, ai, y, h int32
	var z, A, B, C, aj, D, E, ak, F, G, al, q, am, an, r, H int32
	var i, I, J, K, L, ao, N, O, ap, P, Q, aq, s, ar, as, t int32
	var at, u, au, b, R, av, S, aw, T, ax, n, o, ay, az, j, aA int32
	var U, p, V, W, f, aB, X, Y, v, w, Z, k, g int32
	_, _, _ = ai, aA, aB
	e = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ab = Fn4626(m, 16787775, l2, 1, 3)
	a = m.M
	if ab == 0 {
		g = e
		goto a
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&16 != 0 {
		goto o
	}
	ae = m.G0
	d = ae - 16
	m.G0 = d
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 19619644 {
		goto p
	}
	x = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16787775
	ai = Fn4454(m, af, 16823403, d)
	a = m.M
	m.G0 = d + 16
	g = e
a:
	m.G0 = c + 16
	return g
o:
	y = 2147483647
	if l2 < 2 {
		u = y
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = c + 12
	if h == 19619644 {
		q = 1
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if B != 19610276 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(C) {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj * (D - C&3)
	r = D
g:
	if r == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		u = y
		goto e
	}
	H = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	I = c + H
	if i == 19619644 {
		s = 1
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if K != 19610276 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(L) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao * (N - L&3)
	t = N
i:
	if t == 0 {
		g = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = at
e:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn3425(m, l0, l, au, u)
	a = m.M
	if b != -1 {
		goto r
	}
	R = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	S = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if S == R {
		T = R
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aw
s:
	if T != 0 {
		g = e
		goto a
	}
r:
	if 1029 < uint32(b+5) {
		goto t
	}
	k = b<<4 + 19674560
b:
	g = k
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	x = ah
	goto q
j:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4466(m, A, an, 16920040)
	a = m.M
	r = am
	goto g
c:
	r = q
	goto g
f:
	E = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if E == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if ak == 0 {
		goto j
	}
	F = Fn507(m, h, 0)
	a = m.M
	if F != -1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if G == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if al != 0 {
		q = 0
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	q = 1
	goto c
l:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4466(m, J, as, 16920040)
	a = m.M
	t = ar
	goto i
d:
	t = s
	goto i
h:
	O = *(*int32)(unsafe.Add(a, uint32(K+48)))
	if O == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O+132)))
	if ap == 0 {
		goto l
	}
	P = Fn507(m, i, 0)
	a = m.M
	if P != -1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if Q == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aq != 0 {
		s = 0
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(I))) = P
	s = 1
	goto d
t:
	if 2147483646 < uint32(b+1073741823) {
		goto u
	}
	ax = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if o == ax {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = az + -1
	Fn2386(m, o)
	a = m.M
	p = o
w:
	V = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ V - V
	W = 8
	*(*int32)(unsafe.Add(a, uint32(p+W))) = int32(uint32(b)>>30)&2 | W
	k = p
	goto b
u:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	aB = Fn4493(m)
	a = m.M
	k = 0
	goto b
v:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aA = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = U + 1
y:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto w
x:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = Y + 1
z:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	v = f + 12
	w = b ^ X - X
A:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & 1073741823
	Z = int32(uint32(w) >> 30)
	if Z != 0 {
		v = v + 4
		w = Z
		goto A
	}
	k = f
	goto b
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ab, c, ac, l, ad, ae, af, d, ag, ah, ai, y, aj, z, h int32
	var A, B, C, D, ak, E, F, al, G, H, am, q, an, ao, r, I int32
	var i, J, K, L, N, ap, O, P, aq, Q, R, ar, s, as, at, t int32
	var au, u, av, v, S, aw, T, ax, U, b, ay, n, o, az, aA, j int32
	var aB, V, p, W, X, f, aC, Y, Z, w, x, aa, k, g int32
	_, _, _ = aj, aB, aC
	e = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ac = Fn4626(m, 16921543, l2, 1, 3)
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
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 19619644 {
		goto p
	}
	y = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16921543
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
	B = *(*int32)(unsafe.Add(a, _consts[5]))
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
	K = *(*int32)(unsafe.Add(a, _consts[5]))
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
	if -1 < v {
		goto r
	}
	S = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if T == S {
		U = S
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = ax
s:
	if U != 0 {
		g = e
		goto a
	}
r:
	b = v | v>>31
	if 1029 < uint32(b+5) {
		goto t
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
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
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
	at = *(*int32)(unsafe.Add(a, _consts[2]))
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
t:
	if 2147483646 < uint32(b+1073741823) {
		goto u
	}
	ay = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if o == ay {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = aA + -1
	Fn2386(m, o)
	a = m.M
	p = o
w:
	W = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ W - W
	X = 8
	*(*int32)(unsafe.Add(a, uint32(p+X))) = int32(uint32(b)>>30)&2 | X
	k = p
	goto b
u:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	aC = Fn4493(m)
	a = m.M
	k = 0
	goto b
v:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aB = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = V + 1
y:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto w
x:
	Y = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = Z + 1
z:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Y - Y
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	aa = int32(uint32(x) >> 30)
	if aa != 0 {
		w = w + 4
		x = aa
		goto A
	}
	k = f
	goto b
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, ah, b, ai, aj, ak, j, al, u, v, w, x, am, o int32
	var p, y, an, k, z, A, ao, B, l, C, D, E, ap, F, aq, G int32
	var q, H, c, ar, I, n, J, as, at, au, av, aw, ax, ay, az, e int32
	var r, K, aA, aB, aC, L, aD, aE, aF, N, aG, O, aH, f, s, P int32
	var Q, R, aI, S, T, U, V, W, X, Y, g, Z, aa, aJ, ab, t int32
	var ac, aK, ad, ae, h, aL, aM, i int32
	_ = aw
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	if uint32(l2+-1) < 2 {
		goto e
	}
	ag = Fn4626(m, 16784488, l2, 1, 2)
	a = m.M
	if ag != 0 {
		goto e
	}
	i = 0
a:
	m.G0 = d + 16
	return i
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, ah)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	B = -1
n:
	l = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if l != -1 {
		q = l
		goto i
	}
l:
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if F == E {
		G = E
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aq
o:
	if G == 0 {
		goto p
	}
	i = 0
	goto a
i:
	if l2 < 2 {
		goto j
	}
	H = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ar = m.G0
	I = 16
	n = ar - I
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(c+H)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if as&I != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = Fn4454(m, av, 16830940, n)
	a = m.M
	s = au
k:
	m.G0 = n + 16
	if s != 0 {
		goto j
	}
	i = 0
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&1 == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ak, 16928100)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		al = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = al * (1 - j&3)
		goto g
	}
	u = 3
	v = int32(uint32(j) >> (uint(u) % 32))
	w = j & u
	x = v<<2 + b
	am = *(*int32)(unsafe.Add(a, uint32(x+8)))
	o = am
	p = x + 4
	y = v + -1
r:
	if 3 < uint32(o) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	k = an | o<<30
	z = y + -1
	if 0 < z {
		o = k
		p = p + -4
		y = z
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - w)
	goto g
d:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ao, 16800745)
	a = m.M
	goto f
s:
	if uint32(w) < 2 {
		goto d
	}
	A = -2147483648
	if k == A {
		B = A
		goto n
	}
	goto d
p:
	q = -1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < q {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 19646544 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R <= 1073741823 {
		goto v
	}
	h = l0
b:
	i = h
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ax != 1 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, az, 16876140)
		a = m.M
		s = ay
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if r == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	N = 28
A:
	O = c + N
B:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	f = aH
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	s = 1
	goto k
x:
	if r == 0 {
		goto C
	}
	if e&64 != 0 {
		goto D
	}
	L = 28
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	f = aD
	goto c
w:
	if r == 0 {
		goto F
	}
	if e&64 != 0 {
		goto G
	}
	K = 28
H:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	f = aA
	goto c
F:
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	f = aC
	goto c
G:
	K = 20
	goto H
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	f = aF
	goto c
D:
	L = 20
	goto E
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = aG
	goto B
z:
	N = 20
	goto A
t:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = Fn3540(m, l0, 0, q-P, aL)
	a = m.M
	i = aM
	goto a
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aI&16 != 0 {
		goto I
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	h = l0
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T&64 != 0 {
		Y = 127
		goto J
	}
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 7
	if V == U {
		goto K
	}
	W = 1114111
L:
	if V == 1 {
		goto M
	}
	X = W
N:
	Y = X
J:
	g = Fn3297(m, S, Y)
	a = m.M
	if g != 0 {
		goto O
	}
	h = 0
	goto b
K:
	W = 65535
	goto L
M:
	X = 255
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Z&32 == 0 {
		goto P
	}
	if Z&64 != 0 {
		goto Q
	}
	aa = 28
R:
	ab = g + aa
S:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto T
	}
	if t&64 != 0 {
		goto U
	}
	ac = 28
V:
	ad = l0 + ac
W:
	ae = int32(uint32(t)>>2) & 7 * S
	if ae == 0 {
		goto X
	}
	base.MemoryCopy(m, ab, ad, ae)
X:
	h = g
	goto b
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ab = aJ
	goto S
Q:
	aa = 20
	goto R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aK
	goto W
U:
	ac = 20
	goto V
}
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ac, c, ad, l, ae, af, ag, d, ah, ai, aj, y, ak, z, h int32
	var A, B, C, D, al, E, F, am, G, H, an, q, ao, ap, r, I int32
	var i, J, K, L, N, aq, O, P, ar, Q, R, as, s, at, au, t int32
	var av, u, aw, S, v, T, ax, U, ay, V, b, az, n, o, aA, aB int32
	var j, aC, W, p, X, Y, f, aD, Z, aa, w, x, ab, k, g int32
	_, _, _ = ak, aC, aD
	e = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ad = Fn4626(m, 16921542, l2, 1, 3)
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
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 19619644 {
		goto p
	}
	y = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16921542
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
	B = *(*int32)(unsafe.Add(a, _consts[5]))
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
	K = *(*int32)(unsafe.Add(a, _consts[5]))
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
	if S < v {
		goto r
	}
	T = 0
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if U == T {
		V = T
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = ay
s:
	if V != 0 {
		g = e
		goto a
	}
r:
	b = v | v>>31
	if 1029 < uint32(b+5) {
		goto t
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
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
	au = *(*int32)(unsafe.Add(a, _consts[2]))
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
t:
	if 2147483646 < uint32(b+1073741823) {
		goto u
	}
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if o == az {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = aB + -1
	Fn2386(m, o)
	a = m.M
	p = o
w:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(p+Y))) = int32(uint32(b)>>30)&2 | Y
	k = p
	goto b
u:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	aD = Fn4493(m)
	a = m.M
	k = 0
	goto b
v:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		aC = Fn4493(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	W = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = W + 1
y:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto w
x:
	Z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	aa = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aa + 1
z:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Z - Z
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	ab = int32(uint32(x) >> 30)
	if ab != 0 {
		w = w + 4
		x = ab
		goto A
	}
	k = f
	goto b
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, ah, b, ai, aj, ak, j, al, u, v, w, x, am, o int32
	var p, y, an, k, z, A, ao, B, l, C, D, E, ap, F, aq, G int32
	var q, H, c, ar, I, n, J, as, at, au, av, aw, ax, ay, az, e int32
	var r, K, aA, aB, aC, L, aD, aE, aF, N, aG, O, aH, f, s, P int32
	var Q, R, aI, S, T, U, V, W, X, Y, g, Z, aa, aJ, ab, t int32
	var ac, aK, ad, ae, h, aL, aM, i int32
	_ = aw
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	if uint32(l2+-1) < 2 {
		goto e
	}
	ag = Fn4626(m, 16784482, l2, 1, 2)
	a = m.M
	if ag != 0 {
		goto e
	}
	i = 0
a:
	m.G0 = d + 16
	return i
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, ah)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	B = -1
n:
	l = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if l != -1 {
		q = l
		goto i
	}
l:
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if F == E {
		G = E
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aq
o:
	if G == 0 {
		goto p
	}
	i = 0
	goto a
i:
	if l2 < 2 {
		goto j
	}
	H = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ar = m.G0
	I = 16
	n = ar - I
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(c+H)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if as&I != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	aw = Fn4454(m, av, 16830940, n)
	a = m.M
	s = au
k:
	m.G0 = n + 16
	if s != 0 {
		goto j
	}
	i = 0
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&1 == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, ak, 16928100)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		al = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = al * (1 - j&3)
		goto g
	}
	u = 3
	v = int32(uint32(j) >> (uint(u) % 32))
	w = j & u
	x = v<<2 + b
	am = *(*int32)(unsafe.Add(a, uint32(x+8)))
	o = am
	p = x + 4
	y = v + -1
r:
	if 3 < uint32(o) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	k = an | o<<30
	z = y + -1
	if 0 < z {
		o = k
		p = p + -4
		y = z
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - w)
	goto g
d:
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ao, 16800745)
	a = m.M
	goto f
s:
	if uint32(w) < 2 {
		goto d
	}
	A = -2147483648
	if k == A {
		B = A
		goto n
	}
	goto d
p:
	q = -1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < q {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 19646544 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R <= 1073741823 {
		goto v
	}
	h = l0
b:
	i = h
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ax != 1 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, az, 16876140)
		a = m.M
		s = ay
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if r == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	N = 28
A:
	O = c + N
B:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	f = aH
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	s = 1
	goto k
x:
	if r == 0 {
		goto C
	}
	if e&64 != 0 {
		goto D
	}
	L = 28
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	f = aD
	goto c
w:
	if r == 0 {
		goto F
	}
	if e&64 != 0 {
		goto G
	}
	K = 28
H:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	f = aA
	goto c
F:
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	f = aC
	goto c
G:
	K = 20
	goto H
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	f = aF
	goto c
D:
	L = 20
	goto E
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = aG
	goto B
z:
	N = 20
	goto A
t:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = Fn3540(m, l0, q-P, 0, aL)
	a = m.M
	i = aM
	goto a
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aI&16 != 0 {
		goto I
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	h = l0
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T&64 != 0 {
		Y = 127
		goto J
	}
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 7
	if V == U {
		goto K
	}
	W = 1114111
L:
	if V == 1 {
		goto M
	}
	X = W
N:
	Y = X
J:
	g = Fn3297(m, S, Y)
	a = m.M
	if g != 0 {
		goto O
	}
	h = 0
	goto b
K:
	W = 65535
	goto L
M:
	X = 255
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Z&32 == 0 {
		goto P
	}
	if Z&64 != 0 {
		goto Q
	}
	aa = 28
R:
	ab = g + aa
S:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto T
	}
	if t&64 != 0 {
		goto U
	}
	ac = 28
V:
	ad = l0 + ac
W:
	ae = int32(uint32(t)>>2) & 7 * S
	if ae == 0 {
		goto X
	}
	base.MemoryCopy(m, ab, ad, ae)
X:
	h = g
	goto b
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ab = aJ
	goto S
Q:
	aa = 20
	goto R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aK
	goto W
U:
	ac = 20
	goto V
}
func Fn3629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, r, s, t, u, i, e, j, k, v, l, w, f, c, x int32
	var g, n, d, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if -1 < r {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	u = *(*int32)(unsafe.Add(a, uint32(b+180)))
	i = u + -1
	e = t + i*28
	j = e + 91548
	if 10 < uint32(i) {
		goto d
	}
	k = e + 97240
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	if v == b {
		goto f
	}
	l = k
g:
	f = l + 24
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 19619644
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = c
j:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
k:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
c:
	n = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if d == o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(h+104)))
	f = b + w
	goto h
d:
	k = j
	goto e
f:
	l = j
	goto g
}
func Fn3641(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, b, e, p, h, q, r, f, s, t, i, j, g, k, l int32
	var n, u, v, c int32
	_ = t
	o = m.G0
	d = o - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 1 {
		goto b
	}
	if 1073741823 < uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h = *(*int32)(unsafe.Add(a, uint32(p+112)))
	if base.B2i32(h != 0)&base.B2i32(h != 51) != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = Fn4454(m, s, 16798850, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = f
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j == 0 {
		n = f
		goto c
	}
	c = f
a:
	m.G0 = d + 16
	return c
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn4467(m, v, 16801931)
	a = m.M
	c = u
	goto a
c:
	Fn2323(m, b)
	a = m.M
	c = n
	goto a
e:
	g = Fn592(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = g
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = g
		goto a
	}
	n = g
	goto c
}
func Fn3717(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = 0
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = 0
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
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, e, l, n, o, p, q, r, f, s, t, g, u, v int32
	var h, i, j, w, x, d int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	e = c + 41388
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	if l == 4 {
		goto b
	}
	n = Fn5066(m, e, 1589, e)
	a = m.M
	if 0 <= n {
		goto b
	}
	d = -1
a:
	m.G0 = b + 32
	return d
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	f = l1 << 2
	s = *(*int32)(unsafe.Add(a, uint32(b+16+f)))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn614(m, t, l0, s)
	a = m.M
	switch g + 1 {
	case 0:
		d = g
		goto a
	case 1:
		goto c
	default:
	}
	d = 0
	goto a
c:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(v+12)))
	i = Fn9547(m, h, 46)
	a = m.M
	if i != 0 {
		goto d
	}
	j = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = Fn4454(m, u, 16823777, b)
	a = m.M
	d = -1
	goto a
d:
	j = i + 1
	goto e
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, e, D, i, j, k, E, l, F, n, G, H, c, o, I, J int32
	var b, g, p, q, K, L, N, O, r, P, Q, s, R, S, t, T int32
	var u, v, U, w, V, x, f, y, z, h, A, B, d int32
	C = m.G0
	e = C - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if D != 0 {
		goto e
	}
	d = 1
a:
	m.G0 = e + 16
	return d
e:
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if j < i {
		d = i
		goto a
	}
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = E + j*3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F != k {
		d = k
		goto a
	}
	n = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	if G != 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16852406
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	o = c + 12
	Fn3245(m, o)
	a = m.M
	I = Fn3325(m, o, 16871856, e)
	a = m.M
	if -1 < I {
		goto f
	}
	Fn3249(m, c+12)
	a = m.M
	b = 0
g:
	m.G0 = c + 48
	if b == 0 {
		goto h
	}
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = 0
	P = *(*int32)(unsafe.Add(a, _consts[99]))
	Q = Fn3703(m, P, b, p, q, O, r)
	a = m.M
	if -1 < Q {
		h = r
		goto c
	}
	s = 0
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if t == s {
		u = s
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = T
i:
	v = -1
	U = Fn4470(m, u, R)
	a = m.M
	if U == 0 {
		h = v
		goto c
	}
	w = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	x = V + 88
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if f == w {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	Fn4522(m, b, p, q, K+g, L, N+g)
	a = m.M
	h = v
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	if -1 < h {
		d = g
		goto a
	}
h:
	d = 0
	goto a
f:
	J = Fn3264(m, c+12)
	a = m.M
	b = J
	goto g
}
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, e, C, j, k, g, D, l, E, F, G, c, n, H, I, b int32
	var h, o, p, J, K, L, N, q, O, P, r, Q, R, s, S, t int32
	var u, T, v, U, w, f, x, y, i, z, A, d int32
	B = m.G0
	e = B - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if C != 0 {
		goto e
	}
	d = 1
a:
	m.G0 = e + 16
	return d
e:
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if k < j {
		d = j
		goto a
	}
	g = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = D + k*3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != g {
		d = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if F != 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	G = m.G0
	c = G - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	n = c + 12
	Fn3245(m, n)
	a = m.M
	H = Fn3325(m, n, 16871856, e)
	a = m.M
	if -1 < H {
		goto f
	}
	Fn3249(m, c+12)
	a = m.M
	b = 0
g:
	m.G0 = c + 48
	if b == 0 {
		goto h
	}
	h = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 0
	O = *(*int32)(unsafe.Add(a, _consts[99]))
	P = Fn3703(m, O, b, o, p, N, q)
	a = m.M
	if -1 < P {
		i = q
		goto c
	}
	r = 0
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if s == r {
		t = r
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = S
i:
	u = -1
	T = Fn4470(m, t, Q)
	a = m.M
	if T == 0 {
		i = u
		goto c
	}
	v = 0
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	w = U + 88
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if f == v {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	Fn4522(m, b, o, p, J+h, K, L+h)
	a = m.M
	i = u
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	if -1 < i {
		d = h
		goto a
	}
h:
	d = 0
	goto a
f:
	I = Fn3264(m, c+12)
	a = m.M
	b = I
	goto g
}
func Fn4003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, L, q, b, N, k, r, O, P, Q, R, f, S, h, s, t int32
	var d, e, T, U, u, V, W, X, Y, Z, aa, v, w, l, x, y int32
	var z, n, o, ab, ac, A, B, g, C, ad, ae, D, c, E, af, ag int32
	var F, ah, G, p, ai, H, i, I, aj, ak, J, al, am, an, K int32
	j = 0
	L = m.G0
	q = 16
	b = L - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	N = m.G0
	k = N - q
	m.G0 = k
	r = 4
	O = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&r != 0 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, R, 16900653)
	a = m.M
	g = Q
b:
	m.G0 = k + 16
	if g == 0 {
		K = j
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	D = *(*int32)(unsafe.Add(a, uint32(ae+56)))
	if D == ad {
		goto c
	}
	c = D
i:
	E = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < E {
		goto d
	}
	if E != 1 {
		goto j
	}
	p = c
e:
	if p == 0 {
		goto k
	}
	ai = Fn4084(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = an
g:
	m.G0 = b + 16
	return K
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = Fn4626(m, 16809639, f, j, 1)
	a = m.M
	if S == 0 {
		g = 0
		goto b
	}
	h = 1
	if f < h {
		g = h
		goto b
	}
	s = f & 3
	if uint32(f) < 4 {
		x = 0
		y = b
		goto l
	}
	t = 0
	d = l1 + 28
	e = b
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	u = 4
	V = *(*int32)(unsafe.Add(a, uint32(e+u)))
	W = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	v = 16
	w = e + v
	l = t + u
	if f&2147483644 != l {
		t = l
		d = d + v
		e = w
		goto m
	}
	if s == 0 {
		g = h
		goto b
	}
	x = l
	y = w
l:
	z = s
	n = x<<2 + l1 + 16
	o = y
n:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		n = n + A
		o = o + A
		goto n
	}
	g = h
	goto b
h:
	al = Fn2340(m, C, 19700032, b+8)
	a = m.M
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, am, 16889182)
	a = m.M
	goto a
k:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	i = Fn4086(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if I == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aj != 0 {
		goto a
	}
p:
	ak = Fn4084(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	goto a
c:
	p = 0
	goto e
d:
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if G != 0 {
		c = G
		goto i
	}
	goto c
j:
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ag & -2
	ah = *(*int32)(unsafe.Add(a, uint32(F+120)))
	if uint32(af) < uint32(F+ah<<1+128) {
		goto d
	}
	p = c
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto a
}
func Fn4020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, x, y, h, b, o, p, q, c, r, d, e, z, f, i int32
	var A, s, B, t, C, j, u, g, v, D, w, k int32
	_ = y
	if l1 < 11 {
		goto b
	}
	l = Fn2579(m, l1<<2+4)
	a = m.M
	if l == 0 {
		goto c
	}
	n = l + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	b = n
d:
	o = 3
	p = l1 & o
	if uint32(l1+-1) < uint32(o) {
		u = 0
		goto e
	}
	q = 0
	c = q
	r = q
f:
	d = b + c
	e = l0 + c
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = -2
	*(*int32)(unsafe.Add(a, uint32(d))) = z & f
	i = 4
	A = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = A & f
	s = 8
	B = *(*int32)(unsafe.Add(a, uint32(e+s)))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = B & f
	t = 12
	C = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = C & f
	j = r + i
	if l1&-4 != j {
		c = c + 16
		r = j
		goto f
	}
	if p == 0 {
		k = b
		goto a
	}
	u = j
e:
	g = u << 2
	v = p
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int32)(unsafe.Add(a, uint32(b+g))) = D & -2
	w = v + -1
	if w != 0 {
		g = g + 4
		v = w
		goto g
	}
	k = b
a:
	return k
b:
	h = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if l1 < 1 {
		k = h
		goto a
	}
	b = h
	goto d
c:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn1228(m, x)
	a = m.M
	return 0
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, f, c, o, g, p, d int32
	e = 3
	if l0&e == e {
		b = 19610276
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	b = h
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+208)))
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 3
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if j == 144 {
		d = l0
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if b != 19601172 {
		goto b
	}
	if l2 != 3 {
		d = l0
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, l, 16837351)
	a = m.M
	if l0&1 == k {
		goto e
	}
	return 2
a:
	return d
b:
	c = Fn591(m, l0&-2)
	a = m.M
	if l0&1 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		goto c
	}
	Fn2323(m, l0)
	a = m.M
c:
	if c != 0 {
		goto f
	}
	return 2
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = n + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		return 2
	}
	Fn2323(m, l0)
	a = m.M
	return 2
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(1073741823 < p) | c
	goto a
}
func Fn4034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, t, u, i, v, w, c, j, x, k, l, d, b, n, y, z int32
	var o, f, A, B, g, p, C, q, e, r, s int32
	h = l0 + 64
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != l1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		*(*int32)(unsafe.Add(a, uint32(h))) = u
		i = l0 + 68
		v = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+38))))
	if w != 0 {
		B = 5
		*(*uint8)(unsafe.Add(a, uint32(l1+-1))) = uint8(B)
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = g
		p = l1 + -12
		C = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = g
		*(*int32)(unsafe.Add(a, uint32(l0+92))) = C
		Fn4554(m, l1)
		a = m.M
		q = l1 + -16
		e = *(*int32)(unsafe.Add(a, uint32(q)))
		if e == g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q))) = 0
			r = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = s
				if s != 0 {
				} else {
					Fn2323(m, e)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0+812))) = 0
		return
	}
	Fn4554(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if c&j != 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		k = x + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		if k != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	l = l0 + 160
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if l1 != d+12 {
		*(*int32)(unsafe.Add(a, uint32(l0+164))) = l1
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(l))) = b
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		y = *(*int32)(unsafe.Add(a, uint32(b+4)))
		*(*int32)(unsafe.Add(a, uint32(l0+168))) = b + y
		z = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+164))) = b + z<<2 + 12
		o = l0 + 172
		f = *(*int32)(unsafe.Add(a, uint32(o)))
		if f == n {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(f+4)))
			Fn2574(m, f, A)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(o))) = d
	}
	return
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, g, x, h, y, z, A, B, C, D, E, F, i, b, G, j int32
	var c, f, H, I, k, d, l, n, o, p, q, J, K, L, N, r int32
	var O, s, e, t, u, v int32
	_, _ = z, K
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(w&-2+112)))
	if g == 0 {
		goto d
	}
	h = g + 16
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	if y == 0 {
		goto b
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4458(m, B, A, l3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C&-2+27))))
	if D&2 != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	i = F + 88
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	G = m.G0
	j = 16
	c = G - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	f = Fn4941(m, l2, l0, 10, l1, l2, 3, c)
	a = m.M
	m.G0 = c + j
	if f != 0 {
		goto f
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	k = I + 88
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	if d == H {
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
a:
	r = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	s = O + 88
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if e == r {
		goto b
	}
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
	v = 0
g:
	return v
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = x + 114036
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[39]))
	if q == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	K = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, J)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+24)))
	m.T0[N].(func(*base.Module, int32))(m, b)
	a = m.M
c:
	if f < 0 {
		v = f
		goto g
	}
	goto a
	goto a
}
func Fn4101(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, w, b, c, k, x, e, l, y, z, n, A, o, p, B, g int32
	var q, f, r, s, d, t, u, C, h, D, E, F, v, i, G, H int32
	var I int32
	_ = G
	j = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(k) <= uint32(b) {
		h = j
		goto c
	}
	if uint32(b) < uint32(k+-16384) {
		h = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(x) {
		goto d
	}
	e = c + 44
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	z = base.I32_div_s(y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	o = 16
	p = b + o
	B = m.G0
	g = B - o
	m.G0 = g
	q = c + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	if f == n {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	d = Fn3324(m, 16832682, p)
	a = m.M
	if d == 0 {
		goto b
	}
	Fn4458(m, c, A, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	m.G0 = g + 16
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + -1
e:
	h = base.B2i32(l == 0)
c:
	m.G0 = b + 112
	return h
d:
	D = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	E = base.I32_div_s(D-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = m.G0
	v = 16
	i = F - v
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	G = Fn9516(m, b+32, 80, 16832638, b)
	a = m.M
	m.G0 = i + v
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	I = Fn9480(m, H)
	a = m.M
	Fn5228(m, I, 1, 16868904, b+32, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, f, y, z, ad, ae, g, af, d, A, ag, B, C, n, D, ah int32
	var o, E, p, F, ai, j, q, G, H, I, J, c, K, L, aj, r int32
	var s, t, N, b, ak, i, al, h, am, O, k, P, Q, an, R, S int32
	var T, U, V, ao, W, e, X, u, v, ap, aq, Y, ar, Z, aa, l int32
	var w, ab, x int32
	var as, at, au, av, aw int64
	_, _, _, _ = ak, al, am, an
	ac = m.G0
	f = ac - 16
	m.G0 = f
	y = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	g = Fn5560(m, ad, ae, l4)
	a = m.M
	if g == 0 {
		x = y
		goto b
	}
	af = m.G0
	d = af - 16
	m.G0 = d
	A = -1
	ag = Fn1954(m, l3, g, d+12)
	a = m.M
	if ag < 0 {
		c = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = Fn1812(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n == 0 {
		c = A
		goto a
	}
	D = -1
	ah = Fn1964(m, l3, g, n)
	a = m.M
	if D < ah {
		j = C
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		c = D
		goto a
	}
	p = -1
	F = E + p
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F == 0 {
		I = o
		J = p
		goto d
	}
	c = p
a:
	m.G0 = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if c < 0 {
		x = y
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	s = -1
	t = 95
	N = base.B2i32(l2 == s)
	if l2 == s {
		goto h
	}
	b = l2
i:
	ak = base.B2i32(b == -2)
	if b == -2 {
		goto j
	}
	i = b
k:
	al = base.B2i32(i == -3)
	if i == -3 {
		goto l
	}
	h = i
m:
	am = base.B2i32(h == -4)
	if h == -4 {
		goto n
	}
	O = h
o:
	k = 2
	if h == -4 {
		goto p
	}
	P = N | base.B2i32(l2 == 79)
q:
	if i == -3 {
		goto r
	}
	Q = P
s:
	an = base.B2i32(b == 95)
	if b == 95 {
		goto t
	}
	R = Q
u:
	if b == -2 {
		goto v
	}
	S = R
w:
	if b == 95 {
		goto x
	}
	T = N
y:
	if b == -2 {
		goto z
	}
	U = T
A:
	if h == -4 {
		goto B
	}
	V = U
C:
	ao = m.G0
	W = 16
	e = ao - W
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	X = r + 8
	au = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	u = -1
	v = r + W
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = Fn4148(m, e, ap+1)
	a = m.M
	if aq == u {
		w = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ar
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa == 0 {
		w = u
		goto f
	}
	l = Y + Z*44
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l+4))) = int32(int64(c<<(uint(S)%32)) | int64(V))
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aw
	w = 0
f:
	m.G0 = e + 16
	if w == -1 {
		goto D
	}
	ab = 0
E:
	x = ab
b:
	m.G0 = f + 16
	return x
d:
	Fn2323(m, I)
	a = m.M
	c = J
	goto a
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G <= 1073741823 {
		goto F
	}
	c = j
	goto a
g:
	ai = Fn1790(m, B)
	a = m.M
	j = ai
	goto c
F:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		c = j
		goto a
	}
	I = q
	J = j
	goto d
h:
	b = 79
	goto i
j:
	i = t
	goto k
l:
	h = t
	goto m
n:
	O = t
	goto o
p:
	P = k
	goto q
r:
	Q = k
	goto s
t:
	R = k
	goto u
v:
	S = k
	goto w
x:
	T = 2
	goto y
z:
	U = 3
	goto A
B:
	V = 1
	goto C
D:
	ab = s
	goto E
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, f, g, V, W, w, X, b, x, l, Y, y, Z, c, z, h int32
	var A, aa, ab, n, B, C, o, D, ac, ad, E, ae, p, af, F, e int32
	var G, q, r, ag, ah, H, ai, I, J, i, s, t, K, aj, d, L int32
	var j, N, ak, al, u, O, P, v, Q, am, an, R, S, T, ao, k int32
	var ap, aq, ar, as, at int64
	U = m.G0
	f = U - 16
	m.G0 = f
	g = l2 + 12
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if V != 0 {
		goto b
	}
	k = 0
a:
	m.G0 = f + 16
	return k
b:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	w = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b = *(*int32)(unsafe.Add(a, uint32(X+28)))
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if w == 0 {
		goto d
	}
	l = -1
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x+Y<<2)))
	Z = m.G0
	c = Z - 16
	m.G0 = c
	z = b + 28
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	A = b + 24
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = Fn4148(m, c, y)
	a = m.M
	if ab == l {
		E = l
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	if B <= h {
		goto f
	}
	C = h
	o = n + h<<2
g:
	*(*int32)(unsafe.Add(a, uint32(o))) = -111
	D = C + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if D < ac {
		C = D
		o = o + 4
		goto g
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(n+y<<2))) = ad
	E = 0
e:
	m.G0 = c + 16
	if E == -1 {
		k = l
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aq
	af = m.G0
	F = 16
	e = af - F
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	G = p + 8
	ar = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ar
	q = -1
	r = p + F
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = Fn4148(m, e, ag+1)
	a = m.M
	if ah == q {
		s = q
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ai
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J == 0 {
		s = q
		goto c
	}
	i = H + I*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 29
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = at
	s = 0
c:
	m.G0 = e + 16
	if -1 < s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 0
	S = -1
h:
	T = l2 + 8
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn2582(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	k = S
	goto a
d:
	t = -1
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	aj = m.G0
	d = aj - 16
	m.G0 = d
	L = b + 28
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	N = b + 24
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = Fn4148(m, d, K)
	a = m.M
	if al == t {
		R = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	if O <= j {
		goto j
	}
	P = j
	v = u + j<<2
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = -111
	Q = P + 1
	am = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if Q < am {
		P = Q
		v = v + 4
		goto k
	}
j:
	an = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(u+K<<2))) = an
	R = 0
i:
	m.G0 = d + 16
	if R == -1 {
		k = t
		goto a
	}
	S = 0
	goto h
}
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, r, b, g, c, h, f, i, j, k, l, n, o, p, d int32
	e = 19620436
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 19655200 {
		d = e
	} else {
		if uint32(l2+-4) < 4294967294 {
			d = e
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if r != 19655200 {
				d = e
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
				}
				c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
				h = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < h {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
				}
				f = Fn4682(m, b, c)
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
				n = 0
				if f < n {
					d = n
				} else {
					if l2 == 3 {
						o = base.B2i32(f == 0)
					} else {
						o = f
					}
					if o != 0 {
						p = 19571608
					} else {
						p = 19571624
					}
					d = p
				}
			}
		}
	}
	return d
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, H, o, b, I, J, f, K, l, L, i, g, p, q, r int32
	var n, s, N, O, d, t, u, v, w, j, x, y, P, z, A, B int32
	var k, C, D, Q, R, h, E, F, e int32
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	h = Fn3310(m, 16853582)
	a = m.M
	if h == Q {
		goto a
	}
	Fn4458(m, l0, R, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	e = -1
b:
	return e
i:
	c = 0
	H = Fn4382(m, l0, l1, 1, l3)
	a = m.M
	if H == c {
		e = c
		goto b
	}
	o = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 19605664 {
		goto g
	}
	J = m.G0
	f = J - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 19605664 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	Fn4373(m, l0, 0, f, 16959468, f)
	a = m.M
	d = -1
c:
	m.G0 = f + 16
	if d != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
h:
	G = Fn4382(m, l0, l1, 0, l3)
	a = m.M
	return G
g:
	P = Fn4385(m, l0, l1, l3)
	a = m.M
	if P != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		e = c
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		e = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
k:
	v = 0
	w = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if j == v {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	goto g
j:
	l = -1
	L = Fn1590(m, l0, l1)
	a = m.M
	if l < L {
		goto m
	}
	i = Fn4461(m, l0)
	a = m.M
	g = Fn3310(m, 16905030)
	a = m.M
	if g == 0 {
		goto e
	}
	Fn4368(m, l0, i, 0, g)
	a = m.M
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
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		d = l
		goto c
	}
	n = -1
	s = r + n
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		d = n
		goto c
	}
	Fn2323(m, i)
	a = m.M
	d = n
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	O = Fn4370(m, l0, N, l3)
	a = m.M
	if O < 0 {
		d = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1759
	d = 0
	goto c
l:
	B = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	if k == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	goto a
	goto a
}
func Fn4414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, B, C, c, l, D, d, E, n, o, p, F, G, q, b int32
	var H, I, J, r, e, K, s, i, t, f, j, u, v, w, L, N int32
	var g, x, y, z, h int32
	_, _, _ = E, I, K
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A != 0 {
		h = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = m.G0
	c = C - 16
	m.G0 = c
	l = 19619644
	D = *(*int32)(unsafe.Add(a, uint32(B+8)))
	d = Fn4733(m, D)
	a = m.M
	if d == l {
		b = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = Fn510(m, d, 19701904, c+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		b = p
		goto d
	}
	F = Fn4469(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto i
	}
	q = 19619644
j:
	b = q
d:
	m.G0 = c + 16
	if b == 0 {
		goto k
	}
	if b != 19619644 {
		goto l
	}
k:
	H = Fn4469(m)
	a = m.M
	if H != 0 {
		f = -1
		goto a
	}
	I = Fn4502(m, 19701904)
	a = m.M
	j = -1
f:
	if -1 < j {
		goto m
	}
	if b == 0 {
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
	if l1 == 0 {
		h = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967291
	return -1
b:
	return h
m:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == 19619052 {
		goto g
	}
	L = Fn2866(m, w, 19619052)
	a = m.M
	if L != 0 {
		goto g
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	g = 0
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if g != 0 {
		goto o
	}
	if l1 == 0 {
		h = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967291
	return -1
i:
	q = G
	goto j
a:
	j = f
	goto f
l:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J == 19619052 {
		j = 0
		goto f
	}
	r = -1
	e = Fn3310(m, 16899910)
	a = m.M
	if e == 0 {
		f = r
		goto a
	}
	K = Fn4501(m, e, 19701904, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		f = r
		goto a
	}
	i = -1
	t = s + i
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		f = i
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = i
	goto a
g:
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = N
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
	h = k
	goto b
}
func Fn4415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, i, j, k, B, C, l, D, b, n, E, c, o, f, p int32
	var g, F, G, H, q, r, I, d, s, t, u, v, w, x, h, y int32
	var J, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(1 <= A) {
		return 0
	}
	e = l0 + 16
	i = 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	k = Fn9540(m, j)
	a = m.M
	if -1 < k {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, C, 16876201)
	a = m.M
	b = B
h:
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(n+16)))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		w = b
		x = f
		goto c
	}
	z = f
j:
	return z
a:
	z = -1
	goto j
k:
	return 0
g:
	l = 0
	D = Fn3308(m, j, k, 1, l, l)
	a = m.M
	b = D
	goto h
b:
	if h != 0 {
		goto a
	}
	y = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y < J {
		e = e + 8
		i = y
		goto f
	}
	goto k
c:
	Fn2323(m, w)
	a = m.M
	h = x
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if F&32 != 0 {
		goto l
	}
	if g == 19614240 {
		goto m
	}
	G = Fn2866(m, g, 19614240)
	a = m.M
	if G == 0 {
		goto n
	}
m:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, H, 16789825)
	a = m.M
	d = -1
d:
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		h = d
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		h = d
		goto b
	}
	w = c
	x = d
	goto c
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
p:
	I = Fn1946(m, l1, b, c)
	a = m.M
	d = I
	goto d
n:
	Fn4503(m, 16937485, 2799)
	a = m.M
	d = -1
	goto d
}
func Fn4417(m *base.Module, l0 int32) {
	a := m.M
	var b, i, d, j, k, l, e, n, o, p, w, x, q, y, z, r int32
	var s, c, A, t, B, f, C, D, g, E, u, v int32
	var h int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	l = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	p = l0 + 20
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(x+3704))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
c:
	q = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y == z {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	Fn5277(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if c == r {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if A == 0 {
		goto f
	}
	Fn4341(m, c)
	a = m.M
f:
	t = c + 16
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B & -17
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = f
	*(*int32)(unsafe.Add(a, _consts[17])) = f
	*(*int32)(unsafe.Add(a, _consts[5])) = f
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4654(m, C, c, f)
	a = m.M
e:
	if s == 0 {
		goto g
	}
	Fn5299(m, s)
	a = m.M
g:
	D = m.G0
	g = D - 16
	m.G0 = g
	if b == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if b == E {
		goto i
	}
	u = 0
	Fn5280(m, b, u, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != v+114856 {
		goto j
	}
	base.MemoryCopy(m, b, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(v+3700))) = b
k:
	m.G0 = g + 16
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	return
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn5249(m, 16890179, 16788511, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn5245(m, 16890179, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2578(m, b)
	a = m.M
	goto k
}
func Fn4433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, p, f, g int64
	var h, c, i, q, b, j, r, k, l, s, n, o, t int32
	d = 0
	e = -1
	h = 8
	*(*int64)(unsafe.Add(a, uint32(l2+h))) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	if l1 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	}
	if c == 0 {
		g = e
	} else {
		if c != 0 {
			p = *(*int64)(unsafe.Add(a, uint32(c+3648)))
			f = p
		} else {
			q = *(*int32)(unsafe.Add(a, _consts[102]))
			Fn4467(m, q, 16931478)
			a = m.M
			f = -1
		}
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1772
	*(*int64)(unsafe.Add(a, uint32(l2+8))) = g
	b = Fn2576(m, 1, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+20))) = 1502
		j = l1 + 16
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(r)>>2) & 7
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		if k&32 == 0 {
			s = *(*int32)(unsafe.Add(a, uint32(l1+28)))
			n = s
		} else {
			if k&64 != 0 {
				l = 20
			} else {
				l = 28
			}
			n = l1 + l
		}
		*(*int32)(unsafe.Add(a, uint32(b+4))) = n
		o = 8
		t = *(*int32)(unsafe.Add(a, uint32(l1+o)))
		*(*int32)(unsafe.Add(a, uint32(b+o))) = t
		return 0
	}
	return -1
}
func Fn4440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, o, p int32
	var q, r, d int64
	_ = e
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = b + 92
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[105])) = q
	f = Fn5336(m)
	a = m.M
	g = Fn2967(m, l1, 19656328, 1, base.B2i32(l1 == f))
	a = m.M
	if g < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[107]))) = 19656328
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[108])) = r
	h = Fn5336(m)
	a = m.M
	i = Fn2967(m, l1, 19656540, 1, base.B2i32(l1 == h))
	a = m.M
	if -1 < i {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[106])))
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[106]))) = 0
		k = Fn5336(m)
		a = m.M
		Fn2930(m, l1, 19656540, 1, base.B2i32(l1 == k))
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[107])))
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[107]))) = 0
		n = Fn5336(m)
		a = m.M
		Fn2930(m, l1, 19656328, 1, base.B2i32(l1 == n))
		a = m.M
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5378(m, p, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16818966
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16819380
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[106]))) = 19656540
	return
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, b, c, e, f, g, h, i, j, k, l, n int32
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(p+92)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == 19619644 {
		c = o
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
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = i
			if i != 0 {
			} else {
				Fn2323(m, l1)
				a = m.M
			}
		}
	}
	if l0 == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = k
			if k != 0 {
			} else {
				Fn2323(m, l0)
				a = m.M
			}
		}
	}
	if l2 == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = n
			if n != 0 {
			} else {
				Fn2323(m, l2)
				a = m.M
			}
		}
	}
	return
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, f, x, d, k, b, l, c, y, z, g, A, B, n, C, D int32
	var o, E, F, p, q, h, r, s, i, t, j, G, H, u, v, e int32
	w = m.G0
	f = w - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l5
	x = Fn4626(m, l2, l1, l3, l4)
	a = m.M
	if x != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	d = 1
	if l1 < d {
		e = d
		goto a
	}
	k = l1 & 3
	if uint32(l1) < 4 {
		r = 0
		s = l5
		goto c
	}
	b = l0
	l = 0
	c = l5
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	g = 4
	A = *(*int32)(unsafe.Add(a, uint32(c+g)))
	B = *(*int32)(unsafe.Add(a, uint32(b+g)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	n = 8
	C = *(*int32)(unsafe.Add(a, uint32(c+n)))
	D = *(*int32)(unsafe.Add(a, uint32(b+n)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	o = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+o)))
	F = *(*int32)(unsafe.Add(a, uint32(b+o)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	p = 16
	q = c + p
	h = l + g
	if l1&2147483644 != h {
		b = b + p
		l = h
		c = q
		goto d
	}
	if k == 0 {
		e = d
		goto a
	}
	r = h
	s = q
c:
	i = l0 + r<<2
	t = k
	j = s
e:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	u = 4
	v = t + -1
	if v != 0 {
		i = i + u
		t = v
		j = j + u
		goto e
	}
	e = d
	goto a
}
func Fn4645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, j, u, v, w, x, y, e, z, A, b, f, B, g, C, h int32
	var D, E, F, G, i, k, l, H, I, J, n, K, o, p, L, q int32
	var r, N, O, s, P, Q, R, S, T int32
	var c, d int64
	_, _ = z, J
	if l1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	j = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	v = *(*int32)(unsafe.Add(a, uint32(t+j)))
	i = u
	k = v
	l = 0
c:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = l
	*(*int32)(unsafe.Add(a, uint32(i+8))) = k
	if l0 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	if H != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if I != 0 {
		goto f
	}
	Fn4007(m, l0)
	a = m.M
f:
	Fn4653(m, l0)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	n = 8
	K = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	*(*int32)(unsafe.Add(a, _consts[17])) = K
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	o = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&n != 0 {
		s = p
		goto g
	}
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	if q == L {
		goto h
	}
	r = q + 16
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N & -9
h:
	*(*int32)(unsafe.Add(a, _consts[114])) = l0
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = O | 8
g:
	*(*int32)(unsafe.Add(a, uint32(o))) = s | 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if P == 0 {
		goto i
	}
	Fn4342(m, l0)
	a = m.M
i:
	return
j:
	S = *(*int32)(unsafe.Add(a, _consts[101]))
	T = Fn9480(m, S)
	a = m.M
	Fn5228(m, T, 1, 16869058, 16929965, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	R = Fn9480(m, Q)
	a = m.M
	Fn5228(m, R, 1, 16869058, 16930115, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	x = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if x != 0 {
		goto l
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(y)
l:
	e = 19666336
	z = Fn9331(m, e)
	a = m.M
	A = Fn9332(m, e, 19551284)
	a = m.M
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = e
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = b + 4016
	B = m.G0
	g = B - 32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(f))) = c
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c
	C = m.G0
	h = C - 32
	d = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b+4088))) = d
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	E = Fn9348(m, b+3968, D)
	a = m.M
	if E != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[111]))
	G = Fn9348(m, b+4040, F)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b+3956))) = 0
	i = b
	k = b + 3952
	l = 1
	goto c
e:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, j, t, f, g, u, v, k, h, i, w, x, y, z, d int32
	var A, l, n, o, c, b, B, p, C, q, D, r int32
	_, _, _, _, _, _, _, _ = s, t, u, v, x, z, A, B
	s = 1944
	e = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if e != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(j)
	if e != 0 {
		t = Fn5057(m, 19667112, -1, 1)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	u = base.B2i32(f == g)
	if f == g {
		goto e
	}
	v = 5564
	k = *(*int32)(unsafe.Add(a, _consts[119]))
	h = k * 12
	i = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120]))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122]))) = l0
	w = base.I32_rem_s(k+i, int32(300))
	*(*int32)(unsafe.Add(a, _consts[119])) = w
	x = 1948
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = y + i
e:
	z = 1944
	d = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	A = base.B2i32(d == 1)
	if d == 1 {
		goto f
	}
	l = d
g:
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(l)
	if d == 1 {
		goto a
	}
	n = 19667112
	o = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if o&1 == 0 {
		goto b
	}
	c = o
h:
	if c&2 == 0 {
		goto i
	}
	Fn5157(m, n, 1905, n)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	q = C + 12
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = D | 4
	if f == g {
		goto j
	}
	r = 0
k:
	return r
c:
	j = e
	goto d
f:
	l = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
i:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	B = base.B2i32(b == c&255)
	if b == c&255 {
		goto m
	}
	p = b
n:
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(p)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto h
	}
	goto l
m:
	p = 0
	goto n
j:
	r = -1
	goto k
}
func Fn4905(m *base.Module) int32 {
	b := m.M
	var e, a, k, d, h, f int32
	var i, g, j, c int64
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(372)))
	a = Fn9578(m, e)
	b = m.M
	if a == 0 {
	} else {
		k = int32(*(*uint8)(unsafe.Add(b, uint32(a+-4))))
		if k&3 == 0 {
		} else {
			if e == 0 {
			} else {
				base.MemoryFill(m, a, int32(0), e)
			}
		}
	}
	if a == 0 {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = 3
		*(*int32)(unsafe.Add(b, uint32(a+36))) = 0
		i = 0
		*(*int64)(unsafe.Add(b, uint32(a+20))) = i
		*(*int64)(unsafe.Add(b, uint32(a+4))) = 4294967296
		*(*int64)(unsafe.Add(b, uint32(a+28))) = 1
		*(*int64)(unsafe.Add(b, uint32(a+12))) = i
		d = 0
		base.MemoryFill(m, a+64, d, int32(268))
		h = a + 76
		g = -1
		*(*int64)(unsafe.Add(b, uint32(h))) = g
		*(*int64)(unsafe.Add(b, uint32(a+68))) = g
		j = 4294967297
		*(*int64)(unsafe.Add(b, uint32(a+332))) = j
		*(*int32)(unsafe.Add(b, uint32(a+340))) = d
		*(*int64)(unsafe.Add(b, uint32(a+244))) = g
		*(*int64)(unsafe.Add(b, uint32(a+84))) = 8589934591
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a+172))) = c
		f = 1
		*(*int32)(unsafe.Add(b, uint32(a+160))) = f
		*(*int64)(unsafe.Add(b, uint32(a+180))) = c
		*(*int32)(unsafe.Add(b, uint32(a+208))) = f
		*(*int32)(unsafe.Add(b, uint32(a+188))) = f
		*(*int64)(unsafe.Add(b, uint32(a+40))) = 4294967299
		*(*int64)(unsafe.Add(b, uint32(a+56))) = c
		*(*int64)(unsafe.Add(b, uint32(a+48))) = c
		*(*int32)(unsafe.Add(b, uint32(a+232))) = 4300
		*(*int64)(unsafe.Add(b, uint32(a+224))) = j
		*(*int64)(unsafe.Add(b, uint32(a+360))) = c
		*(*int64)(unsafe.Add(b, uint32(a+352))) = c
		*(*int32)(unsafe.Add(b, uint32(h))) = d
		*(*int32)(unsafe.Add(b, uint32(a+72))) = d
	}
	return a
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c int64
	var B, d, s, e, t, C, u, v, D, E, F, G, H, I, J, K int32
	var L, N, O, b, P, w, f, Q, R, l, n, g, o, p, q, h int32
	var x, i, j, k, y, z, A, r int32
	c = l2
	B = m.G0
	d = B - 16
	m.G0 = d
	s = d + 12
	e = 17256016
	t = 16783275
g:
	C = Fn9534(m, l1, t)
	a = m.M
	if C == 0 {
		goto h
	}
	u = e + 36
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		e = u
		t = v
		goto g
	}
	D = Fn9534(m, l1, 16837874)
	a = m.M
	if D != 0 {
		goto i
	}
	b = 17258656
a:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0 + P
	f = b
e:
	if f != 0 {
		goto j
	}
	r = -1
f:
	m.G0 = d + 16
	return r
j:
	Q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	switch Q {
	case 0:
		goto k
	case 1, 3:
		goto l
	case 2:
		goto m
	default:
		k = 16787890
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	y = 0
	z = -1
	A = 364
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A))) = y
	r = z
	goto f
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0+364))) = w
	*(*int32)(unsafe.Add(a, uint32(l0+360))) = 16898316
	*(*int32)(unsafe.Add(a, uint32(l0+356))) = 16837996
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = 1
	f = w
	goto e
i:
	F = Fn9534(m, l1, 16905193)
	a = m.M
	if F != 0 {
		goto p
	}
	b = 17258692
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0 + E + 40
	f = e
	goto e
p:
	G = Fn9534(m, l1, 16853105)
	a = m.M
	if G == 0 {
		b = 17258728
		goto a
	}
	H = Fn9534(m, l1, 16905176)
	a = m.M
	if H == 0 {
		b = 17258764
		goto a
	}
	I = Fn9534(m, l1, 16910525)
	a = m.M
	if I == 0 {
		b = 17258800
		goto a
	}
	J = Fn9534(m, l1, 16792407)
	a = m.M
	if J == 0 {
		b = 17258836
		goto a
	}
	K = Fn9534(m, l1, 16910460)
	a = m.M
	if K == 0 {
		b = 17258872
		goto a
	}
	L = Fn9534(m, l1, 16927066)
	a = m.M
	if L == 0 {
		b = 17258908
		goto a
	}
	N = Fn9534(m, l1, 16783197)
	a = m.M
	if N == 0 {
		b = 17258944
		goto a
	}
	O = Fn9534(m, l1, 16789747)
	a = m.M
	if O != 0 {
		goto o
	}
	b = 17258980
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint32)(unsafe.Add(a, uint32(R))) = uint32(c)
	l = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == l {
		i = n
		j = g
		goto d
	}
	if g != n&255 {
		i = n
		j = g
		goto d
	}
	o = l1 + 1
	p = 16930951
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if h == 0 {
		i = q
		j = h
		goto d
	}
	x = 1
	if h == q&255 {
		o = o + x
		p = p + x
		goto q
	}
	i = q
	j = h
d:
	if j-i&255 != 0 {
		r = l
		goto f
	}
	y = 1
	z = l
	A = 60
	goto n
m:
	if uint64(c) <= 4294967295 {
		goto c
	}
	k = 16905975
	goto b
l:
	if uint64(c) <= 4294967295 {
		goto c
	}
	k = 16905895
	goto b
k:
	if 18446744069414584320 <= uint64(c+-2147483648) {
		goto c
	}
	k = 16905855
	goto b
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, j, x, e, f, k, y, z, l, n, A, B, C, D, E int32
	var d, F, o, G, H, I, J, K, L, N, O, b, P, Q, p, q int32
	var R, S, T, g, U, V, W, i, r, s, t, X, u, Y, v, Z int32
	var aa, h int32
	_, _, _ = L, S, aa
	w = m.G0
	c = w - 32
	m.G0 = c
	j = -1
	x = m.G0
	e = x - 16
	m.G0 = e
	f = 17256016
	k = 16783275
f:
	y = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if y == 0 {
		goto g
	}
	z = Fn9534(m, l0, k)
	a = m.M
	if z == 0 {
		goto h
	}
g:
	l = f + 36
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto f
	}
	A = Fn9534(m, l0, 16837874)
	a = m.M
	if A != 0 {
		goto i
	}
	d = 17258656
a:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	o = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if G != 3 {
		goto j
	}
	H = Fn629(m, base.B2i32(o != 0))
	a = m.M
	b = H
b:
	m.G0 = e + 16
	if b == 0 {
		h = j
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&1 != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = Fn4454(m, R, 16787952, c)
	a = m.M
	h = j
c:
	m.G0 = c + 32
	return h
h:
	N = Fn5356(m)
	a = m.M
	O = Fn4886(m, N, f, 1)
	a = m.M
	b = O
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn4454(m, K, 16834974, e)
	a = m.M
	b = J
	goto b
i:
	B = Fn9534(m, l0, 16905193)
	a = m.M
	if B == 0 {
		d = 17258692
		goto a
	}
	C = Fn9534(m, l0, 16853105)
	a = m.M
	if C == 0 {
		d = 17258728
		goto a
	}
	D = Fn9534(m, l0, 16905176)
	a = m.M
	if D == 0 {
		d = 17258764
		goto a
	}
	E = Fn9534(m, l0, 16910525)
	a = m.M
	if E != 0 {
		goto l
	}
	d = 17258800
	goto a
j:
	I = Fn1784(m, o)
	a = m.M
	b = I
	goto b
k:
	T = m.G0
	g = T - 16
	m.G0 = g
	U = Fn1789(m, b, g+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if V == 0 {
		i = U
		goto m
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, W, 16788227)
	a = m.M
	i = -1
m:
	m.G0 = g + 16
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
	if i != -1 {
		goto n
	}
	t = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if u == t {
		v = t
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = Y
o:
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
		Z = *(*int32)(unsafe.Add(a, _consts[7]))
		aa = Fn4454(m, Z, 16788268, c+16)
		a = m.M
		h = -1
		goto c
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	h = 0
	goto c
}
func Fn4926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, z, A, p, B, C, b, q, D, E, F, r, i, e, j int32
	var k, l, f, s, g, h, G, H, t, u, n, v, o, w, x, c int32
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y == 3 {
		goto e
	}
	d = l1
f:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if p == z {
		goto g
	}
	B = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = B
h:
	q = -1
	if b == 0 {
		c = q
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = Fn5601(m, D, b)
	a = m.M
	if E < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(A+4136+F))) = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if e == 0 {
		g = i
		h = e
		goto b
	}
	if e != i&255 {
		g = i
		h = e
		goto b
	}
	j = r + 1
	k = 16911062
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		g = l
		h = f
		goto b
	}
	s = 1
	if f == l&255 {
		j = j + s
		k = k + s
		goto i
	}
	g = l
	h = f
b:
	if h-g&255 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	H = Fn5577(m, G, 16911056, b)
	a = m.M
	if H < 0 {
		goto c
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		c = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	n = 0
	if u == n {
		x = n
		goto d
	}
	c = n
a:
	return c
e:
	d = base.B2i32(l1 != 0)
	goto f
g:
	C = Fn1784(m, d)
	a = m.M
	b = C
	goto h
d:
	Fn2323(m, b)
	a = m.M
	c = x
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = q
		goto a
	}
	o = -1
	w = v + o
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = o
		goto a
	}
	x = o
	goto d
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, g, n, h, o, p, q, b, r, d, e, C, D, s, E int32
	var F, i, t, u, v, w, x, j, y, k, z, G, A, B, f, H int32
	l = 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = l1 + l2*c
	n = g + l
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(c) < 3 {
		f = h
		goto a
	}
	o = c + -2
	p = 3
	q = o & p
	if uint32((c+-3)&255) < uint32(p) {
		v = n
		w = h
		x = l
		goto b
	}
	b = 32
	r = h
	d = 0
c:
	e = g + d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	s = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = int32(int64(C<<(uint(b)%32)) | int64(int32(int64(D<<(uint(b+-8)%32))|int64(int32(int64(E<<(uint(b+-16)%32))|int64(int32(int64(F<<(uint(b+-24)%32))|int64(r))))))))
	t = d + s
	if o&-4 != t {
		b = b + 32
		r = i
		d = t
		goto c
	}
	if q == 0 {
		f = i
		goto a
	}
	u = d + 6
	v = u + g
	w = i
	x = u
b:
	j = v + 1
	y = w
	k = x<<3 + -8
	z = q
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(int64(G<<(uint(k)%32)) | int64(y))
	B = z + -1
	if B != 0 {
		j = j + 1
		y = A
		k = k + 8
		z = B
		goto d
	}
	f = A
a:
	if f == 0 {
		return -1
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return f + H + -2
}
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, s int64
	var e, c, k, b, f, d, t, u, l, v, w, n, x, y, z, A int32
	var g, h, i, o, j, B, C, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	r = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	if q == r {
		goto b
	}
	if l3 < 1 {
		goto a
	}
	c = e + 114036
	k = l3 & 3
	if uint32(l3) < 4 {
		h = 0
		goto c
	}
	b = l0
	f = 0
d:
	d = l2 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	l = 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(w)
	n = 4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(A)
	g = f + n
	if l3&2147483644 != g {
		b = b + 8
		f = g
		goto d
	}
	if k == 0 {
		goto a
	}
	h = g
c:
	i = l2 + h
	o = k
	j = l0 + h<<1
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	p = o + -1
	if p != 0 {
		i = i + 1
		o = p
		j = j + 2
		goto e
	}
a:
	s = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
b:
	return 0
}
func Fn4990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, o, d, e, p, q, f, r, g, c int32
	_, _, _ = k, o, q
	h = m.G0
	b = h - 32
	m.G0 = b
	if uint32(l0) < 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn4454(m, j, 17018688, b)
	a = m.M
	c = i
a:
	m.G0 = b + 32
	return c
b:
	if !(uint32(l1) < 524288) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		o = Fn4454(m, n, 16782362, b+16)
		a = m.M
		c = l
		goto a
	}
	if l1&196608 == 0 {
		goto c
	}
	d = 196624
	if l1&d != d {
		e = 0
		p = *(*int32)(unsafe.Add(a, _consts[0]))
		q = Fn4454(m, p, 16779707, e)
		a = m.M
		c = e
		goto a
	}
c:
	if uint32(l1) < 262144 {
		goto d
	}
	f = l1&64767 | 768
e:
	r = Fn4952(m, l0, f)
	a = m.M
	if r != 0 {
		goto f
	}
	g = 19619644
g:
	c = g
	goto a
d:
	f = l1 & 327679
	goto e
f:
	g = 0
	goto g
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, f, g, w, x, y, d, z, A, B, h, i, C, j, c, k int32
	var D, E, l, F, n, o, p, b, G, H, I, q, r, J, K, L int32
	var N, s, t, u, e int32
	v = 0
	f = 19619644
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	w = *(*int32)(unsafe.Add(a, uint32(g+76)))
	if w == v {
		e = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = m.G0
	d = y - 16
	m.G0 = d
	z = Fn1789(m, x, d+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		h = z
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, B, 16788227)
	a = m.M
	h = -1
e:
	m.G0 = d + 16
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if j == i {
		b = i
		goto b
	}
	c = j
f:
	k = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < k {
		goto g
	}
	if k == 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+28)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = E & -2
	F = *(*int32)(unsafe.Add(a, uint32(l+120)))
	if uint32(l+F<<1+128) <= uint32(D) {
		goto c
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n != 0 {
		c = n
		goto f
	}
	b = i
b:
	if b != 0 {
		goto h
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, H, 16990632)
	a = m.M
	return G
a:
	return e
h:
	if h < 0 {
		e = f
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if I&255 == 0 {
		e = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
i:
	r = b + 20
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	J = *(*int32)(unsafe.Add(a, uint32(g+84)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = *(*int32)(unsafe.Add(a, uint32(g+76)))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, b, K, 19619644)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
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
	if N != 0 {
		goto j
	}
	u = 19619644
k:
	e = u
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if o != 0 {
		b = o
		goto b
	}
	p = Fn4552(m, c)
	a = m.M
	if p != 0 {
		b = p
		goto b
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto b
j:
	u = 0
	goto k
}
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, g, Q, e, n, h, s, o, R, S, t, T, U, b, V, c int32
	var u, p, v, w, x, y, d, i, W, z, q, A, B, C, X, Y int32
	var j, Z, D, E, f, k, F, G, H, I, J, aa, K, ab, ac, ad int32
	var L, l, N, O, ae, af, r int32
	_, _, _, _, _ = Z, aa, ac, ad, ae
	P = m.G0
	g = P - 16
	m.G0 = g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = Q
a:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(e)
	n = e & 255
	switch n {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	if e&2 != 0 {
		goto f
	}
	L = e | 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == n {
		goto g
	}
	N = l
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	if l != n {
		e = l
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(L)
f:
	O = 1
	ae = Fn5156(m, l0, g+15, O, -1, 0, O)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = af
	goto a
b:
	m.G0 = g + 16
	return r
e:
	r = 0
	goto b
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto i
	}
	s = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	if h != 0 {
		e = h
		goto a
	}
	o = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	switch o + 1 {
	case 0:
		t = 0
		goto c
	case 1:
		goto k
	default:
	}
	R = *(*int32)(unsafe.Add(a, _consts[101]))
	S = Fn9480(m, R)
	a = m.M
	Fn5228(m, S, 1, 16911769, 16913114, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = h
	goto j
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	if T&2 == 0 {
		r = o
		goto b
	}
	U = m.G0
	b = U - 16
	m.G0 = b
	V = base.I32_rem_u_s(l0, int32(257))
	c = V << 4
	u = c + 19661040
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	if p != 0 {
		goto l
	}
	v = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = v
	w = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if p == 0 {
		goto n
	}
	Fn5060(m, u)
	a = m.M
n:
	x = c + 19661044
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	if y == x {
		goto o
	}
	d = y
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d+-80)))
	if W != l0 {
		goto q
	}
	z = 4
	q = d + z
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i+z))) = A
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	C = 8
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b + C
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
q:
	if i != x {
		d = i
		goto p
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto r
	}
	D = j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = D
	if j == 1 {
		goto t
	}
	Fn5061(m, u)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == b+8 {
		goto u
	}
	f = E
v:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 4
	G = f + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(k+F))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	J = f + -76
	aa = Fn9358(m, J)
	a = m.M
	K = f + -4
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
	ac = Fn9349(m, f+-52)
	a = m.M
	ad = Fn9362(m, J)
	a = m.M
	if k != b+8 {
		f = k
		goto v
	}
u:
	m.G0 = b + 16
	r = o
	goto b
k:
	t = 4
	goto c
l:
	v = p
	goto m
r:
	D = 0
	goto s
g:
	N = L
	goto h
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, e, c, n, o, f, g, h, p, q, i, j, r, s int32
	var t int32
	var d int64
	_, _ = q, t
	k = m.G0
	b = k - 1072
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	o = Fn5582(m, n, 16809883, 16873797, b)
	a = m.M
	m.G0 = c + e
	if o < 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 1072
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	f = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l2 < 3 {
		goto b
	}
	g = 0
	h = Fn4726(m, 1777, 1778, 1906, g, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn1228(m, p)
	a = m.M
a:
	m.G0 = b + 1072
	return
b:
	Fn5089(m, l0, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 0 {
		goto c
	}
	Fn4730(m, i)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = Fn9501(m, j, 1, r-j, s)
	a = m.M
	goto a
}
func Fn5090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, w, o, x, c, y, b, d, e, p, q int32
	var f, r, s, t, z, u, g, v int32
	_ = w
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == h {
		v = h
		goto b
	}
	j = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = i - k
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto c
	}
	w = Fn9501(m, k, 1, l, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	return base.B2i32(l1 <= x-o)
b:
	return v
c:
	c = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 16777216 < b {
		goto d
	}
	d = b + 1024
e:
	if l1 < d {
		goto f
	}
	e = l1
g:
	if !(e <= b^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 3
		return 0
	}
	p = e + b
	q = Fn816(m, c, p)
	a = m.M
	if -1 < q {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	if q == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = t
	return t
d:
	d = int32(uint32(b) >> 3)
	goto e
f:
	e = d
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = 16
	g = z + u
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g + p
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = g + l
	v = 1
	goto b
}
func Fn5112(m *base.Module, l0 int32) float64 {
	a := m.M
	var t, b, e, u, v, f, h, w, x, y, i, z, n, o, A, d int32
	var p, q, B, c, C, r, D, j, E, F, G, H, I int32
	var J, K, k, l, s, g float64
	_, _, _ = D, G, I
	t = m.G0
	b = t - 256
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(u) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e + 1
	o = e
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = A
f:
	p = Fn5094(m, d, l0)
	a = m.M
	if p != 0 {
		goto g
	}
	g = float64(-1)
a:
	m.G0 = b + 256
	return g
h:
	n = Fn5094(m, 1, l0)
	a = m.M
	if n != 0 {
		o = n
		goto e
	}
	g = float64(-1)
	goto a
b:
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4467(m, z, 16926666)
	a = m.M
	g = float64(-1)
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h == w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = x
j:
	if i != -1 {
		d = i
		goto f
	}
	goto b
i:
	y = Fn9478(m, f)
	a = m.M
	i = y
	goto j
g:
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, b, p, d)
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(q)
	B = m.G0
	c = B - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[66])) = q
	J = Fn5800(m, b, c+44)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if C != b {
		k = J
		goto l
	}
	K = Fn5792(m, b, c+44)
	a = m.M
	k = K
l:
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if r != 48 {
		goto m
	}
	D = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b
n:
	l = float64(-1)
c:
	s = l
o:
	m.G0 = c + 48
	g = s
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j == b {
		goto p
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 0 {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4454(m, F, 17025171, c)
	a = m.M
	s = float64(-1)
	goto o
q:
	if j == b {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		I = Fn4454(m, H, 17025171, c+16)
		a = m.M
		goto n
	}
	if r != 68 {
		l = k
		goto c
	}
	l = k
	goto c
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, f, v, k, b, l, c, n, w, o, x, y, d, z, A, B int32
	var g, h, C, p, D, q, i, j, r, E, s, t, F, e int32
	u = m.G0
	f = u - 16
	m.G0 = f
	if l3 != 0 {
		goto d
	}
	k = 0
e:
	if l3 != 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l2+-1) < 2 {
		c = l1
		goto f
	}
b:
	b = 0
	l = Fn4625(m, l1, l2, b, l3, 19660900, 1, 2, b, b, f+4)
	a = m.M
	if l == b {
		e = b
		goto a
	}
	c = l
f:
	n = k + l2
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= l2 {
		goto g
	}
	i = n + -1
	j = 6
c:
	if i != 0 {
		goto h
	}
	t = 1
i:
	F = Fn5102(m, w, j, t)
	a = m.M
	e = F
a:
	m.G0 = f + 16
	return e
d:
	v = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	k = v
	goto e
g:
	o = n + -2
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = m.G0
	d = y - 16
	m.G0 = d
	z = Fn1789(m, x, d+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		g = z
		goto j
	}
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, B, 16788227)
	a = m.M
	g = -1
j:
	m.G0 = d + 16
	if g != -1 {
		i = o
		j = g
		goto c
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if p == h {
		q = h
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = D
k:
	if q != 0 {
		e = h
		goto a
	}
	i = o
	j = -1
	goto c
h:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = Fn2345(m, E)
	a = m.M
	if s < r {
		e = r
		goto a
	}
	t = s
	goto i
}
func Fn5269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, e, q, c, r, s, t, d, u int32
	var v, f int32
	var w, x, g, h int64
	_ = u
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[131])))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132])))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[133])))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[134])))
	o = *(*int32)(unsafe.Add(a, uint32(l1+888)))
	if o == 0 {
	} else {
		base.MemoryCopy(m, l1, int32(17278496), int32(182168))
		*(*int64)(unsafe.Add(a, uint32(l1))) = 8750607829840520312
	}
	Fn4861(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132]))) = k
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[133]))) = l
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[134]))) = n
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[21]))) = 4294967298
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[135]))) = e
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[136]))) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[137]))) = e
		g = -1
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[138]))) = g
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[139]))) = g
		q = m.G0
		c = q - 16
		m.G0 = c
		r = *(*int32)(unsafe.Add(a, _consts[109]))
		if r != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[109])) = 1
			s = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
			if s != 0 {
			} else {
				t = 1
				*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(t)
			}
			d = 19666336
			u = Fn9331(m, d)
			a = m.M
			v = Fn9332(m, d, 19551284)
			a = m.M
			if v != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[111])) = d
			}
		}
		f = Fn9342(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		m.G0 = c + 16
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[131]))) = j
		*(*int32)(unsafe.Add(a, uint32(l1+944))) = f
		*(*int32)(unsafe.Add(a, uint32(l1+888))) = 1
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	} else {
		w = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
	}
	m.G0 = b + 16
	return
}
func Fn5304(m *base.Module, l0 int64) int32 {
	a := m.M
	var v, d, w, h, k, x, l, n, e, o, f, y, g, z, p, q int32
	var r, c, b, A, s, i, B, t, C, u, D, E, F, j int32
	var G int64
	_, _, _, _, _, _ = w, x, y, z, A, F
	v = m.G0
	d = v - 16
	m.G0 = d
	if l0 < 0 {
		goto e
	}
	w = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if h != 0 {
		goto f
	}
	k = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(k)
	if h == 0 {
		goto h
	}
	x = Fn5057(m, 19666088, -1, 0)
	a = m.M
h:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	if n == l {
		f = l
		goto a
	}
	e = n
i:
	G = *(*int64)(unsafe.Add(a, uint32(e+3648)))
	if l0 != G {
		goto j
	}
	f = e
a:
	y = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	z = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	p = g
l:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(p)
	if g == 1 {
		goto b
	}
	q = 19666088
	r = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if r&1 == 0 {
		goto c
	}
	c = r
m:
	if c&2 == 0 {
		goto n
	}
	Fn5157(m, q, 1905, q)
	a = m.M
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	t = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if t == i {
		u = i
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = C
o:
	if u != 0 {
		j = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = l0
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[142]))
	F = Fn4454(m, E, 16922122, d)
	a = m.M
	j = D
d:
	m.G0 = d + 16
	return j
f:
	k = h
	goto g
p:
	f = 0
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(e+3644)))
	if o != 0 {
		e = o
		goto i
	}
	goto p
k:
	p = 0
	goto l
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto c
n:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	A = base.B2i32(b == c&255)
	if b == c&255 {
		goto r
	}
	s = b
s:
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(s)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto m
	}
	goto q
r:
	s = 0
	goto s
}
func Fn5439(m *base.Module, l0 int64, l1 int32) int64 {
	var e, a, f, g, h, i, v, w, j, x, y, b, k, l, n, o int64
	var p, q, c, r, s, t, u, d int64
	switch l1 {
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
	p = 1000
	q = base.I64_div_u_s(l0, p)
	return q + base.I64_extend_i32_u(base.B2i32(l0-q*p != 0))
a:
	return d
b:
	if l0 < 0 {
		goto f
	}
	y = base.I64_div_u_s(l0, int64(1000))
	return y
c:
	if l0 < 0 {
		goto g
	}
	i = 1000
	v = base.I64_div_u_s(l0, i)
	w = base.I64_rem_u_s(l0, i)
	return v + base.I64_extend_i32_u(base.B2i32(w != 0))
d:
	e = 1000
	a = base.I64_div_s(l0, e)
	f = l0 - a*e
	g = f >> 63
	h = f ^ g - g
	if 500 < uint64(h) {
		goto h
	}
	if a&1 == 0 {
		d = a
		goto a
	}
	if h != 500 {
		d = a
		goto a
	}
h:
	if !(l0 < 0) {
		return a + 1
	}
	return a + -1
g:
	j = 0
	x = base.I64_div_u_s(j-l0, int64(1000))
	return j - x
f:
	b = 0
	k = b - l0
	l = 1000
	n = base.I64_div_u_s(k, l)
	if k-n*l != b {
		goto i
	}
	o = b
j:
	return o - n
i:
	o = -1
	goto j
e:
	c = 0
	r = c - l0
	s = 1000
	t = base.I64_div_u_s(r, s)
	if r-t*s != c {
		goto k
	}
	u = c
l:
	d = u - t
	goto a
k:
	u = -1
	goto l
}
func Fn5440(m *base.Module, l0 int64, l1 int32) int64 {
	var e, a, f, g, h, i, v, w, j, x, y, b, k, l, n, o int64
	var p, q, c, r, s, t, u, d int64
	switch l1 {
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
	p = 1000000
	q = base.I64_div_u_s(l0, p)
	return q + base.I64_extend_i32_u(base.B2i32(l0-q*p != 0))
a:
	return d
b:
	if l0 < 0 {
		goto f
	}
	y = base.I64_div_u_s(l0, int64(1000000))
	return y
c:
	if l0 < 0 {
		goto g
	}
	i = 1000000
	v = base.I64_div_u_s(l0, i)
	w = base.I64_rem_u_s(l0, i)
	return v + base.I64_extend_i32_u(base.B2i32(w != 0))
d:
	e = 1000000
	a = base.I64_div_s(l0, e)
	f = l0 - a*e
	g = f >> 63
	h = f ^ g - g
	if 500000 < uint64(h) {
		goto h
	}
	if a&1 == 0 {
		d = a
		goto a
	}
	if h != 500000 {
		d = a
		goto a
	}
h:
	if !(l0 < 0) {
		return a + 1
	}
	return a + -1
g:
	j = 0
	x = base.I64_div_u_s(j-l0, int64(1000000))
	return j - x
f:
	b = 0
	k = b - l0
	l = 1000000
	n = base.I64_div_u_s(k, l)
	if k-n*l != b {
		goto i
	}
	o = b
j:
	return o - n
i:
	o = -1
	goto j
e:
	c = 0
	r = c - l0
	s = 1000000
	t = base.I64_div_u_s(r, s)
	if r-t*s != c {
		goto k
	}
	u = c
l:
	d = u - t
	goto a
k:
	u = -1
	goto l
}
func Fn5482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, e, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	if l1 != 1 {
		goto c
	}
	if b != 19632768 {
		goto d
	}
	f = 176
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(g)
	return
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[143]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(u)
	e = l2 + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v&7<<1)+uint32(_consts[144]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(b+208)))
	if l == 0 {
		goto b
	}
	if b != 19608672 {
		goto e
	}
	n = 175
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	o = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(o)
	return
d:
	if 32767 < l3 {
		goto a
	}
	if b != 19600612 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	if h != 0 {
		goto f
	}
	d = 1
g:
	if d == 0 {
		goto a
	}
	j = 174
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	k = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(k)
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	d = base.B2i32(i != 0)
	goto g
b:
	r = 178
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	s = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(s)
	return
e:
	if b != 19637168 {
		goto b
	}
	p = 177
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(p)
	q = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(q)
	return
}
func Fn5591(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, d, G, H, c, I, q, J, r, i, K, s, L, t, N, O int32
	var e, u, P, Q, R, v, S, j, w, T, k, b, U, V, x, f int32
	var y, W, X, Y, Z, aa, ab, ac, z, l, A, B, ad, ae, af, C int32
	var n, D, g, ag, ah, o, h, ai, E, p int32
	_, _, _, _, _, _, _ = J, L, O, T, V, ag, ai
	F = m.G0
	d = F - 4096
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, _consts[147]))
	if G != 0 {
		goto i
	}
	H = m.G0
	c = H - 144
	m.G0 = c
	I = Fn8695(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(I)
	q = c + 32
	J = Fn9512(m, q, 99, 16850329, c+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = 384
	r = -1
	i = Fn9273(m, q, 285216769, c)
	a = m.M
	if i == r {
		e = r
		goto a
	}
	K = 0
	s = Fn9462(m, i, 16939967)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[147])) = s
	if s != 0 {
		goto j
	}
	L = Fn9191(m, i)
	a = m.M
	e = -1
a:
	m.G0 = c + 144
	if e != 0 {
		p = e
		goto c
	}
i:
	u = 16848548
	P = int32(*(*int8)(unsafe.Add(a, _consts[148])))
	Q = Fn9529(m, 16938844, P, 4)
	a = m.M
	if Q != 0 {
		goto k
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	b = R
l:
	if b != 0 {
		goto m
	}
	p = -1
c:
	m.G0 = d + 4096
	return p
j:
	t = Fn5711(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[149])) = t
	if t != 0 {
		e = K
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[147]))
	O = Fn9472(m, N)
	a = m.M
	e = -2
	goto a
m:
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	V = Fn5057(m, U, -1, 0)
	a = m.M
	x = Fn9494(m, d, 1, 4096, b)
	a = m.M
	if x == 0 {
		goto d
	}
	f = x
n:
	y = -1
	W = *(*int32)(unsafe.Add(a, _consts[147]))
	X = Fn9501(m, d, 1, f, W)
	a = m.M
	if uint32(X) < uint32(f) {
		g = y
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[147]))
	Z = Fn9475(m, Y)
	a = m.M
	if Z != 0 {
		g = y
		goto b
	}
	if 4095 < uint32(f) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < aa {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ab
f:
	if int32(uint32(l)>>4)&1 == 0 {
		goto e
	}
	g = 0
b:
	ag = Fn9472(m, b)
	a = m.M
	ah = 0
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ai = base.B2i32(h == 1)
	if h == 1 {
		goto p
	}
	E = h
q:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	if h == 1 {
		goto r
	}
	Fn5083(m, o)
	a = m.M
r:
	p = g
	goto c
k:
	v = 0
	S = Fn9482(m, u)
	a = m.M
	j = Fn9274(m, l0, S)
	a = m.M
	if j < v {
		k = v
		goto g
	}
	w = Fn9462(m, j, u)
	a = m.M
	if w != 0 {
		k = w
		goto g
	}
	T = Fn9191(m, j)
	a = m.M
	k = 0
g:
	b = k
	goto l
d:
	B = -1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B < ad {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ae
h:
	if int32(uint32(n)>>5)&1 != 0 {
		goto t
	}
	D = 0
u:
	g = D
	goto b
e:
	A = Fn9494(m, d, 1, 4096, b)
	a = m.M
	if A != 0 {
		f = A
		goto n
	}
	goto d
o:
	ac = Fn9469(m, b)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		l = z
		goto f
	}
	Fn9470(m, b)
	a = m.M
	l = z
	goto f
s:
	af = Fn9469(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if af == 0 {
		n = C
		goto h
	}
	Fn9470(m, b)
	a = m.M
	n = C
	goto h
t:
	D = B
	goto u
p:
	E = ah
	goto q
}
func Fn5623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, n, d, w, x, y, e, h, i, ab, z, o, ac, A, B, ad int32
	var ae, af, C, D, E, j, F, G, p, H, q, I, k, l, ag, ah int32
	var J, b, K, L, N, O, r, P, ai, Q, aj, f, R, s, S, t int32
	var ak, T, U, al, am, an, V, ao, ap, aq, c, W, ar, as, X, at int32
	var Y, u, au, av, v, Z, g int32
	aa = m.G0
	n = aa - 16
	m.G0 = n
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		y = l1
		goto f
	}
c:
	d = 0
	w = 1
	x = Fn4625(m, l1, l2, d, l3, 19849964, w, w, d, d, n+12)
	a = m.M
	if x == d {
		g = d
		goto a
	}
	y = x
f:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = m.G0
	z = 16
	o = ab - z
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ac = Fn5582(m, i, 16871225, h, h)
	a = m.M
	m.G0 = o + z
	if -1 < ac {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	B = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if B != 0 {
		goto h
	}
	ad = Fn4470(m, 0, A)
	a = m.M
	C = ad
i:
	if C == 0 {
		g = h
		goto a
	}
	D = 0
	E = i + 88
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if j == D {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	g = 19619644
a:
	m.G0 = n + 16
	return g
g:
	p = *(*int32)(unsafe.Add(a, uint32(i+8)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	if H != 0 {
		c = H
		goto j
	}
	q = 0
	I = 0
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	if l == I {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = ah + -1
	Fn2386(m, l)
	a = m.M
	b = l
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	r = b + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = r
	P = b + -4
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ai&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = q
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	Q = K + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = r
	f = b
m:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = f
	if f == 0 {
		g = q
		goto a
	}
	R = f + -8
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	if s == 0 {
		goto n
	}
	S = -4
	t = f + S
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	T = ak & S
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	U = s + 4
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = al&3 | T
	am = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = am
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	V = an + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + -1
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ap & 1
n:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	c = aq
j:
	W = 0
	if e == W {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+84)))
	if as&33554432 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
o:
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if at <= u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = u + 1
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(au+u<<2))) = e
	v = 0
e:
	if v < 0 {
		goto q
	}
	Z = 19619644
r:
	g = Z
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	af = Fn4470(m, ae, A)
	a = m.M
	C = af
	goto i
s:
	f = I
	goto m
k:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		goto s
	}
	b = J
	goto l
d:
	Fn4503(m, 16937432, 569)
	a = m.M
	v = -1
	goto e
p:
	av = Fn1700(m, c, e)
	a = m.M
	v = av
	goto e
q:
	Z = W
	goto r
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, d, b, r, J, s, K, L, t, N, n, f, O, c, j, P int32
	var o, u, Q, R, S, v, w, p, x, T, U, e, g, h, V, W int32
	var i, X, y, Y, z, Z, A, k, B, C, aa, ab, D, ac, E, F int32
	var q, G, H, l int32
	_, _, _, _, _ = Q, R, T, U, ac
	I = m.G0
	d = I - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[5]))
	if l3 != 0 {
		goto e
	}
	r = 19619644
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if K&8 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+28)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if t != 0 {
		goto h
	}
g:
	N = Fn889(m, b, l0, d+4, 3, 0)
	a = m.M
	g = N
i:
	if g != 0 {
		goto j
	}
	h = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = Fn5581(m, V, 16901921, h, h)
	a = m.M
	if W < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))))
	if X == 4 {
		goto k
	}
	y = 0
	Y = Fn5066(m, i+114052, 1889, y)
	a = m.M
	if Y < y {
		goto b
	}
k:
	Fn5327(m, i)
	a = m.M
	z = b + 72
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + 80
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153]))) = 0 - base.B2i32(Z != C) + aa
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	if ab != 0 {
		goto l
	}
	D = C
m:
	ac = Fn4952(m, 6, D)
	a = m.M
	Fn5328(m, i)
	a = m.M
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	l = -1
c:
	m.G0 = d + 16
	return l
e:
	r = l3
	goto f
h:
	n = 0
	f = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d+4, 3, n)
	a = m.M
	O = m.G0
	c = O - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if f != 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if P != 0 {
		e = 0
		goto a
	}
o:
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	Q = Fn4459(m, b, u, 16854222, c+16)
	a = m.M
	e = o
a:
	m.G0 = c + 64
	g = e
	goto i
n:
	if j == 0 {
		e = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if S == 0 {
		e = f
		goto a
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
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	T = Fn4489(m, b, x, 16794399, c+48)
	a = m.M
	e = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	R = Fn4459(m, b, u, 16854176, c)
	a = m.M
	e = o
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	U = Fn4489(m, b, x, 16794356, c+32)
	a = m.M
	e = p
	goto a
j:
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		l = q
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		l = q
		goto c
	}
	Fn2323(m, g)
	a = m.M
	l = q
	goto c
l:
	D = 24607
	goto m
}
func Fn5759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, r, e, g, s, t, h, f, u, v, w, x, y int32
	var z, d, A, i, j, k, c, b, B, l int32
	_, _, _, _, _, _ = r, s, u, z, A, B
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, l1)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	q = Fn9335(m, p)
	a = m.M
	if q != 0 {
		goto a
	}
	r = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if e != 0 {
		goto d
	}
	g = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(g)
	if e == 0 {
		goto f
	}
	s = Fn5057(m, 19670912, -1, 0)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	if t == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	if h == 0 {
		goto b
	}
	f = Fn4722(m, h, l1)
	a = m.M
	if f == 0 {
		goto b
	}
	u = 5748
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[158])) = v - w
	x = *(*int32)(unsafe.Add(a, _consts[159]))
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[y].(func(*base.Module, int32, int32))(m, x, f)
	a = m.M
b:
	z = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	A = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	i = d
h:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(i)
	if d == 1 {
		goto a
	}
	j = 19670912
	k = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if k&1 == 0 {
		goto c
	}
	c = k
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, j, 1905, j)
	a = m.M
a:
	return
d:
	g = e
	goto e
g:
	i = 0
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
	b = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	B = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	l = b
m:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(l)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	l = 0
	goto m
}
func Fn5784(m *base.Module) int32 {
	a := m.M
	var s, b, t, f, g, u, v, h, i, w, x, j, k, y, z, l int32
	var n, A, B, C, D, E, e, F, o, p, q, d, c, G, r, H int32
	_, _, _, _, _, _ = t, u, D, E, F, G
	s = m.G0
	b = s - 16
	m.G0 = b
	t = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if f != 0 {
		goto c
	}
	g = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(g)
	if f == 0 {
		goto e
	}
	u = Fn5057(m, 19670912, -1, 0)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	if v == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[161]))
	i = 4
	w = *(*int32)(unsafe.Add(a, uint32(h+i)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, _consts[162]))
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(j+k)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	n = 4
	A = *(*int32)(unsafe.Add(a, uint32(l+n)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w<<2 + x<<(uint(i)%32) + 40 + (y<<2 + z<<(uint(k)%32) + 40) + (A<<2 + B<<(uint(n)%32) + 40)
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	D = Fn4725(m, C, 2034, b+12)
	a = m.M
g:
	E = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	F = base.B2i32(e == 1)
	if e == 1 {
		goto h
	}
	o = e
i:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(o)
	if e == 1 {
		goto a
	}
	p = 19670912
	q = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if q&1 == 0 {
		goto b
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn5157(m, p, 1905, p)
	a = m.M
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return H
c:
	g = f
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
h:
	o = 0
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
	c = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	G = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	r = c
n:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(r)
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
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, as, c, r, L, N, at, au, O, P, Q, R, S, i, d, s int32
	var t, T, u, v, w, x, y, U, V, W, av, z, j, A, B, b int32
	var C, f, X, Y, aw, ax, ay, Z, aa, ab, az, ac, ad, e, D, E int32
	var F, G, ae, af, ag, ah, k, H, I, ai, aj, aA, l, n, ak, o int32
	var p, aB, aC, aD, al, J, K, q, am, aE, an, ao, ap, aq, ar, aF int32
	var h int32
	_, _ = aE, aF
	g = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	r = c + 8
	L = 1
	N = 2
	at = *(*int32)(unsafe.Add(a, _consts[164]))
	if at < 1 {
		goto j
	}
	au = Fn3396(m, l0, r, g, g, L, N)
	a = m.M
	j = au
c:
	if j != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	h = g
a:
	m.G0 = c + 16
	return h
l:
	B = 0
	b = Fn9316(m, A, B)
	a = m.M
	Fn2578(m, A)
	a = m.M
	if b == B {
		h = B
		goto a
	}
	C = c + 12
	f = c + 4
	X = 0
	Y = 2
	aw = *(*int32)(unsafe.Add(a, _consts[164]))
	if aw < 1 {
		goto m
	}
	ax = Fn9540(m, b)
	a = m.M
	ay = Fn3394(m, b, ax, C, f, X, Y)
	a = m.M
	o = ay
d:
	if o == 0 {
		goto n
	}
	Fn9581(m, b)
	a = m.M
o:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	h = aB
	goto a
e:
	j = z
	goto c
g:
	Fn2578(m, d)
	a = m.M
	z = -2
	goto e
p:
	av = Fn5827(m, l0, r, g, g, L, N)
	a = m.M
	z = av
	goto e
j:
	O = *(*int32)(unsafe.Add(a, _consts[165]))
	if O != -1 {
		Q = O
		goto q
	}
	P = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[165])) = P
	Q = P
q:
	if Q == 0 {
		goto p
	}
	R = 1
	switch R {
	case 0:
		goto r
	case 1:
		S = R
	default:
		z = -3
		goto e
	}
s:
	i = Fn9555(m, l0)
	a = m.M
	d = Fn2575(m, i+1)
	a = m.M
	if d != 0 {
		goto t
	}
	j = -1
	goto c
r:
	S = 0
	goto s
t:
	if i == 0 {
		V = d
		goto u
	}
	if S != 0 {
		goto v
	}
	s = l0
	t = 0
w:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 127 < T {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(T)
	u = t + 1
	if i != u {
		s = s + 4
		t = u
		goto w
	}
	U = u
x:
	V = d + U
u:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	j = W
	goto c
v:
	v = l0
	w = 0
y:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x < 128 {
		goto z
	}
	if x&2147483520 != 56448 {
		goto g
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(x)
	y = w + 1
	if i != y {
		v = v + 4
		w = y
		goto y
	}
	U = y
	goto x
A:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(aC) < uint32(l2) {
		goto B
	}
	Fn2578(m, p)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	h = aD
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9581(m, b)
	a = m.M
	if p != 0 {
		goto A
	}
	goto o
f:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if f == ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = (n - e) >> 2
C:
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	o = 0
	goto d
b:
	o = l
	goto d
D:
	aA = Fn5818(m, b, C, f, X, Y)
	a = m.M
	l = aA
	goto b
m:
	Z = *(*int32)(unsafe.Add(a, _consts[165]))
	if Z != -1 {
		ab = Z
		goto E
	}
	aa = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[165])) = aa
	ab = aa
E:
	if ab == 0 {
		goto D
	}
	az = Fn9540(m, b)
	a = m.M
	switch int32(1) {
	case 0:
		goto F
	case 1:
		ac = 0
	default:
		l = -3
		goto b
	}
G:
	ad = az + 1
	if uint32(ad) <= 536870911 {
		goto H
	}
	o = -1
	goto d
F:
	ac = 1
	goto G
H:
	e = Fn2575(m, ad<<2)
	a = m.M
	if e == 0 {
		l = -1
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D == 0 {
		n = e
		goto f
	}
	if ac != 0 {
		goto I
	}
	E = b + 1
	F = e
	G = D
J:
	ae = G & 255
	if base.I32_extend8_s(G) < 0 {
		goto K
	}
	af = ae
L:
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	ag = F + 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ah != 0 {
		E = E + 1
		F = ag
		G = ah
		goto J
	}
	n = ag
	goto f
I:
	k = 0
	H = e
	I = D
M:
	if base.I32_extend8_s(I) < 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I & 255
	ai = H + 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+1+k))))
	if aj == 0 {
		n = ai
		goto f
	}
	k = k + 1
	H = ai
	I = aj
	goto M
K:
	af = ae | 56320
	goto L
N:
	Fn2578(m, e)
	a = m.M
	if f == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
O:
	l = -2
	goto b
B:
	al = 0
	if l2 == al {
		aq = al
		ar = l1
		goto h
	}
	J = p
	K = l2
	q = l1
P:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if am != 0 {
		goto Q
	}
	aE = Fn9565(m, q, 0, K)
	a = m.M
R:
	Fn2578(m, p)
	a = m.M
	h = l1
	goto a
h:
	aF = Fn9565(m, ar, 0, aq)
	a = m.M
	goto R
i:
	aq = 0
	ar = ao
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 4
	ao = q + an
	ap = K + -1
	if ap != 0 {
		J = J + an
		K = ap
		q = ao
		goto P
	}
	goto i
	goto i
}
func Fn5907(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, u, v, b, c, h, i, j, d, k, l, n, e, o, p int32
	var q, f, r, s int32
	_ = u
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto e
	}
	t = Fn2866(m, g, 19619052)
	a = m.M
	if t != 0 {
		goto e
	}
	u = Fn4492(m)
	a = m.M
	b = 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	j = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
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
	n = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
	q = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = v
	goto f
}
func Fn5934(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, u, i, j, v, w, x, k, y, z, A, B int32
	var C, l, c, n, o, p, d, q, r, D, s, t int32
	_ = B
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
		x = *(*int32)(unsafe.Add(a, _consts[17]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+88))))
	if A != 1 {
	} else {
		B = Fn8724(m, l0+8)
		a = m.M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Fn2582(m, C)
	a = m.M
	l = l0 + 72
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
	p = l0 + 64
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
	D = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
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
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, i, y, z, j, e, n, k, o, p, A, q, d, l, h, B int32
	var b, C, r, f, D, E, s, t, F, u, v, G, H, I, c, J int32
	var K, w, g int32
	_, _, _, _ = F, G, H, I
	x = m.G0
	i = x - 16
	m.G0 = i
	if l3 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = y + l2
c:
	e = 0
	n = 1
	k = Fn4625(m, l1, l2, e, l3, 19854984, n, n, e, e, i+8)
	a = m.M
	if k == e {
		g = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if j == 1 {
		d = o
		l = 0
		goto d
	}
	p = 0
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	q = Fn2345(m, A)
	a = m.M
	if q < p {
		g = p
		goto b
	}
	d = o
	l = q
d:
	h = 16839839
	B = m.G0
	b = B - 64
	m.G0 = b
	if d != 0 {
		goto f
	}
	C = Fn5303(m)
	a = m.M
	f = C
g:
	D = Fn5287(m, f)
	a = m.M
	if D == 0 {
		goto h
	}
	if l == 0 {
		c = f
		goto a
	}
	E = Fn5288(m, f)
	a = m.M
	if E == 5 {
		c = f
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	F = Fn4454(m, t, 16841643, b)
	a = m.M
	c = s
a:
	m.G0 = b + 64
	if c != 0 {
		goto j
	}
	g = 0
b:
	m.G0 = i + 16
	return g
e:
	if l1 == 0 {
		j = l2
		goto c
	}
	if l2 != 1 {
		j = l2
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = z
	l = 0
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(c+3704)))
	if base.B2i32(J != 0) == 0 {
		goto k
	}
	g = 19571608
	goto b
f:
	r = Fn5305(m, d)
	a = m.M
	if r != 0 {
		f = r
		goto g
	}
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	I = Fn4454(m, t, 16960397, b+16)
	a = m.M
	c = s
	goto a
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[166]))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
		G = Fn4454(m, v, 17003731, b+32)
		a = m.M
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	H = Fn4454(m, v, 17003773, b+48)
	a = m.M
	c = u
	goto a
k:
	K = *(*int32)(unsafe.Add(a, _consts[115]))
	if c != K {
		goto l
	}
	w = 19571608
m:
	g = w
	goto b
l:
	w = 19571624
	goto m
}
func Fn6015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, d, l, e, f, n, o, p, q, r, c int32
	_, _, _, _ = k, n, o, p
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&16 != 0 {
		d = 0
		l = Fn3333(m, l2, d, d)
		a = m.M
		if l == 2 {
			p = Fn3333(m, l2, b+44, 1)
			a = m.M
			if l1 < 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				r = *(*int32)(unsafe.Add(a, uint32(b)+44))
				*(*int32)(unsafe.Add(a, uint32(q+l1<<2))) = r
			}
			c = 0
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[2]))
			f = *(*int32)(unsafe.Add(a, uint32(l2+8)))
			if f == 1 {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
				o = Fn4454(m, e, 16842332, b+16)
				a = m.M
				c = -1
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
				n = Fn4454(m, e, 16918345, b+32)
				a = m.M
				c = -1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn4454(m, j, 16952122, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 48
	return c
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, p, q, r, i, s, G, t, j, k, H, u, v, I int32
	var J, w, l, d, b, K, L, N, O, P, Q, R, S, T, U, V int32
	var x, W, y, z, A, X, B, n, C, Y, D, Z, c, o, aa, ab int32
	var E, F, ac, ad, ae, af, e int32
	_, _ = O, Z
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == l0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto i
	}
	h = f
j:
	if h != l0 {
		goto k
	}
	k = 1
d:
	if k == 0 {
		H = Fn6056(m, l1, l2)
		a = m.M
		return H
	}
h:
	u = 20
	v = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	I = *(*int32)(unsafe.Add(a, uint32(l2+u)))
	if v == I {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, J, 16921486)
	a = m.M
	return -1
b:
	k = j
	goto d
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r < 1 {
		j = q
		goto b
	}
	i = g + 16
	s = r
m:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == l0 {
		goto n
	}
	t = s + -1
	if t == 0 {
		j = q
		goto b
	}
	i = i + 4
	s = t
	goto m
o:
	j = base.B2i32(l0 == 19638760)
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if p != 0 {
		h = p
		goto j
	}
	goto o
n:
	k = 1
	goto d
l:
	w = 8
	l = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+w)))
	if d^2147483647 < l {
		goto p
	}
	b = d + l
	K = *(*int32)(unsafe.Add(a, uint32(v+4)))
	L = base.I32_div_s(int32(2147483647), K)
	if b <= L {
		goto q
	}
p:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = Fn1228(m, N)
	a = m.M
	return -1
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if P < 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b == Q {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn4467(m, R, 16809213)
	a = m.M
	c = -1
a:
	if c == -1 {
		e = -1
		goto c
	}
	o = 0
	if d < 1 {
		e = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	E = ab * d
	if E == 0 {
		e = o
		goto c
	}
	F = 12
	ac = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l2+F)))
	base.MemoryCopy(m, ac+ae*l, af, E)
	e = o
c:
	return e
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if S < b {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b+16 <= T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if U != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
		c = 0
		goto a
	}
f:
	if b == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		Fn2582(m, V)
		a = m.M
		x = 0
		*(*int32)(unsafe.Add(a, uint32(l1+16))) = x
		*(*int64)(unsafe.Add(a, uint32(l1+8))) = 0
		c = x
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(W+y)))
	A = 7
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A < X {
		goto r
	}
	B = 3
s:
	n = b>>(uint(y)%32) + b + B
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(z)*base.I64_extend_i32_u(n))>>32)) != 0 {
		goto g
	}
	C = n * z
	if C < 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	D = Fn2581(m, Y, C)
	a = m.M
	if D != 0 {
		goto t
	}
g:
	Z = Fn4493(m)
	a = m.M
	c = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = D
	c = 0
	goto a
r:
	B = A
	goto s
}
func Fn6081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, s, R, f, S, h, T, t, u, i, v, w, U, j int32
	var V, x, W, X, Y, Z, k, aa, ab, y, l, g, n, z, c, A int32
	var B, ac, o, b, C, D, E, F, ad, G, d, ae, H, I, J, af int32
	var ag, K, L, N, O, p, P, ah, Q, ai int32
	_ = Z
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = 19857096
	R = m.G0
	f = R - 16
	m.G0 = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if S&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if T == s {
		k = h
		goto c
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(e+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto b
	}
	i = t + 20
	v = u + -1
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if U&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if j == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if V == s {
		k = j
		goto c
	}
d:
	x = v + -1
	if x != 0 {
		i = i + 4
		v = x
		goto j
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn4454(m, Y, 16899538, f)
	a = m.M
	k = X
c:
	m.G0 = f + 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = 0
	if y < r {
		goto k
	}
	l = y
l:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if l < g {
		goto m
	}
	n = g
n:
	z = g & (g >> 31)
	c = n - z
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if -1 < c {
		goto o
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	d = 0
e:
	if d == 0 {
		goto p
	}
	if n < 1 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	I = H * c
	if I == 0 {
		goto f
	}
	J = 12
	af = *(*int32)(unsafe.Add(a, uint32(d+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	base.MemoryCopy(m, af, ag+H*z, I)
f:
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ah&3
	Q = K + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = p
p:
	return d
k:
	l = r
	goto l
m:
	n = l
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ac = base.I32_div_s(int32(2147483647), B)
	if ac < c {
		goto a
	}
	o = 0
	b = Fn2863(m, ab, o)
	a = m.M
	if b == o {
		G = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	d = b
	goto e
g:
	d = G
	goto e
a:
	ad = Fn4493(m)
	a = m.M
	G = ad
	goto g
q:
	C = B * c
	if -1 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
s:
	D = Fn2579(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto r
	}
	goto h
	goto h
}
func Fn6083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, s, R, f, S, h, T, t, u, i, v, w, U, j int32
	var V, x, W, X, Y, Z, k, aa, ab, y, l, g, n, z, c, A int32
	var B, ac, o, b, C, D, E, F, ad, G, d, ae, H, I, J, af int32
	var ag, K, L, N, O, p, P, ah, Q, ai int32
	_ = Z
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = 19857096
	R = m.G0
	f = R - 16
	m.G0 = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if S&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if T == s {
		k = h
		goto c
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(e+172)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 2 {
		goto b
	}
	i = t + 20
	v = u + -1
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if U&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(w+448)))
	if j == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if V == s {
		k = j
		goto c
	}
d:
	x = v + -1
	if x != 0 {
		i = i + 4
		v = x
		goto j
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn4454(m, Y, 16899538, f)
	a = m.M
	k = X
c:
	m.G0 = f + 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = 0
	if y < r {
		goto k
	}
	l = y
l:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if l < g {
		goto m
	}
	n = g
n:
	z = g & (g >> 31)
	c = n - z
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if -1 < c {
		goto o
	}
	Fn4503(m, 16938161, 807)
	a = m.M
	d = 0
e:
	if d == 0 {
		goto p
	}
	if n < 1 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	I = H * c
	if I == 0 {
		goto f
	}
	J = 12
	af = *(*int32)(unsafe.Add(a, uint32(d+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	base.MemoryCopy(m, af, ag+H*z, I)
f:
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	P = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ah&3
	Q = K + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = p
p:
	return d
k:
	l = r
	goto l
m:
	n = l
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ac = base.I32_div_s(int32(2147483647), B)
	if ac < c {
		goto a
	}
	o = 0
	b = Fn2863(m, ab, o)
	a = m.M
	if b == o {
		G = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	d = b
	goto e
g:
	d = G
	goto e
a:
	ad = Fn4493(m)
	a = m.M
	G = ad
	goto g
q:
	C = B * c
	if -1 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
s:
	D = Fn2579(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto r
	}
	goto h
	goto h
}
func Fn6086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, N, O, l, P, Q, R, d, n, b, c, S, T, U, V int32
	var W, X, Y, o, Z, p, q, r, aa, s, f, t, ab, u, ac, e int32
	var v, g, h, ad, w, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, x, y, z, ar, A, i, B, as, C, at, au, D, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, E, F, G, aF, H, j, I, aG int32
	var J, aH, k int32
	_, _, _ = ac, at, aH
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&2 == 0 {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, O, 16785058)
		a = m.M
		return N
	}
	l = 19619644
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&2 != 0 {
		goto n
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	d = -1
o:
	if d < 1 {
		k = l
		goto d
	}
	n = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	c = b + d
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if S < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == T {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn4467(m, U, 16809213)
	a = m.M
	e = -1
a:
	if e != -1 {
		goto p
	}
	return 0
d:
	return k
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = R
	goto o
p:
	v = 0
	g = v
	h = v - d
q:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	w = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+g)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+w)))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, h+ad, af)
	a = m.M
	if ai == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aj < 1 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn4467(m, al, 16809213)
	a = m.M
b:
	return 0
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if V < c {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+16 <= W {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		e = 0
		goto a
	}
g:
	if c == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, Y)
		a = m.M
		o = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		e = o
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(Z+p)))
	r = 7
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < aa {
		goto s
	}
	s = 3
t:
	f = c>>(uint(p)%32) + c + s
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(q)*base.I64_extend_i32_u(f))>>32)) != 0 {
		goto h
	}
	t = f * q
	if t < 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn2581(m, ab, t)
	a = m.M
	if u != 0 {
		goto u
	}
h:
	ac = Fn4493(m)
	a = m.M
	e = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	e = 0
	goto a
s:
	s = r
	goto t
v:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn4467(m, aw, 16857018)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ax < 1 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, _consts[167]))
	Fn4467(m, az, 16809213)
	a = m.M
c:
	k = av
	goto d
r:
	au = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != au {
		goto v
	}
	D = h + 1
	if D != 0 {
		g = g + 4
		h = D
		goto q
	}
	k = l
	goto d
f:
	am = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if am < b {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		goto b
	}
j:
	if b == 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, ap)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = 4
	y = *(*int32)(unsafe.Add(a, uint32(aq+x)))
	z = 7
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z < ar {
		goto w
	}
	A = 3
x:
	i = b>>(uint(x)%32) + b + A
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y)*base.I64_extend_i32_u(i))>>32)) != 0 {
		goto k
	}
	B = i * y
	if B < 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = Fn2581(m, as, B)
	a = m.M
	if C != 0 {
		goto y
	}
k:
	at = Fn4493(m)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = C
	goto b
w:
	A = z
	goto x
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aA < b {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+16 <= aB {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		goto c
	}
l:
	if b == 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2582(m, aD)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(aE+E)))
	G = 7
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G < aF {
		goto z
	}
	H = 3
A:
	j = b>>(uint(E)%32) + b + H
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(F)*base.I64_extend_i32_u(j))>>32)) != 0 {
		goto m
	}
	I = j * F
	if I < 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = Fn2581(m, aG, I)
	a = m.M
	if J != 0 {
		goto B
	}
m:
	aH = Fn4493(m)
	a = m.M
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = J
	goto c
z:
	H = G
	goto A
}
func Fn6143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, c, e, i, j, k, l, n, o, p, q, r, g, v int32
	var s, w, t, u, f int32
	d = 0
	b = Fn591(m, l1)
	a = m.M
	if b == d {
		f = d
		goto a
	}
	h = Fn592(m, b)
	a = m.M
	if h == 0 {
		goto b
	}
	c = h
f:
	e = Fn6141(m, l0, c)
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
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		f = d
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		f = d
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return f
b:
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
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if s == g {
		t = g
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = w
h:
	if t != 0 {
		goto i
	}
	u = 19619644
j:
	f = u
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	p = Fn592(m, b)
	a = m.M
	if p != 0 {
		c = p
		goto f
	}
	goto b
i:
	u = g
	goto j
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ab, b, ac, ad, ae, e, af, ag, ah, v, ai, d, aj, ak, w int32
	var h, al, am, an, x, ao, y, j, ap, k, l, c, z, A, B, n int32
	var C, aq, D, ar, E, F, G, as, o, H, at, i, p, I, J, K int32
	var au, q, f, L, r, N, g, O, P, Q, R, S, T, U, av, s int32
	var V, aw, W, X, Y, Z, ax, t, aa int32
	_, _, _, _ = ai, aj, an, ar
	if l2 == 2 {
		goto g
	}
	u = 2
	ab = Fn4626(m, 16875256, l2, u, u)
	a = m.M
	if ab == 0 {
		return 0
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&2 != 0 {
		goto h
	}
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 19619644 {
		goto i
	}
	v = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16875256
	ai = Fn4454(m, af, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d != 0 {
		goto k
	}
	aj = 0
	ak = m.G0
	w = 16
	h = ak - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 16938189
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 136
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4459(m, al, am, 16855515, h)
	a = m.M
	m.G0 = h + w
	return 0
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	v = ah
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao <= j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+j<<2))) = d
	i = j
n:
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < I {
		goto o
	}
	Y = 16906358
	Z = 19583584
p:
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn4467(m, ax, Y)
	a = m.M
q:
	t = -1
a:
	if t != 0 {
		goto r
	}
	aa = 19619644
s:
	return aa
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = l + 1
	if k < c {
		goto b
	}
	if k < 33 {
		goto t
	}
	if c < k>>1 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
c:
	as = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(as+l<<2))) = d
	o = 0
d:
	H = o
u:
	if H != 0 {
		return 0
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = at + -1
	goto n
b:
	z = -4
	A = (l + c>>3 + 7) & z
	if A-c < 1 {
		goto v
	}
	B = A
w:
	if c != 0 {
		goto x
	}
	n = 0
y:
	if 536870911 < uint32(n) {
		goto z
	}
	C = b + 12
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Fn2581(m, aq, n<<2)
	a = m.M
	if D != 0 {
		goto A
	}
z:
	if k <= c {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	goto c
v:
	B = l&z + 4
	goto w
x:
	n = B
	goto y
B:
	ar = Fn4493(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		o = -1
		goto d
	}
	F = -1
	G = E + F
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		o = F
		goto d
	}
	Fn2323(m, d)
	a = m.M
	H = -1
	goto u
o:
	if !(p < i) {
		t = 0
		goto a
	}
	J = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	q = i
	f = au
	L = K
C:
	r = (q + -1) >> 1
	N = r << 2
	g = *(*int32)(unsafe.Add(a, uint32(L+N)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
E:
	Q = Fn2344(m, f, g, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if Q < 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I == av {
		goto F
	}
	Y = 16857018
	Z = 19583328
	goto p
G:
	t = 0
	goto a
F:
	if Q == 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	V = s + N
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	W = s + q<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	if p < r {
		q = r
		f = X
		L = s
		goto C
	}
H:
	goto G
r:
	aa = p
	goto s
}
func Fn6162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, v, w, i, b, k, j, x, y, z, d, l, n, o, A int32
	var e, p, q, r, g, h, B, s, t, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[79]))
		Fn4467(m, v, 16906358)
		a = m.M
		return u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = c + -1
	b = *(*int32)(unsafe.Add(a, uint32(w+i<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
d:
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if y&2 != 0 {
		goto e
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	e = -1
b:
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		f = j
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		f = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return f
f:
	if c != 1 {
		goto g
	}
	return b
e:
	if l0 != j {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn1703(m, l0, 0, z)
	a = m.M
	if d != 0 {
		goto i
	}
	e = -1
	goto b
c:
	e = l
	goto b
h:
	A = Fn1708(m, l0, i, c, 0)
	a = m.M
	e = A
	goto b
i:
	l = Fn1708(m, l0, i, c, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	e = l
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	h = 0
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	if B == 0 {
		return g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		f = h
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		f = h
		goto a
	}
	Fn2323(m, g)
	a = m.M
	f = h
	goto a
}
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, R, b, S, T, U, c, V, W, X, r, Y, Z, aa, ab, s int32
	var t, h, l, u, ac, v, f, i, ad, w, x, ae, j, n, y, z int32
	var o, A, B, d, e, C, D, E, F, G, H, I, af, ag, g, k int32
	var J, K, ah, L, ai, N, aj, O, ak, p, P, Q int32
	_ = Y
	if l2 == 2 {
		goto e
	}
	q = 2
	R = Fn4626(m, 16913524, l2, q, q)
	a = m.M
	if R == 0 {
		return 0
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&2 != 0 {
		goto f
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 19619644 {
		goto g
	}
	r = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16913524
	Y = Fn4454(m, V, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z != 0 {
		goto i
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4467(m, ab, 16906358)
	a = m.M
	return aa
g:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	r = X
	goto h
i:
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		v = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	v = ac
j:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < i {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4467(m, ad, 16906358)
	a = m.M
	p = -1
a:
	if p == 0 {
		return h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	return 0
k:
	w = i >> 1
	if w <= f {
		N = f
		goto l
	}
	x = b + 12
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	j = ae
	n = f
m:
	y = 1
	z = n << (uint(y) % 32)
	o = z | y
	A = z + 2
	if i <= A {
		g = o
		k = j
		goto n
	}
	B = 2
	d = *(*int32)(unsafe.Add(a, uint32(j+A<<(uint(B)%32))))
	e = *(*int32)(unsafe.Add(a, uint32(j+o<<(uint(B)%32))))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
p:
	E = Fn2344(m, e, d, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if E < 0 {
		O = -1
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i != af {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	g = E ^ 1 + o
	k = ag
n:
	J = 2
	K = k + g<<(uint(J)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	L = k + n<<(uint(J)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	if g < w {
		j = k
		n = g
		goto m
	}
	N = g
l:
	aj = Fn6158(m, b, f, N)
	a = m.M
	O = aj
q:
	p = O
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn4467(m, ak, 16857018)
	a = m.M
	p = -1
	goto a
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ab, b, ac, ad, ae, e, af, ag, ah, v, ai, d, aj, ak, w int32
	var h, al, am, an, x, ao, y, j, ap, k, l, c, z, A, B, n int32
	var C, aq, D, ar, E, F, G, as, o, H, at, i, p, I, J, K int32
	var au, q, f, L, r, N, g, O, P, Q, R, S, T, U, av, s int32
	var V, aw, W, X, Y, Z, ax, t, aa int32
	_, _, _, _ = ai, aj, an, ar
	if l2 == 2 {
		goto g
	}
	u = 2
	ab = Fn4626(m, 16781980, l2, u, u)
	a = m.M
	if ab == 0 {
		return 0
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&2 != 0 {
		goto h
	}
	ae = m.G0
	e = ae - 16
	m.G0 = e
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 19619644 {
		goto i
	}
	v = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(e))) = 16781980
	ai = Fn4454(m, af, 16823403, e)
	a = m.M
	m.G0 = e + 16
	return 0
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d != 0 {
		goto k
	}
	aj = 0
	ak = m.G0
	w = 16
	h = ak - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 16938189
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 518
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4459(m, al, am, 16855515, h)
	a = m.M
	m.G0 = h + w
	return 0
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	v = ah
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
l:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao <= j {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+j<<2))) = d
	i = j
n:
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < I {
		goto o
	}
	Y = 16906358
	Z = 19583584
p:
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn4467(m, ax, Y)
	a = m.M
q:
	t = -1
a:
	if t != 0 {
		goto r
	}
	aa = 19619644
s:
	return aa
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = l + 1
	if k < c {
		goto b
	}
	if k < 33 {
		goto t
	}
	if c < k>>1 {
		goto b
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
c:
	as = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(as+l<<2))) = d
	o = 0
d:
	H = o
u:
	if H != 0 {
		return 0
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = at + -1
	goto n
b:
	z = -4
	A = (l + c>>3 + 7) & z
	if A-c < 1 {
		goto v
	}
	B = A
w:
	if c != 0 {
		goto x
	}
	n = 0
y:
	if 536870911 < uint32(n) {
		goto z
	}
	C = b + 12
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Fn2581(m, aq, n<<2)
	a = m.M
	if D != 0 {
		goto A
	}
z:
	if k <= c {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	goto c
v:
	B = l&z + 4
	goto w
x:
	n = B
	goto y
B:
	ar = Fn4493(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		o = -1
		goto d
	}
	F = -1
	G = E + F
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		o = F
		goto d
	}
	Fn2323(m, d)
	a = m.M
	H = -1
	goto u
o:
	if !(p < i) {
		t = 0
		goto a
	}
	J = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	au = *(*int32)(unsafe.Add(a, uint32(K+i<<2)))
	q = i
	f = au
	L = K
C:
	r = (q + -1) >> 1
	N = r << 2
	g = *(*int32)(unsafe.Add(a, uint32(L+N)))
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
D:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
E:
	Q = Fn2344(m, g, f, 0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if Q < 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I == av {
		goto F
	}
	Y = 16857018
	Z = 19583328
	goto p
G:
	t = 0
	goto a
F:
	if Q == 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(J)))
	V = s + N
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	W = s + q<<2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	*(*int32)(unsafe.Add(a, uint32(W))) = aw
	if p < r {
		q = r
		f = X
		L = s
		goto C
	}
H:
	goto G
r:
	aa = p
	goto s
}
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, R, b, S, T, U, c, V, W, X, r, Y, Z, aa, ab, s int32
	var t, h, l, u, ac, v, f, i, ad, w, x, ae, j, n, y, z int32
	var o, A, B, d, e, C, D, E, F, G, H, I, af, ag, g, k int32
	var J, K, ah, L, ai, N, aj, O, ak, p, P, Q int32
	_ = Y
	if l2 == 2 {
		goto e
	}
	q = 2
	R = Fn4626(m, 16781993, l2, q, q)
	a = m.M
	if R == 0 {
		return 0
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&2 != 0 {
		goto f
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 19619644 {
		goto g
	}
	r = 16896318
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16781993
	Y = Fn4454(m, V, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z != 0 {
		goto i
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4467(m, ab, 16906358)
	a = m.M
	return aa
g:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	r = X
	goto h
i:
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		v = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	v = ac
j:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	f = 0
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < i {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn4467(m, ad, 16906358)
	a = m.M
	p = -1
a:
	if p == 0 {
		return h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	return 0
k:
	w = i >> 1
	if w <= f {
		N = f
		goto l
	}
	x = b + 12
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	j = ae
	n = f
m:
	y = 1
	z = n << (uint(y) % 32)
	o = z | y
	A = z + 2
	if i <= A {
		g = o
		k = j
		goto n
	}
	B = 2
	d = *(*int32)(unsafe.Add(a, uint32(j+o<<(uint(B)%32))))
	e = *(*int32)(unsafe.Add(a, uint32(j+A<<(uint(B)%32))))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
p:
	E = Fn2344(m, e, d, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if E < 0 {
		O = -1
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i != af {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	g = E ^ 1 + o
	k = ag
n:
	J = 2
	K = k + g<<(uint(J)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	L = k + n<<(uint(J)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai
	*(*int32)(unsafe.Add(a, uint32(L))) = ah
	if g < w {
		j = k
		n = g
		goto m
	}
	N = g
l:
	aj = Fn6167(m, b, f, N)
	a = m.M
	O = aj
q:
	p = O
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn4467(m, ak, 16857018)
	a = m.M
	p = -1
	goto a
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	b = 0
a:
	return b
}
func Fn6200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn6203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, K, L, aP, N, i, p, q, u, v, O, w, P, Q, r int32
	var R, S, x, y, T, z, U, V, s, W, X, A, B, Y, C, Z int32
	var aa, t, ab, ac, aQ, D, j, k, aR, aS, ad, aT, aU, f, E, aV int32
	var aW, F, ae, c, af, ag, ah, ai, aj, G, aX, aY, ak, aZ, a0, a1 int32
	var al, am, an, ao, ap, aq, ar, as, at, au, a2, av, aw, a3, a4, ax int32
	var ay, az, a5, aA, a6, a7, aB, aC, a8, aD, a9, aE, H, l, ba, bb int32
	var aF, bc, bd, g, I, be, bf, J, aG, aH, aI, aJ, b, aK, bg, bh int32
	var n, bi, aL, aM, h, aN, aO, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if o&32 == 0 {
		goto r
	}
	K = o & 64
	if K != 0 {
		goto s
	}
	L = 28
t:
	N = K
	i = l1 + L
u:
	p = -1
	q = int32(uint32(o)>>2) & 7
	if 1 <= e {
		goto v
	}
	j = 2
d:
	if j < 0 {
		d = p
		goto a
	}
	if j != e+2 {
		goto w
	}
	k = 34
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aR) < uint32(k) {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < aS-ad {
		f = ad
		goto e
	}
x:
	aT = Fn3247(m, l0, 1, k)
	a = m.M
	if 0 <= aT {
		goto y
	}
	ae = -1
z:
	if ae < 0 {
		d = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c != 0 {
		goto A
	}
	H = 0
f:
	if H < 0 {
		d = p
		goto a
	}
	l = 34
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ba) < uint32(l) {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < bb-aF {
		g = aF
		goto g
	}
B:
	bc = Fn3247(m, l0, 1, l)
	a = m.M
	if 0 <= bc {
		goto C
	}
	aG = -1
D:
	return aG
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	N = o & 64
	i = aP
	goto u
s:
	L = 20
	goto t
a:
	return d
v:
	switch q + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	x = i
	y = 2
	T = e
G:
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	U = z + -8
	if 26 < uint32(U) {
		goto H
	}
	if int32(1)<<(uint(U)%32)&67108919 != 0 {
		s = 2
		goto h
	}
H:
	if z == 92 {
		s = 2
		goto h
	}
	if uint32(z) < 32 {
		goto I
	}
	V = 1
J:
	s = V
h:
	if s^2147483647 < y {
		goto b
	}
	W = s + y
	X = T + -1
	if X != 0 {
		x = x + 4
		y = W
		T = X
		goto G
	}
	D = W
i:
	j = D
	goto d
b:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aQ, 16895087)
	a = m.M
	j = -1
	goto d
F:
	A = i
	B = q
	Y = e
K:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	Z = C + -8
	if 26 < uint32(Z) {
		goto L
	}
	if int32(1)<<(uint(Z)%32)&67108919 != 0 {
		t = 2
		goto j
	}
L:
	if C == 92 {
		t = 2
		goto j
	}
	if uint32(C) < 32 {
		goto M
	}
	aa = 1
N:
	t = aa
j:
	if t^2147483647 < B {
		goto b
	}
	ab = t + B
	ac = Y + -1
	if ac != 0 {
		A = A + 2
		B = ab
		Y = ac
		goto K
	}
	D = ab
	goto i
E:
	u = i
	v = 2
	O = e
O:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = w + -8
	if 26 < uint32(P) {
		goto P
	}
	if int32(1)<<(uint(P)%32)&67108919 != 0 {
		r = 2
		goto k
	}
P:
	if w == 92 {
		r = 2
		goto k
	}
	if uint32(w) < 32 {
		goto Q
	}
	Q = 1
R:
	r = Q
k:
	if r^2147483647 < v {
		goto b
	}
	R = r + v
	S = O + -1
	if S != 0 {
		u = u + 1
		v = R
		O = S
		goto O
	}
	D = R
	goto i
Q:
	Q = 6
	goto R
I:
	V = 6
	goto J
M:
	aa = 6
	goto N
w:
	if q == 2 {
		goto S
	}
	aH = 1114111
T:
	if q == 1 {
		goto U
	}
	aI = aH
V:
	if N != 0 {
		goto W
	}
	aJ = aI
X:
	b = Fn6180(m, i, aJ, e, j)
	a = m.M
	if b == 0 {
		d = p
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 19646544 {
		goto Y
	}
	bg = Fn3254(m, l0, b)
	a = m.M
	h = bg
c:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		d = h
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		d = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = h
	goto a
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aV + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(E+f<<2))) = k
	F = f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = F + 1
	ae = 0
	goto z
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = aU
	goto e
aa:
	*(*uint16)(unsafe.Add(a, uint32(E+f<<1))) = uint16(k)
	F = f
	goto l
Z:
	*(*uint8)(unsafe.Add(a, uint32(E+f))) = uint8(k)
	aW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = aW
	goto l
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if af&64 != 0 {
		G = 127
		goto ab
	}
	ag = 2
	ah = int32(uint32(af)>>(uint(ag)%32)) & 7
	if ah == ag {
		goto ac
	}
	ai = 1114111
ad:
	if ah == 1 {
		goto ae
	}
	aj = ai
af:
	G = aj
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aX) < uint32(G) {
		goto ag
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= aY-ak {
		aB = ak
		goto m
	}
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aZ != 0 {
		goto n
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if a0 != 0 {
		goto n
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(a1)
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = l1 + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an&64 != 0 {
		as = 127
		goto ai
	}
	ao = 2
	ap = int32(uint32(an)>>(uint(ao)%32)) & 7
	if ap == ao {
		goto aj
	}
	aq = 1114111
ak:
	if ap == 1 {
		goto al
	}
	ar = aq
am:
	as = ar
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = as
	at = *(*int32)(unsafe.Add(a, uint32(am)))
	if at&32 == 0 {
		goto an
	}
	if at&64 != 0 {
		goto ao
	}
	au = 28
ap:
	av = l1 + au
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = av
	aw = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if a3 != 0 {
		ax = aw
		ay = aw
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ax = int32(uint32(a4)>>2) & 7
	ay = c
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ax
	az = l0 + 20
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + c
	H = 0
	goto f
ac:
	ai = 65535
	goto ad
ae:
	aj = 255
	goto af
o:
	H = aE
	goto f
m:
	aC = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, a8, aB, l1, aC, c)
	a = m.M
	aD = l0 + 20
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a9 + c
	aE = aC
	goto o
n:
	aA = -1
	a6 = Fn3247(m, l0, c, G)
	a = m.M
	if a6 == aA {
		aE = aA
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aB = a7
	goto m
aj:
	aq = 65535
	goto ak
al:
	ar = 255
	goto am
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = a2
	goto aq
ao:
	au = 20
	goto ap
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch be + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(I+g<<2))) = l
	J = g
p:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = J + 1
	aG = 0
	goto D
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = bd
	goto g
at:
	*(*uint16)(unsafe.Add(a, uint32(I+g<<1))) = uint16(l)
	J = g
	goto p
as:
	*(*uint8)(unsafe.Add(a, uint32(I+g))) = uint8(l)
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = bf
	goto p
S:
	aH = 65535
	goto T
U:
	aI = 255
	goto V
W:
	aJ = 127
	goto X
Y:
	if aK == 19610276 {
		bh = Fn1829(m, l0, b, 10, 0)
		a = m.M
		h = bh
		goto c
	}
	n = Fn2333(m, b)
	a = m.M
	if n == 0 {
		h = -1
		goto c
	}
	bi = Fn3254(m, l0, n)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto q
	}
	Fn2323(m, n)
	a = m.M
q:
	h = bi
	goto c
}
func Fn6388(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, h, i, d, j, k, l, e, n, o, p, f, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
		i = b + 4
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		if d == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
		l = b + 8
		e = *(*int32)(unsafe.Add(a, uint32(l)))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
		p = b + 12
		f = *(*int32)(unsafe.Add(a, uint32(p)))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
		}
	}
	return 0
}
func Fn6416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, u, b, v, e, l, w, f, x, h, y, n, o, i, p, q int32
	var z, j, A, r, B, C, D, E, k, F, G, H, s, I, t, J int32
	var K, L, N, g, O int32
	var c int64
	_, _ = E, K
	d = 0
	u = m.G0
	b = u - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	v = Fn524(m, l1, b+16, d)
	a = m.M
	if v != 0 {
		g = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 19864640
	w = m.G0
	f = w - 16
	m.G0 = f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if x&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if y == l {
		k = h
		goto c
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(e+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto b
	}
	i = n + 20
	p = o + -1
f:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if z&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if A == l {
		k = j
		goto c
	}
d:
	r = p + -1
	if r != 0 {
		i = i + 4
		p = r
		goto f
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn4454(m, D, 16899538, f)
	a = m.M
	k = C
c:
	m.G0 = f + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F != 0 {
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn4467(m, H, 16923935)
	a = m.M
	g = G
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == 0 {
		goto h
	}
	Fn519(m, b+16)
	a = m.M
h:
	m.G0 = b + 64
	return g
g:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I != t {
		J = *(*int32)(unsafe.Add(a, uint32(s+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		K = Fn4454(m, J, 16816918, b)
		a = m.M
		g = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = Fn6400(m, l0, L, s)
	a = m.M
	g = N
	goto a
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, p, q, d, r, e, s, f, g, b, h, i, j, k int32
	var t, u, v, l int32
	_ = v
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&1 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	d = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if d != 0 {
		goto e
	}
	e = 0
f:
	if e != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, s, 16845731)
	a = m.M
b:
	l = -1
h:
	m.G0 = c + 16
	return l
a:
	h = 0
	i = Fn1805(m, b, l1, 8, 1, h, h)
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
	if -1 < i {
		l = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = Fn4454(m, t, 16783564, c)
	a = m.M
	goto b
g:
	g = Fn509(m, l2)
	a = m.M
	if g == 0 {
		goto b
	}
	b = g
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		b = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	b = l2
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(d+132)))
	e = base.B2i32(r != 0)
	goto f
}
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, p, q, e, r, f, s, g, h, b, d, i, j, k int32
	var t, u, v, l int32
	_ = v
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&1 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if e != 0 {
		goto e
	}
	f = 0
f:
	if f != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, s, 16845731)
	a = m.M
b:
	l = -1
h:
	m.G0 = c + 16
	return l
a:
	d = 0
	i = Fn1805(m, b, l1, 8, d, d, d)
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
	if -1 < i {
		l = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = Fn4454(m, t, 16783564, c)
	a = m.M
	goto b
g:
	h = Fn509(m, l2)
	a = m.M
	if h == 0 {
		goto b
	}
	b = h
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		b = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	b = l2
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(e+132)))
	f = base.B2i32(r != 0)
	goto f
}
func Fn6531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, d, s, n, e, i, t, u, o, j, p, v, w, g, x, y int32
	var z, A, B, c, C, L, D, E, q, k, N, F, r, O, b, l int32
	var P, Q, R, h, G, H, I, J, f int32
	_ = L
	K = m.G0
	d = K - 16
	m.G0 = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+101))))
	if s != 2 {
		goto h
	}
	n = 0
	e = Fn3310(m, 16901728)
	a = m.M
	if e == n {
		c = n
		goto b
	}
	i = Fn3310(m, 16839141)
	a = m.M
	if i != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		c = n
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	o = 0
	if u == o {
		B = o
		goto e
	}
	c = o
b:
	if c != 0 {
		goto j
	}
	f = 0
a:
	m.G0 = d + 16
	return f
f:
	Fn2323(m, J)
	a = m.M
	f = I
	goto a
h:
	k = Fn2348(m, l0, 16901686)
	a = m.M
	if k != 0 {
		goto k
	}
	f = 0
	goto a
j:
	C = 0
	L = Fn4454(m, c, 16992209, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		f = C
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	q = 0
	if E == q {
		I = q
		J = c
		goto f
	}
	f = q
	goto a
e:
	Fn2323(m, e)
	a = m.M
	c = B
	goto b
i:
	j = Fn4799(m, e)
	a = m.M
	if j != 0 {
		goto l
	}
	g = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, i)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		c = g
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		c = g
		goto b
	}
	B = g
	goto e
l:
	p = Fn2349(m, j, i)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		g = p
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		g = p
		goto c
	}
	Fn2323(m, j)
	a = m.M
	g = p
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(s == 1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	F = 17018416
	r = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = Fn5126(m, F, r)
	a = m.M
	if l < r {
		h = r
		goto d
	}
	if l != 0 {
		goto m
	}
	h = 19619644
d:
	m.G0 = b + 16
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		f = h
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		f = h
		goto a
	}
	I = h
	J = k
	goto f
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l == 1 {
		Q = Fn5127(m, b+8, b+4)
		a = m.M
		h = Q
		goto d
	}
	R = Fn5128(m, b+8, b+4, 0, l)
	a = m.M
	h = R
	goto d
}
func Fn6572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, i, A, p, B, q, e, r, j, C, D, k, s, l int32
	var E, b, g, F, G, H, h, t int32
	var I, u, f, d, J, v, n, o float64
	var w, x int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 19603868 {
		goto f
	}
	I = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	f = I
g:
	if base.F64_eq(f, f) != 0 {
		d = f
		goto b
	}
	k = 0
	o = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(c))) = o
	s = 17010739
	l = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = Fn5126(m, s, l)
	a = m.M
	if g < l {
		h = l
		goto a
	}
	if g != 0 {
		goto h
	}
	h = 19619644
a:
	m.G0 = b + 16
	t = h
i:
	m.G0 = c + 32
	return t
b:
	w = base.I64_reinterpret_f64(d) & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(w+-1))&base.B2i32(9214364837600034815 < uint64(w+-4503599627370496)) == 0 {
		goto j
	}
	k = 0
	o = d
	goto c
f:
	u = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(u, float64(-1)) != 0 {
		f = u
		goto g
	}
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if p == i {
		q = i
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = B
k:
	if q != 0 {
		t = i
		goto i
	}
	d = float64(-1)
	goto b
j:
	e = c + 28
	x = base.I64_reinterpret_f64(d)
	r = 2047
	j = base.I32_wrap_i64(int64(uint64(x)>>52)) & r
	if j == r {
		v = d
		goto d
	}
	if j != 0 {
		goto l
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	n = d
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = D
	o = n
	goto c
d:
	n = v
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + -1022
	v = base.F64_reinterpret_i64(x&-9218868437227405313 | 4602678819172646912)
	goto d
m:
	J = Fn9435(m, base.F64_mul(d, float64(1.8446744073709552e+19)), e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + -64
	n = J
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if g == 1 {
		G = Fn5127(m, b+8, b+4)
		a = m.M
		h = G
		goto a
	}
	H = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = H
	goto a
}
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, n, Q, R, S, s, T, U, V, t, f, o, u, v, g int32
	var b, w, h, p, W, X, Y, x, Z, aa, ab, y, i, q, z, A int32
	var j, c, B, C, r, ac, d, D, ad, E, F, G, ae, H, af, ag int32
	var ah, ai, aj, k, I, J, K, L, N, O, l int32
	_ = aj
	if uint32(l2+-1) < 2 {
		goto i
	}
	P = Fn4626(m, 16876046, l2, 1, 2)
	a = m.M
	if P == 0 {
		return 0
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 2610
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		goto j
	}
	S = Fn6614(m, e, n)
	a = m.M
	b = S
d:
	if l2 != 1 {
		goto k
	}
	return b
j:
	s = Fn6545(m, e, n, 0, 16833647)
	a = m.M
	if s != 0 {
		g = s
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[7]))
	U = Fn4474(m, T)
	a = m.M
	if U != 0 {
		goto l
	}
	b = 0
	goto d
a:
	b = g
	goto d
l:
	V = Fn575(m, e)
	a = m.M
	if V == 0 {
		b = 0
		goto d
	}
	Fn4479(m)
	a = m.M
	t = 0
	f = Fn509(m, e)
	a = m.M
	if f == t {
		g = t
		goto a
	}
	o = Fn6614(m, f, n)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		g = o
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		g = o
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = o
	goto a
k:
	if b == 0 {
		return b
	}
	w = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	p = 2610
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&1 == 0 {
		goto m
	}
	Y = Fn6614(m, h, p)
	a = m.M
	c = Y
e:
	if c != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B <= 1073741823 {
		goto o
	}
	return 0
c:
	return l
f:
	Fn2323(m, O)
	a = m.M
	l = N
	goto c
n:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	D = Fn540(m, b, c, 120)
	a = m.M
	if D != 19620436 {
		k = D
		goto p
	}
	ad = 0
	E = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[168])) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
g:
	G = 4
	ae = *(*int32)(unsafe.Add(a, uint32(c+G)))
	H = 12
	af = *(*int32)(unsafe.Add(a, uint32(ae+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+G)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+H)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984865
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = Fn4454(m, ai, 17025835, d)
	a = m.M
	k = ad
p:
	m.G0 = d + 16
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		l = k
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		l = k
		goto c
	}
	N = k
	O = c
	goto f
m:
	x = Fn6545(m, h, p, 0, 16833647)
	a = m.M
	if x != 0 {
		j = x
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = Fn4474(m, Z)
	a = m.M
	if aa != 0 {
		goto q
	}
	c = 0
	goto e
b:
	c = j
	goto e
q:
	ab = Fn575(m, h)
	a = m.M
	if ab == 0 {
		c = 0
		goto e
	}
	Fn4479(m)
	a = m.M
	y = 0
	i = Fn509(m, h)
	a = m.M
	if i == y {
		j = y
		goto b
	}
	q = Fn6614(m, i, p)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		j = q
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		j = q
		goto b
	}
	Fn2323(m, i)
	a = m.M
	j = q
	goto b
o:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	r = 0
	if C == r {
		N = r
		O = b
		goto f
	}
	l = r
	goto c
}
func Fn6636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, c, k, w, d, l, n, x, i, y, o, z, p, q, r int32
	var A, B, C, D, f, j, E, F, g, G, s, e, t, h int32
	var H, I, J, K, L, N int64
	var O, P, Q, R, S, T, u, U float64
	v = m.G0
	b = v - 48
	m.G0 = b
	c = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 19579228 {
		goto e
	}
	w = Fn2866(m, k, 19579228)
	a = m.M
	if w == 0 {
		goto f
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
a:
	R = *(*float64)(unsafe.Add(a, uint32(b)+40))
	S = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	o = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if o == i {
		p = i
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = z
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = q
	Fn6635(m, b+32, S, R)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+40))
	u = float64(2.302585092994046)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_div(T, u)
	U = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_div(U, u)
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, B, 16838176)
	a = m.M
	h = A
b:
	m.G0 = b + 48
	return h
f:
	d = Fn1056(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	O = *(*float64)(unsafe.Add(a, uint32(d+16)))
	P = *(*float64)(unsafe.Add(a, uint32(d+8)))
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
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
j:
	x = Fn4469(m)
	a = m.M
	if x != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	Q = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = Q
	goto a
i:
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	if j == D {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))) = F + -1
	e = j
d:
	Fn2386(m, e)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = N
	t = e
l:
	h = t
	goto b
h:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, C, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		G = Fn4493(m)
		a = m.M
		t = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[171])) = s + 1
	e = g
	goto d
}
func Fn6655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, l, n, e, f, o, g, p, q, r, s int32
	var t, b int32
	_ = t
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 == 0 {
			g = 0
			p = Fn524(m, l0, l1, g)
			a = m.M
			if p != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				r = *(*int32)(unsafe.Add(a, uint32(q+12)))
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				s = *(*int32)(unsafe.Add(a, _consts[2]))
				t = Fn4454(m, s, 17025393, c)
				a = m.M
				b = g
			} else {
				b = 131072
			}
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			if d&64 != 0 {
				if d&32 == 0 {
					n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					e = n
				} else {
					e = l0 + 20
				}
				*(*int32)(unsafe.Add(a, uint32(l1))) = e
				*(*int32)(unsafe.Add(a, uint32(l1+4))) = 0
				f = 8
				o = *(*int32)(unsafe.Add(a, uint32(l0+f)))
				*(*int32)(unsafe.Add(a, uint32(l1+f))) = o
				b = 1
			} else {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4467(m, l, 16808561)
				a = m.M
				b = k
			}
		}
	} else {
		Fn519(m, l1)
		a = m.M
		b = 1
	}
	m.G0 = c + 16
	return b
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, U, V, W, k, X, s, t, Y, Z, aa, ab, ac, u, e, v int32
	var o, w, x, ad, ae, y, z, b, A, af, B, p, l, ag, C, D int32
	var E, F, G, ah, H, ai, d, q, I, aj, r, f, J, c, K, h int32
	var i, L, n, ak, N, O, j, g, al, P, am, Q, R, an, ao, S int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	_, _, _, _ = ab, aj, ak, al
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if T == 0 {
		goto a
	}
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, V, 16803316)
	a = m.M
	return U
a:
	W = m.G0
	k = W - 16
	m.G0 = k
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if X&2 != 0 {
		goto i
	}
	t = 16893528
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = Fn4454(m, aa, t, k)
	a = m.M
	u = Z
k:
	m.G0 = k + 16
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+84)))
	w = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if o&4 == v {
		z = w
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+444)))
	ad = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = ad + ae
	z = w + y<<2 + (y+3)&-4 + 4
l:
	b = Fn4589(m, z, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != v))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
m:
	Fn2386(m, b)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if af&4 == 0 {
		goto b
	}
	Fn2054(m, b, e)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	B = b + 12
	p = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(p)
	l = b + -8
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag == p {
		goto n
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(s+12)))
	u = ac
	goto k
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if s != 0 {
		goto o
	}
	t = 16899772
	goto j
p:
	d = l0 + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 0 {
		goto q
	}
	I = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	if q != 0 {
		aj = Fn5057(m, d, -1, 1)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ap = *(*int64)(unsafe.Add(a, uint32(r)+8))
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	c = Fn9582(m, 64, 1)
	a = m.M
	if c == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	K = 4
	h = Fn9582(m, K, K)
	a = m.M
	if h == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h))) = az
	i = Fn9577(m, 16)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	L = i
t:
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ak = base.B2i32(n == 1)
	if n == 1 {
		goto u
	}
	N = n
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(N)
	if n == 1 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O&1 == 0 {
		goto f
	}
	j = O
w:
	if j&2 == 0 {
		goto x
	}
	Fn5157(m, d, 1905, d)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if am != 0 {
		S = b
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = Fn1228(m, an)
	a = m.M
	S = ao
y:
	return S
n:
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = b + -4
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ah&3
	H = C + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	goto p
q:
	I = q
	goto r
c:
	L = 0
	goto t
d:
	Fn9580(m, c)
	a = m.M
	goto c
s:
	Fn9580(m, h)
	a = m.M
	goto d
u:
	N = 0
	goto v
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto f
x:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	al = base.B2i32(g == j&255)
	if g == j&255 {
		goto A
	}
	P = g
B:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	if g == j&255 {
		goto e
	}
	if g&1 != 0 {
		j = g
		goto w
	}
	goto z
A:
	P = 0
	goto B
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, R, S, T, e, s, n, t, u, U, V, v, w, b, x int32
	var W, o, k, X, y, z, A, B, C, Y, D, Z, d, p, E, aa int32
	var F, G, q, f, r, c, g, ab, i, H, l, ac, I, J, j, h int32
	var ad, K, ae, L, N, af, ag, O int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	_, _, _ = aa, ac, ad
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if P == 0 {
		goto a
	}
h:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, R, 16803316)
	a = m.M
	return Q
a:
	S = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	s = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+84)))
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if n&4 == s {
		w = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+444)))
	U = *(*int32)(unsafe.Add(a, uint32(u+16)))
	V = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = U + V
	w = t + v<<2 + (v+3)&-4 + 4
i:
	b = Fn4589(m, w, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
j:
	Fn2386(m, b)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if W&4 == 0 {
		goto b
	}
	Fn2054(m, b, e)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	k = b + -8
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == o {
		goto k
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = l0 + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != 0 {
		goto m
	}
	E = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	if p != 0 {
		aa = Fn5057(m, d, -1, 1)
		a = m.M
	}
	F = 12
	G = b + F
	q = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	ah = *(*int64)(unsafe.Add(a, uint32(q)+8))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = Fn9582(m, 64, 1)
	a = m.M
	if c == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	g = Fn9582(m, 5, 4)
	a = m.M
	if g == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	aq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	i = Fn9577(m, 16)
	a = m.M
	if i == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	H = i
p:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(l == 1)
	if l == 1 {
		goto q
	}
	I = l
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	if l == 1 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J&1 == 0 {
		goto f
	}
	j = J
s:
	if j&2 == 0 {
		goto t
	}
	Fn5157(m, d, 1905, d)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if ae != 0 {
		O = b
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = Fn1228(m, af)
	a = m.M
	O = ag
u:
	return O
k:
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	C = b + -4
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Y&3
	D = y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	goto l
m:
	E = p
	goto n
c:
	H = 0
	goto p
d:
	Fn9580(m, c)
	a = m.M
	goto c
o:
	Fn9580(m, g)
	a = m.M
	goto d
q:
	I = 0
	goto r
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto f
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = base.B2i32(h == j&255)
	if h == j&255 {
		goto w
	}
	K = h
x:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	if h == j&255 {
		goto e
	}
	if h&1 != 0 {
		j = h
		goto s
	}
	goto v
w:
	K = 0
	goto x
}
func Fn6707(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, h, i, d, j, k, l, e, n, o, p, f, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
	i = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
	l = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	}
	return 0
}
func Fn6810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, b, g, i, p, q, r, h, f, s, j, k, d, c, t int32
	var l, u, v, w, x, y, z, A, n int32
	_, _, _, _, _ = p, s, t, y, A
	o = m.G0
	e = o - 16
	m.G0 = e
	b = l0 + 8
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto d
	}
	i = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if g != 0 {
		p = Fn5057(m, b, -1, 1)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn8859(m, q, l1, r)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = base.B2i32(f == 1)
	if f == 1 {
		goto f
	}
	j = f
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if f == 1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto c
	}
	d = k
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
b:
	switch h {
	case 0:
		n = h
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	A = Fn4454(m, z, 16783680, e)
	a = m.M
a:
	n = -1
j:
	m.G0 = e + 16
	return n
d:
	i = g
	goto e
f:
	j = 0
	goto g
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto c
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(c == d&255)
	if c == d&255 {
		goto p
	}
	l = c
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto o
p:
	l = 0
	goto q
n:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn1228(m, x)
	a = m.M
	goto a
m:
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, w, 16931598)
	a = m.M
	goto a
l:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, v, 16874680)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, u, 16867246)
	a = m.M
	goto a
}
func Fn6878(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, u, ad, e, f, v, w, ae, x, y, z, A, B, C, D int32
	var af, E, h, b, i, ag, F, G, j, ah, H, I, k, ai, J, K int32
	var l, aj, L, N, n, ak, O, P, o, al, Q, R, p, am, S, T int32
	var U, q, an, V, W, r, ao, X, Y, s, ap, Z, aa, t, aq, ab int32
	var ac, c int32
	g = 0
	d = -1
	u = 16869560
	ad = Fn9547(m, u, 46)
	a = m.M
	e = Fn2265(m, u)
	a = m.M
	if e == g {
		h = g
		goto b
	}
	f = Fn3310(m, u)
	a = m.M
	if f != 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		h = g
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		h = g
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = 0
n:
	if b == 0 {
		c = d
		goto a
	}
	i = Fn3310(m, 16990907)
	a = m.M
	ag = Fn5134(m, b, 16943370, i)
	a = m.M
	if i == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	if ag < 0 {
		c = d
		goto a
	}
	j = Fn1784(m, 1)
	a = m.M
	ah = Fn5134(m, b, 16944469, j)
	a = m.M
	if j == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	if ah < 0 {
		c = d
		goto a
	}
	k = Fn1784(m, 2)
	a = m.M
	ai = Fn5134(m, b, 16944714, k)
	a = m.M
	if k == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, k)
	a = m.M
e:
	if ai < 0 {
		c = d
		goto a
	}
	l = Fn1784(m, 3)
	a = m.M
	aj = Fn5134(m, b, 16972987, l)
	a = m.M
	if l == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	if aj < 0 {
		c = d
		goto a
	}
	n = Fn1784(m, 4)
	a = m.M
	ak = Fn5134(m, b, 16970929, n)
	a = m.M
	if n == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, n)
	a = m.M
g:
	if ak < 0 {
		c = d
		goto a
	}
	o = Fn1784(m, 5)
	a = m.M
	al = Fn5134(m, b, 16971997, o)
	a = m.M
	if o == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	if al < 0 {
		c = d
		goto a
	}
	p = Fn1784(m, 6)
	a = m.M
	am = Fn5134(m, b, 16962434, p)
	a = m.M
	if p == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto i
	}
	Fn2323(m, p)
	a = m.M
i:
	if am < 0 {
		c = d
		goto a
	}
	U = 0
	q = Fn1784(m, U)
	a = m.M
	an = Fn5134(m, b, 16970553, q)
	a = m.M
	if q == U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	if an < 0 {
		c = d
		goto a
	}
	r = Fn1784(m, 1)
	a = m.M
	ao = Fn5134(m, b, 16948025, r)
	a = m.M
	if r == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto k
	}
	Fn2323(m, r)
	a = m.M
k:
	if ao < 0 {
		c = d
		goto a
	}
	s = Fn1784(m, 2)
	a = m.M
	ap = Fn5134(m, b, 16963032, s)
	a = m.M
	if s == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto l
	}
	Fn2323(m, s)
	a = m.M
l:
	if ap < 0 {
		c = d
		goto a
	}
	t = Fn1784(m, 3)
	a = m.M
	aq = Fn5134(m, b, 16955017, t)
	a = m.M
	if t == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto m
	}
	Fn2323(m, t)
	a = m.M
m:
	c = aq >> 31
a:
	return c
b:
	b = h
	goto n
q:
	ae = Fn4736(m, f, e)
	a = m.M
	if -1 < ae {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto o
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		h = g
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		h = g
		goto b
	}
	Fn2323(m, f)
	a = m.M
	b = 0
	goto n
r:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto p
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto p
	}
	Fn2323(m, f)
	a = m.M
p:
	D = 0
	af = Fn5135(m, l0, ad+1, e)
	a = m.M
	if af < D {
		goto s
	}
	E = e
t:
	h = E
	goto b
s:
	E = D
	goto t
}
func Fn6879(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, J, f, s, h, i, K, L, t, e, u, v, w, x, l, y int32
	var N, z, O, b, P, j, A, n, Q, d, k, R, S, T, c, U int32
	var V, B, W, C, o, X, Y, p, D, E, Z, q, F, G, aa, H int32
	var I, g int32
	var ab int64
	r = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	if i == s {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = L + -1
	Fn2386(m, i)
	a = m.M
	e = i
j:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	y = e + -4
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | N&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = r
	*(*int32)(unsafe.Add(a, uint32(e+8))) = r
	z = u + 3824
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	b = e
k:
	if b != 0 {
		goto l
	}
	g = -1
a:
	m.G0 = f + 16
	return g
l:
	P = *(*int32)(unsafe.Add(a, _consts[172]))
	if P == 0 {
		goto d
	}
	j = 19543240
m:
	ab = *(*int64)(unsafe.Add(a, uint32(j+-4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	A = 16873411
	n = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	k = Fn5126(m, A, n)
	a = m.M
	if k < n {
		c = n
		goto b
	}
	if k != 0 {
		goto n
	}
	c = 19619644
b:
	m.G0 = d + 16
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if V&33554432 == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
o:
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	C = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if W <= o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = o + 1
	X = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(X+o<<2))) = c
	p = 0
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
	if p < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if Z == 0 {
		goto d
	}
	j = j + 12
	goto m
q:
	b = s
	goto k
i:
	t = Fn4588(m, 19608672)
	a = m.M
	if t == 0 {
		goto q
	}
	e = t
	goto j
d:
	aa = Fn5134(m, l0, 16818392, b)
	a = m.M
	if b == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	g = aa
	goto a
e:
	q = -1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		g = q
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		g = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = q
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	if k == 1 {
		S = Fn5127(m, d+8, d+4)
		a = m.M
		c = S
		goto b
	}
	T = Fn5128(m, d+8, d+4, 0, k)
	a = m.M
	c = T
	goto b
f:
	Fn4503(m, 16937432, 569)
	a = m.M
	p = -1
	goto g
p:
	Y = Fn1700(m, b, c)
	a = m.M
	p = Y
	goto g
}
func Fn6881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, e, f, A, g, h, b, i, B, C, j, D, c, k, l int32
	var E, F, n, G, o, p, q, r, s, t, u, H, v, w, x, d int32
	y = Fn9540(m, l1)
	a = m.M
	z = Fn9531(m, l1, 46, y+1)
	a = m.M
	e = 0
	f = Fn3310(m, l1)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
g:
	if b == 0 {
		d = e
		goto a
	}
	i = Fn9540(m, l1)
	a = m.M
	if -1 < i {
		goto h
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, C, 16876201)
	a = m.M
	c = B
i:
	if c != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return d
f:
	A = Fn2262(m, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	if h != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	b = A
	goto g
j:
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	n = *(*int32)(unsafe.Add(a, uint32(F+3848)))
	if n != 0 {
		goto k
	}
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = 0
	D = Fn3308(m, l1, i, 1, j, j)
	a = m.M
	c = D
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	u = 0
	H = Fn5134(m, l0, z+1, b)
	a = m.M
	if b == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if H < 0 {
		goto m
	}
	x = b
n:
	d = x
	goto a
o:
	if -1 < G {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		d = e
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		d = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
k:
	G = Fn512(m, n, c, b)
	a = m.M
	goto o
m:
	x = u
	goto n
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, g, h, q, b, E, F, r, G, H, c, i, I, J, j, s int32
	var k, t, l, K, n, u, L, v, d, N, O, w, P, Q, e, o int32
	var R, S, p, x, y, z, T, A, B, C, f int32
	if !(1 <= l3) {
		return 0
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = l3
	h = D
f:
	q = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	b = q & 255
	if q < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(E) < uint32(b) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < F-r {
		c = r
		goto b
	}
h:
	G = Fn3247(m, l4, 1, b)
	a = m.M
	if 0 <= G {
		goto i
	}
	s = -1
j:
	if s < 0 {
		goto k
	}
	y = 1
	z = -1
l:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = T + y
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	B = 0
	C = g + z
	if B < C {
		g = C
		h = A
		goto f
	}
	f = B
a:
	return f
m:
	return -4
g:
	if g != 1 {
		goto n
	}
	return -2
k:
	return -4
b:
	i = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch I + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i+c<<2))) = b
	j = c
c:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = j + 1
	s = 0
	goto j
i:
	H = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	c = H
	goto b
p:
	*(*uint16)(unsafe.Add(a, uint32(i+c<<1))) = uint16(b)
	j = c
	goto c
o:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(b)
	J = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = J
	goto c
n:
	k = b & 127 << 3
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	if t == 0 {
		return 1
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h+l))))
	n = K ^ 128
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[174]))))
	if uint32(n) < uint32(u) {
		f = l
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[175]))))
	if uint32(L) < uint32(n) {
		f = l
		goto a
	}
	v = 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(t+(n-u)<<(uint(v)%32)))))
	if d == 65534 {
		f = v
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(N) < uint32(d) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < O-w {
		e = w
		goto d
	}
q:
	P = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= P {
		goto r
	}
	x = -1
s:
	if x < 0 {
		goto m
	}
	y = 2
	z = -2
	goto l
d:
	o = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	R = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch R + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = d
	p = e
e:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = p + 1
	x = 0
	goto s
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = Q
	goto d
u:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(d)
	p = e
	goto e
t:
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(d)
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = S
	goto e
}
func Fn7061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, e, D, q, r, c, b, s, f, E, F, j, G, g, t, H int32
	var u, k, v, w, l, I, n, o, J, h, K, L, i, N, O, x int32
	var y, z, A, B, C, d int32
	p = -1
	e = Fn3310(m, l0)
	a = m.M
	if e != 0 {
		goto i
	}
	c = 0
j:
	if c == 0 {
		d = p
		goto a
	}
	b = Fn2348(m, c, l1)
	a = m.M
	if b == 0 {
		goto k
	}
	s = 16850347
	f = 0
	if b == f {
		g = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 19576388 {
		g = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j != 0 {
		goto l
	}
	t = base.B2i32(j == s)
m:
	if t != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, H, 16996348)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		d = p
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		C = k
		goto e
	}
	d = k
a:
	return d
i:
	D = Fn4799(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	c = D
	goto j
e:
	Fn2323(m, c)
	a = m.M
	d = C
	goto a
n:
	w = 16850347
	l = 16797582
	if b == 0 {
		h = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I != 19576388 {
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
	J = Fn9534(m, w, o)
	a = m.M
	if J != 0 {
		goto d
	}
	i = n
g:
	if l2 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
p:
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = 0
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = 0
	if A != 0 {
		d = B
		goto a
	}
	C = B
	goto e
b:
	t = g
	goto m
l:
	G = Fn9534(m, j, s)
	a = m.M
	g = base.B2i32(G == 0)
	goto b
c:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, L, h)
	a = m.M
	i = K
	goto g
d:
	h = 16898171
	goto c
o:
	if w == o {
		i = n
		goto g
	}
	goto d
	goto d
}
func Fn7077(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, R, e, o, bt, bu, S, G, T, bv, bw, U, V, W, X int32
	var Y, Z, p, aa, ab, f, q, bx, by, ac, H, ad, bz, bA, ae, af int32
	var ag, ah, ai, aj, r, ak, al, g, s, bB, bC, am, I, an, bD, bE int32
	var ao, ap, aq, ar, as, at, t, au, av, h, u, bF, bG, aw, J, ax int32
	var bH, bI, ay, az, aA, aB, aC, aD, v, aE, aF, i, w, bJ, bK, aG int32
	var K, aH, bL, bM, aI, aJ, aK, aL, aM, aN, x, aO, aP, j, y, bN int32
	var bO, aQ, L, aR, bP, bQ, aS, aT, aU, aV, aW, aX, z, aY, aZ, k int32
	var A, bR, bS, a0, N, a1, bT, bU, a2, a3, a4, a5, a6, a7, B, a8 int32
	var a9, l, C, bV, bW, ba, O, bb, bX, bY, bc, bd, be, bf, bg, bh int32
	var D, P, bi, n, E, bZ, b0, bj, Q, bk, bl, b1, b2, bm, bn, bo int32
	var bp, bq, br, F, bs, c int32
	b = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	R = d + 24
	e = Fn4798(m, 16850101)
	a = m.M
	if e == 0 {
		p = b
		goto b
	}
	o = Fn2348(m, e, 16853402)
	a = m.M
	if o == 0 {
		goto C
	}
	bt = Fn927(m, o, 16850347)
	a = m.M
	if bt != 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bu, 16996348)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		p = b
		goto b
	}
	G = -1
	T = S + G
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T == 0 {
		Z = G
		goto k
	}
	p = G
b:
	if p != 0 {
		c = b
		goto a
	}
	aa = d + 28
	ab = -1
	f = Fn4798(m, 16850101)
	a = m.M
	if f == 0 {
		r = ab
		goto c
	}
	q = Fn2348(m, f, 16980444)
	a = m.M
	if q == 0 {
		goto E
	}
	bx = Fn927(m, q, 16850347)
	a = m.M
	if bx != 0 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, by, 16996348)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = ab
		goto c
	}
	H = -1
	ad = ac + H
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad == 0 {
		aj = H
		goto l
	}
	r = H
c:
	if r != 0 {
		c = b
		goto a
	}
	ak = d + 36
	al = -1
	g = Fn4798(m, 16850101)
	a = m.M
	if g == 0 {
		t = al
		goto d
	}
	s = Fn2348(m, g, 16850001)
	a = m.M
	if s == 0 {
		goto G
	}
	bB = Fn927(m, s, 16850347)
	a = m.M
	if bB != 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bC, 16996348)
	a = m.M
G:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		t = al
		goto d
	}
	I = -1
	an = am + I
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an == 0 {
		at = I
		goto m
	}
	t = I
d:
	if t != 0 {
		c = b
		goto a
	}
	au = d + 40
	av = -1
	h = Fn4798(m, 16850101)
	a = m.M
	if h == 0 {
		v = av
		goto e
	}
	u = Fn2348(m, h, 16850041)
	a = m.M
	if u == 0 {
		goto I
	}
	bF = Fn927(m, u, 16850347)
	a = m.M
	if bF != 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bG, 16996348)
	a = m.M
I:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		v = av
		goto e
	}
	J = -1
	ax = aw + J
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax == 0 {
		aD = J
		goto n
	}
	v = J
e:
	if v != 0 {
		c = b
		goto a
	}
	aE = d + 44
	aF = -1
	i = Fn4798(m, 16850101)
	a = m.M
	if i == 0 {
		x = aF
		goto f
	}
	w = Fn2348(m, i, 16850020)
	a = m.M
	if w == 0 {
		goto K
	}
	bJ = Fn927(m, w, 16850347)
	a = m.M
	if bJ != 0 {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bK, 16996348)
	a = m.M
K:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		x = aF
		goto f
	}
	K = -1
	aH = aG + K
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH == 0 {
		aN = K
		goto o
	}
	x = K
f:
	if x != 0 {
		c = b
		goto a
	}
	aO = d + 48
	aP = -1
	j = Fn4798(m, 16850101)
	a = m.M
	if j == 0 {
		z = aP
		goto g
	}
	y = Fn2348(m, j, 16849895)
	a = m.M
	if y == 0 {
		goto M
	}
	bN = Fn927(m, y, 16850347)
	a = m.M
	if bN != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bO, 16996348)
	a = m.M
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		z = aP
		goto g
	}
	L = -1
	aR = aQ + L
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR == 0 {
		aX = L
		goto p
	}
	z = L
g:
	if z != 0 {
		c = b
		goto a
	}
	aY = d + 52
	aZ = -1
	k = Fn4798(m, 16850101)
	a = m.M
	if k == 0 {
		B = aZ
		goto h
	}
	A = Fn2348(m, k, 16849935)
	a = m.M
	if A == 0 {
		goto O
	}
	bR = Fn927(m, A, 16850347)
	a = m.M
	if bR != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bS, 16996348)
	a = m.M
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		B = aZ
		goto h
	}
	N = -1
	a1 = a0 + N
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 == 0 {
		a7 = N
		goto q
	}
	B = N
h:
	if B != 0 {
		c = b
		goto a
	}
	a8 = d + 56
	a9 = -1
	l = Fn4798(m, 16850101)
	a = m.M
	if l == 0 {
		D = a9
		goto i
	}
	C = Fn2348(m, l, 16849914)
	a = m.M
	if C == 0 {
		goto Q
	}
	bV = Fn927(m, C, 16850347)
	a = m.M
	if bV != 0 {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bW, 16996348)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		D = a9
		goto i
	}
	O = -1
	bb = ba + O
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb == 0 {
		bh = O
		goto r
	}
	D = O
i:
	if D != 0 {
		c = b
		goto a
	}
	P = -1
	bi = 0
	n = Fn4798(m, 16850101)
	a = m.M
	if n == bi {
		F = P
		goto j
	}
	E = Fn2348(m, n, 16840372)
	a = m.M
	if E == 0 {
		goto S
	}
	bZ = Fn927(m, E, 16850347)
	a = m.M
	if bZ != 0 {
		goto T
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, b0, 16996348)
	a = m.M
S:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		F = P
		goto j
	}
	Q = -1
	bk = bj + Q
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk == 0 {
		br = Q
		goto s
	}
	F = Q
j:
	if F != 0 {
		goto U
	}
	bs = bi
V:
	c = bs
a:
	return c
k:
	Fn2323(m, e)
	a = m.M
	p = Z
	goto b
D:
	bv = Fn928(m, o, 16850347)
	a = m.M
	if R == 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
W:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto t
	}
	Fn2323(m, o)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		p = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = 0
	if X != 0 {
		p = Y
		goto b
	}
	Z = Y
	goto k
l:
	Fn2323(m, f)
	a = m.M
	r = aj
	goto c
F:
	bz = Fn928(m, q, 16850347)
	a = m.M
	if aa == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA
X:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto u
	}
	Fn2323(m, q)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		r = 0
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = 0
	if ah != 0 {
		r = ai
		goto c
	}
	aj = ai
	goto l
m:
	Fn2323(m, g)
	a = m.M
	t = at
	goto d
H:
	bD = Fn928(m, s, 16850347)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto v
	}
	Fn2323(m, s)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		t = 0
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	as = 0
	if ar != 0 {
		t = as
		goto d
	}
	at = as
	goto m
n:
	Fn2323(m, h)
	a = m.M
	v = aD
	goto e
J:
	bH = Fn928(m, u, 16850347)
	a = m.M
	if au == 0 {
		goto Z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bI
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto w
	}
	Fn2323(m, u)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		v = 0
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 0
	if aB != 0 {
		v = aC
		goto e
	}
	aD = aC
	goto n
o:
	Fn2323(m, i)
	a = m.M
	x = aN
	goto f
L:
	bL = Fn928(m, w, 16850347)
	a = m.M
	if aE == 0 {
		goto aa
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto x
	}
	Fn2323(m, w)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		x = 0
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aM = 0
	if aL != 0 {
		x = aM
		goto f
	}
	aN = aM
	goto o
p:
	Fn2323(m, j)
	a = m.M
	z = aX
	goto g
N:
	bP = Fn928(m, y, 16850347)
	a = m.M
	if aO == 0 {
		goto ab
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto y
	}
	Fn2323(m, y)
	a = m.M
y:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		z = 0
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = 0
	if aV != 0 {
		z = aW
		goto g
	}
	aX = aW
	goto p
q:
	Fn2323(m, k)
	a = m.M
	B = a7
	goto h
P:
	bT = Fn928(m, A, 16850347)
	a = m.M
	if aY == 0 {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto z
	}
	Fn2323(m, A)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		B = 0
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	a6 = 0
	if a5 != 0 {
		B = a6
		goto h
	}
	a7 = a6
	goto q
r:
	Fn2323(m, l)
	a = m.M
	D = bh
	goto i
R:
	bX = Fn928(m, C, 16850347)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bY
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto A
	}
	Fn2323(m, C)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		D = 0
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	bg = 0
	if bf != 0 {
		D = bg
		goto i
	}
	bh = bg
	goto r
s:
	Fn2323(m, n)
	a = m.M
	F = br
	goto j
T:
	bl = Fn928(m, E, 16850347)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	*(*int32)(unsafe.Add(a, _consts[176])) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	*(*int32)(unsafe.Add(a, _consts[177])) = b2
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto B
	}
	Fn2323(m, E)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		F = 0
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	bq = 0
	if bp != 0 {
		F = bq
		goto j
	}
	br = bq
	goto s
U:
	bs = P
	goto V
}
func Fn7152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, R, S, F, b, r, d, s, t, u, e, G, f, g, v int32
	var h, w, x, y, i, H, j, k, z, l, A, B, C, n, I, o int32
	var p, J, T, U, K, V, D, q, L, c, N, O, E int32
	if l1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[84]))
		Fn4467(m, P, 16889091)
		a = m.M
		return -1
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, S, 16878530)
		a = m.M
		return -1
	}
	F = -1
	b = Fn3380(m, l1, 0)
	a = m.M
	if b == 0 {
		E = F
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 0 {
		f = r
		g = d
		goto b
	}
	if d != r&255 {
		f = r
		g = d
		goto b
	}
	s = b + 1
	t = 16795052
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if e == 0 {
		f = u
		g = e
		goto b
	}
	G = 1
	if e == u&255 {
		s = s + G
		t = t + G
		goto g
	}
	f = u
	g = e
b:
	if g-f&255 != 0 {
		goto h
	}
	q = 1
c:
	L = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if uint32(c) < 4 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	E = 0
f:
	return E
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		j = v
		k = h
		goto d
	}
	if h != v&255 {
		j = v
		k = h
		goto d
	}
	w = b + 1
	x = 16892376
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if i == 0 {
		j = y
		k = i
		goto d
	}
	H = 1
	if i == y&255 {
		w = w + H
		x = x + H
		goto j
	}
	j = y
	k = i
d:
	if k-j&255 == 0 {
		q = 2
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		o = z
		p = l
		goto e
	}
	if l != z&255 {
		o = z
		p = l
		goto e
	}
	A = b + 1
	B = 16913576
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if n == 0 {
		o = C
		p = n
		goto e
	}
	I = 1
	if n == C&255 {
		A = A + I
		B = B + I
		goto k
	}
	o = C
	p = n
e:
	if p-o&255 == 0 {
		q = 3
		goto c
	}
	J = Fn9540(m, b)
	a = m.M
	if -1 < J {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, U, 16876201)
	a = m.M
	D = T
m:
	if D == 0 {
		E = F
		goto f
	}
	q = D
	goto c
l:
	K = 0
	V = Fn3308(m, b, J, 1, K, K)
	a = m.M
	D = V
	goto m
}
func Fn7222(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, u, v, b, c, h, i, j, d, k, l, n, e, o, p int32
	var q, f, r, s int32
	_ = u
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19619052 {
		goto e
	}
	t = Fn2866(m, g, 19619052)
	a = m.M
	if t != 0 {
		goto e
	}
	u = Fn4492(m)
	a = m.M
	b = 0
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	j = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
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
	n = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
	q = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = v
	goto f
}
func Fn7247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cm, h, cn, A, ax, co, cp, cq, cr, cs, ct, ay, az, cu, cv, k int32
	var c, cw, i, e, aA, X, aB, cx, aC, B, r, aD, cy, Y, aE, aF int32
	var aG, C, cz, aH, aI, Z, aJ, cA, aK, D, s, aL, cB, aa, aM, aN int32
	var aO, E, cC, aP, aQ, ab, aR, cD, aS, F, t, aT, cE, ac, aU, aV int32
	var aW, G, cF, aX, aY, ad, aZ, cG, a0, H, u, a1, cH, ae, a2, a3 int32
	var a4, cI, a5, cJ, a6, g, j, af, n, a7, a8, a9, ag, ba, bb, bc int32
	var ah, cK, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var I, J, ai, K, aj, br, bs, cL, ak, bt, bu, v, L, N, al, bv int32
	var am, bw, bx, by, bz, bA, o, O, bB, d, cM, bC, cN, bD, cO, bE int32
	var cP, bF, cQ, bG, cR, bH, cS, bI, cT, cU, bJ, bK, bL, f, bM, an int32
	var bN, cV, bO, P, w, bP, cW, ao, bQ, bR, bS, Q, cX, bT, bU, ap int32
	var bV, cY, bW, R, x, bX, cZ, aq, bY, bZ, b0, S, c0, b1, b2, ar int32
	var b3, c1, b4, T, y, b5, c2, as, b6, b7, b8, U, c3, b9, ca, at int32
	var cb, c4, cc, V, z, cd, c5, au, ce, cf, cg, c6, b, l, av, c7 int32
	var c8, c9, da, db, aw, ch, p, ci, dc, cj, W, ck, cl, dd, de, q int32
	_, _, _, _, _, _, _, _, _ = cy, cB, cE, cH, cW, cZ, c2, c5, c8
	cm = m.G0
	h = cm - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 28
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 24
	cn = m.G0
	A = cn - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	ax = 4
	co = *(*int32)(unsafe.Add(a, uint32(l1+ax)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if cp&ax != 0 {
		goto m
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cr, 16900702)
	a = m.M
	ay = cq
n:
	m.G0 = A + 16
	if ay != 0 {
		goto o
	}
	q = 0
c:
	m.G0 = h + 32
	return q
o:
	az = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if az != 2 {
		goto p
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn4467(m, cv, 16930347)
	a = m.M
	q = cu
	goto c
m:
	cs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ct = Fn4600(m, l1, l1+16, cs, 16853140, A+12, 0)
	a = m.M
	ay = ct
	goto n
p:
	k = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c = h + 20
	cw = m.G0
	i = cw - 16
	switch az + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 5
	l = -1
b:
	if !(-1 < l) {
		av = 0
		c7 = *(*int32)(unsafe.Add(a, _consts[181]))
		c8 = Fn4495(m, c7, av, av)
		a = m.M
		q = av
		goto c
	}
	if l != 0 {
		goto s
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn4467(m, da, 16853153)
	a = m.M
	q = c9
	goto c
a:
	l = b
	goto b
r:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if a5 != 58 {
		a6 = k
		goto g
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cJ == 58 {
		goto t
	}
	l = 0
	goto b
q:
	e = 0
	aA = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	X = aA + -48
	if 9 < uint32(X) {
		b = e
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if uint32(aB+-48) <= 9 {
		goto u
	}
	aF = X
	aG = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aF)
	C = k + aG
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cz != 46 {
		b = e
		goto a
	}
	aH = C + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	Z = aI + -48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	if uint32(aJ+-48) <= 9 {
		goto w
	}
	aN = 1
	aO = Z
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aO)
	E = aH + aN
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cC != 46 {
		b = e
		goto a
	}
	aP = E + 1
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	ab = aQ + -48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if uint32(aR+-48) <= 9 {
		goto y
	}
	aV = 1
	aW = ab
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aW)
	G = aP + aV
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cF != 46 {
		b = e
		goto a
	}
	aX = G + 1
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	ad = aY + -48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(aZ+-48) {
		a3 = ad
		a4 = 1
		goto A
	}
	if aY == 48 {
		b = e
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	a0 = -48
	H = cG + a0
	u = 10
	a1 = ad*u + aZ + a0
	cH = base.B2i32(uint32(H) < uint32(u))
	if uint32(H) < uint32(u) {
		goto B
	}
	ae = a1
C:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(H) < uint32(u) {
		goto D
	}
	a2 = 2
E:
	a3 = ae
	a4 = a2
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a3)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aX+a4))))
	l = base.B2i32(cI == 0)
	goto b
u:
	if aA == 48 {
		b = e
		goto a
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	aC = -48
	B = cx + aC
	r = 10
	aD = X*r + aB + aC
	cy = base.B2i32(uint32(B) < uint32(r))
	if uint32(B) < uint32(r) {
		goto F
	}
	Y = aD
G:
	if 255 < uint32(Y) {
		b = e
		goto a
	}
	if uint32(B) < uint32(r) {
		goto H
	}
	aE = 2
I:
	aF = Y
	aG = aE
	goto v
F:
	Y = B + aD*r
	goto G
H:
	aE = 3
	goto I
w:
	if aI == 48 {
		b = e
		goto a
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(C)+3)))
	aK = -48
	D = cA + aK
	s = 10
	aL = Z*s + aJ + aK
	cB = base.B2i32(uint32(D) < uint32(s))
	if uint32(D) < uint32(s) {
		goto J
	}
	aa = aL
K:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(D) < uint32(s) {
		goto L
	}
	aM = 2
M:
	aN = aM
	aO = aa
	goto x
J:
	aa = D + aL*s
	goto K
L:
	aM = 3
	goto M
y:
	if aQ == 48 {
		b = e
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	aS = -48
	F = cD + aS
	t = 10
	aT = ab*t + aR + aS
	cE = base.B2i32(uint32(F) < uint32(t))
	if uint32(F) < uint32(t) {
		goto N
	}
	ac = aT
O:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(F) < uint32(t) {
		goto P
	}
	aU = 2
Q:
	aV = aU
	aW = ac
	goto z
N:
	ac = F + aT*t
	goto O
P:
	aU = 3
	goto Q
B:
	ae = H + a1*u
	goto C
D:
	a2 = 3
	goto E
g:
	g = 0
	j = a6
	af = a5
	n = -1
R:
	if af&255 != 58 {
		goto S
	}
	if n < 0 {
		goto T
	}
S:
	a7 = base.I32_extend8_s(af)
	a8 = a7 + -48
	if uint32(a8) < 10 {
		ag = a8
		goto U
	}
	a9 = a7 | 32
	if 5 < uint32(a9+-97) {
		goto h
	}
	ag = a9 + -87
U:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bb = ba + -48
	if uint32(bb) < 10 {
		bf = bb
		goto i
	}
	bc = ba | 32
	if uint32(bc+-97) <= 5 {
		goto V
	}
	I = ag
	J = 1
e:
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<1))) = uint16(I)
	ai = j + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if K != 0 {
		goto W
	}
	if -1 < n {
		ak = g
		goto f
	}
	if g == 7 {
		ak = g
		goto f
	}
	l = 0
	goto b
t:
	a6 = k + 1
	goto g
X:
	f = 0
	bM = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	an = bM + -48
	if 9 < uint32(an) {
		b = f
		goto a
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if uint32(bN+-48) <= 9 {
		goto Y
	}
	bR = an
	bS = 1
Z:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bR)
	Q = o + bS
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cX != 46 {
		b = f
		goto a
	}
	bT = Q + 1
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	ap = bU + -48
	if 9 < uint32(ap) {
		b = f
		goto a
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if uint32(bV+-48) <= 9 {
		goto aa
	}
	bZ = 1
	b0 = ap
ab:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(b0)
	S = bT + bZ
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if c0 != 46 {
		b = f
		goto a
	}
	b1 = S + 1
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	ar = b2 + -48
	if 9 < uint32(ar) {
		b = f
		goto a
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if uint32(b3+-48) <= 9 {
		goto ac
	}
	b7 = 1
	b8 = ar
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(b8)
	U = b1 + b7
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if c3 != 46 {
		b = f
		goto a
	}
	b9 = U + 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	at = ca + -48
	if 9 < uint32(at) {
		b = f
		goto a
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(U)+2)))
	if 9 < uint32(cb+-48) {
		cf = at
		cg = 1
		goto ae
	}
	if ca == 48 {
		b = f
		goto a
	}
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(U)+3)))
	cc = -48
	V = c4 + cc
	z = 10
	cd = at*z + cb + cc
	c5 = base.B2i32(uint32(V) < uint32(z))
	if uint32(V) < uint32(z) {
		goto af
	}
	au = cd
ag:
	if 255 < uint32(au) {
		b = f
		goto a
	}
	if uint32(V) < uint32(z) {
		goto ah
	}
	ce = 2
ai:
	cf = au
	cg = ce
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cf)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cg))))
	b = base.B2i32(c6 == 0)
	goto a
j:
	g = g + 1
	j = bK
	af = bJ
	n = bL
	goto R
aj:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	bJ = cU
	bK = ai + 1
	bL = n
	goto j
d:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	d = 8
	cM = bB<<(uint(d)%32) | int32(uint32(bB)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cM)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cN = bC<<(uint(d)%32) | int32(uint32(bC)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cN)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cO = bD<<(uint(d)%32) | int32(uint32(bD)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cP = bE<<(uint(d)%32) | int32(uint32(bE)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cP)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cQ = bF<<(uint(d)%32) | int32(uint32(bF)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cQ)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cR = bG<<(uint(d)%32) | int32(uint32(bG)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cR)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cS = bH<<(uint(d)%32) | int32(uint32(bH)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cS)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cT = bI<<(uint(d)%32) | int32(uint32(bI)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cT)
	if O == 0 {
		goto X
	}
	l = 1
	goto b
k:
	bv = 1
	am = i + al<<(uint(bv)%32)
	bw = (v-al)<<(uint(bv)%32) + 2
	if bw == 0 {
		goto ak
	}
	base.MemoryCopy(m, am-v<<1+14, am, bw)
ak:
	if 6 < v {
		o = L
		O = N
		goto d
	}
	bx = 7 - v
	by = 1
	if by < bx {
		goto al
	}
	bz = by
am:
	bA = bz << 1
	if bA == 0 {
		o = L
		O = N
		goto d
	}
	base.MemoryFill(m, am, int32(0), bA)
	o = L
	O = N
	goto d
i:
	bg = bf + ag<<4
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bi = bh + -48
	if uint32(bi) < 10 {
		bk = bi
		goto an
	}
	bj = bh | 32
	if 5 < uint32(bj+-97) {
		goto ao
	}
	bk = bj + -87
an:
	bl = bk + bg<<4
	bm = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bn = bm + -48
	if uint32(bn) < 10 {
		bp = bn
		goto ap
	}
	bo = bm | 32
	if 5 < uint32(bo+-97) {
		goto aq
	}
	bp = bo + -87
ap:
	bq = 4
	I = bp + bl<<(uint(bq)%32)
	J = bq
	goto e
V:
	bf = bc + -87
	goto i
h:
	l = 0
	goto b
T:
	ah = 1
	cK = 0
	*(*uint16)(unsafe.Add(a, uint32(i|g&7<<(uint(ah)%32)))) = uint16(cK)
	bd = j + ah
	be = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if be == 0 {
		v = g
		L = bd
		N = ah
		al = g
		goto k
	}
	if g != 7 {
		bJ = be
		bK = bd
		bL = g
		goto j
	}
	goto h
aq:
	I = bl
	J = 3
	goto e
ao:
	I = bg
	J = 2
	goto e
f:
	bt = 0
	bu = base.B2i32(K == bt)
	if n < bt {
		o = j
		O = bu
		goto d
	}
	v = ak
	L = j
	N = bu
	al = n
	goto k
W:
	aj = 0
	if g == 7 {
		b = aj
		goto a
	}
	if K == 58 {
		goto aj
	}
	if K != 46 {
		b = aj
		goto a
	}
	if 5 < uint32(g) {
		goto ar
	}
	if n < 0 {
		b = aj
		goto a
	}
ar:
	br = 1
	bs = g + br
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bs&7<<(uint(br)%32)))) = uint16(cL)
	ak = bs
	goto f
al:
	bz = bx
	goto am
Y:
	if bM == 48 {
		b = f
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	bO = -48
	P = cV + bO
	w = 10
	bP = an*w + bN + bO
	cW = base.B2i32(uint32(P) < uint32(w))
	if uint32(P) < uint32(w) {
		goto as
	}
	ao = bP
at:
	if 255 < uint32(ao) {
		b = f
		goto a
	}
	if uint32(P) < uint32(w) {
		goto au
	}
	bQ = 2
av:
	bR = ao
	bS = bQ
	goto Z
as:
	ao = P + bP*w
	goto at
au:
	bQ = 3
	goto av
aa:
	if bU == 48 {
		b = f
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	bW = -48
	R = cY + bW
	x = 10
	bX = ap*x + bV + bW
	cZ = base.B2i32(uint32(R) < uint32(x))
	if uint32(R) < uint32(x) {
		goto aw
	}
	aq = bX
ax:
	if 255 < uint32(aq) {
		b = f
		goto a
	}
	if uint32(R) < uint32(x) {
		goto ay
	}
	bY = 2
az:
	bZ = bY
	b0 = aq
	goto ab
aw:
	aq = R + bX*x
	goto ax
ay:
	bY = 3
	goto az
ac:
	if b2 == 48 {
		b = f
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	b4 = -48
	T = c1 + b4
	y = 10
	b5 = ar*y + b3 + b4
	c2 = base.B2i32(uint32(T) < uint32(y))
	if uint32(T) < uint32(y) {
		goto aA
	}
	as = b5
aB:
	if 255 < uint32(as) {
		b = f
		goto a
	}
	if uint32(T) < uint32(y) {
		goto aC
	}
	b6 = 2
aD:
	b7 = b6
	b8 = as
	goto ad
aA:
	as = T + b5*y
	goto aB
aC:
	b6 = 3
	goto aD
af:
	au = V + cd*z
	goto ag
ah:
	ce = 3
	goto ai
s:
	db = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if db != 1 {
		goto aE
	}
	aw = h + 20
	ch = 4
	if aw != 0 {
	}
	p = Fn2589(m, 21)
	a = m.M
	if p == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19575216
	ci = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ci {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ci + 1
aG:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ch
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(p+20))) = uint8(dc)
	W = p
aH:
	if aw == 0 {
		ck = W
		goto l
	}
	base.MemoryCopy(m, W+16, aw, ch)
	cl = W
aI:
	q = cl
	goto c
aE:
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[181]))
	Fn4467(m, de, 16780147)
	a = m.M
	q = dd
	goto c
l:
	cl = ck
	goto aI
aF:
	cj = Fn4493(m)
	a = m.M
	if cj != 0 {
		W = cj
		goto aH
	}
	ck = 0
	goto l
}
func Fn7270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, u, b, v, e, j, w, x, y, z, A, B, k, l, C, D int32
	var c, i, E, F, n, o, p, G, H, q, f, r, s, g, I, J int32
	var t, K, d int32
	var L int64
	h = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	j = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&j != 0 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, z, 16900702)
	a = m.M
	k = y
f:
	m.G0 = e + 16
	if k == 0 {
		d = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < l {
		goto g
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, D, 16783348)
	a = m.M
	d = C
a:
	m.G0 = b + 32
	return d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = Fn4600(m, l1, l1+16, A, 16783339, e+12, 0)
	a = m.M
	k = B
	goto f
g:
	c = Fn774(m, l, 0)
	a = m.M
	if c == 0 {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if i == 0 {
		n = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+20)))
	o = F
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto j
	}
	t = 0
k:
	K = Fn776(m, c, t)
	a = m.M
	d = K
	goto a
c:
	o = n
	goto i
h:
	n = i + 16
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	H = Fn7265(m, l0, 0, 3254, b+16, L)
	a = m.M
	if H <= -1 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < q {
		t = q
		goto k
	}
l:
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if f == 0 {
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
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	if I != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183]))) = c
n:
	d = 0
	goto a
d:
	goto n
m:
	Fn2582(m, c)
	a = m.M
	goto d
}
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, h, d, r, s, t, c, i, u, v, e, j, k, w, x, y int32
	var l, z, Q, A, n, o, B, f, R, C, D, E, b, F, S, T int32
	var G, U, V, W, X, Y, H, I, J, K, p, L, Z, N, aa, ab int32
	var q, O, g int32
	P = m.G0
	h = P - 16
	m.G0 = h
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		t = l1
		goto h
	}
d:
	d = 0
	r = 1
	s = Fn4625(m, l1, l2, d, l3, 19886628, r, r, d, d, h+12)
	a = m.M
	if s == d {
		g = d
		goto a
	}
	t = s
h:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	e = *(*int32)(unsafe.Add(a, uint32(v+u)))
	if i == e {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto j
	}
	k = i
k:
	if k != e {
		goto l
	}
	o = 1
e:
	if o == 0 {
		goto m
	}
i:
	B = 19619644
	f = c + 80
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 0 {
		g = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 816
	D = C + 820
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c+84))) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	g = B
a:
	m.G0 = h + 16
	return g
m:
	b = *(*int32)(unsafe.Add(a, uint32(v+28)))
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 19634640 {
		goto n
	}
	S = Fn2866(m, F, 19634640)
	a = m.M
	if S == 0 {
		goto o
	}
n:
	T = Fn2691(m, b, c)
	a = m.M
	q = T
f:
	if q < 0 {
		goto p
	}
	O = 19619644
q:
	g = O
	goto a
b:
	o = n
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if y < 1 {
		n = x
		goto b
	}
	l = j + 16
	z = y
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q == e {
		goto s
	}
	A = z + -1
	if A == 0 {
		n = x
		goto b
	}
	l = l + 4
	z = A
	goto r
t:
	n = base.B2i32(e == 19638760)
	goto b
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
o:
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if G == 19635216 {
		goto u
	}
	U = Fn2866(m, G, 19635216)
	a = m.M
	if U == 0 {
		goto g
	}
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V != 1 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W != 19635216 {
		goto c
	}
	X = Fn4594(m, b)
	a = m.M
	if X != 0 {
		goto c
	}
	Y = Fn4594(m, c)
	a = m.M
	if Y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	L = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | Z&3
	N = H + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = p
c:
	ab = Fn2691(m, b, c)
	a = m.M
	q = ab
	goto f
g:
	Fn4503(m, 16937459, 3121)
	a = m.M
	q = -1
	goto f
p:
	O = 0
	goto q
}
func Fn7298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, c, h, i, e, r, j, s, k, t, u, l, n, d, o int32
	var f, p, g int32
	_ = u
	q = m.G0
	b = q - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	if l2 != 2 {
		goto a
	}
	if l3 == 0 {
		e = l1
		goto d
	}
a:
	c = 0
	h = 2
	i = Fn4625(m, l1, l2, c, l3, 19887000, h, h, c, c, b+8)
	a = m.M
	if i == c {
		g = c
		goto b
	}
	e = i
d:
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	s = *(*int32)(unsafe.Add(a, uint32(j+804)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	u = Fn4454(m, t, 16849550, b)
	a = m.M
	g = r
b:
	m.G0 = b + 16
	return g
e:
	l = j + 808
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if d != 19619644 {
		goto f
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	if n != 0 {
		goto g
	}
	p = 19619644
h:
	g = p
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	f = d
	goto c
g:
	p = n
	goto h
}
func Fn7301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, ay, R, c, d, i, S, e, p, j, q, r, T, U, V, s int32
	var W, az, X, t, u, f, v, w, x, Y, Z, aa, y, ab, aA, ac int32
	var z, A, aB, h, k, l, B, C, ad, ae, af, D, ag, aC, ah, E int32
	var F, G, n, H, I, ai, aj, ak, J, al, aD, am, K, L, an, ao int32
	var aE, aF, N, ap, b, aG, aq, ar, as, O, aH, aI, at, au, av, P int32
	var aw, ax, aJ, g, o int32
	if l2 == 2 {
		goto o
	}
	Q = 2
	ay = Fn4626(m, 16780784, l2, Q, Q)
	a = m.M
	if ay == 0 {
		return 0
	}
o:
	R = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d+R)))
	S = 12
	e = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	p = *(*int32)(unsafe.Add(a, uint32(e+S)))
	if i == p {
		h = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if i == j {
		h = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if q != 0 {
		goto p
	}
	r = i
q:
	if r != j {
		goto r
	}
	u = 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if u != 0 {
		h = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if v == f {
		h = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto s
	}
	x = v
t:
	if x != f {
		goto u
	}
	A = 1
j:
	if A == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = aB
b:
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if k == l {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if B != 0 {
		goto v
	}
	C = k
w:
	if C != l {
		goto x
	}
	F = 1
l:
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if G == n {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto y
	}
	I = G
z:
	if I != n {
		goto A
	}
	L = 1
m:
	if L == 0 {
		goto k
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if an != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = c
D:
	g = 0
a:
	o = g
d:
	if o != 0 {
		return 0
	}
k:
	return 19619644
e:
	u = t
	goto i
p:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if V < 1 {
		t = U
		goto e
	}
	s = q + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if az == j {
		goto F
	}
	X = W + -1
	if X == 0 {
		t = U
		goto e
	}
	s = s + 4
	W = X
	goto E
G:
	t = base.B2i32(j == 19638760)
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if T != 0 {
		r = T
		goto q
	}
	goto G
F:
	u = 1
	goto i
f:
	A = z
	goto j
s:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aa < 1 {
		z = Z
		goto f
	}
	y = w + 16
	ab = aa
H:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA == f {
		goto I
	}
	ac = ab + -1
	if ac == 0 {
		z = Z
		goto f
	}
	y = y + 4
	ab = ac
	goto H
J:
	z = base.B2i32(f == 19638760)
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if Y != 0 {
		x = Y
		goto t
	}
	goto J
I:
	A = 1
	goto j
g:
	F = E
	goto l
v:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af < 1 {
		E = ae
		goto g
	}
	D = B + 16
	ag = af
K:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if aC == l {
		goto L
	}
	ah = ag + -1
	if ah == 0 {
		E = ae
		goto g
	}
	D = D + 4
	ag = ah
	goto K
M:
	E = base.B2i32(l == 19638760)
	goto g
x:
	ad = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ad != 0 {
		C = ad
		goto w
	}
	goto M
L:
	F = 1
	goto l
h:
	L = K
	goto m
y:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ak < 1 {
		K = aj
		goto h
	}
	J = H + 16
	al = ak
N:
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if aD == n {
		goto O
	}
	am = al + -1
	if am == 0 {
		K = aj
		goto h
	}
	J = J + 4
	al = am
	goto N
P:
	K = base.B2i32(n == 19638760)
	goto h
A:
	ai = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ai != 0 {
		I = ai
		goto z
	}
	goto P
O:
	L = 1
	goto m
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+57))))
	if aE != 0 {
		aF = Fn2690(m, an, c)
		a = m.M
		o = aF
		goto d
	}
	N = -1
	ap = 0
	b = Fn2681(m, ap)
	a = m.M
	if b == ap {
		g = N
		goto a
	}
	aG = Fn2690(m, b, c)
	a = m.M
	if aG == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		g = N
		goto a
	}
	ar = -1
	as = aq + ar
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		g = ar
		goto a
	}
	Fn2323(m, b)
	a = m.M
	o = -1
	goto d
Q:
	O = d + 48
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = Fn2690(m, b, aH)
	a = m.M
	if aI == 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		g = N
		goto a
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		g = au
		goto a
	}
	Fn2323(m, b)
	a = m.M
	o = -1
	goto d
R:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	if ax != 0 {
		goto n
	}
	Fn2323(m, P)
	a = m.M
n:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d+57))) = uint8(aJ)
	goto D
}
func Fn7324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, r, i, j, s, k, t, u, d, v, w, l, x, y, f int32
	var z, A, e, B, n, o, c, g, p, q, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[100]))
		E = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4458(m, E, D, C)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if r != 0 {
		u = m.G0
		d = u - 16
		m.G0 = d
		v = *(*int32)(unsafe.Add(a, uint32(b+4)))
		w = Fn2907(m, v, 19886096)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(w+12)))
		x = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if x != 0 {
			f = 0
			z = Fn7319(m, l, b, d+12)
			a = m.M
			switch z + 1 {
			case 0:
				c = f
			case 1:
				A = *(*int32)(unsafe.Add(a, uint32(d)+12))
				c = A
			default:
				e = *(*int32)(unsafe.Add(a, uint32(d)+12))
				B = *(*int32)(unsafe.Add(a, uint32(e+4)))
				Fn4462(m, B, e)
				a = m.M
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < n {
					c = f
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = o
					if o != 0 {
						c = f
					} else {
						Fn2323(m, e)
						a = m.M
						c = f
					}
				}
			}
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l+48)))
			Fn4467(m, y, 16997917)
			a = m.M
			c = 0
		}
		m.G0 = d + 16
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = c
			g = 0
		} else {
			g = -1
		}
	} else {
		i = b + 58
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		if j&2 != 0 {
			t = *(*int32)(unsafe.Add(a, _consts[102]))
			Fn4467(m, t, 16892136)
			a = m.M
			g = -1
		} else {
			s = j | 2
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(s)
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = b
			g = 1
		}
	}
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
	return g
}
func Fn7339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, d, b, f, g, h, n, o, p, q, i, r, s, e, j, t int32
	var k, c int32
	l = m.G0
	d = l - 16
	m.G0 = d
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
	g = Fn4625(m, l2, l3, b, l4, 19888028, f, f, b, b, d+12)
	a = m.M
	if g == b {
		c = b
		goto a
	}
	h = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	Fn4467(m, p, 16997917)
	a = m.M
	c = o
a:
	m.G0 = d + 16
	return c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	i = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(i+48)))
		Fn4467(m, s, 16890637)
		a = m.M
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
	t = Fn7313(m, i, l0)
	a = m.M
	if t == -1 {
		goto f
	}
	k = 19619644
g:
	c = k
	goto a
f:
	k = 0
	goto g
}
func Fn7362(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, f, b, g, h, i, c, j, k, l, d, n, o, p, e, q int32
	var r int32
	_ = s
	s = Fn7330(m, l0)
	a = m.M
	f = l0 + 68
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 76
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
	l = l0 + 72
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 64
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, d, c, e, f, g, h, o, i, j, p, q, r, s int32
	var k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	if l4 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	d = n + l3
a:
	c = 0
	e = Fn4625(m, l2, l3, c, l4, 19889092, c, c, c, c, b+12)
	a = m.M
	if e == c {
		k = c
		goto e
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto f
	}
	h = 19619644
g:
	o = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = o
	j = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	q = *(*int32)(unsafe.Add(a, uint32(p+12)))
	r = *(*int32)(unsafe.Add(a, uint32(q+56)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	s = Fn899(m, r, b+20, 3, 0)
	a = m.M
	k = s
e:
	m.G0 = b + 32
	return k
c:
	i = 19619644
	j = g
	goto h
f:
	if d != 1 {
		h = f
		goto g
	}
	g = f
	goto c
b:
	g = 19619644
	goto c
d:
	if l2 == 0 {
		d = l3
		goto a
	}
	if l3 == 0 {
		goto b
	}
	d = l3
	goto a
}
func Fn7448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, q, I, J, r, s, K, L, t, l, N, O, n, u, e int32
	var f, P, Q, R, S, T, U, V, W, j, X, k, v, Y, Z, w int32
	var aa, ab, x, y, ac, ad, z, o, A, ae, b, af, h, ag, ah, ai int32
	var d, aj, ak, al, g, B, C, i, D, E, am, F, G, p int32
	H = m.G0
	c = H - 16
	m.G0 = c
	q = 52
	I = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if l3 == -2 {
		goto i
	}
	r = l3
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if l2 == -2 {
		goto k
	}
	s = l2
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = 0
	L = m.G0
	t = 16
	l = L - t
	m.G0 = l
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	O = Fn5582(m, N, 16897929, 16873675, c)
	a = m.M
	m.G0 = l + t
	if O < 0 {
		p = K
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, n)
	a = m.M
	u = 32
	e = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	if l2 != -2 {
		goto m
	}
	if l3 == -2 {
		goto n
	}
m:
	if l2 == -2 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P != 47 {
		goto p
	}
o:
	if l3 == -2 {
		goto q
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 47 {
		goto r
	}
q:
	R = Fn9285(m, f, e)
	a = m.M
	j = R
c:
	y = j
s:
	if n != 0 {
		goto t
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	r = -1
	goto j
k:
	s = -1
	goto l
b:
	m.G0 = c + 16
	return p
n:
	X = m.G0
	k = X - 16
	m.G0 = k
	v = Fn9258(m, f, k+8, 19949984, 19949988, 1)
	a = m.M
	if v == -1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	Z = 19949976
	w = Fn9258(m, e, k+12, Z, 19949980, 1)
	a = m.M
	if w == -1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[185]))
	ab = Fn9244(m, v, Y, w, aa)
	a = m.M
	x = ab
u:
	m.G0 = k + 16
	y = x
	goto s
e:
	W = Fn9244(m, l2, f, l3, e)
	a = m.M
	j = W
	goto c
p:
	if l3 == -2 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U != 47 {
		goto e
	}
v:
	V = Fn9289(m, l2, f, e)
	a = m.M
	j = V
	goto c
r:
	if l2 == -2 {
		goto w
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if S != 47 {
		goto e
	}
w:
	T = Fn9290(m, f, l3, e)
	a = m.M
	j = T
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[66])) = 44
	x = -1
	goto u
x:
	if y != 0 {
		goto y
	}
	p = 19619644
	goto b
t:
	Fn5299(m, n)
	a = m.M
	goto x
y:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[181]))
	z = 52
	o = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	ae = m.G0
	b = ae - 64
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, _consts[66]))
	if h == ac {
		goto z
	}
	if h != 27 {
		goto A
	}
	ag = Fn7545(m)
	a = m.M
	if ag != 0 {
		goto a
	}
A:
	ah = Fn5862(m, h)
	a = m.M
	d = ah
B:
	if d == 0 {
		goto a
	}
	if o == 0 {
		goto C
	}
	if A == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aj = Fn5125(m, 17017959, b+32)
	a = m.M
	g = aj
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	i = Fn901(m, ad, g, 0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4458(m, af, am, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto a
	}
	Fn2323(m, i)
	a = m.M
a:
	m.G0 = b + 64
	p = 0
	goto b
z:
	ai = Fn3310(m, 16839811)
	a = m.M
	d = ai
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	al = Fn5125(m, 17017967, b)
	a = m.M
	g = al
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ak = Fn5125(m, 17017972, b+16)
	a = m.M
	g = ak
	goto f
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, am, an, ao, g, ap, aq, ar, h, I, as, J, at, K, L, i int32
	var au, d, av, aw, N, O, c, P, ax, Q, v, ay, R, S, T, U int32
	var az, V, aA, W, aB, aC, j, aD, aE, aF, w, x, aG, k, y, X int32
	var Y, aH, Z, aI, aa, z, aJ, l, A, ab, B, aK, aL, ac, aM, ad int32
	var aN, ae, aO, n, o, aP, aQ, e, aR, af, p, C, ag, ah, D, q int32
	var E, f, r int32
	var aS, ai, s, aT, t, aU, u, F, b, aj, ak, G, al int64
	_, _ = aL, aR
	if l2 == 3 {
		goto h
	}
	H = 3
	am = Fn4626(m, 16871536, l2, H, H)
	a = m.M
	if am == 0 {
		return 0
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = Fn1789(m, an, g+12)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aq == 0 {
		h = ap
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ar, 16788227)
	a = m.M
	h = -1
i:
	m.G0 = g + 16
	if h != -1 {
		goto j
	}
	I = 0
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if J == I {
		K = I
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = at
k:
	if K != 0 {
		return 0
	}
j:
	L = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	au = m.G0
	d = au - 16
	m.G0 = d
	if i != 0 {
		goto l
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	s = -1
e:
	m.G0 = d + 16
	U = 0
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if V == U {
		W = U
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aA
m:
	if W != 0 {
		r = L
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = m.G0
	j = aC - 16
	m.G0 = j
	aD = Fn1789(m, aB, j+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aE == 0 {
		w = aD
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aF, 16788227)
	a = m.M
	w = -1
n:
	m.G0 = j + 16
	if w == -1 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, x)
	a = m.M
	aG = m.G0
	k = aG - 16
	m.G0 = k
	y = Fn9210(m, h, s, w&255, k+8)
	a = m.M
	if y == 0 {
		goto p
	}
	if y == 76 {
		goto q
	}
	X = y
r:
	*(*int32)(unsafe.Add(a, _consts[66])) = X
	t = -1
s:
	m.G0 = k + 16
	if x != 0 {
		goto t
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	av = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+84)))
	N = aw & 16777216
	if N != 0 {
		c = i
		goto f
	}
	O = Fn509(m, i)
	a = m.M
	if O != 0 {
		c = O
		goto f
	}
	s = -1
	goto e
f:
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(P) {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_s(ax * (1 - P&3))
	R = 0
v:
	if N != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	aS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if R != 0 {
		goto w
	}
	ai = aS
x:
	s = ai
	goto e
u:
	Q = 8
	v = 1
	ay = Fn1805(m, c, d+Q, Q, v, v, v)
	a = m.M
	R = int32(uint32(ay) >> 31)
	goto v
w:
	ai = -1
	goto x
a:
	return r
b:
	if 1029 < uint64(b+5) {
		goto y
	}
	f = base.I32_wrap_i64(b)<<4 + 19674560
c:
	r = f
	goto a
g:
	B = 0
	aK = *(*int32)(unsafe.Add(a, _consts[181]))
	aL = Fn4495(m, aK, B, B)
	a = m.M
	if F != -1 {
		b = F
		goto b
	}
	ac = 0
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if ad == ac {
		ae = ac
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aN
z:
	if ae != 0 {
		r = B
		goto a
	}
	b = -1
	goto b
o:
	Y = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if Z == Y {
		aa = Y
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aI
A:
	if aa != 0 {
		r = L
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, z)
	a = m.M
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	A = Fn9210(m, h, s, 255, l+8)
	a = m.M
	if A == 0 {
		goto B
	}
	if A == 76 {
		goto C
	}
	ab = A
D:
	*(*int32)(unsafe.Add(a, _consts[66])) = ab
	u = -1
E:
	m.G0 = l + 16
	if z != 0 {
		goto F
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aT = *(*int64)(unsafe.Add(a, uint32(k)+8))
	t = aT
	goto s
q:
	X = 70
	goto r
G:
	if t < 0 {
		F = t
		goto g
	}
	b = t
	goto b
t:
	Fn5299(m, x)
	a = m.M
	goto G
B:
	aU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	u = aU
	goto E
C:
	ab = 70
	goto D
H:
	if -1 < u {
		b = u
		goto b
	}
	F = u
	goto g
F:
	Fn5299(m, z)
	a = m.M
	goto H
y:
	if 2147483646 < uint64(b+1073741823) {
		goto I
	}
	aO = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	if o == aO {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = aQ + -1
	Fn2386(m, o)
	a = m.M
	p = o
K:
	C = base.I32_wrap_i64(b)
	ag = C >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = C ^ ag - ag
	ah = 8
	*(*int32)(unsafe.Add(a, uint32(p+ah))) = int32(uint32(C)>>30)&2 | ah
	f = p
	goto c
I:
	aj = b >> 63
	ak = b ^ aj - aj
	if uint64(ak) < 1152921504606846976 {
		goto L
	}
	D = 3
M:
	q = Fn1781(m, D)
	a = m.M
	if q != 0 {
		goto N
	}
	f = 0
	goto c
J:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		aR = Fn4493(m)
		a = m.M
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = af + 1
O:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	p = e
	goto K
N:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = D<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	E = q + 12
	G = ak
P:
	*(*int32)(unsafe.Add(a, uint32(E))) = base.I32_wrap_i64(G) & 1073741823
	al = int64(uint64(G) >> 30)
	if al != 0 {
		E = E + 4
		G = al
		goto P
	}
	f = q
	goto c
L:
	D = 2
	goto M
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, P, b, t, Q, R, S, k, T, U, V, p, u, W, v, X int32
	var w, x, Y, Z, y, aa, d, ab, ac, ad, z, ae, af, A, B, C int32
	var ag, ah, q, D, ai, aj, ak, E, c, F, al, G, am, H, an, l int32
	var n, ao, ap, g, aq, I, o, J, K, e, ar, L, N, r, s, O int32
	var h, i, as int32
	var j int64
	_, _, _, _ = ae, ak, aq, ar
	f = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	if l2 == 2 {
		goto e
	}
	t = 2
	Q = Fn4626(m, 16851006, l2, t, t)
	a = m.M
	if Q == 0 {
		i = f
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = m.G0
	k = S - 16
	m.G0 = k
	T = Fn1789(m, R, k+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == 0 {
		p = T
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, V, 16788227)
	a = m.M
	p = -1
f:
	m.G0 = k + 16
	if p != -1 {
		goto g
	}
	u = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	v = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if v == u {
		w = u
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = X
h:
	if w != 0 {
		i = f
		goto a
	}
g:
	x = l1 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = Fn524(m, Y, b, 1)
	a = m.M
	if -1 < Z {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 19619644 {
		goto j
	}
	z = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16798012
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(d))) = 16851006
	ae = Fn4454(m, ab, 16823403, d)
	a = m.M
	m.G0 = d + 16
	i = f
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if as == 0 {
		goto l
	}
	Fn519(m, b)
	a = m.M
l:
	m.G0 = b + 48
	return i
i:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto m
	}
	C = B
c:
	ag = Fn4657(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = ah
	q = Fn9186(m, p, af, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4658(m, ag)
	a = m.M
	if -1 < q {
		goto d
	}
	if D != 27 {
		goto d
	}
	ai = Fn7545(m)
	a = m.M
	if ai == 0 {
		goto c
	}
	E = 27
n:
	*(*int32)(unsafe.Add(a, _consts[66])) = E
	c = -1
o:
	if c != -1 {
		goto p
	}
	F = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if G == F {
		H = F
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = am
q:
	if H != 0 {
		i = f
		goto a
	}
p:
	if 1029 < uint32(c+5) {
		goto r
	}
	h = c<<4 + 19674560
b:
	i = h
	goto a
j:
	ac = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	z = ad
	goto k
m:
	C = A
	goto c
d:
	if -1 < q {
		c = q
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[181]))
	ak = Fn4497(m, aj)
	a = m.M
	E = D
	goto n
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	an = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	if n == an {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = ap + -1
	Fn2386(m, n)
	a = m.M
	o = n
u:
	J = c >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(o+K))) = int32(uint32(c)>>30)&2 | K
	h = o
	goto b
s:
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto v
	}
	ar = Fn4493(m)
	a = m.M
	h = 0
	goto b
t:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		aq = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = I + 1
w:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	o = g
	goto u
v:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = N + 1
x:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(c)>>30)&2 | 16
	r = e + 12
	s = c ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	O = int32(uint32(s) >> 30)
	if O != 0 {
		r = r + 4
		s = O
		goto y
	}
	h = e
	goto b
}
func Fn7592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, c, u, l, i, j, n, o, d, p, q, r, v, s, k int32
	var w, b, g, x, y, z, h, f int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn2340(m, l0, 19700640, c+12)
	a = m.M
	if u < e {
		f = e
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if l == 0 {
			d = 19731580
		} else {
			i = Fn888(m, l)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(c)+12))
			n = *(*int32)(unsafe.Add(a, uint32(j)))
			if 1073741823 < n {
				d = i
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(j))) = o
				if o != 0 {
					d = i
				} else {
					Fn2323(m, j)
					a = m.M
					d = i
				}
			}
		}
		if d == 0 {
			f = e
		} else {
			p = Fn2953(m, l0, 0)
			a = m.M
			if p != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
				*(*int32)(unsafe.Add(a, uint32(c))) = v
				s = 17018066
				k = 0
				w = m.G0
				b = w - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b))) = c
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
				g = Fn5126(m, s, k)
				a = m.M
				if g < k {
					h = k
				} else {
					if g != 0 {
						x = *(*int32)(unsafe.Add(a, uint32(b)+12))
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
						if g != 1 {
							z = Fn5128(m, b+8, b+4, 0, g)
							a = m.M
							h = z
						} else {
							y = Fn5127(m, b+8, b+4)
							a = m.M
							h = y
						}
					} else {
						h = 19619644
					}
				}
				m.G0 = b + 16
				f = h
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < q {
					f = e
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = r
					if r != 0 {
						f = e
					} else {
						Fn2323(m, d)
						a = m.M
						f = e
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return f
}
func Fn7613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, f, e, g, x, h, i, j, y, k, z, A, B, C int32
	var D, b, l, n, E, F, o, G, H, p, q, r, s, I, J, t int32
	var u, c int32
	_, _, _ = D, H, J
	v = m.G0
	d = v - 32
	m.G0 = d
	w = m.G0
	f = 16
	e = w - f
	m.G0 = e
	g = Fn540(m, l0, l1, f)
	a = m.M
	if g != 19620436 {
		b = g
		goto d
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[168])) = i
	if i != 0 {
		goto c
	}
	Fn2323(m, 19620436)
	a = m.M
c:
	j = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	k = 12
	z = *(*int32)(unsafe.Add(a, uint32(y+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17021101
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = Fn4454(m, C, 17025835, e)
	a = m.M
	b = x
d:
	m.G0 = e + 16
	if b == 0 {
		c = 0
		goto a
	}
	l = 4
	n = *(*int32)(unsafe.Add(a, uint32(b+l)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if E&l != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn4454(m, G, 17007450, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = o
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		goto b
	}
	c = o
a:
	m.G0 = d + 32
	return c
b:
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if r == 2 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	s = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = Fn4454(m, I, 16919037, d+16)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		c = s
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		c = s
		goto a
	}
	goto b
	goto b
}
func Fn7616(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, d, j, k, l, n, g, h, o, f, p, b, e int32
	_ = n
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < d {
		goto b
	}
	j = Fn7614(m, l0)
	a = m.M
	e = j
a:
	m.G0 = c + 16
	return e
b:
	if !(uint32(d) < 1000000000) {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 999999999
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[7]))
		n = Fn4454(m, l, 16935353, c)
		a = m.M
		e = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g|d|h != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[187]))
	if o == 19897088 {
		e = 19897396
		goto a
	}
c:
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 19897088, f)
	a = m.M
	if b == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	e = b
	goto a
}
func Fn7620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, h, c, p, q, r, V, b, s, t, W, j, X, k, u, v int32
	var Y, Z, w, x, l, y, z, A, B, C, f, aa, D, E, n, g int32
	var F, G, H, o, I, ab, d, J, ac, K, L, N, ad, O, ae, af int32
	var ag, ah, ai, i, P, Q, R, S, T, e int32
	_ = ai
	U = m.G0
	h = U - 16
	m.G0 = h
	c = Fn7609(m, l0)
	a = m.M
	if c != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = h + 16
	return e
j:
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	if p != 0 {
		goto k
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2323(m, c)
	a = m.M
	e = T
	goto a
l:
	I = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ab = m.G0
	d = ab - 16
	m.G0 = d
	J = Fn540(m, c, I, 120)
	a = m.M
	if J != 19620436 {
		i = J
		goto m
	}
	ac = 0
	K = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, _consts[168])) = L
	if L != 0 {
		goto g
	}
	Fn2323(m, 19620436)
	a = m.M
g:
	N = 4
	ad = *(*int32)(unsafe.Add(a, uint32(I+N)))
	O = 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad+O)))
	af = *(*int32)(unsafe.Add(a, uint32(c+N)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16984865
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = Fn4454(m, ah, 17025835, d)
	a = m.M
	i = ac
m:
	m.G0 = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = i
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = i
		goto a
	}
	T = i
	goto f
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= 1073741823 {
		goto n
	}
	e = 0
	goto a
k:
	q = h + 12
	r = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn5292(m, p)
	a = m.M
	if s == r {
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	W = Fn1954(m, s, 19707652, b+8)
	a = m.M
	if W < t {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto b
	}
	if j == 19619644 {
		goto b
	}
	X = Fn3647(m, j, b+12)
	a = m.M
	if -1 < X {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	B = -1
p:
	m.G0 = b + 16
	if B < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != 0 {
		g = C
		goto q
	}
	f = Fn3310(m, 16897147)
	a = m.M
	if f != 0 {
		goto r
	}
	n = 0
s:
	if n == 0 {
		goto d
	}
	g = n
q:
	F = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if F != 0 {
		goto l
	}
	goto d
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	B = base.B2i32(A != 0)
	goto p
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != 19619644 {
		goto e
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	w = *(*int32)(unsafe.Add(a, _consts[188]))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[188])) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
	goto b
r:
	aa = Fn4799(m, f)
	a = m.M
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
	n = aa
	goto s
n:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	o = 0
	if H == o {
		T = o
		goto f
	}
	e = o
	goto a
}
func Fn7641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, h, d, i, j, k, e, r, s, f, t, l, g, u int32
	var v, w, x, y, z, c, n, A, B, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	d = q<<8 | h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	k = j << 2
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	if uint32(j) < 3 {
		f = e
	} else {
		if h&3 != 0 {
			f = e
		} else {
			r = base.I32_rem_u_s(d, int32(100))
			if r == 0 {
				s = base.I32_rem_u_s(d, int32(400))
				if s != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = -1
	g = d + l
	u = base.I32_div_s(g, int32(4))
	v = base.I32_div_s(g, int32(-100))
	w = base.I32_div_s(g, int32(400))
	x = base.I32_rem_s(d*365+(i+u)+v+w+f+-359, int32(7))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = m.G0
	c = z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	n = c + 12
	Fn3245(m, n)
	a = m.M
	A = Fn3325(m, n, 16932944, b)
	a = m.M
	if l < A {
		B = Fn3264(m, c+12)
		a = m.M
		o = B
	} else {
		Fn3249(m, c+12)
		a = m.M
		o = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return o
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, e, j, k, l, g, r, s, t, b, u, v, w, n, x int32
	var h, f, i, o, p, c int32
	_ = x
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		l = l1
		goto c
	}
b:
	e = 0
	j = 1
	k = Fn4625(m, l1, l2, e, l3, 19898272, j, j, e, e, d+8)
	a = m.M
	if k == e {
		c = e
		goto a
	}
	l = k
c:
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	r = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&16 != 0 {
		goto d
	}
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 19619644 {
		goto e
	}
	n = 16896318
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17022679
	*(*int32)(unsafe.Add(a, uint32(b))) = 16897126
	x = Fn4454(m, u, 16823403, b)
	a = m.M
	m.G0 = b + 16
	c = 0
a:
	m.G0 = d + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	h = 0
	f = Fn920(m, 19723076, d+12, -2147483647, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	i = Fn7643(m, l0, g, f, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		c = i
		goto a
	}
	Fn2323(m, f)
	a = m.M
	c = i
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	n = w
	goto f
}
func Fn7680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, d, al, j, am, an, ao, w, ap, e, aq, f, ar, F, as, at int32
	var au, G, av, aw, k, H, I, l, ax, x, ay, J, az, K, aA, y int32
	var L, g, N, aB, O, n, P, c, aC, o, Q, R, aD, i, aE, p int32
	var q, aF, aG, S, h, T, z, U, V, W, r, aH, aI, A, X, Y int32
	var Z, aa, ab, ac, B, ad, aJ, ae, aK, C, af, ag, aL, s, ah, ai int32
	var t, aj, D, aM, b, u, aN, aO, aP, v, E int32
	ak = m.G0
	d = ak - 32
	m.G0 = d
	al = m.G0
	j = al - 16
	m.G0 = j
	am = Fn1789(m, l1, j+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if an == 0 {
		w = am
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ao, 16788227)
	a = m.M
	w = -1
h:
	m.G0 = j + 16
	if w == -1 {
		goto i
	}
	ap = m.G0
	e = ap - 32
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = Fn770(m, l0+13, 6)
	a = m.M
	if f != 0 {
		goto j
	}
	l = 0
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ax = Fn5125(m, 17018061, e)
	a = m.M
	m.G0 = e + 32
	E = ax
d:
	m.G0 = d + 32
	return E
i:
	x = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if J == x {
		K = x
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = az
k:
	if K != 0 {
		E = x
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = l0 + 13
	L = 6
	if y != 0 {
	}
	g = Fn2589(m, 23)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = N + 1
m:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = L
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+22))) = uint8(aB)
	n = g
n:
	if y == 0 {
		P = n
		goto e
	}
	base.MemoryCopy(m, n+16, y, L)
	c = n
o:
	if c != 0 {
		goto p
	}
	t = 0
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aj = 17018061
	D = 0
	aM = m.G0
	b = aM - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	u = Fn5126(m, aj, D)
	a = m.M
	if u < D {
		v = D
		goto c
	}
	if u != 0 {
		goto q
	}
	v = 19619644
c:
	m.G0 = b + 16
	E = v
	goto d
j:
	if w < 4 {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if ar == 0 {
		goto f
	}
	F = f + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	at = as | 128
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(at)
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if au == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if G != 19619644 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	av = Fn2798(m, 1, e+16)
	a = m.M
	k = av
t:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		l = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		l = k
		goto a
	}
	Fn2323(m, f)
	a = m.M
	l = k
	goto a
s:
	aw = Fn2799(m, f, G)
	a = m.M
	k = aw
	goto t
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aC == 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o != 19619644 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Q = 1
	R = 16
	aD = m.G0
	i = aD - R
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d + R
	aE = 0
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if q == aE {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = aG + -1
	Fn2386(m, q)
	a = m.M
	h = q
x:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	T = Q
	z = h + 16
	U = 0
y:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 4
	W = 1
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if U&W != 0 {
		A = W
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+85))))
	A = int32(uint32(aI&64) >> 6)
z:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	Y = T + -1
	if Y != 0 {
		T = Y
		z = z + 4
		U = A
		goto y
	}
	if A == 0 {
		C = h
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ad = h + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aJ&3
	ae = Z + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	C = h
g:
	m.G0 = i + 16
	s = C
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		t = s
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		t = s
		goto b
	}
	Fn2323(m, c)
	a = m.M
	t = s
	goto b
e:
	c = P
	goto o
l:
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		n = O
		goto n
	}
	P = 0
	goto e
v:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
D:
	aL = Fn2800(m, c, o)
	a = m.M
	s = aL
	goto B
E:
	C = 0
	goto g
w:
	S = Fn4590(m, 19637168, Q)
	a = m.M
	if S != 0 {
		h = S
		goto x
	}
	goto E
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if u == 1 {
		aO = Fn5127(m, b+8, b+4)
		a = m.M
		v = aO
		goto c
	}
	aP = Fn5128(m, b+8, b+4, 0, u)
	a = m.M
	v = aP
	goto c
}
func Fn7721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, f, g, b, h, n, o, e, p, q, i, j, c int32
	_ = q
	k = m.G0
	d = k - 16
	m.G0 = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if l != 0 {
		f = 19619644
		g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		if g == f {
			c = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
			b = Fn920(m, 19723512, d+8, -2147483646, 0)
			a = m.M
			if b != 0 {
				if b != 19619644 {
					h = *(*int32)(unsafe.Add(a, uint32(b+4)))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
					if n&16 == 0 {
						o = *(*int32)(unsafe.Add(a, uint32(h+12)))
						*(*int32)(unsafe.Add(a, uint32(d))) = o
						e = 0
						p = *(*int32)(unsafe.Add(a, _consts[2]))
						q = Fn4454(m, p, 17026225, d)
						a = m.M
						i = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < i {
							c = e
						} else {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = j
							if j != 0 {
								c = e
							} else {
								Fn2323(m, b)
								a = m.M
								c = e
							}
						}
					} else {
						c = b
					}
				} else {
					c = b
				}
			} else {
				c = b
			}
		}
	} else {
		c = 19619644
	}
	m.G0 = d + 16
	return c
}
func Fn7726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, d, al, j, am, an, ao, w, ap, e, aq, f, ar, F, as, at int32
	var au, G, av, aw, k, H, I, l, ax, x, ay, J, az, K, aA, y int32
	var L, g, N, aB, O, n, P, c, aC, o, Q, R, aD, i, aE, p int32
	var q, aF, aG, S, h, T, z, U, V, W, r, aH, aI, A, X, Y int32
	var Z, aa, ab, ac, B, ad, aJ, ae, aK, C, af, ag, aL, s, ah, ai int32
	var t, aj, D, aM, b, u, aN, aO, aP, v, E int32
	ak = m.G0
	d = ak - 32
	m.G0 = d
	al = m.G0
	j = al - 16
	m.G0 = j
	am = Fn1789(m, l1, j+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if an == 0 {
		w = am
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ao, 16788227)
	a = m.M
	w = -1
h:
	m.G0 = j + 16
	if w == -1 {
		goto i
	}
	ap = m.G0
	e = ap - 32
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = Fn770(m, l0+13, 10)
	a = m.M
	if f != 0 {
		goto j
	}
	l = 0
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ax = Fn5125(m, 17018061, e)
	a = m.M
	m.G0 = e + 32
	E = ax
d:
	m.G0 = d + 32
	return E
i:
	x = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	J = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if J == x {
		K = x
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = az
k:
	if K != 0 {
		E = x
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = l0 + 13
	L = 10
	if y != 0 {
	}
	g = Fn2589(m, 27)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = N + 1
m:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = L
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(g+26))) = uint8(aB)
	n = g
n:
	if y == 0 {
		P = n
		goto e
	}
	base.MemoryCopy(m, n+16, y, L)
	c = n
o:
	if c != 0 {
		goto p
	}
	t = 0
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aj = 17018061
	D = 0
	aM = m.G0
	b = aM - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	u = Fn5126(m, aj, D)
	a = m.M
	if u < D {
		v = D
		goto c
	}
	if u != 0 {
		goto q
	}
	v = 19619644
c:
	m.G0 = b + 16
	E = v
	goto d
j:
	if w < 4 {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if ar == 0 {
		goto f
	}
	F = f + 18
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	at = as | 128
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(at)
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if au == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if G != 19619644 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	av = Fn2798(m, 1, e+16)
	a = m.M
	k = av
t:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		l = k
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		l = k
		goto a
	}
	Fn2323(m, f)
	a = m.M
	l = k
	goto a
s:
	aw = Fn2799(m, f, G)
	a = m.M
	k = aw
	goto t
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aC == 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o != 19619644 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Q = 1
	R = 16
	aD = m.G0
	i = aD - R
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d + R
	aE = 0
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if q == aE {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = aG + -1
	Fn2386(m, q)
	a = m.M
	h = q
x:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	T = Q
	z = h + 16
	U = 0
y:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V + 4
	W = 1
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if U&W != 0 {
		A = W
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+85))))
	A = int32(uint32(aI&64) >> 6)
z:
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	Y = T + -1
	if Y != 0 {
		T = Y
		z = z + 4
		U = A
		goto y
	}
	if A == 0 {
		C = h
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	ad = h + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aJ&3
	ae = Z + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	C = h
g:
	m.G0 = i + 16
	s = C
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		t = s
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		t = s
		goto b
	}
	Fn2323(m, c)
	a = m.M
	t = s
	goto b
e:
	c = P
	goto o
l:
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		n = O
		goto n
	}
	P = 0
	goto e
v:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
C:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
D:
	aL = Fn2800(m, c, o)
	a = m.M
	s = aL
	goto B
E:
	C = 0
	goto g
w:
	S = Fn4590(m, 19637168, Q)
	a = m.M
	if S != 0 {
		h = S
		goto x
	}
	goto E
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if u == 1 {
		aO = Fn5127(m, b+8, b+4)
		a = m.M
		v = aO
		goto c
	}
	aP = Fn5128(m, b+8, b+4, 0, u)
	a = m.M
	v = aP
	goto c
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, f, p, q, r, i, F, G, H, d, I, J, K, s, L int32
	var j, N, b, O, P, Q, t, u, c, k, l, v, w, R, S, g int32
	var n, x, y, z, T, o, A, U, V, B, W, C, D, h int32
	_ = L
	E = m.G0
	e = E - 16
	m.G0 = e
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		r = l1
		goto f
	}
c:
	f = 0
	p = 1
	q = Fn4625(m, l1, l2, f, l3, 19902588, p, p, f, f, e+8)
	a = m.M
	if q == f {
		h = f
		goto a
	}
	r = q
f:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(i+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 != 0 {
		goto g
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if i != 19619644 {
		goto h
	}
	s = 16896318
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(d))) = 16880493
	L = Fn4454(m, I, 16823403, d)
	a = m.M
	m.G0 = d + 16
	h = 0
a:
	m.G0 = e + 16
	return h
g:
	j = Fn3380(m, i, e+12)
	a = m.M
	if j != 0 {
		goto j
	}
	h = 0
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(i+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	s = K
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = Fn2579(m, N+1)
	a = m.M
	if b == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[5]))
		P = Fn1228(m, O)
		a = m.M
		h = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != 0 {
		goto k
	}
	z = b
l:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(T)
	o = 1
d:
	if o == 0 {
		D = 0
		goto m
	}
	A = Fn9540(m, b)
	a = m.M
	if -1 < A {
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, V, 16876201)
	a = m.M
	C = U
o:
	D = C
m:
	Fn2582(m, b)
	a = m.M
	h = D
	goto a
k:
	u = b + (Q + 1) + -1
	c = b
	k = j + 1
	l = t
	v = 0
p:
	w = l & 255
	if w == 46 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[192])))
	if R&7 != 0 {
		goto e
	}
	n = c
	x = 1
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if y != 0 {
		c = n
		k = k + 1
		l = y
		v = x
		goto p
	}
	z = n
	goto l
e:
	if v == 0 {
		g = c
		goto b
	}
	if c == b {
		g = c
		goto b
	}
	if c != u {
		goto r
	}
	o = 0
	goto d
b:
	if g != u {
		goto s
	}
	o = 0
	goto d
r:
	S = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
	g = c + 1
	goto b
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(l)
	n = g + 1
	x = 0
	goto q
n:
	B = 0
	W = Fn3308(m, b, A, 1, B, B)
	a = m.M
	C = W
	goto o
}
func Fn7812(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, d, u, j, k, v, w, x, l, y, z, A, e int32
	var B, C, n, o, f, p, D, g, q, E, r, F, G, s, t int32
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		i = -4
		d = l0 + i
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		j = u & i
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		k = c + 4
		v = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = v&3 | j
		w = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = w
		x = *(*int32)(unsafe.Add(a, _consts[17]))
		l = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = z & 1
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if A == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	e = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
	} else {
		C = Fn7813(m, l0)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		o = l0 + 36
		f = *(*int32)(unsafe.Add(a, uint32(o)))
		if 15 < f {
			Fn2582(m, n)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(o))) = f + 1
			*(*int32)(unsafe.Add(a, uint32(l0+f<<2+40))) = n
		}
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	p = l0 + 36
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D < 1 {
	} else {
		g = l0 + 40
		q = 0
		for {
			E = *(*int32)(unsafe.Add(a, uint32(g)))
			Fn2582(m, E)
			a = m.M
			r = q + 1
			F = *(*int32)(unsafe.Add(a, uint32(p)))
			if r < F {
				g = g + 4
				q = r
				continue
			}
			break
			break
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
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
func Fn7814(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, b, s, D, t, aj, E, u, ak, n, v, al, w, F, am, G int32
	var an, h, x, H, I, J, ao, ap, K, aq, L, N, O, P, ar, as int32
	var at, i, d, o, Q, R, S, T, j, c, au, U, k, av, aw, y int32
	var ax, z, p, ay, V, az, W, aA, X, Y, A, aB, e, Z, aC, aD int32
	var aa, ab, aE, f, ac, aF, aG, ad, q, aH, ae, l, aI, aJ, B, aK int32
	var C, r, aL, af, aM, ag, ah, g int32
	_, _ = az, aM
	ai = m.G0
	b = ai - 32
	m.G0 = b
	s = Fn5319(m)
	a = m.M
	if s != 0 {
		goto h
	}
	x = 0
i:
	if x == 0 {
		goto j
	}
	H = 0
	if x < H {
		g = H
		goto c
	}
	I = 16944286
	J = Fn9540(m, I)
	a = m.M
	if -1 < J {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ap, 16876201)
	a = m.M
	L = ao
l:
	g = L
c:
	m.G0 = b + 32
	return g
j:
	if l0 != 0 {
		goto m
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P == N {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if ar != 0 {
		j = N
		goto d
	}
n:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, O, at, 16896653)
	a = m.M
	c = as
f:
	if c != 0 {
		goto o
	}
	au = Fn4477(m)
	a = m.M
	U = Fn5319(m)
	a = m.M
	if U == 0 {
		goto a
	}
	k = Fn1956(m, U, 19698520)
	a = m.M
	if k == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&2 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if y+-1 < 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k+12)))
	z = y<<2 + ax + -4
	p = y
p:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if ay == l0 {
		goto q
	}
	V = p + -1
	if V < 1 {
		goto a
	}
	z = z + -4
	p = V
	goto p
h:
	D = Fn1956(m, s, 19698520)
	a = m.M
	if D != 0 {
		n = D
		goto r
	}
	t = -1
	aj = Fn4469(m)
	a = m.M
	if aj != 0 {
		h = t
		goto e
	}
	E = 0
	u = Fn1692(m, E)
	a = m.M
	if u == E {
		h = t
		goto e
	}
	ak = Fn1960(m, s, 19698520, u)
	a = m.M
	if ak < 0 {
		h = t
		goto e
	}
	n = u
r:
	v = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if v+-1 < 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(n+12)))
	w = v<<2 + al + -4
	F = v
t:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == l0 {
		h = 1
		goto e
	}
	G = F + -1
	if 1 <= G {
		w = w + -4
		F = G
		goto t
	}
s:
	an = Fn1701(m, n, l0)
	a = m.M
	h = an >> 31
e:
	x = h
	goto i
k:
	K = 0
	aq = Fn3308(m, I, J, 1, K, K)
	a = m.M
	L = aq
	goto l
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Y = Fn9547(m, X, 46)
	a = m.M
	if Y != 0 {
		goto u
	}
	A = X
v:
	if W < 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	aB = m.G0
	e = aB - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	Z = e + 12
	Fn3245(m, Z)
	a = m.M
	aC = Fn3325(m, Z, 17013567, b)
	a = m.M
	if -1 < aC {
		goto x
	}
	Fn3249(m, e+12)
	a = m.M
	aa = 0
y:
	m.G0 = e + 48
	q = aa
z:
	aH = Fn4477(m)
	a = m.M
	ae = Fn5319(m)
	a = m.M
	if ae == 0 {
		goto b
	}
	l = Fn1956(m, ae, 19698520)
	a = m.M
	if l == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&2 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if B+-1 < 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l+12)))
	C = B<<2 + aK + -4
	r = B
A:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == l0 {
		goto B
	}
	af = r + -1
	if af < 1 {
		goto b
	}
	C = C + -4
	r = af
	goto A
d:
	c = j
	goto f
m:
	i = 0
	d = Fn1692(m, i)
	a = m.M
	if d == i {
		j = i
		goto d
	}
	o = Fn1709(m, d, l0)
	a = m.M
	if o != 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		j = i
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		j = i
		goto d
	}
	Fn2323(m, d)
	a = m.M
	c = 0
	goto f
C:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	j = d
	goto d
D:
	g = 0
	goto c
a:
	Fn4456(m, au)
	a = m.M
	goto D
q:
	az = Fn1707(m, k, p+-1, p, 0)
	a = m.M
	goto a
u:
	A = Y + 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ab = b + 16
	aE = m.G0
	f = aE - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	ac = f + 12
	Fn3245(m, ac)
	a = m.M
	aF = Fn3325(m, ac, 17017689, ab)
	a = m.M
	if -1 < aF {
		goto E
	}
	Fn3249(m, f+12)
	a = m.M
	ad = 0
F:
	m.G0 = f + 48
	q = ad
	goto z
x:
	aD = Fn3264(m, e+12)
	a = m.M
	aa = aD
	goto y
E:
	aG = Fn3264(m, f+12)
	a = m.M
	ad = aG
	goto F
G:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		g = q
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		g = q
		goto c
	}
	Fn2323(m, c)
	a = m.M
	g = q
	goto c
b:
	Fn4456(m, aH)
	a = m.M
	goto G
B:
	aM = Fn1707(m, l, r+-1, r, 0)
	a = m.M
	goto b
}
func Fn7822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, n, e, f, o, A, g, B, i, C, p, q, j, r, s int32
	var D, k, E, t, F, G, H, I, l, J, K, L, u, N, O, P int32
	var Q, R, d, h, v, w, x, y, b int32
	_, _ = I, R
	c = 0
	z = m.G0
	n = 16
	e = z - n
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = 19902644
	A = m.G0
	g = A - n
	m.G0 = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if B&2 == c {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if C == o {
		l = i
		goto c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(f+172)))
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q < 2 {
		goto b
	}
	j = p + 20
	r = q + -1
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if D&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(s+448)))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if E == o {
		l = k
		goto c
	}
d:
	t = r + -1
	if t != 0 {
		j = j + 4
		r = t
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn4454(m, H, 16899538, g)
	a = m.M
	l = G
c:
	m.G0 = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(l+12)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn614(m, L, l1, K)
	a = m.M
	if 0 < u {
		goto h
	}
	if u != 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	R = Fn4454(m, Q, 16885612, e)
	a = m.M
	b = P
a:
	m.G0 = e + 16
	return b
h:
	d = Fn7823(m, l0)
	a = m.M
	if d == 0 {
		b = c
		goto a
	}
	h = Fn7819(m, d, l1)
	a = m.M
	if h != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		b = c
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		b = c
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = c
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	b = d
	goto a
}
func Fn7859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, x, d, f, k, Q, i, R, S, T, U, g, V, W, l, X int32
	var Y, y, n, z, A, Z, aa, B, b, C, j, ab, D, o, p, E int32
	var F, G, q, H, ac, I, r, s, t, ad, J, h, K, ae, af, L int32
	var u, ag, c, v, ah, ai, aj, ak, w, N, O, e int32
	_ = U
	P = m.G0
	x = 16
	d = P - x
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = 19902808
	Q = m.G0
	i = Q - x
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	if S < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = Fn4454(m, T, 16799225, i)
	a = m.M
	b = -1
b:
	m.G0 = i + 16
	if b < 0 {
		e = 0
		goto a
	}
	if b != 0 {
		goto j
	}
	C = l0
k:
	j = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if j == 19614240 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if ab&536870912 != 0 {
		goto c
	}
	D = 19614240
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto l
	}
	p = j
m:
	if p != D {
		goto n
	}
	s = 1
e:
	if s != 0 {
		goto c
	}
	e = 19620436
a:
	m.G0 = d + 16
	return e
i:
	g = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if V&2 == g {
		b = g
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+456)))
	if W == k {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if l != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+168)))
	Y = Fn2909(m, X, k)
	a = m.M
	if Y == 0 {
		b = g
		goto b
	}
f:
	b = 1
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if y < 2 {
		b = g
		goto b
	}
	n = l + 20
	z = y + -1
p:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+85))))
	if Z&2 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A+456)))
	if aa == k {
		goto f
	}
q:
	B = z + -1
	if B != 0 {
		n = n + 4
		z = B
		goto p
	}
	b = g
	goto b
c:
	if b != 0 {
		goto r
	}
	t = l1
s:
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	J = *(*int32)(unsafe.Add(a, uint32(t+32)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	if J != 0 {
		goto t
	}
	K = 19619644
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	ae = 0
	af = m.G0
	L = 16
	u = af - L
	m.G0 = u
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	c = Fn922(m, ag, ae, ad, d)
	a = m.M
	m.G0 = u + L
	if c == 0 {
		e = h
		goto a
	}
	if c == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l1 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ah&536870912 != 0 {
		goto w
	}
v:
	if v == 19614240 {
		goto x
	}
	ai = Fn2866(m, v, 19614240)
	a = m.M
	if ai == 0 {
		goto g
	}
x:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aj, 16789825)
	a = m.M
	w = -1
h:
	if w != 0 {
		goto y
	}
	e = c
	goto a
j:
	C = l1
	goto k
d:
	s = r
	goto e
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if G < 1 {
		r = F
		goto d
	}
	q = o + 16
	H = G
z:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac == D {
		goto A
	}
	I = H + -1
	if I == 0 {
		r = F
		goto d
	}
	q = q + 4
	H = I
	goto z
B:
	r = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if E != 0 {
		p = E
		goto m
	}
	goto B
A:
	s = 1
	goto e
r:
	t = l0
	goto s
t:
	K = J
	goto u
y:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = h
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = h
	goto a
w:
	ak = Fn1983(m, c, l1, 1, 0)
	a = m.M
	w = ak
	goto h
g:
	Fn4503(m, 16937485, 4369)
	a = m.M
	w = -1
	goto h
}
func Fn7898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn920(m, 19720720, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 19571608 {
			if l2 == 19571608 {
				h = *(*int32)(unsafe.Add(a, _consts[193]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[193])) = i
					if i != 0 {
						b = 19571608
					} else {
						j = 19571608
						Fn2323(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 19571608
				}
			} else {
				b = 19571608
			}
		} else {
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
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4467(m, l, 16996825)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn920(m, 19719576, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 19571608 {
			if l2 == 19571608 {
				h = *(*int32)(unsafe.Add(a, _consts[193]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[193])) = i
					if i != 0 {
						b = 19571608
					} else {
						j = 19571608
						Fn2323(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 19571608
				}
			} else {
				b = 19571608
			}
		} else {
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
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4467(m, l, 16996857)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn920(m, 19724220, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 19571608 {
			if l2 == 19571608 {
				h = *(*int32)(unsafe.Add(a, _consts[193]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[193])) = i
					if i != 0 {
						b = 19571608
					} else {
						j = 19571608
						Fn2323(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 19571608
				}
			} else {
				b = 19571608
			}
		} else {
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
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4467(m, l, 16996793)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn8009(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, B, l, n, C, o, p, D, E, q, r, F, G, H, i, I int32
	var J, d, K, L, N, s, e, t, u, O, b, P, c, Q, v, w int32
	var R, S, T, x, U, y, f, z, A int32
	var g, j, h int64
	_, _, _ = E, I, T
	k = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if 0 < k {
		l = l0 + 48
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if n == 0 {
			o = k
		} else {
			Fn2582(m, n)
			a = m.M
			C = *(*int32)(unsafe.Add(a, uint32(l0+104)))
			o = C
		}
		p = Fn2579(m, o)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = p
		if p != 0 {
			q = l0 + 96
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			if r == 0 {
			} else {
				Fn2578(m, r)
				a = m.M
			}
			F = *(*int32)(unsafe.Add(a, _consts[109]))
			if F != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[109])) = 1
				G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
				if G != 0 {
				} else {
					H = 1
					*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(H)
				}
				i = 19666336
				I = Fn9331(m, i)
				a = m.M
				J = Fn9332(m, i, 19551284)
				a = m.M
				if J != 0 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[111])) = i
				}
			}
			d = Fn2575(m, 1)
			a = m.M
			if d == 0 {
			} else {
				K = 0
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
			}
			*(*int32)(unsafe.Add(a, uint32(q))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
				N = *(*int32)(unsafe.Add(a, uint32(l0+104)))
				s = N + -1
				e = s
				for {
					t = 1
					if e&t != 0 {
						e = e >> (uint(t) % 32)
						continue
					}
					break
					break
				}
				if e != 0 {
					u = 0
				} else {
					u = s
				}
				*(*int32)(unsafe.Add(a, uint32(l0+108))) = u
				O = m.G0
				b = O - 16
				m.G0 = b
				P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
				c = Fn920(m, 19722660, b+12, -2147483647, 0)
				a = m.M
				if c != 0 {
					Q = *(*int32)(unsafe.Add(a, _consts[0]))
					g = Fn7886(m, c, Q)
					a = m.M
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
					j = -1
					if j < g {
						*(*int64)(unsafe.Add(a, uint32(l0+40))) = g
						h = g
					} else {
						R = Fn4469(m)
						a = m.M
						if R != 0 {
							h = j
						} else {
							*(*int64)(unsafe.Add(a, uint32(b))) = g
							S = *(*int32)(unsafe.Add(a, _consts[181]))
							T = Fn4454(m, S, 16922022, b)
							a = m.M
							h = j
						}
					}
				} else {
					h = -1
				}
				m.G0 = b + 16
				if h != -1 {
				} else {
					x = 0
					U = *(*int32)(unsafe.Add(a, _consts[5]))
					y = U + 88
					f = *(*int32)(unsafe.Add(a, uint32(y)))
					*(*int32)(unsafe.Add(a, uint32(y))) = x
					if f == x {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < z {
						} else {
							A = z + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = A
							if A != 0 {
							} else {
								Fn2323(m, f)
								a = m.M
							}
						}
					}
				}
				return 0
			}
			L = *(*int32)(unsafe.Add(a, _consts[102]))
			Fn4467(m, L, 16872276)
			a = m.M
			return -1
		}
		D = *(*int32)(unsafe.Add(a, _consts[5]))
		E = Fn1228(m, D)
		a = m.M
		return -1
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, B, 16884299)
	a = m.M
	return -1
}
func Fn8010(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, E, F, i, G, H, I, j, J, K, q, L, N, O, P int32
	var Q, R, r, e, s, S, T, t, k, b, U, d, u, v, V, l int32
	var w, x, f, n, W, y, z, A, B, X, C, Y, Z, aa, g, h int32
	var ab, ac, ad, ae, af, ag, ah, o, p int32
	var ai int64
	_, _, _, _, _, _, _, _, _, _ = J, O, S, Z, ab, ad, ae, af, ag, ah
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	F = m.G0
	i = F - 16
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if H != 0 {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(I)
e:
	j = 19666336
	J = Fn9331(m, j)
	a = m.M
	K = Fn9332(m, j, 19551284)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = j
b:
	q = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	m.G0 = i + 16
	if E != q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[102]))
	O = Fn4454(m, N, 16961528, c)
	a = m.M
	p = L
c:
	m.G0 = c + 32
	return p
f:
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	Q = *(*int32)(unsafe.Add(a, _consts[194]))
	if Q != 0 {
		r = 1
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(P+3724)))
	r = base.B2i32(R != 0)
g:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn5281(m, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if r != 0 {
		goto h
	}
	S = Fn5057(m, s, -1, 0)
	a = m.M
	if e != 0 {
		goto i
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = Fn5433(m, 1000000)
	a = m.M
	T = Fn5057(m, s, ai, 0)
	a = m.M
	if e != 0 {
		goto j
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = 1
	goto c
i:
	Fn5299(m, e)
	a = m.M
	goto k
l:
	t = 1
	if T == t {
		p = t
		goto c
	}
	k = 0
	b = Fn2334(m, l0)
	a = m.M
	if b == k {
		f = k
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if U&64 == 0 {
		goto m
	}
	n = b
n:
	if n == 0 {
		y = 16979303
		goto o
	}
	W = Fn3380(m, n, 0)
	a = m.M
	y = W
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = 16778512
	A = 16
	B = c + A
	X = m.G0
	C = X - A
	m.G0 = C
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if Y != 0 {
		goto p
	}
	Z = 0
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[195])) = uint8(aa)
	g = *(*int32)(unsafe.Add(a, _consts[101]))
	h = Fn9480(m, g)
	a = m.M
	ab = Fn5844(m, h, 17032012, 20)
	a = m.M
	ac = Fn9540(m, z)
	a = m.M
	ad = Fn5844(m, h, z, ac)
	a = m.M
	ae = Fn5844(m, h, 17032206, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	af = Fn9572(m, g, 16822115, B)
	a = m.M
	ag = Fn9492(m, 10, g)
	a = m.M
	ah = Fn9475(m, g)
	a = m.M
	o = 0
	Fn5228(m, h, o, o, o, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn5299(m, e)
	a = m.M
	goto l
a:
	n = f
	goto n
m:
	d = Fn3367(m, b, 16913536)
	a = m.M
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
	if d == 0 {
		f = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	l = Fn3342(m, d+16, V, 0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		f = l
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		f = l
		goto a
	}
	Fn2323(m, d)
	a = m.M
	f = l
	goto a
p:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, f, v, w, x, y, z, A, B, h, C, D, g, b, j, E int32
	var i, k, l, F, G, H, I, n, J, K, L, e, o, p, c, q int32
	var N, r, O, s, t, P, d int32
	_, _ = y, L
	u = m.G0
	f = u - 16
	m.G0 = f
	if l1 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	y = Fn4454(m, x, 16926380, f)
	a = m.M
	d = -1
a:
	m.G0 = f + 16
	return d
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < z) {
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, A, 16798682)
		a = m.M
		d = -1
		goto a
	}
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != B {
		Fn4467(m, h, 16930704)
		a = m.M
		d = -1
		goto a
	}
	D = m.G0
	g = D - 16
	m.G0 = g
	b = Fn509(m, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	c = -1
c:
	m.G0 = g + 16
	if c != -1 {
		goto h
	}
	q = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if r == q {
		s = q
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = O
i:
	if s == 0 {
		goto d
	}
	d = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	d = t
	goto a
d:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, P, 16928123)
	a = m.M
	d = -1
	goto a
h:
	t = 0
	if t < c {
		goto j
	}
	goto d
g:
	j = Fn1792(m, b)
	a = m.M
	if j != -1 {
		e = j
		goto e
	}
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	k = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if k == E {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if l == 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	H = Fn4470(m, l, G)
	a = m.M
	if H == F {
		goto b
	}
	Fn4460(m, i)
	a = m.M
	if h != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I&3 == 2 {
		goto l
	}
	n = 2147483647
m:
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = e
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = e
		goto c
	}
	Fn2323(m, b)
	a = m.M
	c = e
	goto c
b:
	e = -1
	goto e
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = Fn4459(m, i, h, 16846570, g)
	a = m.M
	goto b
l:
	n = -2147483648
	goto m
}
func Fn8135(m *base.Module, l0 int32) {
	a := m.M
	var j, l, k, L, n, o, p, q, r, N, O, s, P, Q, c, t int32
	var u, b, d, v, w, e, R, S, x, f, y, z, A, g, B, C int32
	var D, h, E, F, G, i, H, I, T, U, J, K int32
	j = 0
	l = -4
	k = l0 + l
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	n = L & l
	o = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	q = 4
	r = p + q
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N&3 | n
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	O = *(*int32)(unsafe.Add(a, _consts[17]))
	s = O + 3824
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P + -1
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q & 1
	c = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == j {
		goto h
	}
	Fn2582(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = b
j:
	x = l0 + 40
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	A = l0 + 44
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	D = l0 + 36
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	G = l0 + 48
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if T == 0 {
		goto k
	}
	Fn3649(m, l0)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	return
f:
	goto j
i:
	Fn2582(m, b)
	a = m.M
	goto f
}
func Fn8136(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 40
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 44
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
	l = l0 + 36
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8189(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, p, f, q, g, r, s, b, c, h, i, j, k, l, n int32
	var o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = 4
	p = *(*int32)(unsafe.Add(a, uint32(d+e)))
	f = 112
	q = *(*int32)(unsafe.Add(a, uint32(p+f)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(g+e)))
	s = *(*int32)(unsafe.Add(a, uint32(r+f)))
d:
	b = m.T0[s].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	c = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i == 0 {
		Fn2323(m, b)
		a = m.M
		return 0
	}
a:
	return 0
e:
	j = Fn2345(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if !(j <= 0) {
		return b
	}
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
	if -1 < j {
		goto d
	}
	goto a
	goto a
}
func Fn8207(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, o, p, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+112)))
d:
	b = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o != 1 {
		goto e
	}
	return b
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn903(m, p, b)
	a = m.M
	if c != 0 {
		goto f
	}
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
	return 0
f:
	g = Fn2345(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
		return b
	}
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
	if -1 < g {
		goto d
	}
	goto a
	goto a
}
func Fn8251(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, p, f, q, r, b, s, d, g, h, i, j, k, l, n, o int32
	var c int32
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == 1 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+112)))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b == 0 {
		c = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn903(m, s, b)
	a = m.M
	if d != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		c = e
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		c = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
d:
	i = Fn2345(m, d)
	a = m.M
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
	if !(i <= 0) {
		return b
	}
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
	o = 0
	if i != 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
	c = o
	goto a
}
func Fn8293(m *base.Module, l0 int32) {
	a := m.M
	var f, t, b, g, h, i, j, k, u, c, l, n, d, o, p, q int32
	var r, e, s int32
	f = l0 + 20
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
	} else {
		Fn519(m, f)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 104
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
	} else {
		Fn2582(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	k = l0 + 100
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2582(m, u)
	a = m.M
	c = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	l = l0 + 120
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	if n == c {
	} else {
		d = n
		for {
			o = *(*int32)(unsafe.Add(a, uint32(d+20)))
			Fn2582(m, d)
			a = m.M
			if o != 0 {
				d = o
				continue
			}
			break
			break
		}
	}
	p = l0 + 124
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if q == r {
	} else {
		e = q
		for {
			s = *(*int32)(unsafe.Add(a, uint32(e+20)))
			Fn2582(m, e)
			a = m.M
			if s != 0 {
				e = s
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, H, c, I, j, J, w, x, k, y, z, K, l, L, A, N int32
	var O, P, Q, n, R, o, B, p, q, S, d, C, T, U, V, W int32
	var X, e, D, Y, Z, r, s, aa, f, E, ab, ac, ad, ae, af, g int32
	var ag, h, F, ah, ai, aj, ak, al, i, t, am, b, G int32
	var u int64
	_, _, _, _ = Q, X, af, al
	v = 19917852
	H = m.G0
	c = H - 16
	m.G0 = c
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if I&2 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if j == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if J == v {
		n = j
		goto g
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	x = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if x < 2 {
		goto f
	}
	k = w + 20
	y = x + -1
m:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z+85))))
	if K&2 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(z+448)))
	if l == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if L == v {
		n = l
		goto g
	}
h:
	A = y + -1
	if A != 0 {
		k = k + 4
		y = A
		goto m
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = Fn4454(m, P, 16899538, c)
	a = m.M
	n = O
g:
	m.G0 = c + 16
	R = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if l0 == o {
		goto n
	}
	B = 148
	p = *(*int32)(unsafe.Add(a, uint32(o+B)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if l1 == 0 {
		r = p
		s = q
		goto i
	}
	if q != p {
		r = p
		s = q
		goto i
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	C = 1
	if l1 == 0 {
		e = C
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if T == 19637168 {
		goto o
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	e = 0
a:
	m.G0 = d + 16
	if e == 0 {
		goto b
	}
	D = 148
	Y = *(*int32)(unsafe.Add(a, uint32(o+D)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	r = Y
	s = Z
i:
	if l2 == 0 {
		goto c
	}
	if s == r {
		goto j
	}
c:
	t = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l0, t)
	a = m.M
	if b == t {
		G = t
		goto k
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = u
	*(*int64)(unsafe.Add(a, uint32(b+16))) = u
	*(*int64)(unsafe.Add(a, uint32(b+8))) = u
	return b
k:
	return G
b:
	G = 0
	goto k
j:
	ag = m.G0
	h = ag - 16
	m.G0 = h
	F = 1
	if l2 == 0 {
		i = F
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ah == 19611248 {
		goto p
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	i = 0
d:
	m.G0 = h + 16
	if i != 0 {
		goto c
	}
	goto b
n:
	if l1 == 0 {
		goto q
	}
	aa = m.G0
	f = aa - 16
	m.G0 = f
	E = 1
	if l1 == 0 {
		g = E
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ab == 19637168 {
		goto r
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	g = 0
e:
	m.G0 = f + 16
	if g == 0 {
		goto b
	}
q:
	if l2 == 0 {
		goto c
	}
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U == 0 {
		e = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16872329
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn4454(m, W, 16804087, d)
	a = m.M
	e = V
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ac == 0 {
		g = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16872329
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn4454(m, ae, 16804087, f)
	a = m.M
	g = ad
	goto e
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ai == 0 {
		i = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16872329
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = Fn4454(m, ak, 16804505, h)
	a = m.M
	i = aj
	goto d
}
func Fn8412(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, n, d, o, e, p, B, f, C, g, D, q, r, h, s, t int32
	var E, i, F, u, G, H, I, J, j, K, b, L, k, v, w, N int32
	var O, P, Q, x, l, y, z, c int32
	_, _ = J, Q
	A = m.G0
	n = 16
	d = A - n
	m.G0 = d
	o = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = 19917852
	B = m.G0
	f = B - n
	m.G0 = f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if C&2 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if D == p {
		j = g
		goto c
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e+172)))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if r < 2 {
		goto b
	}
	h = q + 20
	s = r + -1
h:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t+85))))
	if E&2 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+448)))
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if F == p {
		j = i
		goto c
	}
d:
	u = s + -1
	if u != 0 {
		h = h + 4
		s = u
		goto h
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	J = Fn4454(m, I, 16899538, f)
	a = m.M
	j = H
c:
	m.G0 = f + 16
	K = *(*int32)(unsafe.Add(a, uint32(j+12)))
	b = Fn8414(m, l0, K)
	a = m.M
	if b == 0 {
		c = o
		goto a
	}
	L = Fn2344(m, l1, 19700032, 2)
	a = m.M
	switch L + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto i
	}
	k = Fn2369(m, l0, l1, l2, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = k
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		z = k
		goto f
	}
	c = k
a:
	m.G0 = d + 16
	return c
f:
	Fn2323(m, b)
	a = m.M
	c = z
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = o
		goto a
	}
	l = -1
	y = x + l
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = l
		goto a
	}
	z = l
	goto f
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	Q = Fn4454(m, P, 16779988, d)
	a = m.M
	goto e
}
func Fn8419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, q, K, L, N, O, P, Q, i, b, j, r, R, s, S int32
	var T, U, V, W, X, d, h, Y, f, k, Z, aa, ab, ac, ad, t int32
	var u, e, ae, v, w, af, x, ag, y, z, ah, A, B, C, ai, g int32
	var l, D, aj, n, o, E, ak, al, F, am, G, p, H, I int32
	_ = ah
	J = m.G0
	c = J - 32
	m.G0 = c
	q = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&q != 0 {
		goto h
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	i = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if b == 19619644 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < 1 {
		goto a
	}
	if 1073741823 < uint32(j) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
i:
	r = b + 20
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto j
	}
	s = 4
	S = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&s != 0 {
		goto k
	}
	Fn4503(m, 16937735, 107)
	a = m.M
	d = 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = m.G0
	f = Y - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if Z&32 != 0 {
		goto l
	}
	if k == 19614240 {
		goto m
	}
	aa = Fn2866(m, k, 19614240)
	a = m.M
	if aa == 0 {
		goto n
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ab, 16855102)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	if !(-1 < g) {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
		l = 16
		D = c + l
		aj = m.G0
		n = aj - l
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
		Fn4472(m, 16960703, D, 0)
		a = m.M
		m.G0 = n + l
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if o == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if E == 19634640 {
		goto f
	}
	ak = Fn2866(m, E, 19634640)
	a = m.M
	if ak != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	F = -1
p:
	if !(-1 < F) {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		am = m.G0
		G = 16
		p = am - G
		m.G0 = p
		*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
		Fn4472(m, 16960703, c, 0)
		a = m.M
		m.G0 = p + G
	}
o:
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
a:
	m.G0 = c + 32
	return 19619644
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < N) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[79]))
		Fn4467(m, P, 16906327)
		a = m.M
		i = O
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = Q
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(1 < U) {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[79]))
		Fn4467(m, W, 16906327)
		a = m.M
		d = V
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = X
	goto e
l:
	ac = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ac != 0 {
		goto q
	}
	g = 0
	goto b
n:
	Fn4503(m, 16937485, 3288)
	a = m.M
	g = -1
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 19646544 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t != -1 {
		C = t
		goto g
	}
r:
	u = Fn2347(m, d)
	a = m.M
	if u != -1 {
		C = u
		goto g
	}
	e = Fn4477(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae == v {
		goto s
	}
	Fn4456(m, e)
	a = m.M
c:
	g = -1
	goto b
g:
	ai = Fn1978(m, h, d, C, 0)
	a = m.M
	g = ai
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if w != 19614240 {
		goto t
	}
	y = 17017318
	z = v
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	ah = Fn4454(m, z, y, f)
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
	Fn2323(m, e)
	a = m.M
	goto c
t:
	af = Fn2866(m, w, 19614240)
	a = m.M
	if af != 0 {
		goto v
	}
	x = 17017359
w:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	y = x
	z = ag
	goto u
v:
	x = 17017318
	goto w
f:
	al = Fn2689(m, o, l1)
	a = m.M
	F = al
	goto p
}
func Fn8434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aj, b, u, ak, v, z, al, am, an, ao, n, ap, r, A, B int32
	var f, g, aq, ar, C, as, at, au, av, aw, ax, D, E, w, F, G int32
	var H, x, y, ay, az, I, J, o, h, K, aA, p, aB, L, aC, s int32
	var aD, aE, aF, aG, N, aH, e, aI, c, O, aJ, aK, aL, aM, t, aN int32
	var P, aO, aP, Q, aQ, R, S, aR, T, aS, aT, aU, aV, U, V, W int32
	var aW, aX, i, X, Y, aY, aZ, Z, aa, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, ab, ac, be, bf, ad, d, bg, bh, ae int32
	var bi, bj, j, af, bk, bl, ag, q int32
	var ah, bm, bn, k, bo, ai, bp int64
	_, _ = aB, aG
	l = 0
	aj = m.G0
	b = aj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	u = b + 32
	ak = m.G0
	v = ak - 16
	m.G0 = v
	z = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&z != 0 {
		goto g
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ao, 16900653)
	a = m.M
	o = an
c:
	m.G0 = v + 16
	if o == 0 {
		q = l
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != 0 {
		goto h
	}
	K = 0
	aA = m.G0
	p = aA - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	ah = 1000000000
	aB = Fn9195(m, K, ah, p+8)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bn = base.I64_div_u_s(bm, ah)
	m.G0 = p + 16
	L = 0
	aC = m.G0
	s = aC - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, _consts[66])) = L
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bn
	aD = Fn9377(m, s+8, b+44)
	a = m.M
	if aD != 0 {
		N = L
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[66]))
	if aE != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
j:
	aF = *(*int32)(unsafe.Add(a, _consts[181]))
	aG = Fn4497(m, aF)
	a = m.M
	N = -1
i:
	m.G0 = s + 16
	if N == 0 {
		goto e
	}
	q = K
d:
	m.G0 = b + 96
	return q
g:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = Fn4626(m, 16897223, n, l, 1)
	a = m.M
	if ap == 0 {
		o = 0
		goto c
	}
	r = 1
	if n < r {
		o = r
		goto c
	}
	A = n & 3
	if uint32(n) < 4 {
		F = 0
		G = u
		goto k
	}
	B = 0
	f = l1 + 28
	g = u
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	C = 4
	as = *(*int32)(unsafe.Add(a, uint32(g+C)))
	at = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	D = 16
	E = g + D
	w = B + C
	if n&2147483644 != w {
		B = w
		f = f + D
		g = E
		goto l
	}
	if A == 0 {
		o = r
		goto c
	}
	F = w
	G = E
k:
	H = A
	x = F<<2 + l1 + 16
	y = G
m:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	I = 4
	J = H + -1
	if J != 0 {
		H = J
		x = x + I
		y = y + I
		goto m
	}
	o = r
	goto c
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+44))
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(bo, ai)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bg + 1900
	bp = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(bp, ai)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = bh<<(uint(ae)%32) + 19033616
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi<<(uint(ae)%32) + 19033648
	bj = m.G0
	j = bj - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	af = j + 12
	Fn3245(m, af)
	a = m.M
	bk = Fn3325(m, af, 16934999, b)
	a = m.M
	if -1 < bk {
		goto n
	}
	Fn3249(m, j+12)
	a = m.M
	ag = 0
o:
	m.G0 = j + 48
	q = ag
	goto d
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = b + 44
	aI = m.G0
	c = aI - 48
	m.G0 = c
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	O = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(h+O)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&O != 0 {
		goto p
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aM, 16927943)
	a = m.M
	i = aL
b:
	m.G0 = c + 48
	if i == 0 {
		q = l
		goto d
	}
	X = b + 60
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
r:
	Z = b + 56
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if uint32(a2) < 24 {
		goto u
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a4, 16906490)
	a = m.M
	d = a3
a:
	if d == 0 {
		q = l
		goto d
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(c+24))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	t = 0
	aN = Fn4602(m, h, 16789298, c)
	a = m.M
	if aN == t {
		i = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if !(-2147481749 < P) {
		aO = 0
		aP = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aP, 16906565)
		a = m.M
		i = aO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = P + -1900
	Q = b + 60
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + R
	S = b + 72
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aR + R
	T = b + 68
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = base.I32_rem_s(aS+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aU != aV {
		goto f
	}
	U = Fn2764(m, h, 9)
	a = m.M
	if U == 19619644 {
		goto v
	}
	V = Fn3381(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+84))) = V
	if V == 0 {
		i = t
		goto b
	}
v:
	W = Fn2764(m, h, 10)
	a = m.M
	if W == 19619644 {
		goto f
	}
	aW = Fn1790(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aW
	aX = Fn4469(m)
	a = m.M
	if aX != 0 {
		i = t
		goto b
	}
f:
	i = 1
	goto b
q:
	if uint32(Y) < 12 {
		goto r
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aZ, 16906666)
	a = m.M
	d = aY
	goto a
s:
	if uint32(aa) < 32 {
		goto t
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a1, 16906659)
	a = m.M
	d = a0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if !(uint32(a5) < 60) {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, a7, 16906802)
		a = m.M
		d = a6
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if !(uint32(a8) < 62) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ba, 16906469)
		a = m.M
		d = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if !(-1 < bb) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, bd, 16906634)
		a = m.M
		d = bc
		goto a
	}
	ab = b + 72
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		*(*int32)(unsafe.Add(a, uint32(ab))) = 0
		d = 1
		goto a
	}
	if uint32(ac) < 366 {
		ad = 1
		goto w
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bf, 16906558)
	a = m.M
	ad = be
w:
	d = ad
	goto a
n:
	bl = Fn3264(m, j+12)
	a = m.M
	ag = bl
	goto o
}
func Fn8437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, I, b, J, j, r, K, L, N, O, P, Q, s, g, R, h int32
	var S, o, t, T, c, U, V, W, X, Y, Z, aa, ab, ac, ad, i int32
	var p, ae, k, af, ag, ah, ai, u, aj, ak, v, al, am, f, w, an int32
	var ao, x, l int32
	var y, ap, aq, z, ar, A, as, B, at int64
	var C, D, d, E, F, G, H, e, au, q float64
	_, _, _ = S, ai, au
	n = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	J = m.G0
	j = J - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 32
	r = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, O, 16900702)
	a = m.M
	s = N
g:
	m.G0 = j + 16
	if s == 0 {
		l = n
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g == 0 {
		goto h
	}
	if g != 19619644 {
		goto i
	}
h:
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	y = 1000000000
	S = Fn9195(m, 0, y, h+8)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = base.I64_div_u_s(ap, y)
	m.G0 = h + 16
	A = aq
j:
	p = 0
	ae = m.G0
	k = ae - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, _consts[66])) = p
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	af = Fn9377(m, k+8, b+40)
	a = m.M
	if af != 0 {
		u = p
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
l:
	ah = *(*int32)(unsafe.Add(a, _consts[181]))
	ai = Fn4497(m, ah)
	a = m.M
	u = -1
k:
	m.G0 = k + 16
	if u != 0 {
		l = p
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = 32
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(as, B)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj + 1900
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(at, B)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ak<<(uint(v)%32) + 19033616
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al<<(uint(v)%32) + 19033648
	am = m.G0
	f = am - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	w = f + 12
	Fn3245(m, w)
	a = m.M
	an = Fn3325(m, w, 16934999, b)
	a = m.M
	if -1 < an {
		goto m
	}
	Fn3249(m, f+12)
	a = m.M
	x = 0
n:
	m.G0 = f + 48
	l = x
c:
	m.G0 = b + 96
	return l
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4600(m, l1, l1+16, P, 16897240, j+12, 0)
	a = m.M
	s = Q
	goto g
i:
	o = b + 40
	t = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	U = Fn575(m, g)
	a = m.M
	if U == t {
		goto o
	}
	z = Fn1813(m, g)
	a = m.M
	if z != -1 {
		goto p
	}
	V = Fn4469(m)
	a = m.M
	if V == 0 {
		goto e
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = Fn4474(m, X)
	a = m.M
	if Y == W {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, Z, 16800907)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(o))) = -1
	aa = Fn4469(m)
	a = m.M
	if aa == 0 {
		goto d
	}
	i = -1
a:
	m.G0 = c + 32
	if i == -1 {
		l = n
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	A = ar
	goto j
d:
	i = 0
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(o))) = z
	goto d
o:
	C = Fn1450(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = C
	if base.F64_ne(C, float64(-1)) != 0 {
		goto q
	}
	ab = Fn4469(m)
	a = m.M
	if ab != 0 {
		i = -1
		goto a
	}
q:
	D = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(D, D) == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4467(m, ac, 17008344)
		a = m.M
		i = -1
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	switch t {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(d, float64(0)) != 0 {
		goto u
	}
	H = base.F64_floor(G)
v:
	e = H
b:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	au = Fn9444(m, e, c+8)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(q, float64(-9.223372036854776e+18)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(9.223372036854776e+18)) != 0 {
		goto x
	}
w:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ad, 16800907)
	a = m.M
	i = -1
	goto a
r:
	e = base.F64_floor(d)
	goto b
s:
	e = base.F64_ceil(d)
	goto b
t:
	E = Fn9449(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, E)), float64(0.5)) != 0 {
		e = E
		goto b
	}
	F = Fn9449(m, base.F64_mul(d, float64(0.5)))
	a = m.M
	e = base.F64_add(F, F)
	goto b
u:
	H = base.F64_ceil(G)
	goto v
x:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_trunc_sat_f64_s(q)
	goto d
m:
	ao = Fn3264(m, f+12)
	a = m.M
	x = ao
	goto n
}
func Fn8453(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, x, ac, k, y, ad, ae, z, af, ag, A, ah, ai, aj, ak int32
	var e, B, al, l, C, am, an, D, ao, ap, E, aq, ar, as, at, f int32
	var F, au, n, G, av, aw, H, ax, ay, I, az, aA, aB, aC, g, J int32
	var aD, o, K, aE, aF, L, aG, aH, N, aI, aJ, aK, aL, h, O, aM int32
	var p, P, aN, aO, Q, aP, aQ, R, aR, aS, aT, aU, i, S, aV, q int32
	var T, aW, aX, U, aY, aZ, V, a0, a1, a2, a3, j, a4, r, W, a5 int32
	var a6, X, a7, a8, a9, ba, u, bb, s, Y, bc, bd, Z, be, bf, bg int32
	var bh, v, bi, t, aa, bj, bk, ab, bl, bm, bn, bo, w, b int32
	_, _, _, _, _, _, _, _, _ = aj, as, aB, aK, aT, a2, a9, bg, bn
	c = -1
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	ac = m.G0
	k = ac - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y == 19619052 {
		goto h
	}
	ad = Fn2866(m, y, 19619052)
	a = m.M
	if ad != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16899825)
	a = m.M
	e = -1
b:
	m.G0 = k + 16
	if e < 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	al = m.G0
	l = al - 16
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19619052 {
		goto i
	}
	am = Fn2866(m, C, 19619052)
	a = m.M
	if am != 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, an, 16899825)
	a = m.M
	f = -1
c:
	m.G0 = l + 16
	if f < 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	au = m.G0
	n = au - 16
	m.G0 = n
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 19619052 {
		goto j
	}
	av = Fn2866(m, G, 19619052)
	a = m.M
	if av != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 16899825)
	a = m.M
	g = -1
d:
	m.G0 = n + 16
	if g < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	aD = m.G0
	o = aD - 16
	m.G0 = o
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 19619052 {
		goto k
	}
	aE = Fn2866(m, K, 19619052)
	a = m.M
	if aE != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aF, 16899825)
	a = m.M
	h = -1
e:
	m.G0 = o + 16
	if h < 0 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	aM = m.G0
	p = aM - 16
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P == 19619052 {
		goto l
	}
	aN = Fn2866(m, P, 19619052)
	a = m.M
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aO, 16899825)
	a = m.M
	i = -1
f:
	m.G0 = p + 16
	if i < 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	aV = m.G0
	q = aV - 16
	m.G0 = q
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if T == 19619052 {
		goto m
	}
	aW = Fn2866(m, T, 19619052)
	a = m.M
	if aW != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aX, 16899825)
	a = m.M
	j = -1
g:
	m.G0 = q + 16
	if j < 0 {
		b = c
		goto a
	}
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if W == 19619052 {
		goto n
	}
	a5 = Fn2866(m, W, 19619052)
	a = m.M
	if a5 != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a6, 16899825)
	a = m.M
	u = -1
o:
	m.G0 = r + 16
	if u < 0 {
		b = c
		goto a
	}
	bb = m.G0
	s = bb - 16
	m.G0 = s
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y == 19619052 {
		goto p
	}
	bc = Fn2866(m, Y, 19619052)
	a = m.M
	if bc != 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bd, 16899825)
	a = m.M
	v = -1
q:
	m.G0 = s + 16
	if v < 0 {
		b = c
		goto a
	}
	bi = m.G0
	t = bi - 16
	m.G0 = t
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 19619052 {
		goto r
	}
	bj = Fn2866(m, aa, 19619052)
	a = m.M
	if bj != 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bk, 16899825)
	a = m.M
	w = -1
s:
	m.G0 = t + 16
	b = w >> 31
a:
	return b
h:
	if x != 0 {
		goto t
	}
	z = -1
	af = Fn4469(m)
	a = m.M
	if af != 0 {
		e = z
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ag, 16965334)
	a = m.M
	e = z
	goto b
t:
	A = Fn2277(m, l0)
	a = m.M
	if A == 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[6]))
		ai = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = ai
		aj = Fn4454(m, ah, 16940840, k)
		a = m.M
		e = -1
		goto b
	}
	ak = Fn2031(m, A, 16848482, x)
	a = m.M
	e = ak
	goto b
i:
	if B != 0 {
		goto u
	}
	D = -1
	ao = Fn4469(m)
	a = m.M
	if ao != 0 {
		f = D
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ap, 16965334)
	a = m.M
	f = D
	goto c
u:
	E = Fn2277(m, l0)
	a = m.M
	if E == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[6]))
		ar = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = ar
		as = Fn4454(m, aq, 16940840, l)
		a = m.M
		f = -1
		goto c
	}
	at = Fn2031(m, E, 16901550, B)
	a = m.M
	f = at
	goto c
j:
	if F != 0 {
		goto v
	}
	H = -1
	ax = Fn4469(m)
	a = m.M
	if ax != 0 {
		g = H
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ay, 16965334)
	a = m.M
	g = H
	goto d
v:
	I = Fn2277(m, l0)
	a = m.M
	if I == 0 {
		az = *(*int32)(unsafe.Add(a, _consts[6]))
		aA = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = aA
		aB = Fn4454(m, az, 16940840, n)
		a = m.M
		g = -1
		goto d
	}
	aC = Fn2031(m, I, 16937024, F)
	a = m.M
	g = aC
	goto d
k:
	if J != 0 {
		goto w
	}
	L = -1
	aG = Fn4469(m)
	a = m.M
	if aG != 0 {
		h = L
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aH, 16965334)
	a = m.M
	h = L
	goto e
w:
	N = Fn2277(m, l0)
	a = m.M
	if N == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		aJ = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = aJ
		aK = Fn4454(m, aI, 16940840, o)
		a = m.M
		h = -1
		goto e
	}
	aL = Fn2031(m, N, 16814444, J)
	a = m.M
	h = aL
	goto e
l:
	if O != 0 {
		goto x
	}
	Q = -1
	aP = Fn4469(m)
	a = m.M
	if aP != 0 {
		i = Q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aQ, 16965334)
	a = m.M
	i = Q
	goto f
x:
	R = Fn2277(m, l0)
	a = m.M
	if R == 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[6]))
		aS = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = aS
		aT = Fn4454(m, aR, 16940840, p)
		a = m.M
		i = -1
		goto f
	}
	aU = Fn2031(m, R, 16814148, O)
	a = m.M
	i = aU
	goto f
m:
	if S != 0 {
		goto y
	}
	U = -1
	aY = Fn4469(m)
	a = m.M
	if aY != 0 {
		j = U
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aZ, 16965334)
	a = m.M
	j = U
	goto g
y:
	V = Fn2277(m, l0)
	a = m.M
	if V == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[6]))
		a1 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q))) = a1
		a2 = Fn4454(m, a0, 16940840, q)
		a = m.M
		j = -1
		goto g
	}
	a3 = Fn2031(m, V, 16936497, S)
	a = m.M
	j = a3
	goto g
n:
	X = Fn2277(m, l0)
	a = m.M
	if X == 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[6]))
		a8 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = a8
		a9 = Fn4454(m, a7, 16940840, r)
		a = m.M
		u = -1
		goto o
	}
	ba = Fn2031(m, X, 16894276, 19642872)
	a = m.M
	u = ba
	goto o
p:
	Z = Fn2277(m, l0)
	a = m.M
	if Z == 0 {
		be = *(*int32)(unsafe.Add(a, _consts[6]))
		bf = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = bf
		bg = Fn4454(m, be, 16940840, s)
		a = m.M
		v = -1
		goto q
	}
	bh = Fn2031(m, Z, 16863758, 19648964)
	a = m.M
	v = bh
	goto q
r:
	ab = Fn2277(m, l0)
	a = m.M
	if ab == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[6]))
		bm = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(t))) = bm
		bn = Fn4454(m, bl, 16940840, t)
		a = m.M
		w = -1
		goto s
	}
	bo = Fn2031(m, ab, 16792138, 19642484)
	a = m.M
	w = bo
	goto s
}
func Fn8494(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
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
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, g, q, r, h, s, t, i, j, k, u, v, l, w, e int32
	var d, f, n, o, b int32
	_, _ = t, v
	p = m.G0
	c = p - 16
	m.G0 = c
	g = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if q == r {
		goto b
	}
	h = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = Fn4454(m, s, 16913052, h)
	a = m.M
	b = h
a:
	m.G0 = c + 16
	return b
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if j != 0 {
		goto d
	}
c:
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	v = Fn4454(m, u, 16799253, k)
	a = m.M
	b = k
	goto a
d:
	l = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	e = 0
	d = Fn899(m, w, c+l, 2, e)
	a = m.M
	if d == e {
		b = e
		goto a
	}
	f = Fn2341(m, d, 19674560, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		b = f
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		b = f
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = f
	goto a
}
func Fn8629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, D, E, f, o, F, G, k, H, I, g, h, J, K, p int32
	var q, l, d, r, s, t, u, v, n, w, L, x, N, c, y, i int32
	var O, P, z, A, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j < 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 19637168 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if E <= j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+j<<2+16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	return f
a:
	return e
g:
	k = 0
	if b != 0 {
		goto h
	}
	c = 19731580
c:
	if c == 0 {
		e = k
		goto a
	}
	if b < 1 {
		goto d
	}
	y = b
	i = 16
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O+i)))
	z = Fn506(m, l1, P)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = k
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = Fn506(m, l1, F)
	a = m.M
	return G
h:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		c = 0
		goto c
	}
	if 20 < uint32(b) {
		goto k
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	g = I + b<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if h == H {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = K + -1
	Fn2386(m, h)
	a = m.M
	l = h
l:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	d = l
m:
	r = b << 2
	if r == 0 {
		goto n
	}
	base.MemoryFill(m, d+16, int32(0), r)
n:
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	w = d + -4
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | L&3
	x = s + 3824
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	c = d
	goto c
f:
	c = 0
	goto c
o:
	q = Fn4493(m)
	a = m.M
	if q != 0 {
		d = q
		goto m
	}
	goto f
e:
	p = Fn4590(m, 19637168, b)
	a = m.M
	if p != 0 {
		l = p
		goto l
	}
	goto f
k:
	if 536870907 < uint32(b) {
		goto o
	}
	goto e
d:
	e = c
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c+i))) = z
	C = y + -1
	if C != 0 {
		y = C
		i = i + 4
		goto i
	}
	goto d
	goto d
}
func Fn8752(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var be, h, ak, bf, k, al, bg, am, bh, an, bi, ao, bj, bk, v, w int32
	var x, y, z, A, ap, aq, B, b, C, D, ar, bl, bm, bn, bo, as int32
	var at, au, c, E, av, F, p, G, d, H, I, J, q, K, i, L int32
	var bp, N, aw, ax, ay, O, P, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, r, aJ, bq, aK, l, n, aL, aM, s, aN, aO, aP, br, o, aQ int32
	var bs, aR, bt, aS, bu, aT, bv, bw, Q, R, S, T, U, V, aU, aV int32
	var W, e, X, Y, aW, bx, by, bz, bA, aX, aY, aZ, f, Z, a0, aa int32
	var t, ab, g, ac, ad, ae, u, af, j, ag, bB, ah, a1, a2, a3, ai int32
	var aj, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd int64
	be = m.G0
	h = be - 128
	m.G0 = h
	ak = int32(uint32(l3) >> 6)
	bf = m.G0
	k = bf - 320
	m.G0 = k
	if ak == 0 {
		goto d
	}
	al = l0 + 16
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	am = l0 + 12
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	an = l0 + 8
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = l0 + 4
	bj = *(*int32)(unsafe.Add(a, uint32(ao)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = l2
	w = bg
	x = bh
	y = bi
	z = bj
	A = bk
	ap = 0
e:
	aq = 0
	base.MemoryFill(m, k, aq, int32(320))
	B = v
	b = k + -64
	C = aq
f:
	if 15 < uint32(C) {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = 8
	as = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ar)%32)) ^ base.I32_rotr(D, ar)
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = as
	at = 4
	au = C + 1
	if au != 80 {
		B = B + at
		b = b + at
		C = au
		goto f
	}
	E = x
	F = w
	G = -40
	H = y
	J = k
	K = A
	L = z
	c = E
	av = F
	p = G
	d = H
	I = J
	q = K
	i = L
i:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	N = p + 40
	if uint32(N) < 20 {
		goto j
	}
	if 19 < uint32(p) {
		goto k
	}
	ax = (d^i)&c ^ d&i
l:
	if uint32(N) < 60 {
		goto m
	}
	ay = -899497514
n:
	O = ay
	P = ax
a:
	az = base.I32_rotl(i, int32(30))
	aA = av + base.I32_rotl(q, int32(5)) + bp + P + O
	aB = p + 1
	if aB != 40 {
		E = d
		F = c
		G = aB
		H = az
		J = I + 4
		K = aA
		L = q
		c = E
		av = F
		p = G
		d = H
		I = J
		q = K
		i = L
		goto i
	}
	aC = c + w
	*(*int32)(unsafe.Add(a, uint32(al))) = aC
	aD = d + x
	*(*int32)(unsafe.Add(a, uint32(am))) = aD
	aE = az + y
	*(*int32)(unsafe.Add(a, uint32(an))) = aE
	aF = q + z
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF
	aG = aA + A
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	aH = ap + 1
	if aH != ak {
		v = v + 64
		w = aC
		x = aD
		y = aE
		z = aF
		A = aG
		ap = aH
		goto e
	}
d:
	m.G0 = k + 320
	aI = 0
	base.MemoryFill(m, h, aI, int32(128))
	r = l3 & 63
	if r == aI {
		goto o
	}
	base.MemoryCopy(m, h, l2+l3&-64, r)
o:
	aJ = h + r
	bq = 128
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bq)
	aK = aJ + 1
	bd = l1 + base.I64_extend_i32_u(l3)
	l = base.I32_wrap_i64(bd)
	n = (55 - l) & 63
	if n == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	base.MemoryFill(m, aK, int32(0), n)
b:
	aL = 65280
	aM = 16711680
	s = base.I32_wrap_i64(int64(uint64(bd) >> 29))
	aN = 24
	aO = 8
	*(*int64)(unsafe.Add(a, uint32(aK+n))) = base.I64_extend_i32_u(l<<27|int32(uint32(l)>>21)&255|int32(uint32(l)>>5)&aL|l<<11&aM)<<32 | base.I64_extend_i32_u(s<<(uint(aN)%32)|int32(uint32(s)>>(uint(aN)%32))|int32(uint32(s)>>(uint(aO)%32))&aL|s<<(uint(aO)%32)&aM)
	aP = int32(uint32(r+n+9) >> 6)
	br = m.G0
	o = br - 320
	m.G0 = o
	if aP == 0 {
		goto p
	}
	aQ = l0 + 16
	bs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = l0 + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = l0 + 4
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = h
	R = bs
	S = bt
	T = bu
	U = bv
	V = bw
	aU = 0
q:
	aV = 0
	base.MemoryFill(m, o, aV, int32(320))
	W = Q
	e = o + -64
	X = aV
r:
	if 15 < uint32(X) {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = 8
	aX = int32(uint32((Y^base.I32_rotr(Y, int32(16)))&-16711936)>>(uint(aW)%32)) ^ base.I32_rotr(Y, aW)
t:
	*(*int32)(unsafe.Add(a, uint32(e+64))) = aX
	aY = 4
	aZ = X + 1
	if aZ != 80 {
		W = W + aY
		e = e + aY
		X = aZ
		goto r
	}
	Z = S
	aa = R
	ab = -40
	ac = T
	ae = o
	af = V
	ag = U
	f = Z
	a0 = aa
	t = ab
	g = ac
	ad = ae
	u = af
	j = ag
u:
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	ah = t + 40
	if uint32(ah) < 20 {
		goto v
	}
	if 19 < uint32(t) {
		goto w
	}
	a2 = (g^j)&f ^ g&j
x:
	if uint32(ah) < 60 {
		goto y
	}
	a3 = -899497514
z:
	ai = a3
	aj = a2
c:
	a4 = base.I32_rotl(j, int32(30))
	a5 = a0 + base.I32_rotl(u, int32(5)) + bB + aj + ai
	a6 = t + 1
	if a6 != 40 {
		Z = g
		aa = f
		ab = a6
		ac = a4
		ae = ad + 4
		af = a5
		ag = u
		f = Z
		a0 = aa
		t = ab
		g = ac
		ad = ae
		u = af
		j = ag
		goto u
	}
	a7 = f + R
	*(*int32)(unsafe.Add(a, uint32(aQ))) = a7
	a8 = g + S
	*(*int32)(unsafe.Add(a, uint32(aR))) = a8
	a9 = a4 + T
	*(*int32)(unsafe.Add(a, uint32(aS))) = a9
	ba = u + U
	*(*int32)(unsafe.Add(a, uint32(aT))) = ba
	bb = a5 + V
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	bc = aU + 1
	if bc != aP {
		Q = Q + 64
		R = a7
		S = a8
		T = a9
		U = ba
		V = bb
		aU = bc
		goto q
	}
p:
	m.G0 = o + 320
	m.G0 = h + 128
	return
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	as = base.I32_rotl(bl^bm^bn^bo, int32(1))
	goto h
k:
	aw = d ^ i ^ c
	if uint32(N) < 40 {
		O = 1859775393
		P = aw
		goto a
	}
	ax = aw
	goto l
j:
	O = 1518500249
	P = (d^c)&i ^ c
	goto a
m:
	ay = -1894007588
	goto n
s:
	bx = *(*int32)(unsafe.Add(a, uint32(e+32)))
	by = *(*int32)(unsafe.Add(a, uint32(e+52)))
	bz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = base.I32_rotl(bx^by^bz^bA, int32(1))
	goto t
w:
	a1 = g ^ j ^ f
	if uint32(ah) < 40 {
		ai = 1859775393
		aj = a1
		goto c
	}
	a2 = a1
	goto x
v:
	ai = 1518500249
	aj = (g^f)&j ^ f
	goto c
y:
	a3 = -1894007588
	goto z
}
func Fn8767(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, c, h, i, j, k, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = 8
	f = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	g = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	c = 16
	h = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = -16711936
	*(*int32)(unsafe.Add(b, uint32(l1))) = int32(uint32((k^base.I32_rotr(k, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(k, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = int32(uint32((j^base.I32_rotr(j, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(j, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = int32(uint32((i^base.I32_rotr(i, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(i, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = int32(uint32((h^base.I32_rotr(h, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(h, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = int32(uint32((g^base.I32_rotr(g, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(g, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = int32(uint32((f^base.I32_rotr(f, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(f, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = int32(uint32((e^base.I32_rotr(e, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(e, a)
	return
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, D, b, o, p, q, r, j, s, t, e, u, E, c, f, v int32
	var d, F, g, G, H, I, k, w, l, x, J, K, y int32
	var z, h, A, n, B, C int64
	i = 0
	D = m.G0
	b = D - 128
	m.G0 = b
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	o = int32(uint32(l0) >> 7)
	p = l0 & 127
	q = base.B2i32(p == i) & base.B2i32(o != i)
	r = o - q
	if r == i {
		goto b
	}
	j = l4
	A = 0
c:
	s = 0
	n = A + 128
	B = n&4294967168 + h
	Fn8830(m, l1, l2, s, s, B, int64(uint64(h&(B^-1))>>63)+z, j)
	a = m.M
	if base.I64_extend_i32_u(r)<<7 != n {
		j = j + 128
		A = n
		goto c
	}
b:
	t = 128
	base.MemoryFill(m, b, int32(0), t)
	if q != 0 {
		goto d
	}
	e = p
e:
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l4+l0-e, e)
f:
	u = 0
	C = h + base.I64_extend_i32_u(l0)
	Fn8830(m, l1, l2, 1, u, C, int64(uint64(h&(C^-1))>>63)+z, b)
	a = m.M
	E = m.G0
	c = E - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = base.I32_wrap_i64(int64(128))
	if f == u {
		goto a
	}
	v = f & 3
	if uint32(f) < 4 {
		w = 0
		goto g
	}
	d = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(F+d))) = uint8(g)
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+d+1))) = uint8(g)
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(H+d+2))) = uint8(g)
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(I+d+3))) = uint8(g)
	k = d + 4
	if f&-4 != k {
		d = k
		goto h
	}
	if v == 0 {
		goto a
	}
	w = k
g:
	l = w
	x = v
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J+l))) = uint8(K)
	y = x + -1
	if y != 0 {
		l = l + 1
		x = y
		goto i
	}
a:
	m.G0 = b + 128
	return
d:
	e = t
	goto e
}
func Fn8863(m *base.Module, l0 int32) {
	a := m.M
	var j, b, c, k, l, d, n, o, p, q, e, h, r, f, s, t int32
	var u, i, g, v int32
	_, _ = s, v
	j = m.G0
	b = j - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 14 <= uint32(k) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17019268
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938287
		q = *(*int32)(unsafe.Add(a, _consts[101]))
		e = 16
		h = b + e
		r = m.G0
		f = r - e
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
		s = Fn9572(m, q, 17033876, h)
		a = m.M
		m.G0 = f + e
		Fn9313(m)
		a = m.M
		Fn9476(m)
		a = m.M
		Fn9169(m, 255)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		Fn9581(m, n)
		a = m.M
		Fn9581(m, c)
		a = m.M
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if 14 <= uint32(o) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
			*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
			t = *(*int32)(unsafe.Add(a, _consts[101]))
			u = m.G0
			i = 16
			g = u - i
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
			v = Fn9572(m, t, 17033876, b)
			a = m.M
			m.G0 = g + i
			Fn9313(m)
			a = m.M
			Fn9476(m)
			a = m.M
			Fn9169(m, 255)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(d)+4))
			Fn9581(m, p)
			a = m.M
			Fn9581(m, d)
			a = m.M
			Fn9581(m, l)
			a = m.M
			Fn9581(m, l0)
			a = m.M
			m.G0 = b + 32
			return
		}
	}
}
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, k, e, l, g, v, w, n, c, x, y, z, j, o, A int32
	var f, B, p, q, r, C, s, d, D, E, h int32
	var F, G, t, u int64
	var H float32
	_, _ = y, E
	i = 0
	if 4294967287 < uint32(l1) {
		h = i
		goto a
	}
	b = l0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if k != 0 {
		b = k
		goto c
	}
	e = l1 + 8
	l = *(*int32)(unsafe.Add(a, uint32(b+592)))
	if uint32(l^-1) < uint32(e) {
		h = i
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b+608)))
	g = l + e
	if uint64(base.I64_extend_i32_u(g)) < uint64(F) {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b+560)))
	H = *(*float32)(unsafe.Add(a, uint32(b+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(G)), H) == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if v == 0 {
		h = i
		goto a
	}
	w = m.G0
	n = 48
	c = w - n
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	y = Fn9489(m, x, 17037889, c)
	a = m.M
	m.G0 = c + n
	return 0
a:
	return h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	o = b + 592
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	f = A + e
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	B = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if uint32(B) < 2 {
		goto d
	}
	p = b + 596
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f) <= uint32(q) {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	r = f
e:
	C = m.G0
	s = 48
	d = C - s
	m.G0 = d
	u = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = r
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(f), base.F32_convert_i64_u(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	D = *(*int32)(unsafe.Add(a, _consts[101]))
	E = Fn9489(m, D, 17037889, d)
	a = m.M
	m.G0 = d + s
d:
	h = j + 8
	goto a
}
func Fn8876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, k, c, l, n, u, o, v, p, e, w, x, y, q, b int32
	var z, A, B, C, f, g, r, h, i, j int32
	var s int64
	_ = A
	d = 0
	if l0 == d {
		j = d
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0+520)))
		if (t+-1)&-3 == 0 {
			j = d
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0+248)))
			if k == 0 {
			} else {
				c = l0
				for {
					l = *(*int32)(unsafe.Add(a, uint32(c+516)))
					if l != 0 {
						c = l
						continue
					}
					break
					break
				}
				n = c + 592
				u = *(*int32)(unsafe.Add(a, uint32(n)))
				o = k + -8
				v = *(*int32)(unsafe.Add(a, uint32(o)))
				p = v + 8
				e = u - p
				*(*int32)(unsafe.Add(a, uint32(n))) = e
				w = *(*int32)(unsafe.Add(a, uint32(c+600)))
				if uint32(w) < 2 {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(c+596)))
					y = m.G0
					q = 48
					b = y - q
					m.G0 = b
					s = *(*int64)(unsafe.Add(a, uint32(c+560)))
					*(*int32)(unsafe.Add(a, uint32(b+40))) = 1665
					*(*int32)(unsafe.Add(a, uint32(b+28))) = x
					*(*int32)(unsafe.Add(a, uint32(b+24))) = e
					*(*int32)(unsafe.Add(a, uint32(b+20))) = p
					*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
					*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(e), base.F32_convert_i64_u(s)))
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
					*(*int32)(unsafe.Add(a, uint32(b))) = c
					z = *(*int32)(unsafe.Add(a, _consts[101]))
					A = Fn9489(m, z, 17037889, b)
					a = m.M
					m.G0 = b + q
				}
				B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
				m.T0[B].(func(*base.Module, int32))(m, o)
				a = m.M
			}
			if l1 != 0 {
				C = Fn9540(m, l1)
				a = m.M
				f = C + 1
				g = Fn8870(m, l0, f, 8923)
				a = m.M
				if g != 0 {
					if f == 0 {
					} else {
						base.MemoryCopy(m, g, l1, f)
					}
					h = 1
					i = g
				} else {
					r = 0
					h = r
					i = r
				}
			} else {
				h = 1
				i = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0+248))) = i
			j = h
		}
	}
	return j
}
func Fn9029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, h, f, i, j, k, l, n, o, p, q, r, b, c, g int32
	d = 4498
	switch l1 + -15 {
	case 0:
		g = 33
		goto c
	default:
	case 5:
		goto d
	case 12:
		b = 37
		c = d
		goto a
	}
	if l1 != 28 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r != 0 {
		goto b
	}
	return 59
c:
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = b
	goto c
b:
	b = -1
	c = 4481
	goto a
d:
	e = l4 + 64
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l4 + 24
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+h, l3, 19544887)
	a = m.M
	if j != 0 {
		b = 35
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+k, l3, 19544895)
	a = m.M
	if n != 0 {
		b = 36
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4+64)))
	p = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+o, l3, 19544904)
	a = m.M
	if q == 0 {
		goto b
	}
	b = 33
	c = 4520
	goto a
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, h, i, f, e, j, k, g, d int32
	var l, n, o, p, q, r int64
	if l2-l1 < 1 {
		goto b
	}
	b = l3 + 8
	c = l1
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[204]))))
	switch i + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r + 1
i:
	d = c + 1
a:
	if 0 < l2-d {
		c = d
		goto c
	}
b:
	return
g:
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = q + 1
	f = 1
	e = c + f
	if f <= l2-e {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = p + 1
	goto i
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o + 1
	d = c + 4
	goto a
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	d = c + 3
	goto a
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l + 1
	d = c + 2
	goto a
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[204]))))
	if k == 10 {
		goto k
	}
	g = e
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = g
	goto a
k:
	g = c + 2
	goto l
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, i, j, g, e, k, l, h, d int32
	var n, o, p, q, r, s int64
	if l2-l1 < 1 {
		goto b
	}
	f = l0 + 72
	b = l3 + 8
	c = l1
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	switch j + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s + 1
i:
	d = c + 1
a:
	if 0 < l2-d {
		c = d
		goto c
	}
b:
	return
g:
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = r + 1
	g = 1
	e = c + g
	if g <= l2-e {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = q + 1
	goto i
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p + 1
	d = c + 4
	goto a
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o + 1
	d = c + 3
	goto a
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	d = c + 2
	goto a
j:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	if l == 10 {
		goto k
	}
	h = e
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = h
	goto a
k:
	h = c + 2
	goto l
}
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2)>>25) & 15
	if 10 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&1284 != 0 {
		goto d
	}
	if f&18 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[66])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn9199(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn9218(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn9284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, f, ae, af, ag, b, z, A, ah, B, C, i, ai, D, j, g int32
	var aj, E, F, k, ak, l, al, am, G, H, n, an, ao, o, I, ap int32
	var J, aq, p, ar, as, q, at, K, L, au, c, av, aw, ax, ay, d int32
	var N, O, az, P, Q, r, aA, R, s, h, aB, S, T, t, aC, u int32
	var aD, aE, U, V, v, aF, aG, w, W, aH, X, aI, x, aJ, aK, y int32
	var aL, Y, Z, aM, e, aN, aa, ab, ac int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ae, af, ai, al, ao, au, aw, ax, aA, aD, aG, aM
	ad = m.G0
	f = ad - 16
	m.G0 = f
	ae = 19949984
	af = 19949988
	ag = m.G0
	b = ag - 16
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch z + -46 {
	case 0:
		goto j
	case 1:
		o = l0
		goto a
	default:
	}
	if z != 0 {
		i = l0
		goto e
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[205]))
	if C != 0 {
		o = C
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[184]))
	aw = 19949976
	ax = 19949980
	ay = m.G0
	d = ay - 16
	m.G0 = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch N + -46 {
	case 0:
		goto l
	case 1:
		w = l1
		goto c
	default:
	}
	if N != 0 {
		r = l1
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, _consts[205]))
	if Q != 0 {
		w = Q
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	e = -1
d:
	m.G0 = d + 16
	if e == -1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[185]))
	aa = Fn9217(m, c, 0, av, e, aN)
	a = m.M
	if aa != 0 {
		goto n
	}
	ab = 0
o:
	ac = ab
p:
	m.G0 = f + 16
	return ac
g:
	*(*int32)(unsafe.Add(a, _consts[66])) = 44
	ac = -1
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, _consts[206]))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = Fn9540(m, J)
	a = m.M
	p = aq + 1
	if uint32(ap) < uint32(p) {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[184]))
	K = J
	L = ar
s:
	au = Fn9536(m, L, K)
	a = m.M
	c = I
	goto b
a:
	I = Fn9296(m, o, f+8, b+12)
	a = m.M
	if I != -1 {
		goto q
	}
	c = -1
	goto b
e:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[207]))
	j = *(*int32)(unsafe.Add(a, _consts[205]))
	g = Fn9540(m, j)
	a = m.M
	aj = Fn9540(m, i)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+g+-1))))
	F = base.B2i32(E != 47)
	k = g + aj + F + 1
	ak = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(k) <= uint32(ak) {
		G = D
		H = j
		goto t
	}
	l = Fn9583(m, D, k)
	a = m.M
	if l == 0 {
		goto k
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = k
	*(*int32)(unsafe.Add(a, _consts[207])) = l
	am = *(*int32)(unsafe.Add(a, _consts[205]))
	G = l
	H = am
t:
	n = Fn9536(m, G, H)
	a = m.M
	if E == 47 {
		goto u
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(n+g))) = uint16(an)
u:
	ao = Fn9536(m, n+g+F, i)
	a = m.M
	o = n
	goto a
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A == 0 {
		goto f
	}
	if A == 47 {
		goto v
	}
	B = 0
w:
	i = l0 + B
	goto e
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ah == 0 {
		goto f
	}
	B = 2
	goto w
r:
	as = *(*int32)(unsafe.Add(a, _consts[184]))
	q = Fn9583(m, as, p)
	a = m.M
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = p
	*(*int32)(unsafe.Add(a, _consts[184])) = q
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = at
	L = q
	goto s
x:
	aH = *(*int32)(unsafe.Add(a, _consts[209]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = Fn9540(m, X)
	a = m.M
	x = aI + 1
	if uint32(aH) < uint32(x) {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[185]))
	Y = X
	Z = aJ
z:
	aM = Fn9536(m, Z, Y)
	a = m.M
	e = W
	goto d
c:
	W = Fn9296(m, w, f+12, d+12)
	a = m.M
	if W != -1 {
		goto x
	}
	e = -1
	goto d
h:
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[207]))
	s = *(*int32)(unsafe.Add(a, _consts[205]))
	h = Fn9540(m, s)
	a = m.M
	aB = Fn9540(m, r)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s+h+-1))))
	T = base.B2i32(S != 47)
	t = h + aB + T + 1
	aC = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(t) <= uint32(aC) {
		U = R
		V = s
		goto A
	}
	u = Fn9583(m, R, t)
	a = m.M
	if u == 0 {
		goto m
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = t
	*(*int32)(unsafe.Add(a, _consts[207])) = u
	aE = *(*int32)(unsafe.Add(a, _consts[205]))
	U = u
	V = aE
A:
	v = Fn9536(m, U, V)
	a = m.M
	if S == 47 {
		goto B
	}
	aF = 47
	*(*uint16)(unsafe.Add(a, uint32(v+h))) = uint16(aF)
B:
	aG = Fn9536(m, v+h+T, r)
	a = m.M
	w = v
	goto c
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O == 0 {
		goto i
	}
	if O == 47 {
		goto C
	}
	P = 0
D:
	r = l1 + P
	goto h
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if az == 0 {
		goto i
	}
	P = 2
	goto D
y:
	aK = *(*int32)(unsafe.Add(a, _consts[185]))
	y = Fn9583(m, aK, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = 48
		e = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = x
	*(*int32)(unsafe.Add(a, _consts[185])) = y
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aL
	Z = y
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[66])) = aa
	ab = -1
	goto o
}
func Fn9285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, f, ae, af, ag, b, z, A, ah, B, C, i, ai, D, j, g int32
	var aj, E, F, k, ak, l, al, am, G, H, n, an, ao, o, I, ap int32
	var J, aq, p, ar, as, q, at, K, L, au, c, av, aw, ax, ay, d int32
	var N, O, az, P, Q, r, aA, R, s, h, aB, S, T, t, aC, u int32
	var aD, aE, U, V, v, aF, aG, w, W, aH, X, aI, x, aJ, aK, y int32
	var aL, Y, Z, aM, e, aN, aa, ab, ac int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ae, af, ai, al, ao, au, aw, ax, aA, aD, aG, aM
	ad = m.G0
	f = ad - 16
	m.G0 = f
	ae = 19949984
	af = 19949988
	ag = m.G0
	b = ag - 16
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch z + -46 {
	case 0:
		goto j
	case 1:
		o = l0
		goto a
	default:
	}
	if z != 0 {
		i = l0
		goto e
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[205]))
	if C != 0 {
		o = C
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[184]))
	aw = 19949976
	ax = 19949980
	ay = m.G0
	d = ay - 16
	m.G0 = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch N + -46 {
	case 0:
		goto l
	case 1:
		w = l1
		goto c
	default:
	}
	if N != 0 {
		r = l1
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, _consts[205]))
	if Q != 0 {
		w = Q
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 48
	e = -1
d:
	m.G0 = d + 16
	if e == -1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[185]))
	aa = Fn9221(m, c, av, e, aN)
	a = m.M
	if aa != 0 {
		goto n
	}
	ab = 0
o:
	ac = ab
p:
	m.G0 = f + 16
	return ac
g:
	*(*int32)(unsafe.Add(a, _consts[66])) = 44
	ac = -1
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, _consts[206]))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = Fn9540(m, J)
	a = m.M
	p = aq + 1
	if uint32(ap) < uint32(p) {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[184]))
	K = J
	L = ar
s:
	au = Fn9536(m, L, K)
	a = m.M
	c = I
	goto b
a:
	I = Fn9296(m, o, f+8, b+12)
	a = m.M
	if I != -1 {
		goto q
	}
	c = -1
	goto b
e:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[207]))
	j = *(*int32)(unsafe.Add(a, _consts[205]))
	g = Fn9540(m, j)
	a = m.M
	aj = Fn9540(m, i)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+g+-1))))
	F = base.B2i32(E != 47)
	k = g + aj + F + 1
	ak = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(k) <= uint32(ak) {
		G = D
		H = j
		goto t
	}
	l = Fn9583(m, D, k)
	a = m.M
	if l == 0 {
		goto k
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = k
	*(*int32)(unsafe.Add(a, _consts[207])) = l
	am = *(*int32)(unsafe.Add(a, _consts[205]))
	G = l
	H = am
t:
	n = Fn9536(m, G, H)
	a = m.M
	if E == 47 {
		goto u
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(n+g))) = uint16(an)
u:
	ao = Fn9536(m, n+g+F, i)
	a = m.M
	o = n
	goto a
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A == 0 {
		goto f
	}
	if A == 47 {
		goto v
	}
	B = 0
w:
	i = l0 + B
	goto e
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ah == 0 {
		goto f
	}
	B = 2
	goto w
r:
	as = *(*int32)(unsafe.Add(a, _consts[184]))
	q = Fn9583(m, as, p)
	a = m.M
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = p
	*(*int32)(unsafe.Add(a, _consts[184])) = q
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = at
	L = q
	goto s
x:
	aH = *(*int32)(unsafe.Add(a, _consts[209]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = Fn9540(m, X)
	a = m.M
	x = aI + 1
	if uint32(aH) < uint32(x) {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[185]))
	Y = X
	Z = aJ
z:
	aM = Fn9536(m, Z, Y)
	a = m.M
	e = W
	goto d
c:
	W = Fn9296(m, w, f+12, d+12)
	a = m.M
	if W != -1 {
		goto x
	}
	e = -1
	goto d
h:
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[207]))
	s = *(*int32)(unsafe.Add(a, _consts[205]))
	h = Fn9540(m, s)
	a = m.M
	aB = Fn9540(m, r)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s+h+-1))))
	T = base.B2i32(S != 47)
	t = h + aB + T + 1
	aC = *(*int32)(unsafe.Add(a, _consts[208]))
	if uint32(t) <= uint32(aC) {
		U = R
		V = s
		goto A
	}
	u = Fn9583(m, R, t)
	a = m.M
	if u == 0 {
		goto m
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[208])) = t
	*(*int32)(unsafe.Add(a, _consts[207])) = u
	aE = *(*int32)(unsafe.Add(a, _consts[205]))
	U = u
	V = aE
A:
	v = Fn9536(m, U, V)
	a = m.M
	if S == 47 {
		goto B
	}
	aF = 47
	*(*uint16)(unsafe.Add(a, uint32(v+h))) = uint16(aF)
B:
	aG = Fn9536(m, v+h+T, r)
	a = m.M
	w = v
	goto c
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O == 0 {
		goto i
	}
	if O == 47 {
		goto C
	}
	P = 0
D:
	r = l1 + P
	goto h
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if az == 0 {
		goto i
	}
	P = 2
	goto D
y:
	aK = *(*int32)(unsafe.Add(a, _consts[185]))
	y = Fn9583(m, aK, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = 48
		e = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[209])) = x
	*(*int32)(unsafe.Add(a, _consts[185])) = y
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aL
	Z = y
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[66])) = aa
	ab = -1
	goto o
}
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, d, e, n, o, f, p, q, g, b, h, i, r, s, j, t int32
	var u, c, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	e = -100
c:
	if l1 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != l2 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l1 == f {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != l2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = e + 2
	if g != 0 {
		e = g
		goto c
	}
	if l1 != 0 {
		goto a
	}
	i = 1
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != l2 {
		goto g
	}
h:
	s = m.G0
	j = s - 16
	m.G0 = j
	if 0|l0&3 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == l2 {
		goto j
	}
i:
	m.G0 = j + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == l2 {
		goto h
	}
g:
	if i != 0 {
		goto b
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == c {
		goto l
	}
	k = c
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if c != c {
		goto k
	}
b:
	m.G0 = d + 16
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == b {
		goto n
	}
	h = b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if b != b {
		goto a
	}
	i = 0
	goto f
n:
	h = b + 1
	goto o
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = c + -1
	goto m
}
func Fn9398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var L, s, f, t, d, u, v, h, w, i, a, x, N, j, O, k int32
	var P, y, l, Q, o, e, z, A, B, C, p, D, E, F, q, G int32
	var H, R, g, I, J, K, r, n, S, T, U, c int32
	if l0 != 14 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L != 0 {
		goto h
	}
	s = 16967237
i:
	return s
g:
	f = l0 >> 16
	t = 65535
	d = l0 & t
	if d != t {
		goto e
	}
	if 5 < f {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1+f<<2)))
	if u != 0 {
		goto j
	}
	v = 16974475
k:
	return v
h:
	s = 16980467
	goto i
e:
	h = 17038680
	switch f + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = h
	case 3:
		goto n
	case 4:
		goto o
	}
a:
	return c
j:
	v = u + 8
	goto k
f:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if S == 0 {
		c = n
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1+f<<2)))
	U = Fn9402(m, n, T)
	b = m.M
	c = U
	goto a
d:
	if d == 0 {
		r = i
		goto p
	}
	a = i
	x = d
q:
	if a&3 == 0 {
		e = a
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if N != 0 {
		goto r
	}
	I = a - a
s:
	J = a + I + 1
	K = x + -1
	if K != 0 {
		a = J
		x = K
		goto q
	}
	r = J
p:
	if f == 1 {
		c = r
		goto a
	}
	n = r
	goto f
o:
	if 3 < uint32(d) {
		c = h
		goto a
	}
	i = 19553984
	goto d
n:
	w = 17038680
	if d == 0 {
		n = w
		goto f
	}
	c = w
	goto a
m:
	if 49 < uint32(d) {
		c = h
		goto a
	}
	i = 19553664
	goto d
l:
	if 1 < uint32(d) {
		c = h
		goto a
	}
	i = 19553654
	goto d
c:
	I = g - a
	goto s
b:
	z = e + -5
	A = e + -4
t:
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto t
	}
	F = C
	q = p
u:
	G = 1
	H = F + G
	R = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if R != 0 {
		F = H
		q = q + G
		goto u
	}
	g = H
	goto c
r:
	j = a + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if O == 0 {
		g = j
		goto c
	}
	k = a + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		g = k
		goto c
	}
	y = 3
	l = a + y
	if l&y == 0 {
		e = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		g = l
		goto c
	}
	o = a + 4
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
	goto b
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, k, v, d, w, l, b, e, n, x, y, f, g, o int32
	var z, h, p, q, r, s, t, u, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto c
	}
	s = 32
	t = 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A | s
	return t
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = l2 - base.B2i32(j != 0)
	if k != 0 {
		goto e
	}
	l = l2
	b = 0
	e = j
f:
	if 1 < uint32(l) {
		h = b
		goto a
	}
	if e == 0 {
		h = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, x, n, e)
	a = m.M
	if f < 1 {
		p = b
		q = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + f
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + o
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(z)
	h = b + o
a:
	return h
b:
	if q != 0 {
		goto g
	}
	r = 16
h:
	s = r
	t = p
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, v, l1, k)
	a = m.M
	if !(1 <= d) {
		p = 0
		q = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - d
	b = d
	e = w
	goto f
g:
	r = 32
	goto h
}
func Fn9494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, Q, R, S, T, n, b, o, w, x, h, y, z, c, A, p int32
	var B, C, i, D, j, q, g, E, k, F, G, d, H, r, s, l int32
	var U, V, t, u, e, I, J, W, K, L, v, f, N, O int32
	_ = T
	P = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if 0 <= P {
		goto e
	}
	q = 1
f:
	g = l2 * l1
	E = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = E + -1 | E
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != F {
		goto g
	}
	H = l0
	r = g
h:
	if r == 0 {
		goto b
	}
	s = H
	l = r
i:
	U = Fn9477(m, l3)
	a = m.M
	if U != 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	t = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l3, s, l)
	a = m.M
	if t != 0 {
		goto k
	}
j:
	if q != 0 {
		goto c
	}
	u = l3 + 68
l:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == e {
		goto m
	}
	I = e
n:
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	if e != e {
		goto l
	}
	if e&1073741824 == 0 {
		goto c
	}
	J = 1
	Fn9345(m, u, J, J)
	a = m.M
c:
	W = base.I32_div_u_s(g-l, l1)
	return W
e:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[210]))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if R == 19951440 {
		goto o
	}
	T = Fn9334(m, 19951440)
	a = m.M
o:
	n = *(*int32)(unsafe.Add(a, _consts[211]))
	if S&-1073741825 == n {
		j = Q
		goto a
	}
	b = l3 + 68
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto p
	}
	w = n
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = 1
	if o == 0 {
		j = x
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	y = n | 1073741824
	if h != 0 {
		goto r
	}
	z = y
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if h == 0 {
		j = x
		goto a
	}
	c = h
t:
	if c&1073741824 != 0 {
		C = c
		goto u
	}
	A = c | 1073741824
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == c {
		goto v
	}
	B = p
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if p != c {
		goto x
	}
	C = A
u:
	Fn9346(m, b, C, 1)
	a = m.M
x:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto y
	}
	D = y
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if i != 0 {
		c = i
		goto t
	}
	j = 1
a:
	q = base.B2i32(j == 0)
	goto f
p:
	w = o
	goto q
r:
	z = h
	goto s
v:
	B = A
	goto w
y:
	D = i
	goto z
g:
	G = F - k
	if uint32(G) < uint32(g) {
		goto A
	}
	d = g
B:
	if d == 0 {
		goto C
	}
	base.MemoryCopy(m, l0, k, d)
C:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = k + d
	H = l0 + d
	r = g - d
	goto h
A:
	d = G
	goto B
b:
	if l1 != 0 {
		goto D
	}
	L = 0
E:
	if q != 0 {
		goto d
	}
	v = l3 + 68
F:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == f {
		goto G
	}
	N = f
H:
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if f != f {
		goto F
	}
	if f&1073741824 == 0 {
		goto d
	}
	O = 1
	Fn9345(m, v, O, O)
	a = m.M
d:
	return L
k:
	K = l - t
	if K != 0 {
		s = s + t
		l = K
		goto i
	}
	goto b
m:
	I = 0
	goto n
D:
	L = l2
	goto E
G:
	N = 0
	goto H
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var a, b, c, e, f, g, h, i, d int32
	a = 0
	if l2 == a {
		d = a
		goto a
	}
	b = l0
	c = l1
	e = l2
b:
	f = int32(*(*uint8)(unsafe.Add(j, uint32(b))))
	g = int32(*(*uint8)(unsafe.Add(j, uint32(c))))
	if f != g {
		goto c
	}
	h = 1
	i = e + -1
	if i != 0 {
		b = b + h
		c = c + h
		e = i
		goto b
	}
	d = a
a:
	return d
c:
	d = f - g
	goto a
}
