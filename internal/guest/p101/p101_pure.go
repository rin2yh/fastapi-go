//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p100"
	"unsafe"
)

func Fn234(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, e, g, s, t, O, u, v, w, x, P, h, Q, i, R int32
	var S, T, U, y, V, W, j, z, X, Y, Z, k, aa, A, ab, B int32
	var C, l, D, n, ac, o, E, p, F, G, f, H, ad, ae, af, ag int32
	var ah, ai, aj, b, d, ak, I, al, J, am, K, an, L, c, N, ao int32
	q = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
	if r == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != R {
		goto f
	}
	S = Fn63(m, l0)
	a = m.M
	if -1 < S {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	c = 0
a:
	N = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, P, 16916446)
	a = m.M
	goto e
i:
	g = m.G0
	s = *(*int32)(unsafe.Add(a, uint32(e+788)))
	t = 8192
	if uint32(s+t) < uint32(g) {
		x = 0
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if O != 0 {
		v = 1
		w = s
		goto l
	}
	Fn3721(m, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e+788)))
	v = base.B2i32(uint32(g) <= uint32(u+t))
	w = u
l:
	x = v & base.B2i32(uint32(w+-16384) <= uint32(g))
k:
	m.G0 = g
	if x == 0 {
		goto e
	}
	goto d
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(U+i<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(y+16)))
	W = *(*int32)(unsafe.Add(a, uint32(y+12)))
	j = Fn235(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != X {
		k = z
		goto m
	}
	Y = Fn63(m, l0)
	a = m.M
	if Y < 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab != 35 {
		B = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	B = A
o:
	C = B
p:
	if C == 0 {
		goto b
	}
	l = Fn232(m, l0)
	a = m.M
	if l == 0 {
		goto b
	}
	D = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n+-1 < D {
		f = D
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = n<<2 + ac + -4
	E = n
q:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(F+-4) < 3 {
		goto r
	}
	if F != 0 {
		f = p
		goto h
	}
r:
	G = E + -1
	if 0 < G {
		o = o + -4
		E = G
		goto q
	}
	f = p
h:
	if f == 0 {
		c = h
		goto a
	}
	H = 20
	ad = *(*int32)(unsafe.Add(a, uint32(f+H)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if j != 0 {
		goto s
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ah, 16876255)
	a = m.M
	d = ag
c:
	if d == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak == 0 {
		c = d
		goto a
	}
t:
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if J == I {
		K = I
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = am
u:
	if K == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		c = h
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		c = h
		goto a
	}
	L = Fn235(m, l0)
	a = m.M
	if L != 0 {
		c = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto p
s:
	if l == 0 {
		ai = 0
		aj = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, aj, 16876219)
		a = m.M
		d = ai
		goto c
	}
	b = Fn4697(m, af, 36)
	a = m.M
	if b == 0 {
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ae
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	d = b
	goto c
}
func Fn275(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, f, q, r, Z, s, t, u, v, aa, ab, w, x, y int32
	var z, ac, ad, ae, d, af, A, ag, ah, j, ai, B, aj, ak, al, am int32
	var C, g, an, D, k, E, ao, ap, aq, l, ar, as, at, au, F, b int32
	var G, av, H, n, aw, e, h, I, J, ax, K, L, N, O, ay, az int32
	var P, aA, Q, aB, R, S, aC, T, U, aD, V, aE, W, aF, i, aG int32
	var X, Y int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto l
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		i = 0
		goto b
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto m
	}
	ac = Fn4804(m)
	a = m.M
	ad = Fn3720(m, ac, 1)
	a = m.M
	if ad == 0 {
		goto n
	}
m:
	Fn94(m, l0)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != af {
		j = 0
		goto o
	}
	A = 0
	ag = Fn63(m, l0)
	a = m.M
	if ag < A {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	j = ah
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+d<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(B+12)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if al == 0 {
		C = j
		goto q
	}
	if j != 0 {
		goto d
	}
	Fn256(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	C = am
q:
	g = 0
	if C != 0 {
		b = g
		goto a
	}
	an = Fn69(m, l0, 16)
	a = m.M
	if an == 0 {
		goto g
	}
	D = Fn164(m, l0)
	a = m.M
	if D == 0 {
		goto g
	}
	k = Fn75(m, l0)
	a = m.M
	if k == 0 {
		b = g
		goto a
	}
	E = 20
	ao = *(*int32)(unsafe.Add(a, uint32(k+E)))
	ap = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	l = Fn3508(m, D, 1, ak, aj, ao, ap, aq)
	a = m.M
	if l == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		b = l
		goto a
	}
r:
	as = Fn4116(m)
	a = m.M
	if as == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	b = 0
a:
	G = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av + -1
	if b != 0 {
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	H = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		X = 0
		Y = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = n + 1
	if n == 4000 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto s
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aa, 16916446)
	a = m.M
	goto f
l:
	f = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = 8192
	if uint32(q+r) < uint32(f) {
		v = 0
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if Z != 0 {
		t = 1
		u = q
		goto u
	}
	Fn3721(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c+788)))
	t = base.B2i32(uint32(f) <= uint32(s+r))
	u = s
u:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(f))
t:
	m.G0 = f
	if v == 0 {
		goto f
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = Y + -1
	return X
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	X = i
	Y = aG
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = A
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	at = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if at == 0 {
		b = g
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if au != 0 {
		b = g
		goto a
	}
	F = Fn257(m, l0)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto d
j:
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		goto c
	}
	P = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = Fn208(m, l0)
	a = m.M
	if Q != 0 {
		T = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		goto c
	}
	R = Fn164(m, l0)
	a = m.M
	if R == 0 {
		goto c
	}
	S = 0
	aC = Fn67(m, S, 6, l0, 53)
	a = m.M
	if aC == S {
		goto c
	}
	T = R
v:
	U = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + -1
	V = 0
	aE = Fn67(m, V, 6, l0, 22)
	a = m.M
	if aE == V {
		goto k
	}
	i = T
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ay, 16916446)
	a = m.M
	goto j
s:
	h = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(e+788)))
	J = 8192
	if uint32(I+J) < uint32(h) {
		O = 0
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ax != 0 {
		L = 1
		N = I
		goto x
	}
	Fn3721(m, e)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e+788)))
	L = base.B2i32(uint32(h) <= uint32(K+J))
	N = K
x:
	O = L & base.B2i32(uint32(N+-16384) <= uint32(h))
w:
	m.G0 = h
	if O == 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	i = 0
	goto b
c:
	W = l0 + 88
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + -1
	goto k
}
func Fn459(m *base.Module) int32 {
	b := m.M
	var a, f, g, d, e int32
	var c int64
	_ = g
	a = Fn2362(m, 1, 12376)
	b = m.M
	if a != 0 {
		c = 0
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
		*(*int64)(unsafe.Add(b, uint32(a))) = c
		d = 0
		*(*int32)(unsafe.Add(b, uint32(a+2736))) = d
		*(*int64)(unsafe.Add(b, uint32(a+32))) = 10
		*(*int64)(unsafe.Add(b, uint32(a+452))) = c
		e = 1
		*(*int32)(unsafe.Add(b, uint32(a+448))) = e
		*(*int32)(unsafe.Add(b, uint32(a+48))) = d
		*(*int64)(unsafe.Add(b, uint32(a+40))) = 8
		*(*int64)(unsafe.Add(b, uint32(a+460))) = c
		*(*int32)(unsafe.Add(b, uint32(a+2292))) = d
		*(*int32)(unsafe.Add(b, uint32(a+480))) = d
		*(*int64)(unsafe.Add(b, uint32(a+472))) = -1
		*(*int32)(unsafe.Add(b, uint32(a+2748))) = d
		*(*int64)(unsafe.Add(b, uint32(a+2284))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2740))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2700))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2692))) = c
		*(*int32)(unsafe.Add(b, uint32(a+2732))) = d
		*(*int64)(unsafe.Add(b, uint32(a+2724))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2716))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[3]))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[4]))) = d
		*(*int32)(unsafe.Add(b, uint32(a+2752))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[5]))) = d
		*(*int64)(unsafe.Add(b, uint32(a+2812))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2804))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2796))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2788))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2780))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2772))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2764))) = c
		*(*int64)(unsafe.Add(b, uint32(a+2756))) = c
		return a
	}
	f = *(*int32)(unsafe.Add(b, _consts[0]))
	g = Fn1131(m, f)
	b = m.M
	return a
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, p, ae, af, q, ag, r, z, ah, ai, aj, ak, al, am, A int32
	var i, B, an, e, C, D, ao, ap, s, aq, E, ar, as, at, F, j int32
	var G, au, f, H, I, av, aw, t, ax, J, ay, az, aA, aB, aC, b int32
	var K, k, aD, L, aE, N, O, g, c, aF, P, aG, l, aH, n, aI int32
	var Q, o, aJ, u, d, R, S, T, U, v, V, W, X, w, Y, Z int32
	var aK, h, aa, x, y, aL, aM, ab int32
	_, _, _, _, _, _, _ = ac, ag, ah, ai, aD, aF, aM
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if ad == p {
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4115(m, af, 16921657)
		a = m.M
		return ae
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, q)
	a = m.M
	ag = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if r != 0 {
		goto k
	}
	z = 1
l:
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(z)
	if r != 0 {
		ah = Fn4594(m, 20516968, -1, 1)
		a = m.M
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = p
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	if aj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 48
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < ak {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = al
e:
	if -1 < i {
		B = i
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8
	B = -1
o:
	an = m.G0
	e = an - 32
	m.G0 = e
	C = Fn12345(m, B, e+8)
	a = m.M
	if C != 0 {
		s = C
		goto c
	}
	D = 59
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao != 2 {
		s = D
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ap&36 != 0 {
		s = D
		goto c
	}
	E = 1
p:
	m.G0 = e + 32
	if E == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if -1 < ar {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	j = as
g:
	if -1 < j {
		G = j
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 8
	G = -1
r:
	au = m.G0
	f = au - 32
	m.G0 = f
	H = Fn12345(m, G, f+8)
	a = m.M
	if H != 0 {
		t = H
		goto d
	}
	I = 59
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if av != 2 {
		t = I
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aw&36 != 0 {
		t = I
		goto d
	}
	J = 1
s:
	m.G0 = f + 32
	if J == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p+8)))
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	if ay == az {
		goto t
	}
f:
	aA = Fn497(m, l0, l1, l2)
	a = m.M
	b = aA
u:
	K = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aD = base.B2i32(k == 1)
	if k == 1 {
		goto v
	}
	L = k
w:
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(L)
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = aE
	if k == 1 {
		goto h
	}
	N = 20516968
	O = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if O&1 == 0 {
		goto i
	}
	g = O
x:
	if g&2 == 0 {
		goto y
	}
	Fn4673(m, N, 1904, N)
	a = m.M
h:
	if q != 0 {
		goto z
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = r
	goto l
t:
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = aC
	goto u
n:
	am = Fn12613(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am == 0 {
		i = A
		goto e
	}
	Fn12614(m, l0)
	a = m.M
	i = A
	goto e
c:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = s
	E = aq
	goto p
q:
	at = Fn12613(m, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if at == 0 {
		j = F
		goto g
	}
	Fn12614(m, l1)
	a = m.M
	j = F
	goto g
d:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = t
	J = ax
	goto s
v:
	L = K
	goto w
i:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto i
y:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	aF = base.B2i32(c == g&255)
	if c == g&255 {
		goto B
	}
	P = c
C:
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(P)
	if c == g&255 {
		goto h
	}
	if c&1 != 0 {
		g = c
		goto x
	}
	goto A
B:
	P = 0
	goto C
D:
	if b == 0 {
		ab = K
		goto E
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG != 0 {
		goto F
	}
	aa = b - b
G:
	x = aa + 1
	y = Fn2361(m, x)
	a = m.M
	if y == 0 {
		goto H
	}
	if x == 0 {
		goto j
	}
	base.MemoryCopy(m, y, b, x)
j:
	Fn2360(m, b)
	a = m.M
	ab = y
E:
	return ab
z:
	Fn4780(m, q)
	a = m.M
	goto D
H:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn1131(m, aL)
	a = m.M
	goto j
b:
	aa = h - b
	goto G
a:
	R = d + -5
	S = d + -4
I:
	T = 4
	U = R + T
	v = S + T
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = v
		goto I
	}
	X = U
	w = v
J:
	Y = 1
	Z = X + Y
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aK != 0 {
		X = Z
		w = w + Y
		goto J
	}
	h = Z
	goto b
F:
	l = b + 1
	if l&3 == 0 {
		d = l
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aH == 0 {
		h = l
		goto b
	}
	n = b + 2
	if n&3 == 0 {
		d = n
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aI == 0 {
		h = n
		goto b
	}
	Q = 3
	o = b + Q
	if o&Q == 0 {
		d = o
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ == 0 {
		h = o
		goto b
	}
	u = b + 4
	if u&3 != 0 {
		h = u
		goto b
	}
	d = u
	goto a
}
func Fn511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, k, l, G, H, I, e, n, o, i, p, q, J, r int32
	var s, t, K, u, L, h, c, v, N, j, w, x, O, P, Q, R int32
	var y, S, T, U, f, z, A, g, V, B, W, C, X, D, Y, Z int32
	var aa, ab, ac, ad, ae, af, d int32
	_, _, _ = U, ac, af
	E = m.G0
	b = E - 32
	m.G0 = b
	if l0 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
h:
	F = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if G != 0 {
		d = -1
		goto a
	}
j:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	e = Fn3051(m, 16921545)
	a = m.M
	if e == H {
		goto b
	}
	Fn4106(m, k, I, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = b + 32
	return d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if p == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q != 0 {
		J = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
		a = m.M
		d = J
		goto a
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(i+52)))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if t == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	L = m.G0
	h = L - 16
	m.G0 = h
	c = Fn506(m, l1)
	a = m.M
	if c != 0 {
		goto l
	}
	g = -1
d:
	m.G0 = h + 16
	if g == -1 {
		goto m
	}
	V = Fn512(m, l0, g)
	a = m.M
	d = V
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	af = Fn4102(m, ae, 16880804, b)
	a = m.M
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(r+20)))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = Fn4102(m, ab, 17045052, b+16)
	a = m.M
	goto b
m:
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if C == B {
		D = B
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = X
n:
	if D != 0 {
		d = -1
		goto a
	}
	Y = Fn512(m, l0, -1)
	a = m.M
	d = Y
	goto a
l:
	v = Fn1655(m, c)
	a = m.M
	if v != -1 {
		f = v
		goto g
	}
	N = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if w == N {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = Fn4117(m, x, P)
	a = m.M
	if Q == O {
		goto c
	}
	Fn4108(m, j)
	a = m.M
	if u != 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if R&3 == 2 {
		goto p
	}
	y = 2147483647
q:
	f = y
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = f
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = f
		goto d
	}
	Fn2143(m, c)
	a = m.M
	g = f
	goto d
c:
	f = -1
	goto g
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	U = Fn4107(m, j, u, 16872193, h)
	a = m.M
	goto c
p:
	y = -2147483648
	goto q
}
func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, e, f, g, h, i, j, u, d, k, l, n, o, p int32
	var v, q, w, r, x, y, z, A, B, C, c int32
	_ = C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+76)))
	if f == 0 {
		goto a
	}
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if g != 20200580 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = i
	if i != 0 {
		goto a
	}
	Fn2143(m, 20200580)
	a = m.M
a:
	j = Fn523(m, l0, l1, 0)
	a = m.M
	if j != 20200580 {
		c = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(u+52)))
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = l
	if l != 0 {
		goto c
	}
	Fn2143(m, 20200580)
	a = m.M
c:
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if n != 0 {
		p = n
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto d
	}
	p = o
e:
	v = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = v
b:
	m.G0 = b + 16
	return c
d:
	q = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	r = 12
	x = *(*int32)(unsafe.Add(a, uint32(w+r)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	z = *(*int32)(unsafe.Add(a, uint32(y+r)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17000451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	C = Fn4102(m, B, 17046922, b)
	a = m.M
	c = A
	goto b
}
func Fn566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, o, p, q, J, r, K, e, s, t, u, v, k, w, L int32
	var N, O, P, h, i, Q, R, f, S, x, j, y, z, c, T, A int32
	var B, l, n, C, b, D, E, F, G, H, U, V, W, X, Y, d int32
	_, _, _ = S, T, Y
	I = m.G0
	g = I - 16
	m.G0 = g
	if l0 != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q == o {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if J != 0 {
		d = o
		goto b
	}
g:
	r = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	e = Fn3051(m, 16921545)
	a = m.M
	if e == r {
		goto d
	}
	Fn4106(m, p, K, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	d = r
b:
	m.G0 = g + 16
	return d
f:
	u = l0 + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if k == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if w == 0 {
		goto h
	}
	L = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	d = L
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	Y = Fn4102(m, X, 16951450, g)
	a = m.M
	d = W
	goto b
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if N&32 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if O == 0 {
		goto a
	}
	if 1029 < uint32(l1+5) {
		goto i
	}
	b = l1<<4 + 20253584
c:
	if b == 0 {
		d = 0
		goto b
	}
	D = Fn523(m, l0, b, 8)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	if D != 20200580 {
		d = D
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = H
	if H != 0 {
		goto a
	}
	Fn2143(m, 20200580)
	a = m.M
	goto a
i:
	if 2147483646 < uint32(l1+1073741823) {
		goto j
	}
	P = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	if i == P {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = R + -1
	Fn2196(m, i)
	a = m.M
	j = i
l:
	y = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = l1 ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(j+z))) = int32(uint32(l1)>>30)&2 | z
	b = j
	goto c
j:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto m
	}
	T = Fn4136(m)
	a = m.M
	b = 0
	goto c
k:
	f = Fn2371(m, 16)
	a = m.M
	if f == 0 {
		S = Fn4136(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = x + 1
n:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	j = f
	goto l
m:
	A = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = B + 1
o:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(l1)>>30)&2 | 16
	l = c + 12
	n = l1 ^ A - A
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	C = int32(uint32(n) >> 30)
	if C != 0 {
		l = l + 4
		n = C
		goto p
	}
	b = c
	goto c
}
func Fn573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, U, V, W, f, s, t, u, v, g, X, w, x, y int32
	var Y, Z, aa, z, ab, ac, h, A, B, j, C, k, l, ad, ae, D int32
	var d, E, F, G, H, n, I, af, J, ag, b, K, ah, i, L, N int32
	var o, O, P, Q, R, c, S, T, e int32
	if l0 != 0 {
		goto f
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if U != 0 {
		e = p
		goto a
	}
g:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	f = Fn3051(m, 16921545)
	a = m.M
	if f == V {
		goto c
	}
	Fn4106(m, q, W, f)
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
	Fn2143(m, f)
	a = m.M
c:
	return 0
a:
	return e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u == 20188816 {
		goto h
	}
	if u != 20217248 {
		goto i
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	return l0
i:
	g = Fn570(m, l0)
	a = m.M
	if g != 0 {
		goto j
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	y = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if y != 0 {
		goto k
	}
	Y = Fn4117(m, 0, x)
	a = m.M
	z = Y
l:
	if z == 0 {
		e = X
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[14]))
	h = Fn3051(m, l1)
	a = m.M
	if h == ab {
		goto d
	}
	Fn4106(m, w, ac, h)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	return 0
j:
	j = 0
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	if l == C {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = ae + -1
	Fn2196(m, l)
	a = m.M
	d = l
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	I = d + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j
	*(*int32)(unsafe.Add(a, uint32(d+8))) = j
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	b = d
o:
	if b == 0 {
		c = j
		goto b
	}
	K = 0
	ah = Fn1575(m, b, g)
	a = m.M
	if ah < K {
		goto p
	}
	i = 20199788
q:
	if i != 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = j
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = 0
	if N == o {
		Q = o
		R = b
		goto e
	}
	c = o
b:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		e = c
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		e = c
		goto a
	}
	Fn2143(m, g)
	a = m.M
	e = c
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aa = Fn4117(m, Z, x)
	a = m.M
	z = aa
	goto l
s:
	b = C
	goto o
m:
	D = Fn4219(m, 20188816)
	a = m.M
	if D == 0 {
		goto s
	}
	d = D
	goto n
e:
	Fn2143(m, R)
	a = m.M
	c = Q
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O <= 1073741823 {
		goto t
	}
	c = b
	goto b
p:
	i = K
	goto q
t:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		c = b
		goto b
	}
	Q = b
	R = i
	goto e
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, f, i, r, F, G, j, H, I, J, g, e, k, s, t, l int32
	var n, u, v, w, x, y, c, z, K, b, h, L, o, A, N, O int32
	var P, B, C, p, D, Q, R, d, q int32
	_, _, _, _ = N, O, Q, R
	E = m.G0
	f = E - 16
	m.G0 = f
	i = l3 & 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if F&8 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+28)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	if j != 0 {
		goto g
	}
f:
	H = Fn849(m, l0, l1, l2, i, l4)
	a = m.M
	q = H
c:
	m.G0 = f + 16
	return q
g:
	if l4 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if I != 0 {
		goto i
	}
h:
	J = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2, l3, 0)
	a = m.M
	c = J
b:
	z = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if c != 0 {
		goto j
	}
	if h == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L != 0 {
		d = 0
		goto a
	}
k:
	o = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	N = Fn4107(m, l0, A, 16879879, b+16)
	a = m.M
	d = o
a:
	m.G0 = b + 64
	q = d
	goto c
m:
	q = 0
	goto c
i:
	g = Fn851(m, l0, l2, i, l4, f+12)
	a = m.M
	if g == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, g, l3|-2147483648, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if s < 1 {
		goto n
	}
	t = s
	l = g + i<<2
o:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	if v != 0 {
		goto d
	}
	Fn2143(m, n)
	a = m.M
d:
	w = t + -1
	if w != 0 {
		t = w
		l = l + 4
		goto o
	}
n:
	Fn2364(m, g+-4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		c = k
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		c = k
		goto b
	}
	Fn2143(m, e)
	a = m.M
	c = k
	goto b
j:
	if h == 0 {
		d = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if P == 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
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
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	if l1 == p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	Q = Fn4132(m, l0, D, 16797469, b+48)
	a = m.M
	d = p
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	O = Fn4107(m, l0, A, 16879833, b)
	a = m.M
	d = o
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	R = Fn4132(m, l0, D, 16797426, b+32)
	a = m.M
	d = p
	goto a
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, d, c, e, f, l, n, o, g, p, A, q, h, i, r int32
	var B, j, C, D, s, E, t, F, G, H, I, u, v, J, K, w int32
	var L, k, N, O, x, P, Q, R, y int32
	_, _ = I, R
	z = m.G0
	b = z - 32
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
	r = 0
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == r {
		s = r
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	s = D << 3 >> 31 & j
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+t)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	I = Fn4102(m, B, 16801503, b+16)
	a = m.M
h:
	y = -1
i:
	m.G0 = b + 32
	return y
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if v == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+16)))
	K = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, J)
	a = m.M
	y = K
	goto i
a:
	i = h
	goto c
d:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto a
	}
	g = e + 16
	p = o
k:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == c {
		goto l
	}
	q = p + -1
	if q == 0 {
		h = n
		goto a
	}
	g = g + 4
	p = q
	goto k
m:
	h = base.B2i32(c == 20218840)
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto e
	}
	goto m
l:
	i = 1
	goto c
j:
	w = 0
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == w {
		x = w
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	x = O << 3 >> 31 & k
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	R = Fn4102(m, L, 16928207, b)
	a = m.M
	goto h
}
func Fn1045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, j, k, b, l, h, x, g, n, o, p, q, y, r, c int32
	var z, i, A, B, s, t, f, u, v, C, e int32
	_, _ = A, B
	w = m.G0
	d = w - 32
	m.G0 = d
	if l1 == 0 {
		goto f
	}
	if l1 != 20199788 {
		goto g
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	e = l0
a:
	m.G0 = d + 32
	return e
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if x&2 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(h+440)))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		r = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	c = g
j:
	z = 0
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if b == z {
		goto e
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	A = Fn4102(m, i, 16866372, d)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	f = 0
	if c == f {
		e = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		e = f
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		e = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	e = f
	goto a
h:
	C = Fn861(m, k, l1)
	a = m.M
	e = C
	goto a
d:
	c = r
	goto j
i:
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = Fn12691(m, o, 46)
	a = m.M
	if p != 0 {
		goto l
	}
	q = o
m:
	y = Fn3051(m, q)
	a = m.M
	r = y
	goto d
l:
	q = p + 1
	goto m
e:
	if c == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	B = Fn4102(m, i, 16866336, d+16)
	a = m.M
o:
	if b == 0 {
		goto b
	}
	goto k
n:
	Fn4115(m, i, 16866313)
	a = m.M
	goto o
}
func Fn1122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, e, g, h, q, r, s, i, t, D, u, j, k, E int32
	var F, c, G, H, I, J, K, L, l, v, w, x, y, n, z, A int32
	var N, o, p, B, d int32
	_, _, _ = F, H, L
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto e
	}
	h = f
f:
	if h != e {
		goto g
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16864984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	F = Fn4102(m, E, 16978123, b+32)
	a = m.M
	d = -1
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16801820
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	H = Fn4102(m, G, 16797031, b)
	a = m.M
	d = -1
	goto a
b:
	k = j
	goto d
e:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if s < 1 {
		j = r
		goto b
	}
	i = g + 16
	t = s
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == e {
		goto j
	}
	u = t + -1
	if u == 0 {
		j = r
		goto b
	}
	i = i + 4
	t = u
	goto i
k:
	j = base.B2i32(e == 20218840)
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if q != 0 {
		h = q
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16843001
		K = *(*int32)(unsafe.Add(a, _consts[14]))
		L = Fn4102(m, K, 16860277, b+16)
		a = m.M
		d = -1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		w = l
		goto l
	}
	v = l + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
l:
	if l1 == 0 {
		o = w
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = 1
	if y < x {
		goto n
	}
	n = y
o:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n < z {
		goto p
	}
	A = z
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	o = N
m:
	p = 0
	if 1073741823 < o {
		d = p
		goto a
	}
	B = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		d = p
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = p
	goto a
n:
	n = x
	goto o
p:
	A = n
	goto q
}
func Fn1178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, w, x, i, j, k, y, l, n, f, o, p, z, A, B int32
	var q, C, D, d, g, E, r, b, h, s, t, u, e int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l1 != 0 {
		goto g
	}
	i = 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if i == 0 {
		goto i
	}
	if k <= -1 {
		goto d
	}
	d = 1
a:
	g = 0
	E = Fn1108(m, l0, d, l1, g, c+8)
	a = m.M
	if E < g {
		e = g
		goto b
	}
	r = 20199788
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != 0 {
		goto j
	}
	h = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
l:
	if b == 0 {
		e = r
		goto b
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
	Fn2143(m, b)
	a = m.M
e:
	e = b
b:
	m.G0 = c + 16
	return e
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+64)))
	i = base.B2i32(x != 0)
	goto h
f:
	if j != 20217248 {
		goto c
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n < 1 {
		d = l
		goto a
	}
	f = l1 + 16
	o = n
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(p+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if -1 < A {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if B&64 == 0 {
		goto c
	}
	q = o + -1
	if q == 0 {
		d = l
		goto a
	}
	f = f + 4
	o = q
	goto m
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if y&64 == 0 {
		goto f
	}
	d = 0
	goto a
i:
	if -1 < k {
		goto f
	}
	goto d
c:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, D, 17026044)
	a = m.M
	e = C
	goto b
j:
	h = b
	goto k
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, k, d, l, n, o, p, B, e, C, D, E, F, G, H int32
	var q, f, i, r, s, t, g, h, u, j, v, w, x, y, z, c int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	p = 20310604
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	B = m.G0
	e = B - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, _consts[25]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&4 == 0 {
		goto c
	}
	if l2 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if F&536870912 == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	H = Fn4234(m, 20310620, G, l2, 0, 16864859, 20172140, e+12)
	a = m.M
	q = H
i:
	m.G0 = e + 16
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	if q != 0 {
		goto j
	}
	if 1073741823 < f {
		c = -1
		goto a
	}
	i = -1
	r = f + i
	*(*int32)(unsafe.Add(a, _consts[27])) = r
	if r == 0 {
		y = p
		z = i
		goto d
	}
	c = i
a:
	m.G0 = b + 16
	return c
c:
	Fn4146(m, 16962332, 1435)
	a = m.M
	q = 0
	goto i
d:
	Fn2143(m, y)
	a = m.M
	c = z
	goto a
j:
	if 1073741823 < f {
		goto e
	}
	s = f + -1
	*(*int32)(unsafe.Add(a, _consts[27])) = s
	if s != 0 {
		goto e
	}
	Fn2143(m, p)
	a = m.M
e:
	t = l0 + 36
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	j = 0
	if g == j {
		c = j
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		c = j
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	x = 0
	if w != 0 {
		c = x
		goto a
	}
	y = g
	z = x
	goto d
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, Q, R, r, S, s, t, T, o, u, j, v, w, d int32
	var x, y, k, U, V, z, W, X, p, A, l, B, C, e, D, E int32
	var F, Y, Z, aa, f, G, H, n, q, ab, ac, ad, I, ae, af, g int32
	var J, K, L, ag, ah, ai, h, N, O, aj, ak, c int32
	P = m.G0
	b = P - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&32 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	r = 0
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	s = 16
	t = b + s
	T = m.G0
	o = T - s
	m.G0 = o
	u = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	if j == r {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	d = Fn3063(m, 16982713, t)
	a = m.M
	if d == 0 {
		goto c
	}
	Fn4106(m, l0, S, d)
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
	Fn2143(m, d)
	a = m.M
c:
	m.G0 = o + 16
	c = -1
a:
	m.G0 = b + 32
	return c
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if k == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&32 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	z = 0
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	X = m.G0
	p = X - 16
	m.G0 = p
	A = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	if l == z {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto d
	}
	Fn2143(m, l)
	a = m.M
d:
	e = Fn3063(m, 16982689, b)
	a = m.M
	if e == 0 {
		goto e
	}
	Fn4106(m, l0, W, e)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	m.G0 = p + 16
	c = -1
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if F == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if Y < 1 {
		goto l
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	f = Fn3051(m, 16949165)
	a = m.M
	if f == Z {
		goto f
	}
	Fn4106(m, l0, aa, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, f)
	a = m.M
f:
	c = -1
	goto a
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if n == 0 {
		goto m
	}
	if n == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if q == 20194384 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if ab&536870912 != 0 {
		goto g
	}
	ac = Fn2626(m, q, 20194384)
	a = m.M
	if ac != 0 {
		goto g
	}
o:
	Fn4146(m, 16961811, 4611)
	a = m.M
	I = -1
p:
	if I < 1 {
		goto m
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	g = Fn3051(m, 16949157)
	a = m.M
	if g == ae {
		goto h
	}
	Fn4106(m, l0, af, g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto h
	}
	Fn2143(m, g)
	a = m.M
h:
	c = -1
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if L == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ag < 1 {
		goto n
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn3051(m, 16949458)
	a = m.M
	if h == ah {
		goto i
	}
	Fn4106(m, l0, ai, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto i
	}
	Fn2143(m, h)
	a = m.M
i:
	c = -1
	goto a
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n+8)))
	I = ad
	goto p
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ak = Fn940(m, l0, aj, 0, i, k)
	a = m.M
	c = ak >> 31
	goto a
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, t, u, v, w, d, j, g, h, x, y, z, A, k, i int32
	var l, n, B, e, o, f, p, q, r, c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 != 0 {
		goto c
	}
b:
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, v, 16800061)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	w = 0
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	if j == w {
		goto d
	}
	g = j
	h = d + 4464
e:
	if g&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 5, l0, l1)
	a = m.M
	if !(-1 < y) {
		z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		*(*int32)(unsafe.Add(a, uint32(b))) = 16992046
		A = m.G0
		k = 16
		i = A - k
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
		Fn4119(m, 16876599, b, 0)
		a = m.M
		m.G0 = i + k
	}
f:
	l = int32(uint32(g)>>1) & 127
	if l != 0 {
		g = l
		h = h + 4
		goto e
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))))
	if n == 255 {
		goto g
	}
	B = n + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = uint8(B)
g:
	e = 0
	o = l0 + 20
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	if f == 0 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		c = e
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		c = e
		goto a
	}
	Fn2143(m, f)
	a = m.M
	c = e
	goto a
}
func Fn1668(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 20253584
	}
	if 2147483646 < uint64(l0+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = z + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	k = base.I32_wrap_i64(l0)
	q = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(k)>>30)&2 | r
	return h
c:
	u = l0 >> 63
	v = l0 ^ u - u
	if uint64(v) < 1152921504606846976 {
		goto f
	}
	b = 3
g:
	if b < 536870909 {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, D, 16871289)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		B = Fn1131(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = p + 1
j:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b<<3 | base.I32_wrap_i64(int64(uint64(l0)>>62))&2
	n = c + 12
	o = v
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(o) & 1073741823
	w = int64(uint64(o) >> 30)
	if w != 0 {
		n = n + 4
		o = w
		goto k
	}
	return c
f:
	b = 2
	goto g
h:
	E = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto b
	}
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = H + -1
	Fn2196(m, j)
	a = m.M
	l = j
l:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b<<3 | base.B2i32(b == 0)
	c = l
	goto a
b:
	if 1 < uint32(b) {
		goto m
	}
	s = 1
n:
	e = Fn2371(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = t + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1689(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 20253584
	}
	if uint64(l0+-1073741824) < 18446744071562067969 {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = z + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	k = base.I32_wrap_i64(l0)
	q = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(k)>>30)&2 | r
	return h
c:
	u = l0 >> 63
	v = l0 ^ u - u
	if uint64(v) < 1152921504606846976 {
		goto f
	}
	b = 3
g:
	if b < 536870909 {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, D, 16871289)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		B = Fn1131(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = p + 1
j:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b<<3 | base.I32_wrap_i64(int64(uint64(l0)>>62))&2
	n = c + 12
	o = v
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(o) & 1073741823
	w = int64(uint64(o) >> 30)
	if w != 0 {
		n = n + 4
		o = w
		goto k
	}
	return c
f:
	b = 2
	goto g
h:
	E = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto b
	}
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = H + -1
	Fn2196(m, j)
	a = m.M
	l = j
l:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b<<3 | base.B2i32(b == 0)
	c = l
	goto a
b:
	if 1 < uint32(b) {
		goto m
	}
	s = 1
n:
	e = Fn2371(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = t + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1725(m *base.Module, l0 int64) int32 {
	a := m.M
	var x, f, g, y, z, d, A, B, p, h, k, q, r, b, C, D int32
	var E, F, i, j, G, H, s, e, I, t, l, c, n int32
	var u, v, o, w int64
	_, _, _ = B, E, I
	if !(1029 < uint64(l0+5)) {
		return base.I32_wrap_i64(l0)<<4 + 20253584
	}
	if 2147483646 < uint64(l0+1073741823) {
		goto c
	}
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if g == x {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = z + -1
	Fn2196(m, g)
	a = m.M
	h = g
e:
	k = base.I32_wrap_i64(l0)
	q = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(h+r))) = int32(uint32(k)>>30)&2 | r
	return h
c:
	u = l0 >> 63
	v = l0 ^ u - u
	if uint64(v) < 1152921504606846976 {
		goto f
	}
	b = 3
g:
	if b < 536870909 {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, D, 16871289)
	a = m.M
	c = C
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		B = Fn1131(m, A)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = p + 1
j:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b<<3 | base.I32_wrap_i64(int64(uint64(l0)>>62))&2
	n = c + 12
	o = v
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(o) & 1073741823
	w = int64(uint64(o) >> 30)
	if w != 0 {
		n = n + 4
		o = w
		goto k
	}
	return c
f:
	b = 2
	goto g
h:
	E = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto b
	}
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if j == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = H + -1
	Fn2196(m, j)
	a = m.M
	l = j
l:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b<<3 | base.B2i32(b == 0)
	c = l
	goto a
b:
	if 1 < uint32(b) {
		goto m
	}
	s = 1
n:
	e = Fn2371(m, s<<2+12)
	a = m.M
	if e == 0 {
		I = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = t + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto l
m:
	s = b
	goto n
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, o, p, O, P, q, c, Q, r, R, S, s, e, t int32
	var u, h, v, i, j, w, x, y, k, z, T, A, l, n, B, U int32
	var C, D, V, E, F, G, W, d, H, I, J, f, g, K int32
	_ = V
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 20226624 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		G = o
		goto d
	}
f:
	p = Fn2164(m, l1)
	a = m.M
	if p != -1 {
		G = p
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	q = P + 88
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	if Q == r {
		goto g
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	s = S + 88
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	if e == R {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	K = -1
h:
	m.G0 = b + 16
	return K
d:
	W = Fn1780(m, l0, l1, G, b+12)
	a = m.M
	if W != -3 {
		goto i
	}
	f = -1
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	K = f
	goto h
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 20194384 {
		goto j
	}
	C = 17038132
	D = r
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	V = Fn4102(m, D, C, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
	goto a
j:
	v = 20194384
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto l
	}
	j = h
m:
	if j != v {
		goto n
	}
	n = 1
e:
	if n != 0 {
		goto o
	}
	B = 17038173
p:
	U = *(*int32)(unsafe.Add(a, _consts[14]))
	C = B
	D = U
	goto k
c:
	n = l
	goto e
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto c
	}
	k = i + 16
	z = y
q:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T == v {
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
n:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto m
	}
	goto s
r:
	n = 1
	goto e
o:
	B = 17038132
	goto p
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		H = 0
		f = H
		g = H
		goto b
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		f = I
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	f = I
	g = d
	goto b
}
func Fn1915(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, P, aK, h, Q, R, aL, c, aM, k, aN, aO, aP, aQ, aR int32
	var S, aS, T, aT, aU, U, aV, V, W, X, Y, t, aW, aX, d, u int32
	var v, aY, Z, aZ, aa, a0, ab, ac, a1, a2, i, l, w, a3, ad, a4 int32
	var n, x, ae, af, a5, o, y, ag, ah, z, A, B, a6, ai, f, aj int32
	var ak, a7, a8, al, am, an, ao, ap, C, aq, ar, as, at, au, D, a9 int32
	var ba, e, E, F, bb, av, bc, aw, bd, ax, ay, be, bf, j, p, G int32
	var bg, az, bh, q, H, aA, aB, bi, r, I, aC, aD, J, K, L, bj int32
	var aE, g, aF, aG, bk, aH, N, aI, O, s int32
	_, _ = aR, aV
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if P != -1 {
		s = P
		goto c
	}
	aK = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(Q) <= uint32(b) {
		goto f
	}
	if uint32(b) < uint32(Q+-16384) {
		goto f
	}
	R = 16798295
	aL = m.G0
	c = aL - 112
	m.G0 = c
	aM = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(c) < uint32(aM) {
		goto i
	}
	k = h + 44
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN != 0 {
		T = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	aP = base.I32_div_s(aO-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[30]))
	aR = Fn4107(m, h, aQ, 16858369, c+16)
	a = m.M
	S = -1
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aS + S
	T = S
j:
	m.G0 = c + 112
	if T != 0 {
		s = -1
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	V = b + 8
	W = b + 12
	X = 4
	Y = b + X
	t = *(*int32)(unsafe.Add(a, uint32(l0+X)))
	if t == 20194384 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aW&536870912 != 0 {
		goto d
	}
	aX = Fn2626(m, t, 20194384)
	a = m.M
	if aX != 0 {
		goto d
	}
	aj = 0
k:
	if aj == 0 {
		aG = aK
		goto l
	}
	ak = 0
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = Fn2164(m, a8)
	a = m.M
	if al == -1 {
		s = -1
		goto c
	}
	am = -2048144777
	an = 13
	ao = -1640531535
	ap = base.I32_rotl(base.I32_rotl(a7*am+374761393, an)*ao+al*am, an)*ao + 375633088
	if ap == -1 {
		goto n
	}
	C = ap
o:
	aq = (C^C<<16^89869747)*-650169129 ^ ak
	ar = b + 8
	as = b + 12
	at = 4
	au = b + at
	D = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if D == 20194384 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if a9&536870912 != 0 {
		goto e
	}
	ba = Fn2626(m, D, 20194384)
	a = m.M
	if ba != 0 {
		goto e
	}
	aF = 0
p:
	if aF != 0 {
		ak = aq
		goto m
	}
	aG = aq
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = 1927868237
	N = bk*aH + aH ^ aG
	aI = (int32(uint32(N)>>25)^int32(uint32(N)>>11)^N)*69069 + 907133923
	if aI == -1 {
		goto q
	}
	O = aI
r:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = O
	s = O
c:
	m.G0 = b + 16
	return s
i:
	aT = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	aU = base.I32_div_s(aT-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	U = c + 32
	aV = Fn12656(m, U, 80, 16858325, c)
	a = m.M
	Fn4733(m, 16894494, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if u == 0 {
		goto s
	}
	v = 0
	if d < v {
		f = v
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aY <= d {
		f = v
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	aa = u + 4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aa+a0<<(uint(ab)%32)+d))))
	a1 = *(*int32)(unsafe.Add(a, uint32(int32(int64(Z)+int64(int32(1)<<(uint(aZ)%32)))+ac<<3+20)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa+ac<<(uint(ab)%32))))
	z = a1 + 12
	A = d
	B = a2
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(V))) = A + 1
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = B
t:
	ai = 1
	if Y == 0 {
		f = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6
	f = ai
a:
	aj = f
	goto k
s:
	i = 0
	if d < i {
		f = i
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	w = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if w <= d {
		f = i
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	ad = int32(int64(l)+int64(int32(1)<<(uint(a3)%32))) + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a4 == 0 {
		goto u
	}
	n = ad + d<<3
	x = d
v:
	ae = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ae != 0 {
		goto w
	}
	af = x + 1
	if w != af {
		n = n + 8
		x = af
		goto v
	}
	f = i
	goto a
u:
	o = ad + d*12
	y = d
x:
	ag = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ag != 0 {
		goto y
	}
	ah = y + 1
	if w != ah {
		o = o + 12
		y = ah
		goto x
	}
	f = i
	goto a
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	z = a5 + 12
	A = x
	B = ae
	goto g
y:
	z = o
	A = y
	B = ag
	goto g
n:
	C = 1546275796
	goto o
e:
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if E == 0 {
		goto z
	}
	F = 0
	if e < F {
		g = F
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bb <= e {
		g = F
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	aw = E + 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ax = 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw+bd<<(uint(ax)%32)+e))))
	be = *(*int32)(unsafe.Add(a, uint32(int32(int64(av)+int64(int32(1)<<(uint(bc)%32)))+ay<<3+20)))
	bf = *(*int32)(unsafe.Add(a, uint32(aw+ay<<(uint(ax)%32))))
	J = be + 12
	K = e
	L = bf
h:
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = K + 1
	if as == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = L
A:
	aE = 1
	if au == 0 {
		g = aE
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bj
	g = aE
b:
	aF = g
	goto p
z:
	j = 0
	if e < j {
		g = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	G = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if G <= e {
		g = j
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	az = int32(int64(p)+int64(int32(1)<<(uint(bg)%32))) + 20
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	if bh == 0 {
		goto B
	}
	q = az + e<<3
	H = e
C:
	aA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aA != 0 {
		goto D
	}
	aB = H + 1
	if G != aB {
		q = q + 8
		H = aB
		goto C
	}
	g = j
	goto b
B:
	r = az + e*12
	I = e
E:
	aC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aC != 0 {
		goto F
	}
	aD = I + 1
	if G != aD {
		r = r + 12
		I = aD
		goto E
	}
	g = j
	goto b
D:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	J = bi + 12
	K = H
	L = aA
	goto h
F:
	J = r
	K = I
	L = aC
	goto h
q:
	O = 590923713
	goto r
}
func Fn2009(m *base.Module, l0 int32) {
	a := m.M
	var P, g, d, Q, h, i, j, k, R, l, n, o, S, p, q, r int32
	var s, b, t, T, u, v, w, x, e, U, y, z, A, B, V, C int32
	var W, D, c, E, F, X, Y, G, H, f, I, Z, J, aa, K, ab int32
	var ac, L, ad, ae, N, O int32
	P = 0
	g = -4
	d = l0 + g
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Q & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = l + 3824
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o + -1
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S & p
	q = l0 + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r&p != 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = r | 1
		s = 12
		b = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		t = b + s
		T = *(*int32)(unsafe.Add(a, uint32(t)))
		u = T + -1
		*(*int32)(unsafe.Add(a, uint32(t))) = u
		if u != 0 {
		} else {
			v = b + 8
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			if w&1 != 0 {
			} else {
				x = -4
				e = b + x
				U = *(*int32)(unsafe.Add(a, uint32(e)))
				y = U & x
				z = b + -8
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				*(*int32)(unsafe.Add(a, uint32(y))) = A
				B = A + 4
				V = *(*int32)(unsafe.Add(a, uint32(B)))
				*(*int32)(unsafe.Add(a, uint32(B))) = V&3 | y
				C = 1
				*(*int32)(unsafe.Add(a, uint32(v))) = w | C
				*(*int32)(unsafe.Add(a, uint32(l+3824))) = o + -2
				*(*int32)(unsafe.Add(a, uint32(z))) = 0
				W = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = W & C
				Fn514(m, b+16)
				a = m.M
			}
		}
	}
	D = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = F
			if F != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if X == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	H = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	if f == 0 {
	} else {
		I = -4
		Z = *(*int32)(unsafe.Add(a, uint32(l0+I)))
		J = Z & I
		*(*int32)(unsafe.Add(a, uint32(J))) = f
		aa = 0
		*(*int32)(unsafe.Add(a, uint32(H))) = aa
		K = f + 4
		ab = *(*int32)(unsafe.Add(a, uint32(K)))
		*(*int32)(unsafe.Add(a, uint32(K))) = ab&3 | J
		ac = *(*int32)(unsafe.Add(a, _consts[17]))
		L = ac + 3824
		ad = *(*int32)(unsafe.Add(a, uint32(L)))
		*(*int32)(unsafe.Add(a, uint32(L))) = ad + -1
	}
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	N = ae + 3752
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = O + -1
	}
	Fn2374(m, l0+(G<<17>>31-base.B2i32(G&24 != 0))<<3)
	a = m.M
	return
}
func Fn2102(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, d, n, e, f, o, p, q, g, r, E, s, h, i, F int32
	var G, t, u, H, j, I, J, v, w, K, x, L, y, N, k, z int32
	var O, P, Q, R, S, A, l, T, B, U, C, V, c int32
	_, _, _, _ = G, J, P, Q
	D = m.G0
	b = D - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto d
	}
	n = 20199196
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto f
	}
	f = d
g:
	if f != n {
		goto h
	}
	i = 1
e:
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	G = Fn4102(m, F, 16978301, b+32)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t < 0 {
		goto b
	}
	u = l0 + 12
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H != 0 {
		goto b
	}
	j = Fn2361(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	if j != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn1131(m, I)
	a = m.M
	c = -1
	goto a
c:
	i = h
	goto e
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if q < 1 {
		h = p
		goto c
	}
	g = e + 16
	r = q
j:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == n {
		goto k
	}
	s = r + -1
	if s == 0 {
		h = p
		goto c
	}
	g = g + 4
	r = s
	goto j
l:
	h = 0
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if o != 0 {
		f = o
		goto g
	}
	goto l
k:
	i = 1
	goto e
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if w == 0 {
		goto m
	}
	K = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if y == x {
		k = x
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(y+4)))
	k = N
n:
	if K == 0 {
		goto o
	}
	z = -1
	if k != 0 {
		c = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	P = Fn4102(m, O, 16879712, b+16)
	a = m.M
	c = z
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if v == 0 {
		goto b
	}
	base.MemoryFill(m, j, int32(0), v)
	goto b
m:
	B = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if U != 1 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if C == 0 {
		c = B
		goto a
	}
	V = Fn2103(m, l0, C)
	a = m.M
	c = V
	goto a
o:
	if k == 0 {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = m.G0
	A = 16
	l = S - A
	m.G0 = l
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	Fn4133(m, T, R, 16880204, b)
	a = m.M
	m.G0 = l + A
	c = -1
	goto a
}
func Fn2151(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, r, d, g, l, s, O, P, Q, R, S, T, n, t, u int32
	var U, V, v, W, w, x, y, o, X, Y, e, z, A, Z, b, aa int32
	var j, ab, ac, ad, ae, af, B, ag, C, ah, ai, D, aj, ak, al, p int32
	var f, am, an, h, ao, ap, q, E, k, F, G, i, H, I, J, K int32
	var c int32
	_, _ = af, aj
	L = 0
	N = m.G0
	r = 16
	d = N - r
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	l = g + 12
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s&r == L {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O & -17
	Fn4218(m, g)
	a = m.M
h:
	if s&8 == 0 {
		goto e
	}
	P = Fn4281(m, g)
	a = m.M
	if 0 <= P {
		goto e
	}
	n = -1
f:
	if n == 0 {
		goto i
	}
	c = 0
a:
	m.G0 = d + 16
	return c
i:
	if l0 != 0 {
		goto j
	}
	t = 17000145
	u = Fn12684(m, t)
	a = m.M
	if -1 < u {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, V, 16901505)
	a = m.M
	w = U
l:
	c = w
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = Fn4828(m)
	a = m.M
	if R == 0 {
		goto g
	}
	S = Fn4808(m)
	a = m.M
	if Q != S {
		goto g
	}
	T = Fn6923(m, g)
	a = m.M
	if !(0 <= T) {
		n = -1
		goto f
	}
g:
	n = 0
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x != 20226624 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto n
	}
	c = l0
	goto a
k:
	v = 0
	W = Fn3049(m, t, u, 1, v, v)
	a = m.M
	w = W
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(x+68)))
	if o != 0 {
		goto o
	}
	X = Fn2152(m, l0)
	a = m.M
	c = X
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	c = l0
	goto a
o:
	Y = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(z) <= uint32(d) {
		p = o
		goto b
	}
	if uint32(d) < uint32(z+-16384) {
		p = o
		goto b
	}
	A = 16799872
	Z = m.G0
	b = Z - 112
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(aa) {
		goto p
	}
	j = e + 44
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 0 {
		C = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	ad = base.I32_div_s(ac-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	af = Fn4107(m, e, ae, 16858369, b+16)
	a = m.M
	B = -1
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + B
	C = B
q:
	m.G0 = b + 112
	if C == 0 {
		goto r
	}
	c = 0
	goto a
b:
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if f == 0 {
		c = Y
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		goto s
	}
	c = f
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+68)))
	p = al
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	ai = base.I32_div_s(ah-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	D = b + 32
	aj = Fn12656(m, D, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	h = 0
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = m.G0
	q = ap - 16
	m.G0 = q
	E = e + 88
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	if k == h {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	i = Fn3063(m, 16975361, d)
	a = m.M
	if i == 0 {
		goto d
	}
	Fn4106(m, e, ao, i)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	m.G0 = q + 16
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = h
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		c = h
		goto a
	}
	Fn2143(m, f)
	a = m.M
	c = h
	goto a
}
func Fn2288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, x, y, b, e, z, A, B, C, c, k, g, D, h int32
	var l, n, o, i, E, p, d, F, q, r, G, f, s, t, j, H int32
	_, _, _, _ = x, D, F, G
	if l0 == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, _consts[31]))
		w = Fn12684(m, l0)
		a = m.M
		x = Fn12645(m, l0, 1, w, v)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	if 16383 < uint32(y) {
		goto a
	}
	b = 3
e:
	e = l0 + b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+-3))))
	if z == 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+-2))))
	if A == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	if B == 0 {
		goto h
	}
	if b == 2147483647 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if C == 0 {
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
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	if h != 0 {
		goto j
	}
	l = 1
k:
	*(*int32)(unsafe.Add(a, _consts[33])) = l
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
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	s = f + c
	*(*int32)(unsafe.Add(a, _consts[32])) = s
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
	H = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = H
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
	E = m.G0
	p = 16
	d = E - p
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i)
	F = Fn12324(m, 20131428, i, d, i)
	a = m.M
	m.G0 = d + p
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[10])) = o
	goto c
o:
	q = n
	goto p
q:
	j = f ^ t
	goto r
}
func Fn2445(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, l, n, o, b, d, t, p, i, j, h, g, k, q, r int32
	var f int32
	var u, v, w, x, y, z, A, B, e int64
	s = m.G0
	c = s - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = l0 + 8
	o = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	d = l0 + 32
	if b != d {
		p = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < 1 {
		i = b
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	p = c
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	i = p
c:
	if l < 1 {
		goto d
	}
	j = i
	h = l
e:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		f = h
		goto a
	}
	if g == 20215524 {
		f = h
		goto a
	}
	k = h + -1
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		f = k
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		f = k
		goto a
	}
	Fn2143(m, g)
	a = m.M
	f = k
a:
	if 0 < f {
		j = j + 8
		h = f
		goto e
	}
d:
	if b == d {
		goto f
	}
	Fn2364(m, i)
	a = m.M
f:
	m.G0 = c + 64
	return 0
}
func Fn2464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, l, n, o, b, d, t, p, i, j, h, g, k, q, r int32
	var f int32
	var u, v, w, x, y, z, A, B, e int64
	s = m.G0
	c = s - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = l0 + 8
	o = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	d = l0 + 32
	if b != d {
		p = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t < 1 {
		i = b
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	p = c
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	i = p
c:
	if l < 1 {
		goto d
	}
	j = i
	h = l
e:
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		f = h
		goto a
	}
	if g == 20215524 {
		f = h
		goto a
	}
	k = h + -1
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		f = k
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		f = k
		goto a
	}
	Fn2143(m, g)
	a = m.M
	f = k
a:
	if 0 < f {
		j = j + 8
		h = f
		goto e
	}
d:
	if b == d {
		goto f
	}
	Fn2364(m, i)
	a = m.M
f:
	m.G0 = c + 64
	return 20199788
}
func Fn2619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, d, an, s, t, ao, ap, u, aq, v, c, w, ar, e, x, as int32
	var at, y, i, z, A, au, B, C, av, aw, ax, ay, az, j, D, E int32
	var aA, b, k, F, G, aB, aC, H, I, aD, J, l, K, L, n, N int32
	var O, aE, P, Q, aF, R, aG, o, S, T, U, aH, V, p, W, X int32
	var q, Y, Z, aI, aa, ab, aJ, ac, aK, r, ad, aL, f, ae, aM, aN int32
	var af, ag, h, ah, ai, aj, ak, al, g int32
	_ = az
	am = m.G0
	d = am - 16
	m.G0 = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if an&2 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = Fn12684(m, s)
	a = m.M
	if -1 < t {
		goto j
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ap, 16901505)
	a = m.M
	v = ao
k:
	g = v
a:
	m.G0 = d + 16
	return g
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
l:
	ar = m.G0
	e = ar - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if x&512 == 0 {
		goto m
	}
	if x&2 == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	at = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	y = at + -1
	i = as + y*28
	z = i + 91548
	if 10 < uint32(y) {
		goto o
	}
	A = i + 97240
p:
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if au == l0 {
		goto q
	}
	B = A
r:
	C = B + 16
s:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	aw = Fn1798(m, av, 20281088, e+12)
	a = m.M
	if aw != 0 {
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	az = Fn4102(m, ay, 16967815, ax)
	a = m.M
b:
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	if b != 0 {
		goto t
	}
	k = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		g = k
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		al = k
		goto d
	}
	g = k
	goto a
j:
	u = 0
	aq = Fn3049(m, s, t, 1, u, u)
	a = m.M
	v = aq
	goto k
d:
	Fn2143(m, c)
	a = m.M
	g = al
	goto a
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&16 == 0 {
		goto c
	}
	H = 20286288
	if b != H {
		goto u
	}
	S = 1
v:
	if S != 0 {
		goto c
	}
	T = 20280928
	if b != T {
		goto w
	}
	ad = 1
x:
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	aL = m.G0
	f = aL - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	ae = f + 12
	Fn2993(m, ae)
	a = m.M
	aM = Fn3064(m, ae, 16971394, d)
	a = m.M
	if -1 < aM {
		goto y
	}
	Fn2997(m, f+12)
	a = m.M
	af = 0
z:
	m.G0 = f + 48
	h = af
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		g = h
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		g = h
		goto a
	}
	al = h
	goto d
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = Fn12691(m, j, 46)
	a = m.M
	if D == 0 {
		goto A
	}
	E = Fn3048(m, j, D-j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	if E == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn3208(m, aA, e+12)
	a = m.M
	goto b
n:
	C = l0 + 132
	goto s
o:
	A = z
	goto p
q:
	B = z
	goto r
A:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 20286288
	goto b
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		h = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
	h = c
	goto e
u:
	I = 0
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aD != J {
		o = I
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	K = 2
	L = 7
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	N = int32(uint32(n)>>(uint(K)%32)) & L
	if int32(uint32(l)>>(uint(K)%32))&L != N {
		o = I
		goto g
	}
	if n&32 == 0 {
		goto B
	}
	if n&64 != 0 {
		goto C
	}
	O = 28
D:
	P = b + O
E:
	if l&32 == 0 {
		goto F
	}
	if l&64 != 0 {
		goto G
	}
	Q = 28
H:
	R = H + Q
I:
	aG = Fn12674(m, P, R, N*J)
	a = m.M
	o = base.B2i32(aG == 0)
g:
	S = o
	goto v
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = aE
	goto E
C:
	O = 20
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, _consts[37]))
	R = aF
	goto I
G:
	Q = 20
	goto H
w:
	U = 0
	aH = *(*int32)(unsafe.Add(a, _consts[38]))
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aH != V {
		r = U
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	W = 2
	X = 7
	q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Y = int32(uint32(q)>>(uint(W)%32)) & X
	if int32(uint32(p)>>(uint(W)%32))&X != Y {
		r = U
		goto h
	}
	if q&32 == 0 {
		goto J
	}
	if q&64 != 0 {
		goto K
	}
	Z = 28
L:
	aa = b + Z
M:
	if p&32 == 0 {
		goto N
	}
	if p&64 != 0 {
		goto O
	}
	ab = 28
P:
	ac = T + ab
Q:
	aK = Fn12674(m, aa, ac, Y*V)
	a = m.M
	r = base.B2i32(aK == 0)
h:
	ad = r
	goto x
J:
	aI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = aI
	goto M
K:
	Z = 20
	goto L
N:
	aJ = *(*int32)(unsafe.Add(a, _consts[40]))
	ac = aJ
	goto Q
O:
	ab = 20
	goto P
y:
	aN = Fn3010(m, f+12)
	a = m.M
	af = aN
	goto z
}
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, z, A, B, C, D, E, F, l, G, H, c, I, J, h int32
	var n, o, i, p, f, K, L, N, q, r, g, s, j, t, k, O int32
	var P, u, d, v, w, x, b int32
	_, _ = B, F
	y = m.G0
	e = y - 16
	m.G0 = e
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
d:
	if l1 != 0 {
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = Fn4102(m, A, 16987475, z)
	a = m.M
	b = -1
a:
	m.G0 = e + 16
	return b
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if !(D < 0) {
		*(*int32)(unsafe.Add(a, uint32(e))) = l0
		E = *(*int32)(unsafe.Add(a, _consts[14]))
		F = Fn4102(m, E, 16801792, e)
		a = m.M
		b = -1
		goto a
	}
	if l2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	l = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if l < H {
		b = l
		goto a
	}
f:
	c = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if I&2 == c {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	if J == l1 {
		d = l0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if h != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 1 {
		goto h
	}
	i = n + 16
	p = o
i:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if K&2 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+456)))
	if L == l1 {
		g = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+168)))
	q = Fn2663(m, N, l1)
	a = m.M
	if q != 0 {
		g = q
		goto c
	}
j:
	r = p + -1
	if r != 0 {
		i = i + 4
		p = r
		goto i
	}
h:
	g = 0
c:
	if g != 0 {
		d = g
		goto b
	}
	b = c
	goto a
b:
	v = 1
	if l2 == 0 {
		b = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		b = v
		goto a
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w + x
	b = x
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if s < 2 {
		b = c
		goto a
	}
	j = h + 20
	t = s + -1
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+85))))
	if O&2 == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(k+456)))
	if P == l1 {
		d = k
		goto b
	}
l:
	u = t + -1
	if u != 0 {
		j = j + 4
		t = u
		goto k
	}
	b = c
	goto a
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, j, k, r, s, l, t, F, u, v, w, G, H, x, I int32
	var J, K, e, L, N, y, n, O, h, f, P, c, i, Q, o, z int32
	var R, S, T, A, B, p, C, U, V, d, q, D, E int32
	_, _, _, _ = R, S, U, V
	b = Fn2166(m, l0, 20279808)
	a = m.M
	if b == 0 {
		return 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 20198408 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if j != 0 {
		goto g
	}
	k = g
h:
	if k == 20198408 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if r != 0 {
		k = r
		goto h
	}
b:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if L&8 == K {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+28)))
	y = *(*int32)(unsafe.Add(a, uint32(b+N)))
	if y != 0 {
		goto j
	}
i:
	n = 0
	O = Fn849(m, e, b, n, n, n)
	a = m.M
	q = O
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	return q
c:
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(b+v)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w+v))))
	if G&32 != 0 {
		x = 0
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = H
k:
	if x != l0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if I != 1173 {
		goto b
	}
	J = Fn2704(m, l0, l1)
	a = m.M
	q = J
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if s < 1 {
		goto b
	}
	l = j + 16
	t = s
l:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F == 20198408 {
		goto c
	}
	u = t + -1
	if u == 0 {
		goto b
	}
	l = l + 4
	t = u
	goto l
j:
	h = 0
	f = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, h, h, h)
	a = m.M
	P = m.G0
	c = P - 64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f != 0 {
		goto m
	}
	if i == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Q != 0 {
		d = 0
		goto a
	}
n:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	R = Fn4107(m, e, z, 16879879, c+16)
	a = m.M
	d = o
a:
	m.G0 = c + 64
	q = d
	goto d
m:
	if i == 0 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if T == 0 {
		d = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	Fn2143(m, f)
	a = m.M
f:
	p = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	U = Fn4132(m, e, C, 16797469, c+48)
	a = m.M
	d = p
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	S = Fn4107(m, e, z, 16879833, c)
	a = m.M
	d = o
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	V = Fn4132(m, e, C, 16797426, c+32)
	a = m.M
	d = p
	goto a
}
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, t, u, v, w, x, y, z, d, i, A, e, B, C, D int32
	var E, F, G, j, f, k, l, H, n, o, p, I, g, J, K, L int32
	var q, r, N, h, c int32
	_, _ = v, z
	s = m.G0
	b = s - 48
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16968090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, _consts[14]))
	v = Fn4102(m, u, 17048072, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if w&1 != 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16968090
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
		y = *(*int32)(unsafe.Add(a, _consts[14]))
		z = Fn4102(m, y, 17048161, b+32)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16968090
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	d = 16
	i = b + d
	A = m.G0
	e = A - d
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	C = Fn5017(m, B, 16966338, 16985775, i)
	a = m.M
	m.G0 = e + d
	if !(0 <= C) {
		c = -1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if D == 0 {
		goto d
	}
	Fn2617(m, l0)
	a = m.M
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if E&2 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	j = G + -1
	f = F + j*28
	k = f + 91548
	if 10 < uint32(j) {
		goto f
	}
	l = f + 97240
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if H == l0 {
		goto h
	}
	n = l
i:
	o = n + 16
j:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	I = 20279184
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if J&32 != 0 {
		goto k
	}
	if g == 20194384 {
		goto l
	}
	K = Fn2626(m, g, 20194384)
	a = m.M
	if K == 0 {
		goto m
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, L, 16792923)
	a = m.M
	h = -1
b:
	c = h
	goto a
e:
	o = l0 + 132
	goto j
f:
	l = k
	goto g
h:
	n = k
	goto i
k:
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = q + 1
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
o:
	N = Fn1791(m, p, I, l1)
	a = m.M
	h = N
	goto b
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	h = -1
	goto b
}
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, y, z, A, e, j, B, f, C, D, E int32
	var F, G, k, g, l, n, H, o, p, q, I, h, J, K, L, r int32
	var s, N, d, i, O, c int32
	_, _ = w, A
	t = m.G0
	b = t - 48
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16966087
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	w = Fn4102(m, v, 17048072, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 48
	return c
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if x&1 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16966087
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
		z = *(*int32)(unsafe.Add(a, _consts[14]))
		A = Fn4102(m, z, 17048161, b+32)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16966087
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	e = 16
	j = b + e
	B = m.G0
	f = B - e
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	D = Fn5017(m, C, 16966338, 16985775, j)
	a = m.M
	m.G0 = f + e
	if !(0 <= D) {
		c = -1
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if E&2 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	k = G + -1
	g = F + k*28
	l = g + 91548
	if 10 < uint32(k) {
		goto e
	}
	n = g + 97240
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if H == l0 {
		goto g
	}
	o = n
h:
	p = o + 16
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	I = 20282984
	h = *(*int32)(unsafe.Add(a, uint32(q+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if J&32 != 0 {
		goto j
	}
	if h == 20194384 {
		goto k
	}
	K = Fn2626(m, h, 20194384)
	a = m.M
	if K == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, L, 16792923)
	a = m.M
	d = -1
b:
	if d != 0 {
		c = d
		goto a
	}
	i = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if O == i {
		c = i
		goto a
	}
	Fn2617(m, l0)
	a = m.M
	c = i
	goto a
d:
	p = l0 + 132
	goto i
e:
	n = l
	goto f
g:
	o = l
	goto h
j:
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = r + 1
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
n:
	N = Fn1791(m, q, I, l1)
	a = m.M
	d = N
	goto b
l:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto b
}
func Fn2891(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, x, g, y, z int32
	h = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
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
	k = l0 + 12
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	o = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	r = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	u = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	x = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, l, E, F, G, c, g, h, f, H, i, n, o, j, p int32
	var q, I, J, r, s, b, t, K, u, v, w, x, y, z, A, B int32
	var k, C, L, D, N int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if d == e {
		c = e
		goto a
	}
	if d == 20199788 {
		c = e
		goto a
	}
	l = 4
	E = *(*int32)(unsafe.Add(a, uint32(d+l)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&l == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if G == 0 {
		c = e
		goto a
	}
d:
	c = d
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = 24
	f = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	H = *(*int32)(unsafe.Add(a, uint32(f+h)))
	i = *(*int32)(unsafe.Add(a, uint32(H+88)))
	n = 20222952
	o = 0
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if j&4 == o {
		s = p
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	I = *(*int32)(unsafe.Add(a, uint32(q+16)))
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = I + J
	s = p + r<<2 + (r+3)&-4 + 4
e:
	b = Fn4220(m, s, (int32(uint32(j)>>14)&1+base.B2i32(j&h != o))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = t + 1
f:
	Fn2196(m, b)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if K&4 == 0 {
		goto b
	}
	Fn1892(m, b, n)
	a = m.M
b:
	if b == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	C = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | L&3
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	D = y + 3824
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = k
g:
	return b
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, T, U, t, d, i, u, V, v, W, f, w, X, Y, x int32
	var y, Z, aa, z, A, B, ab, ac, C, D, ad, j, ae, o, E, p int32
	var af, F, ag, k, n, ah, G, ai, H, I, J, K, aj, q, ak, r int32
	var al, am, L, N, an, O, c, ao, ap, P, e, l, Q, aq, R, ar int32
	var g, S, as, at, h int32
	_, _, _, _, _ = Y, ae, ag, aj, am
	switch l0 + -95 {
	case 0, 1:
		goto g
	case 2:
		goto h
	default:
	}
	if l0 == 0 {
		goto i
	}
	if l0 != 44 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20304532
	s = 44
	if l0 == s {
		goto j
	}
	b = 95
k:
	if uint32(b) < 1114112 {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, U, 17039904)
	a = m.M
	f = T
b:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = f
	w = -1
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X == 0 {
		h = w
		goto a
	}
	if f == 0 {
		h = w
		goto a
	}
	if l0 == 96 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17064834
d:
	if l1 == 0 {
		goto n
	}
	O = 44
	if l1 == O {
		goto o
	}
	c = 95
p:
	if uint32(c) < 1114112 {
		goto q
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ap, 17039904)
	a = m.M
	g = ao
c:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = g
	if g != 0 {
		goto r
	}
	return -1
a:
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20304532
	L = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = L
	N = -1
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an == 0 {
		h = N
		goto a
	}
	if L == 0 {
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17137149
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = 17064832
	goto d
h:
	Y = 20134132
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = Fn12684(m, y)
	a = m.M
	if uint32(x) < uint32(Z) {
		goto s
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -1 < aa {
		z = x
		goto t
	}
s:
	z = 0
t:
	A = 1
	B = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = Fn12684(m, B)
	a = m.M
	if uint32(A) < uint32(ab) {
		goto u
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if z&base.B2i32(-1 < ac<<24) != 0 {
		k = 0
		n = A
		goto e
	}
u:
	C = 0
	D = Fn12549(m, C, C)
	a = m.M
	if D != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4115(m, ad, 16929734)
	a = m.M
	q = -1
f:
	if q < 0 {
		h = -1
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
	r = Fn2367(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = r
	if r != 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn1131(m, al)
	a = m.M
	return -1
j:
	b = s
	goto k
l:
	if 255 < uint32(b) {
		goto x
	}
	if uint32(b) < 128 {
		goto y
	}
	t = b<<5 + 20302404
z:
	f = t
	goto b
x:
	d = Fn3041(m, 1, b)
	a = m.M
	if d != 0 {
		goto A
	}
	f = 0
	goto b
y:
	t = b*24 + 20303428
	goto z
A:
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i&28 != 8 {
		goto B
	}
	if i&32 == 0 {
		goto C
	}
	if i&64 != 0 {
		goto D
	}
	u = 28
E:
	*(*uint16)(unsafe.Add(a, uint32(d+u))) = uint16(b)
	f = d
	goto b
B:
	if i&32 == 0 {
		goto F
	}
	if i&64 != 0 {
		goto G
	}
	v = 28
H:
	*(*int32)(unsafe.Add(a, uint32(d+v))) = b
	f = d
	goto b
C:
	V = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(b)
	f = d
	goto b
D:
	u = 20
	goto E
F:
	W = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(W))) = b
	f = d
	goto b
G:
	v = 20
	goto H
e:
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	G = Fn3105(m, ah, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G != 0 {
		goto I
	}
	K = -1
J:
	if n != 0 {
		goto K
	}
	aj = Fn12549(m, 0, k)
	a = m.M
K:
	Fn2364(m, k)
	a = m.M
	q = K
	goto f
v:
	j = Fn2367(m, D)
	a = m.M
	if j == 0 {
		ae = Fn4136(m)
		a = m.M
		q = -1
		goto f
	}
	o = 1
	E = 0
	p = Fn12549(m, o, E)
	a = m.M
	if p == E {
		k = j
		n = o
		goto e
	}
	af = Fn12678(m, p, j)
	a = m.M
	if af == 0 {
		k = j
		n = o
		goto e
	}
	F = 0
	ag = Fn12549(m, F, p)
	a = m.M
	k = j
	n = F
	goto e
I:
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
	H = 0
	I = Fn3105(m, ai, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = I
	if I != 0 {
		goto L
	}
	J = -1
M:
	K = J
	goto J
L:
	J = H
	goto M
w:
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = r
	goto d
n:
	at = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = at
	h = 0
	goto a
o:
	c = O
	goto p
q:
	if 255 < uint32(c) {
		goto N
	}
	if uint32(c) < 128 {
		goto O
	}
	P = c<<5 + 20302404
P:
	g = P
	goto c
N:
	e = Fn3041(m, 1, c)
	a = m.M
	if e != 0 {
		goto Q
	}
	g = 0
	goto c
O:
	P = c*24 + 20303428
	goto P
Q:
	l = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if l&28 != 8 {
		goto R
	}
	if l&32 == 0 {
		goto S
	}
	if l&64 != 0 {
		goto T
	}
	Q = 28
U:
	*(*uint16)(unsafe.Add(a, uint32(e+Q))) = uint16(c)
	g = e
	goto c
R:
	if l&32 == 0 {
		goto V
	}
	if l&64 != 0 {
		goto W
	}
	R = 28
X:
	*(*int32)(unsafe.Add(a, uint32(e+R))) = c
	g = e
	goto c
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(c)
	g = e
	goto c
T:
	Q = 20
	goto U
V:
	ar = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c
	g = e
	goto c
W:
	R = 20
	goto X
r:
	S = l2 + 12
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	if as != 17137149 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 17064834
	return 0
}
func Fn3016(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		c = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[52]))))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<8|l0&127<<1)+uint32(_consts[53]))))
		b = d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b<<4)+uint32(_consts[54]))))
	return e & 1
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, v, w, ai, x, y, z, A, B, C, D, h, E, F, aj, G int32
	var p, H, ak, I, J, i, q, al, am, K, b, n, an, L, N, O int32
	var P, Q, R, ao, ap, aq, d, ar, S, T, as, at, c, U, V, au int32
	var W, X, Y, av, Z, f, aw, ax, aa, ab, ac, r, j, ad, k, ae int32
	var ay, s, az, t, g, af, ag, aA, ah, aB, aC, aD, aE, u, e, o int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto e
	}
	if l2 < l {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 20226624 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto i
	}
	i = l0
b:
	return i
e:
	if l1 < 0 {
		goto j
	}
	if l2 < l {
		goto k
	}
	q = l
l:
	if -1 < q {
		goto m
	}
j:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4115(m, am, 16930626)
	a = m.M
	return al
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if ai&16 != 0 {
		goto n
	}
	Fn4146(m, 16962116, 2441)
	a = m.M
	i = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	i = l0
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y&64 != 0 {
		D = 127
		goto o
	}
	z = 2
	A = int32(uint32(y)>>(uint(z)%32)) & 7
	if A == z {
		goto p
	}
	B = 1114111
q:
	if A == 1 {
		goto r
	}
	C = B
s:
	D = C
o:
	h = Fn3041(m, x, D)
	a = m.M
	if h != 0 {
		goto t
	}
	i = 0
	goto b
p:
	B = 65535
	goto q
r:
	C = 255
	goto s
t:
	E = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if E&32 == 0 {
		goto u
	}
	if E&64 != 0 {
		goto v
	}
	F = 28
w:
	G = h + F
x:
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto y
	}
	if p&64 != 0 {
		goto z
	}
	H = 28
A:
	I = l0 + H
B:
	J = int32(uint32(p)>>2) & 7 * x
	if J == 0 {
		goto C
	}
	base.MemoryCopy(m, G, I, J)
C:
	i = h
	goto b
u:
	aj = *(*int32)(unsafe.Add(a, uint32(h+28)))
	G = aj
	goto x
v:
	F = 20
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	I = ak
	goto B
z:
	H = 20
	goto A
m:
	K = 20276568
	if l2 < l1 {
		o = K
		goto c
	}
	if l <= l1 {
		o = K
		goto c
	}
	b = q - l1
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n&64 == 0 {
		goto D
	}
	if n&32 == 0 {
		goto E
	}
	L = l0 + 20
F:
	N = L + l1
	if b != 1 {
		goto G
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	P = O & 255
	if O < 0 {
		goto H
	}
	Q = P*24 + 20303428
I:
	return Q
k:
	q = l2
	goto l
c:
	return o
D:
	X = l0 + 28
	Y = int32(uint32(n)>>2) & 7
	if n&32 != 0 {
		Z = X
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = av
J:
	f = Z + Y*l1
	if -1 < b {
		goto K
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ax, 16909409)
	a = m.M
	e = aw
a:
	o = e
	goto c
E:
	an = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	L = an
	goto F
G:
	if b != 0 {
		goto L
	}
	c = 20276568
d:
	if c != 0 {
		goto M
	}
	return 0
H:
	Q = P<<5 + 20302404
	goto I
M:
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if U&32 == 0 {
		goto N
	}
	if U&64 != 0 {
		goto O
	}
	V = 28
P:
	W = c + V
Q:
	if b == 0 {
		o = c
		goto c
	}
	base.MemoryCopy(m, W, N, b)
	return c
L:
	R = 1
	if !(-1 < b) {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, ap, 16786371)
		a = m.M
		c = ao
		goto d
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(R))%32)))) {
		aq = Fn4136(m)
		a = m.M
		c = aq
		goto d
	}
	d = Fn2371(m, 20+R*(b+1))
	a = m.M
	if d == 0 {
		ar = Fn4136(m)
		a = m.M
		c = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20226624
	S = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = S + 1
R:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	T = d + 16
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = as&-256 | 4 | 64 | 32
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(at)
	c = d
	goto d
N:
	au = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = au
	goto Q
O:
	V = 20
	goto P
K:
	switch Y + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	case 3:
		goto U
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, aE, 16945959)
	a = m.M
	u = aD
f:
	e = u
	goto a
U:
	aC = Fn3057(m, f, b)
	a = m.M
	e = aC
	goto a
T:
	aB = Fn3056(m, f, b)
	a = m.M
	e = aB
	goto a
S:
	switch b {
	case 0:
		u = 20276568
		goto f
	case 1:
		goto V
	default:
	}
	r = f + b
	j = f
W:
	ad = 127
	if uint32(r) <= uint32(j) {
		t = ad
		goto g
	}
	if j&3 == 0 {
		goto X
	}
	s = j
Y:
	az = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if -1 < az {
		j = s + 1
		goto W
	}
Z:
	t = 255
g:
	g = Fn3041(m, b, t)
	a = m.M
	if g != 0 {
		goto aa
	}
	e = 0
	goto a
V:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ab = aa & 255
	if aa < 0 {
		goto ab
	}
	ac = ab*24 + 20303428
ac:
	e = ac
	goto a
ab:
	ac = ab<<5 + 20302404
	goto ac
X:
	k = j
ad:
	ae = k + 4
	if uint32(r) < uint32(ae) {
		goto ae
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay&-2139062144 == 0 {
		k = ae
		goto ad
	}
	goto Z
ae:
	if k == r {
		t = ad
		goto g
	}
	s = k
	goto Y
aa:
	af = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if af&32 == 0 {
		goto af
	}
	if af&64 != 0 {
		goto ag
	}
	ag = 28
ah:
	ah = g + ag
ai:
	if b == 0 {
		u = g
		goto f
	}
	base.MemoryCopy(m, ah, f, b)
	e = g
	goto a
af:
	aA = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ah = aA
	goto ai
ag:
	ag = 20
	goto ah
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, n, L, o, e, t, g, u, h, N, O, P, c, Q, R, S int32
	var v, T, w, i, U, V, W, d, X, Y, Z, x, aa, ab, b, ac int32
	var ad, ae, j, af, y, z, A, B, ag, p, q, C, ah, k, D, E int32
	var ai, F, l, G, H, r, aj, I, ak, J, s, al, f int32
	_, _ = T, aa
	K = m.G0
	n = K - 16
	m.G0 = n
	if l3 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = L + l2
c:
	e = 0
	t = Fn4243(m, l1, l2, e, l3, 20227740, 2, 3, e, e, n+4)
	a = m.M
	if t == e {
		f = e
		goto a
	}
	g = t
	u = o
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&16 != 0 {
		goto j
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	if h != 20199788 {
		goto k
	}
	v = 16921210
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938035
	T = Fn4102(m, Q, 16849158, c)
	a = m.M
	m.G0 = c + 16
	f = 0
a:
	m.G0 = n + 16
	return f
h:
	if l1 == 0 {
		o = l2
		goto c
	}
	if l2&-2 != 2 {
		o = l2
		goto c
	}
	g = l1
	u = l2
	goto i
j:
	w = 4
	i = *(*int32)(unsafe.Add(a, uint32(g+w)))
	U = *(*int32)(unsafe.Add(a, uint32(i+w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 != 0 {
		goto m
	}
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	if i != 20199788 {
		goto n
	}
	x = 16921210
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938035
	aa = Fn4102(m, X, 16849158, d)
	a = m.M
	m.G0 = d + 16
	f = 0
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(h+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	v = S
	goto l
m:
	if u == 2 {
		s = -1
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b = Fn506(m, ab)
	a = m.M
	if b == 0 {
		goto p
	}
	if b != 0 {
		goto q
	}
	Fn4146(m, 16961948, 714)
	a = m.M
e:
	F = -1
r:
	l = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	if l != -1 {
		s = l
		goto d
	}
p:
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if I == r {
		J = r
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ak
s:
	if J != 0 {
		f = r
		goto a
	}
	s = -1
d:
	al = Fn3184(m, l0, h, i, s)
	a = m.M
	f = al
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	x = Z
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&1 == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, ae, 16952475)
		a = m.M
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		af = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = af * (1 - j&3)
		goto f
	}
	y = 3
	z = int32(uint32(j) >> (uint(y) % 32))
	A = j & y
	B = z<<2 + b
	ag = *(*int32)(unsafe.Add(a, uint32(B+8)))
	p = ag
	q = B + 4
	C = z + -1
t:
	if 3 < uint32(p) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	k = ah | p<<30
	D = C + -1
	if 0 < D {
		p = k
		q = q + -4
		C = D
		goto t
	}
	if k < 0 {
		goto u
	}
	l = k * (1 - A)
	goto f
b:
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ai, 16803312)
	a = m.M
	goto e
u:
	if uint32(A) < 2 {
		goto b
	}
	E = -2147483648
	if k == E {
		F = E
		goto r
	}
	goto b
	goto b
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, d, K, j, c, t, k, l, n, o, L, b, N, O, P, f int32
	var Q, u, v, w, x, R, p, q, y, S, g, z, A, T, B, h int32
	var C, D, r, U, E, V, F, G, s, i, H, W, I, X, Y, Z int32
	var aa, ab, ac, e int32
	_ = ac
	J = m.G0
	d = J - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = K + l2
c:
	c = 0
	t = Fn4243(m, l1, l2, c, l3, 20227816, c, 2, c, c, d+8)
	a = m.M
	if t == c {
		e = c
		goto a
	}
	k = t
	l = j
h:
	if l != 0 {
		goto i
	}
	H = -1
j:
	W = Fn3189(m, l0, 0, H)
	a = m.M
	e = W
a:
	m.G0 = d + 16
	return e
g:
	if l1 == 0 {
		j = l2
		goto c
	}
	if 3 <= uint32(l2) {
		j = l2
		goto c
	}
	k = l1
	l = l2
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if X&16 == 0 {
		goto l
	}
	Y = Fn3189(m, l0, i, s)
	a = m.M
	e = Y
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n != 0 {
		goto m
	}
	o = 20199788
n:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b = Fn506(m, L)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4146(m, 16961948, 714)
	a = m.M
d:
	B = -1
q:
	h = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if h != -1 {
		s = h
		i = o
		goto r
	}
o:
	r = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if E == r {
		F = r
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = V
s:
	if F != 0 {
		e = r
		goto a
	}
	G = o
t:
	s = -1
	i = G
r:
	if i != 20199788 {
		goto k
	}
	H = s
	goto j
m:
	if l == 1 {
		G = n
		goto t
	}
	o = n
	goto n
p:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, P, 16952475)
		a = m.M
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(f)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = Q * (1 - f&3)
		goto e
	}
	u = 3
	v = int32(uint32(f) >> (uint(u) % 32))
	w = f & u
	x = v<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(x+8)))
	p = R
	q = x + 4
	y = v + -1
u:
	if 3 < uint32(p) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	g = S | p<<30
	z = y + -1
	if 0 < z {
		p = g
		q = q + -4
		y = z
		goto u
	}
	if g < 0 {
		goto v
	}
	h = g * (1 - w)
	goto e
b:
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, T, 16803312)
	a = m.M
	goto d
v:
	if uint32(w) < 2 {
		goto b
	}
	A = -2147483648
	if g == A {
		B = A
		goto q
	}
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = Fn4102(m, ab, 16856731, d)
	a = m.M
	e = aa
	goto a
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, d, K, j, c, t, k, l, n, o, L, b, N, O, P, f int32
	var Q, u, v, w, x, R, p, q, y, S, g, z, A, T, B, h int32
	var C, D, r, U, E, V, F, G, s, i, H, W, I, X, Y, Z int32
	var aa, ab, ac, e int32
	_ = ac
	J = m.G0
	d = J - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = K + l2
c:
	c = 0
	t = Fn4243(m, l1, l2, c, l3, 20227892, c, 2, c, c, d+8)
	a = m.M
	if t == c {
		e = c
		goto a
	}
	k = t
	l = j
h:
	if l != 0 {
		goto i
	}
	H = -1
j:
	W = Fn3192(m, l0, 0, H)
	a = m.M
	e = W
a:
	m.G0 = d + 16
	return e
g:
	if l1 == 0 {
		j = l2
		goto c
	}
	if 3 <= uint32(l2) {
		j = l2
		goto c
	}
	k = l1
	l = l2
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if X&16 == 0 {
		goto l
	}
	Y = Fn3192(m, l0, i, s)
	a = m.M
	e = Y
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n != 0 {
		goto m
	}
	o = 20199788
n:
	L = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b = Fn506(m, L)
	a = m.M
	if b == 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
	Fn4146(m, 16961948, 714)
	a = m.M
d:
	B = -1
q:
	h = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if h != -1 {
		s = h
		i = o
		goto r
	}
o:
	r = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if E == r {
		F = r
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = V
s:
	if F != 0 {
		e = r
		goto a
	}
	G = o
t:
	s = -1
	i = G
r:
	if i != 20199788 {
		goto k
	}
	H = s
	goto j
m:
	if l == 1 {
		G = n
		goto t
	}
	o = n
	goto n
p:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, P, 16952475)
		a = m.M
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(f)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		h = Q * (1 - f&3)
		goto e
	}
	u = 3
	v = int32(uint32(f) >> (uint(u) % 32))
	w = f & u
	x = v<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(x+8)))
	p = R
	q = x + 4
	y = v + -1
u:
	if 3 < uint32(p) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	g = S | p<<30
	z = y + -1
	if 0 < z {
		p = g
		q = q + -4
		y = z
		goto u
	}
	if g < 0 {
		goto v
	}
	h = g * (1 - w)
	goto e
b:
	T = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, T, 16803312)
	a = m.M
	goto d
v:
	if uint32(w) < 2 {
		goto b
	}
	A = -2147483648
	if g == A {
		B = A
		goto q
	}
	goto b
l:
	Z = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = Fn4102(m, ab, 16856731, d)
	a = m.M
	e = aa
	goto a
}
func Fn3298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Z, aa, ab, i, ac, u, v, w, x, ad, n, o, y, ae, j int32
	var z, A, af, B, k, C, D, p, ag, E, ah, F, q, G, H, I int32
	var ai, J, K, L, N, O, P, Q, g, R, S, aj, T, r, U, ak int32
	var V, W, h, s, d, e, t, X, Y, al, b, am, an, ao, f, ap int32
	var aq, l int32
	c = Fn506(m, l1)
	a = m.M
	if c == 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
	Fn4146(m, 16961948, 714)
	a = m.M
d:
	B = -1
k:
	k = B
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	if k != -1 {
		q = k
		goto l
	}
i:
	p = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if E == p {
		F = p
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ah
m:
	if F != 0 {
		l = p
		goto a
	}
	q = -1
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G < q {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H != 20226624 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I <= 1073741823 {
		goto p
	}
	h = l0
b:
	return h
a:
	return l
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, ab, 16952475)
		a = m.M
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(i)) {
		ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
		k = ac * (1 - i&3)
		goto e
	}
	u = 3
	v = int32(uint32(i) >> (uint(u) % 32))
	w = i & u
	x = v<<2 + c
	ad = *(*int32)(unsafe.Add(a, uint32(x+8)))
	n = ad
	o = x + 4
	y = v + -1
q:
	if 3 < uint32(n) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	j = ae | n<<30
	z = y + -1
	if 0 < z {
		n = j
		o = o + -4
		y = z
		goto q
	}
	if j < 0 {
		goto r
	}
	k = j * (1 - w)
	goto e
c:
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, af, 16803312)
	a = m.M
	goto d
r:
	if uint32(w) < 2 {
		goto c
	}
	A = -2147483648
	if j == A {
		B = A
		goto k
	}
	goto c
n:
	s = 0
	d = q - G
	e = Fn3259(m, l0, d, s, 48)
	a = m.M
	if e == s {
		l = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	X = int32(uint32(t)>>2) & 7
	if t&32 == 0 {
		goto s
	}
	if t&64 != 0 {
		goto t
	}
	Y = 28
u:
	b = e + Y
v:
	switch X + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+d<<2)))
	f = ao
g:
	switch f + -43 {
	case 0, 2:
		goto y
	default:
		l = e
		goto a
	}
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if ai&16 != 0 {
		goto z
	}
	Fn4146(m, 16962116, 2441)
	a = m.M
	h = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	h = l0
	goto b
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if K&64 != 0 {
		Q = 127
		goto A
	}
	L = 2
	N = int32(uint32(K)>>(uint(L)%32)) & 7
	if N == L {
		goto B
	}
	O = 1114111
C:
	if N == 1 {
		goto D
	}
	P = O
E:
	Q = P
A:
	g = Fn3041(m, J, Q)
	a = m.M
	if g != 0 {
		goto F
	}
	h = 0
	goto b
B:
	O = 65535
	goto C
D:
	P = 255
	goto E
F:
	R = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if R&32 == 0 {
		goto G
	}
	if R&64 != 0 {
		goto H
	}
	S = 28
I:
	T = g + S
J:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&32 == 0 {
		goto K
	}
	if r&64 != 0 {
		goto L
	}
	U = 28
M:
	V = l0 + U
N:
	W = int32(uint32(r)>>2) & 7 * J
	if W == 0 {
		goto O
	}
	base.MemoryCopy(m, T, V, W)
O:
	h = g
	goto b
G:
	aj = *(*int32)(unsafe.Add(a, uint32(g+28)))
	T = aj
	goto J
H:
	S = 20
	goto I
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	V = ak
	goto N
L:
	U = 20
	goto M
s:
	al = *(*int32)(unsafe.Add(a, uint32(e+28)))
	b = al
	goto v
t:
	Y = 20
	goto u
x:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b+d<<1))))
	f = an
	goto g
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	f = am
	goto g
y:
	switch X + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = 48
h:
	l = e
	goto a
Q:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	aq = 48
	*(*uint16)(unsafe.Add(a, uint32(b+d<<1))) = uint16(aq)
	goto h
P:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	ap = 48
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ap)
	goto h
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, p, q, K, at, c, L, r, s, au, av, N, aw, O int32
	var P, j, t, ax, u, Q, R, ay, S, d, T, v, w, az, aA, U int32
	var aB, V, W, k, x, aC, y, X, aD, Y, e, Z, z, A, aE, aF int32
	var aa, aG, ab, ac, l, B, aH, C, ad, ae, aI, af, f, ag, D, E int32
	var aJ, aK, ah, aL, ai, aj, n, F, g, aM, G, aN, aO, ak, h, al int32
	var H, I, aP, aQ, am, aR, an, ao, o, J, i, ap, aq int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, bc, bd, be, bf, bg int64
	ar = m.G0
	b = ar - 80
	m.G0 = b
	switch l2 + -1 {
	default:
		g = 2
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
	case 8:
		goto o
	case 9:
		goto p
	}
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	G = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	aN = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[56])))
	aO = m.G0
	ak = 16
	h = aO - ak
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	al = G + 8
	be = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(h))) = be
	H = -1
	I = G + ak
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	aQ = Fn3827(m, h, aP+1)
	a = m.M
	if aQ == H {
		J = H
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = aR
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ao
	if ao == 0 {
		J = H
		goto c
	}
	o = am + an*44
	*(*int32)(unsafe.Add(a, uint32(o))) = 54
	*(*int32)(unsafe.Add(a, uint32(o+4))) = aN | g<<5
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = bg
	J = 0
c:
	m.G0 = h + 16
	i = J
b:
	m.G0 = b + 80
	ap = -1
	if i == ap {
		goto q
	}
	aq = 0
r:
	return aq
h:
	g = 3
	goto a
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	C = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	ad = 1
	ae = b + 64
	aI = m.G0
	af = 16
	f = aI - af
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	ag = C + 8
	a9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a9
	D = -1
	E = C + af
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = Fn3827(m, f, aJ+ad)
	a = m.M
	if aK == D {
		F = D
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = aL
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	if aj == 0 {
		F = D
		goto d
	}
	n = ah + ai*44
	*(*int32)(unsafe.Add(a, uint32(n))) = 55
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ad
	ba = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = bb
	F = 0
d:
	m.G0 = f + 16
	i = F
	goto b
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	y = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	X = b + 48
	aD = m.G0
	Y = 16
	e = aD - Y
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	Z = y + 8
	a4 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a4
	z = -1
	A = y + Y
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = Fn3827(m, e, aE+1)
	a = m.M
	if aF == z {
		B = z
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y+12))) = aG
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac == 0 {
		B = z
		goto e
	}
	l = aa + ab*44
	*(*int32)(unsafe.Add(a, uint32(l))) = 55
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 0
	a5 = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = a6
	B = 0
e:
	m.G0 = e + 16
	i = B
	goto b
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	u = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	Q = 1
	R = b + 32
	ay = m.G0
	S = 16
	d = ay - S
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	T = u + 8
	aZ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aZ
	v = -1
	w = u + S
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = Fn3827(m, d, az+Q)
	a = m.M
	if aA == v {
		x = v
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(u+12))) = aB
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = W
	if W == 0 {
		x = v
		goto f
	}
	k = U + V*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 73
	*(*int32)(unsafe.Add(a, uint32(k+4))) = Q
	a0 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = a1
	x = 0
f:
	m.G0 = d + 16
	i = x
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(as+28)))
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aT
	q = 16
	K = b + q
	at = m.G0
	c = at - q
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	L = p + 8
	aU = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aU
	r = -1
	s = p + q
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	av = Fn3827(m, c, au+1)
	a = m.M
	if av == r {
		t = r
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aw
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P == 0 {
		t = r
		goto g
	}
	j = N + O*44
	*(*int32)(unsafe.Add(a, uint32(j))) = 73
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 0
	aV = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = aW
	t = 0
g:
	m.G0 = c + 16
	i = t
	goto b
l:
	g = 5
	goto a
k:
	g = 4
	goto a
j:
	g = 1
	goto a
i:
	g = 0
	goto a
q:
	aq = ap
	goto r
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, ai, aj, ak, al, z, A, p, h int32
	var i, am, an, B, b, C, D, E, F, G, H, I, J, q, K, ao int32
	var L, ap, j, k, r, aq, ar, as, s, at, N, O, t, u, P, e int32
	var Q, R, au, S, l, f, T, U, g, v, av, n, V, w, W, x int32
	var aw, X, o, Y, Z, y, d int32
	var aa, ax, ay int64
	_, _, _ = ai, al, as
	ab = m.G0
	c = ab - 48
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ac == 20234568 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, ad, 16951150)
	a = m.M
	d = -1
a:
	m.G0 = c + 48
	return d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 20234908 {
		af = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, af, 16951189)
		a = m.M
		d = -1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ag != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
		ah = *(*int32)(unsafe.Add(a, _consts[7]))
		ai = Fn4102(m, ah, 16936166, c+32)
		a = m.M
		d = -1
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l0 != aj {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
		ak = *(*int32)(unsafe.Add(a, _consts[2]))
		al = Fn4102(m, ak, 16874032, c+16)
		a = m.M
		d = -1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(z+136)))
	if A != 0 {
		r = A
		goto e
	}
	p = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	if i == p {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58]))) = an + -1
	Fn2196(m, i)
	a = m.M
	b = i
m:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = aa
	*(*int64)(unsafe.Add(a, uint32(b+8))) = aa
	C = Fn4291(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	if C != 0 {
		goto n
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		j = D
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		j = D
		goto c
	}
	Fn2143(m, b)
	a = m.M
	k = 0
o:
	if k == 0 {
		r = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z+136))) = k
	r = k
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if r == aq {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = Fn4102(m, ar, 16787396, c)
	a = m.M
	d = -1
	goto a
c:
	k = j
	goto o
l:
	B = Fn4219(m, 20234224)
	a = m.M
	if B == 0 {
		j = p
		goto c
	}
	b = B
	goto m
n:
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	K = b + -4
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ao&3
	L = G + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	j = b
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if s != 0 {
		goto q
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = at
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+136)))
	if O != 0 {
		u = O
		goto f
	}
	t = Fn3961(m)
	a = m.M
	if t != 0 {
		goto r
	}
	v = -1
g:
	d = v
	goto a
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = av
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(n+136)))
	if V != 0 {
		W = V
		goto h
	}
	w = Fn3961(m)
	a = m.M
	if w != 0 {
		goto s
	}
	y = -1
i:
	d = y
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(u+12)))
	e = Fn4285(m, P, l0)
	a = m.M
	if e == 0 {
		g = -1
		goto b
	}
	if P != e {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	Fn2143(m, e)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn4110(m, au, l0)
	a = m.M
	v = -1
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(N+136))) = t
	u = t
	goto f
b:
	v = g
	goto g
t:
	S = u + 12
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	f = 0
	if l == f {
		g = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		g = f
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		g = f
		goto b
	}
	Fn2143(m, l)
	a = m.M
	g = f
	goto b
h:
	x = W + 12
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	X = Fn4282(m, aw, l0, s)
	a = m.M
	if X != 0 {
		goto u
	}
	y = -1
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(n+136))) = w
	W = w
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = s
	ax = *(*int64)(unsafe.Add(a, uint32(n+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(n+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if o == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto d
	}
	Fn2143(m, o)
	a = m.M
d:
	y = 0
	goto i
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, f, A, k, l, p, B, q, r, b, g, n, i, s, C, t int32
	var d, o, u, v, D, c, j, E, w, x, h, e, F, y int32
	var G int64
	_, _, _ = B, E, F
	z = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+int32(uint32(z)>>7)&4)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == 0 {
		goto h
	}
	k = f + 8
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != 0 {
		goto i
	}
	p = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(p)
	if l != 0 {
		B = Fn4594(m, k, -1, 1)
		a = m.M
	}
h:
	q = f + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto b
	}
	b = r
c:
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if n == 20199788 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if i < 1 {
		goto e
	}
	if 1073741824 <= uint32(i) {
		goto d
	}
	if i == 1073741823 {
		goto k
	}
	s = i
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = s
d:
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if C == l2 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t != 0 {
		b = t
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D == 0 {
		goto a
	}
	c = f + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = base.B2i32(j == 1)
	if j == 1 {
		goto o
	}
	w = j
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	if j == 1 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x&1 == 0 {
		goto f
	}
	h = x
q:
	if h&2 == 0 {
		goto r
	}
	Fn4673(m, c, 1904, c)
	a = m.M
a:
	return
i:
	p = l
	goto j
m:
	G = *(*int64)(unsafe.Add(a, uint32(b+20)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto n
e:
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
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
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	Fn2143(m, g)
	a = m.M
g:
	Fn2360(m, b)
	a = m.M
	if d != 0 {
		b = d
		goto c
	}
	goto b
k:
	s = 1073741824
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	goto t
o:
	w = 0
	goto p
f:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto f
r:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = base.B2i32(e == h&255)
	if e == h&255 {
		goto w
	}
	y = e
x:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	if e == h&255 {
		goto a
	}
	if e&1 != 0 {
		h = e
		goto q
	}
	goto v
w:
	y = 0
	goto x
}
func Fn4212(m *base.Module, l0 int32) {
	a := m.M
	var af, z, d, A, B, C, D, ag, E, F, G, H, ah, n, i, g int32
	var o, j, ai, p, I, J, aj, K, L, k, ak, al, N, O, q, P int32
	var Q, c, R, S, e, T, U, l, r, am, V, s, an, ao, b, t int32
	var ap, W, u, aq, h, ar, as, at, au, X, av, aw, ax, ay, az, aA int32
	var f, v, aB, Y, w, Z, aa, x, aC, y, aD, ab, ac, ad, ae int32
	_ = al
	af = m.G0
	z = 32
	d = af - z
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l0+3736)))
	if A&z != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+3816)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if C < 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	D = 0
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	E = 16961014
	if A&4 != 0 {
		goto h
	}
	F = 16893189
i:
	G = 16
	H = d + G
	ah = m.G0
	n = ah - G
	m.G0 = n
	i = Fn3106(m, E)
	a = m.M
	if i != 0 {
		goto j
	}
	l = -1
d:
	m.G0 = n + 16
	if l != 0 {
		r = 0
		am = m.G0
		V = 16
		s = am - V
		m.G0 = s
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
		Fn4119(m, 16877957, r, r)
		a = m.M
		m.G0 = s + V
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3736))))
	if an&4 == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+3816)))
	b = Fn2152(m, ao)
	a = m.M
	if b != 0 {
		goto k
	}
	t = 0
	ap = m.G0
	W = 16
	u = ap - W
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	Fn4119(m, 16931619, t, t)
	a = m.M
	m.G0 = u + W
a:
	m.G0 = d + 32
	return
h:
	F = 16877784
	goto i
j:
	g = Fn3051(m, E)
	a = m.M
	if g != 0 {
		goto l
	}
	e = -1
c:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		l = e
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		l = e
		goto d
	}
	Fn2143(m, i)
	a = m.M
	l = e
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	o = -1
	j = Fn3063(m, F, H)
	a = m.M
	if j == 0 {
		c = o
		goto b
	}
	ai = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if p == ai {
		goto m
	}
	I = p + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto n
	}
m:
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, aj, 16867002)
	a = m.M
	c = o
b:
	if g == 0 {
		e = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		e = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		e = c
		goto c
	}
	Fn2143(m, g)
	a = m.M
	e = c
	goto c
n:
	K = 5576
	Fn4605(m, J+K)
	a = m.M
	L = 0
	k = Fn3419(m, p, ag, j, i, D, g, D, L, L)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	al = Fn4608(m, ak+K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto e
	}
	Fn2143(m, j)
	a = m.M
e:
	if k == 0 {
		c = o
		goto b
	}
	q = 0
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		c = q
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		c = q
		goto b
	}
	Fn2143(m, k)
	a = m.M
	c = q
	goto b
k:
	aq = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	if ar == aq {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	au = Fn3091(m, b, as, at)
	a = m.M
	f = au
f:
	if f != 0 {
		goto p
	}
	v = 0
	aB = m.G0
	Y = 16
	w = aB - Y
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	Fn4119(m, 16931619, v, v)
	a = m.M
	m.G0 = w + Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
p:
	x = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = f + x
	aC = m.G0
	y = aC - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn5015(m, 20300948, aD, 17055722, d)
	a = m.M
	m.G0 = y + x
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
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
o:
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	if X != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
		aw = Fn3092(m, b, X, av)
		a = m.M
		f = aw
		goto f
	}
	ax = Fn4788(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	az = Fn3093(m, ay)
	a = m.M
	aA = Fn3089(m, b, az, 0)
	a = m.M
	f = aA
	goto f
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bc, b, c, T, U, V, W, bd, X, Y, o, Z, aa, ab, p int32
	var ac, ad, ae, q, af, ag, ah, r, ai, aj, be, ak, d, bf, bg, bh int32
	var G, al, H, am, bi, s, bj, t, bk, an, ao, bl, bm, ap, aq, bn int32
	var bo, bp, bq, ar, br, bs, bt, bu, bv, g, as, bw, bx, by, bz, bA int32
	var I, at, bB, au, av, aw, f, ax, ay, u, az, aA, bC, v, aB, aC int32
	var bD, bE, w, bF, aD, aE, aF, J, x, y, K, aG, bG, aH, bH, aI int32
	var bI, L, aJ, bJ, z, N, bK, bL, h, aK, aL, i, aM, aN, j, aO int32
	var aP, aQ, aR, aS, aT, O, bM, e, bN, P, bO, bP, bQ, Q, aU, bR int32
	var k, aV, aW, R, bS, A, aX, aY, l, aZ, bT, bU, bV, n, a0, B int32
	var a1, a2, a3, C, a4, a5, a6, D, a7, a8, a9, E, ba, bb, S, bW int32
	var bX int32
	_, _, _, _, _, _, _ = bh, bj, bk, bq, bA, bE, bF
	F = 0
	bc = m.G0
	b = bc - 48
	m.G0 = b
	c = b + 16
	T = Fn3092(m, l1, 16899167, F)
	a = m.M
	if T != 0 {
		goto z
	}
	W = -1
A:
	if W < 0 {
		S = F
		goto r
	}
	if l3 == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = Fn3113(m, bd, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	if X != 0 {
		goto s
	}
	Y = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	Fn2143(m, o)
	a = m.M
f:
	ab = b + 20
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto g
	}
	Fn2143(m, p)
	a = m.M
g:
	ae = b + 24
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto h
	}
	Fn2143(m, q)
	a = m.M
h:
	ah = b + 28
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	if r == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto i
	}
	Fn2143(m, r)
	a = m.M
i:
	S = F
r:
	m.G0 = b + 48
	return S
B:
	bW = *(*int32)(unsafe.Add(a, _consts[31]))
	bX = Fn12624(m, bW)
	a = m.M
	Fn4722(m, bX, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + 1
C:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 17281752
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	W = V
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	be = m.G0
	ak = 32
	d = be - ak
	m.G0 = d
	bf = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+ak)))
	bh = 1924
	G = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if G != 0 {
		goto D
	}
	al = 1
E:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(al)
	if G == 0 {
		goto F
	}
	Fn4609(m, 20246116)
	a = m.M
F:
	H = 0
	am = Fn4366(m, bg, bf, H)
	a = m.M
	if am == H {
		s = H
		goto G
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am+12)))
	s = bi
G:
	bj = 1924
	t = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bk = base.B2i32(t == 1)
	if t == 1 {
		goto H
	}
	an = t
I:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(an)
	if t == 1 {
		goto J
	}
	Fn4610(m, 20246116)
	a = m.M
J:
	if s != 0 {
		goto K
	}
	g = 0
j:
	m.G0 = d + 32
	if g != 0 {
		n = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if as == 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bw != 0 {
		n = 0
		goto b
	}
L:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bx == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bA = 1924
	I = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if I != 0 {
		goto M
	}
	at = 1
N:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(at)
	if I == 0 {
		goto O
	}
	Fn4609(m, 20246116)
	a = m.M
O:
	bB = *(*int32)(unsafe.Add(a, _consts[66]))
	if bB == 0 {
		goto k
	}
	au = 0
	av = Fn4366(m, by, bz, au)
	a = m.M
	if av == au {
		goto k
	}
	aw = av + 12
	f = *(*int32)(unsafe.Add(a, uint32(aw)))
	if f == 0 {
		goto k
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == ax {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	if u == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto l
	}
	Fn2143(m, u)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
P:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(bC+16)))
	if v == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto m
	}
	Fn2143(m, v)
	a = m.M
m:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bD+16))) = 0
	Fn2360(m, f)
	a = m.M
k:
	bE = 1924
	w = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	bF = base.B2i32(w == 1)
	if w == 1 {
		goto Q
	}
	aD = w
R:
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(aD)
	if w == 1 {
		goto t
	}
	Fn4610(m, 20246116)
	a = m.M
t:
	if l3 != 0 {
		aZ = l3
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, _consts[67]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 0 {
		goto S
	}
	J = aF
	x = aE + 4
T:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = 0
	aG = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if aG&64 == K {
		L = K
		goto v
	}
	bG = Fn12684(m, J)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if bG != aH {
		L = K
		goto v
	}
	if aG&32 == 0 {
		goto U
	}
	aI = y + 20
V:
	bI = Fn12674(m, aI, J, aH)
	a = m.M
	L = base.B2i32(bI == 0)
v:
	if L != 0 {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aJ != 0 {
		J = aJ
		x = x + 8
		goto T
	}
S:
	bJ = m.G0
	z = bJ - 16
	m.G0 = z
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 0 {
		goto X
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[14]))
	h = Fn3051(m, 16792253)
	a = m.M
	if h == bK {
		goto a
	}
	Fn4106(m, N, bL, h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL == 0 {
		aS = h
		goto w
	}
a:
	m.G0 = z + 16
	n = 0
b:
	a0 = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(a0)))
	if B == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto n
	}
	Fn2143(m, B)
	a = m.M
n:
	a3 = b + 20
	C = *(*int32)(unsafe.Add(a, uint32(a3)))
	if C == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto o
	}
	Fn2143(m, C)
	a = m.M
o:
	a6 = b + 24
	D = *(*int32)(unsafe.Add(a, uint32(a6)))
	if D == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto p
	}
	Fn2143(m, D)
	a = m.M
p:
	a9 = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(a9)))
	if E == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto q
	}
	Fn2143(m, E)
	a = m.M
q:
	S = n
	goto r
D:
	al = G
	goto E
H:
	an = 0
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	ao = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bm = Fn3114(m, bl)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3864)))
	if aq < ao {
		goto x
	}
	if aq != 0 {
		goto Y
	}
	bn = Fn4823(m, ap, 256)
	a = m.M
	if bn == 0 {
		goto x
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[68]))
	bq = Fn4102(m, bp, 16810184, d+16)
	a = m.M
	g = bo
	goto j
x:
	ar = Fn4422(m, l0, s, b+16)
	a = m.M
	if ar == 0 {
		g = ao
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bs = Fn4788(m, br)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(bs+152)))
	if bt == 0 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	Fn5038(m, 17060266, d)
	a = m.M
Z:
	g = ar
	goto j
M:
	at = I
	goto N
Q:
	aD = 0
	goto R
u:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+3848)))
	if bU == 0 {
		goto B
	}
	bV = Fn4377(m, l0, aZ, b+16, l2)
	a = m.M
	n = bV
	goto b
W:
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if aT != 0 {
		aZ = aT
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bM = m.G0
	e = bM - 16
	m.G0 = e
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(bN+3848)))
	if P != 0 {
		goto aa
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4114(m, l0, bP, 16845845)
	a = m.M
	l = bO
c:
	m.G0 = e + 16
	n = l
	goto b
U:
	bH = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aI = bH
	goto V
w:
	Fn2143(m, aS)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(z))) = l1
	i = Fn3069(m, 16944980, z)
	a = m.M
	if i == 0 {
		goto a
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[69]))
	j = Fn4142(m, N, aN, i, l1, aM, aM)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto y
	}
	Fn2143(m, i)
	a = m.M
y:
	if j == 0 {
		goto a
	}
	Fn4106(m, N, aN, j)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto a
	}
	aS = j
	goto w
aa:
	bQ = Fn507(m, P, O, e+12)
	a = m.M
	if bQ < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if aU == 20199196 {
		l = Q
		goto c
	}
	bR = Fn2626(m, aU, 20199196)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bR != 0 {
		l = k
		goto c
	}
	if k == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto e
	}
	Fn2143(m, k)
	a = m.M
e:
	R = Fn2090(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	if R == 0 {
		goto d
	}
	bS = Fn509(m, P, O, R)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bS == 0 {
		l = A
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	Fn2143(m, A)
	a = m.M
d:
	l = 0
	goto c
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, d, g, f, e, u, v, h, w, x, b, y, z, A, B int32
	var C, D, E, F, i, G, H, I, j, k, l, n, o, J, K, p int32
	var L, N int32
	var q, O, P, r, s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	Fn4466(m, l1)
	a = m.M
	d = 17281812
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	f = l2 + g
	e = l1 + g
	u = *(*int32)(unsafe.Add(a, uint32(d+-28)))
	switch u {
	default:
	case 2:
		goto f
	case 4, 5, 6, 7, 8, 9:
		goto g
	case 10, 11:
		goto h
	case 12:
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
a:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != 0 {
		d = d + 36
		goto e
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
c:
	m.G0 = c + 16
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2360(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto a
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = Fn4461(m, e, f, 0)
	a = m.M
	if -1 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783067
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	w = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if y == w {
		goto j
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
k:
	C = *(*int32)(unsafe.Add(a, _consts[71]))
	if C == 0 {
		goto l
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
b:
	m.G0 = b + 80
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = G
	l = H
	n = I
	o = i
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	goto a
j:
	z = 0
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(A)
	Fn4753(m, b+64, 20244192)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == z {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	goto b
l:
	Fn4689(m, b+24, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if D == 0 {
		Fn4716(m, c, b+24, 0)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	Fn4716(m, c, b+24, b+8)
	a = m.M
	goto b
m:
	if h == 0 {
		p = 0
		goto d
	}
	j = Fn2365(m, h)
	a = m.M
	if j != 0 {
		p = j
		goto d
	}
	k = 0
	l = 16953999
	n = 16904084
	o = 1
	goto n
}
func Fn4628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, y, e, j, k, z, l, n, o, A, B, C, D, d, E, c int32
	var f, p, g, F, q, r, h, s, t, G, u, i, v, w, x, H int32
	_, _ = A, D
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if b == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	e = y - b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto d
	}
	if e < l1 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l0, l1)
f:
	k = l2 + 16
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + l1
	return
a:
	return
d:
	if l1 <= e {
		w = b
		goto c
	}
	d = l2 + 12
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if 16777216 < c {
		goto g
	}
	f = c + 1024
h:
	p = l1 - e
	if p < f {
		goto i
	}
	g = p
j:
	if g <= c^2147483647 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
	return
e:
	l = l2 + 24
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = 1
	A = Fn12645(m, n, o, b-n, j)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = Fn12645(m, l0, o, l1, C)
	a = m.M
	return
c:
	if l1 == 0 {
		goto l
	}
	base.MemoryCopy(m, w, l0, l1)
l:
	x = l2 + 16
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = H + l1
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	q = g + c
	r = Fn778(m, d, q)
	a = m.M
	if -1 < r {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
	Fn2143(m, h)
	a = m.M
b:
	if r == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	return
g:
	f = int32(uint32(c) >> 3)
	goto h
i:
	g = f
	goto j
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	u = 16
	i = G + u
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = i
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = i + q
	v = i + (b - F)
	*(*int32)(unsafe.Add(a, uint32(l2+u))) = v
	w = v
	goto c
}
func Fn4640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, l, d, n, e, o, A, B, p, C, D, g, E, F int32
	var G, h, q, H, r, I, s, i, j, t, J, u, v, f, k, w int32
	var x, b int32
	y = m.G0
	c = y - 32
	m.G0 = c
	if l3 != 0 {
		goto d
	}
	l = 0
e:
	if l3 != 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2&-2 == 2 {
		e = l1
		goto f
	}
b:
	d = 0
	n = Fn4243(m, l1, l2, d, l3, 20239780, 2, 3, d, d, c)
	a = m.M
	if n == d {
		b = d
		goto a
	}
	e = n
f:
	o = l + l2
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 3 <= l2 {
		goto g
	}
	i = o + -2
	j = 6
c:
	if i != 0 {
		goto h
	}
	v = 1
i:
	f = Fn4624(m, B, j, v)
	a = m.M
	if f != 0 {
		goto j
	}
	b = 0
a:
	m.G0 = c + 32
	return b
d:
	z = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	l = z
	goto e
g:
	p = o + -3
	C = *(*int32)(unsafe.Add(a, uint32(e+8)))
	D = m.G0
	g = D - 16
	m.G0 = g
	E = Fn1652(m, C, g+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == 0 {
		h = E
		goto k
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, G, 16791302)
	a = m.M
	h = -1
k:
	m.G0 = g + 16
	if h != -1 {
		i = p
		j = h
		goto c
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if r == q {
		s = q
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = I
l:
	if s == 0 {
		i = p
		j = -1
		goto c
	}
	b = 0
	goto a
h:
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(e+12)))
	u = Fn2162(m, J)
	a = m.M
	if u < t {
		b = t
		goto a
	}
	v = u
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	k = Fn872(m, 20303276, c+24, -2147483646, 0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = k
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = k
		goto a
	}
	Fn2143(m, f)
	a = m.M
	b = k
	goto a
}
func Fn4778(m *base.Module, l0 int32) {
	a := m.M
	var q, r, L, b, N, j, O, P, Q, k, R, S, s, f, T, U int32
	var V, W, c, X, t, Y, g, Z, aa, ab, ac, u, ad, v, w, ae int32
	var x, y, af, ag, z, ah, ai, aj, ak, e, A, al, l, n, B, am int32
	var o, h, an, C, p, ao, ap, D, aq, d, ar, E, as, i, at, au int32
	var av, aw, F, ax, G, H, ay, I, J, az, aA, K, aB int32
	_, _, _, _ = R, ac, an, aw
	q = l0 + 3656
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + -1
	if r != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+3660)))
	if L == 0 {
		goto a
	}
	b = Fn4779(m, l0, 2)
	a = m.M
	if b == 0 {
		goto b
	}
	N = m.G0
	j = N - 16
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, _consts[72]))
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if P != 0 {
		goto e
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(Q)
e:
	k = 20245360
	R = Fn12476(m, k)
	a = m.M
	S = Fn12477(m, k, 20131424)
	a = m.M
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = k
c:
	s = Fn12487(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	m.G0 = j + 16
	f = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = s
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V | 8
b:
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if X != 0 {
	}
	t = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y & -17
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	*(*int32)(unsafe.Add(a, _consts[17])) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4266(m, Z, c, g)
	a = m.M
f:
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if ab != 0 {
		goto i
	}
	Fn3721(m, b)
	a = m.M
i:
	Fn4267(m, b)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	u = 8
	ad = *(*int32)(unsafe.Add(a, uint32(b+u)))
	*(*int32)(unsafe.Add(a, _consts[17])) = ad
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&u != 0 {
		z = w
		goto j
	}
	ae = 0
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	if x == ae {
		goto k
	}
	y = x + 16
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af & -9
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = ag | 8
j:
	*(*int32)(unsafe.Add(a, uint32(v))) = z | 16
	ah = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if ah == 0 {
		goto d
	}
	Fn4009(m, b)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != ai {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if aj != ak {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e+3676))) = 1
	A = 0
	Fn4724(m, b, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+3724))) = b
	al = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(e+3728))) = al
	l = Fn4792(m, b)
	a = m.M
	if l == A {
		goto n
	}
	n = l
o:
	Fn4799(m, n)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if B != 0 {
		n = B
		goto o
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	Fn4801(m, am)
	a = m.M
	o = e + 20
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = base.B2i32(h == 1)
	if h == 1 {
		goto p
	}
	C = h
q:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(C)
	if h == 1 {
		goto r
	}
	Fn4610(m, o)
	a = m.M
r:
	Fn4793(m, l, 0)
	a = m.M
	p = b + 8
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4415(m, ao)
	a = m.M
	Fn4726(m, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4412(m, ap)
	a = m.M
	Fn4727(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4814(m, D)
	a = m.M
	Fn4761(m, D)
	a = m.M
	aq = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == aq {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if ar != 0 {
	}
	E = d + 16
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = as & -17
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = i
	*(*int32)(unsafe.Add(a, _consts[17])) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4266(m, at, d, i)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if au != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if av != 0 {
		goto v
	}
	Fn3721(m, c)
	a = m.M
v:
	Fn4267(m, c)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	F = 8
	ax = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, _consts[17])) = ax
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	G = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H&F != 0 {
		K = H
		goto w
	}
	ay = 0
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	if I == ay {
		goto x
	}
	J = I + 16
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = az & -9
x:
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = aA | 8
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = K | 16
	aB = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if aB == 0 {
		goto a
	}
	Fn4009(m, c)
	a = m.M
a:
	return
h:
	Fn4733(m, 16900908, 16915637)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn4733(m, 16900908, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn4733(m, 16867455, 16922710)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn4733(m, 16867455, 16791515)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = 0
	goto q
u:
	Fn4733(m, 16900908, 16915637)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn4733(m, 16900908, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, l, f, G, c, H, n, o, p, q, I, J, g, h, K int32
	var d, L, r, s, t, N, O, i int32
	var u, v, w, P, x, j, y, e, k, z, A, B, C, D, Q, R int64
	var E float64
	_ = J
	F = m.G0
	b = F - 32
	m.G0 = b
	l = 16
	f = b + l
	G = m.G0
	c = G - l
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	n = Fn12341(m, H, 1, c+8)
	a = m.M
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = n
	p = -1
f:
	m.G0 = c + 16
	if p == 0 {
		goto g
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	J = Fn4138(m, I, q, q)
	a = m.M
h:
	i = -1
a:
	m.G0 = b + 32
	return i
g:
	x = 9223372036854775807
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	y = j + 9223372036
	if uint64(y) < 18446744073 {
		goto i
	}
	e = j>>63 ^ x
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = base.I64_extend_i32_s(g)
	if g < 1 {
		goto k
	}
	if k^9223372036854775807 < e {
		A = x
		goto b
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + k
	if 18446744073 <= uint64(y) {
		goto d
	}
	h = 0
	if l1 == h {
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17039169
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = 4294967296
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	r = Fn12340(m, L, d+8)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	t = -1
m:
	m.G0 = d + 16
	if t != 0 {
		E = float64(1e-09)
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	E = base.F64_add(base.F64_mul(base.F64_convert_i32_s(N), float64(1e-09)), base.F64_convert_i64_s(R))
n:
	*(*float64)(unsafe.Add(a, uint32(l1+16))) = E
	i = h
	goto a
e:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	P = u - w*v
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(P)
	p = o
	goto f
i:
	e = j * 1000000000
	goto j
d:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, O, 16803517)
	a = m.M
	goto h
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
k:
	if g == 0 {
		goto c
	}
	z = int64(-9223372036854775807 - 1)
	if z-k <= e {
		goto c
	}
	A = z
	goto b
l:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	B = *(*int64)(unsafe.Add(a, uint32(d)+8))
	C = 1000000000
	D = base.I64_div_u_s(B, C)
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Q = B - D*C
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(Q)
	t = s
	goto m
}
func Fn4889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, l, f, G, c, H, n, o, p, q, I, J, g, h, K int32
	var d, L, r, s, t, N, O, u, P, Q, i int32
	var v, w, x, R, y, j, z, e, k, A, B, C, D, E, S, T int64
	_, _ = J, Q
	F = m.G0
	b = F - 32
	m.G0 = b
	l = 16
	f = b + l
	G = m.G0
	c = G - l
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	n = Fn12341(m, H, 1, c+8)
	a = m.M
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = n
	p = -1
g:
	m.G0 = c + 16
	if p == 0 {
		goto h
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	J = Fn4138(m, I, q, q)
	a = m.M
a:
	i = -1
b:
	m.G0 = b + 32
	return i
h:
	y = 9223372036854775807
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	z = j + 9223372036
	if uint64(z) < 18446744073 {
		goto i
	}
	e = j>>63 ^ y
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = base.I64_extend_i32_s(g)
	if g < 1 {
		goto k
	}
	if k^9223372036854775807 < e {
		B = y
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e + k
	if 18446744073 <= uint64(z) {
		goto e
	}
	h = 0
	if l1 == h {
		i = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 17039199
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = 1
	K = m.G0
	d = K - 16
	m.G0 = d
	L = *(*int32)(unsafe.Add(a, _consts[78]))
	r = Fn12340(m, L, d+8)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	t = -1
m:
	m.G0 = d + 16
	if t != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1+16))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(N), float64(1e-09)), base.F64_convert_i64_s(T))
	i = h
	goto b
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = 1000000000
	x = base.I64_div_u_s(v, w)
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	R = v - x*w
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(R)
	p = o
	goto g
i:
	e = j * 1000000000
	goto j
n:
	u = 0
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	Q = Fn4138(m, P, u, u)
	a = m.M
	goto a
e:
	O = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, O, 16803517)
	a = m.M
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto e
k:
	if g == 0 {
		goto d
	}
	A = int64(-9223372036854775807 - 1)
	if A-k <= e {
		goto d
	}
	B = A
	goto c
l:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	C = *(*int64)(unsafe.Add(a, uint32(d)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	S = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(S)
	t = s
	goto m
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, al, d, am, n, an, ao, ap, e, aq, ar, as, E, at, b, au int32
	var o, av, p, aw, F, q, ax, v, h, G, H, I, J, w, K, L int32
	var N, x, O, P, ay, k, Q, az, aA, aB, f, aC, aD, r, s, aE int32
	var aF, R, S, y, i, T, U, t, V, W, u, aG, aH, z, X, Y int32
	var Z, aa, ab, ac, A, ad, aI, ae, aJ, af, g, aK, B, ag, C, aL int32
	var aM, aN, aO, ah, D, aP, ai, l, aj, ak, c, aQ, aR int32
	_ = at
	j = 0
	al = m.G0
	d = al - 16
	m.G0 = d
	if j < l2 {
		goto j
	}
	am = Fn4244(m, 16796286, l2, 1, 2147483647)
	a = m.M
	if am == 0 {
		c = j
		goto a
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&16 != 0 {
		goto k
	}
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, _consts[14]))
	if n != 20199788 {
		goto l
	}
	E = 16921210
m:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16796286
	at = Fn4102(m, aq, 16849158, e)
	a = m.M
	m.G0 = e + 16
	c = j
a:
	m.G0 = d + 16
	return c
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	aR = Fn12624(m, aQ)
	a = m.M
	Fn4722(m, aR, 1, 16893735, 17038996, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b = Fn3113(m, n, d+12)
	a = m.M
	if b == 0 {
		c = j
		goto a
	}
	if b&3 == 0 {
		h = b
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 0 {
		goto o
	}
	Q = b - b
p:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q == az {
		goto q
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aB, 16868217)
	a = m.M
	c = aA
	goto a
l:
	ar = *(*int32)(unsafe.Add(a, uint32(n+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	E = as
	goto m
q:
	f = l2 + -1
	if f != 0 {
		goto r
	}
	g = 20310604
d:
	if g == 0 {
		c = j
		goto a
	}
	aK = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B == aK {
		goto n
	}
	ag = 20199788
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if C == 0 {
		l = ag
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C+3720)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[79])))
	if aM != 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	if aN == 0 {
		l = ag
		goto e
	}
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	aO = m.G0
	ah = 16
	D = aO - ah
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	aP = Fn5017(m, B, b, 16986242, d)
	a = m.M
	m.G0 = D + ah
	if aP < 0 {
		goto t
	}
	ai = 20199788
u:
	l = ai
e:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		c = l
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		c = l
		goto a
	}
	Fn2143(m, g)
	a = m.M
	c = l
	goto a
c:
	Q = k - b
	goto p
b:
	G = h + -5
	H = h + -4
v:
	I = 4
	J = G + I
	w = H + I
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = w
		goto v
	}
	N = J
	x = w
w:
	O = 1
	P = N + O
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ay != 0 {
		N = P
		x = x + O
		goto w
	}
	k = P
	goto c
o:
	o = b + 1
	if o&3 == 0 {
		h = o
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if av == 0 {
		k = o
		goto c
	}
	p = b + 2
	if p&3 == 0 {
		h = p
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		k = p
		goto c
	}
	F = 3
	q = b + F
	if q&F == 0 {
		h = q
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		k = q
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		k = v
		goto c
	}
	h = v
	goto b
r:
	if -1 < f {
		goto x
	}
	Fn4146(m, 16962061, 40)
	a = m.M
f:
	af = 0
y:
	g = af
	goto d
g:
	T = 0
	U = f
	t = T
	V = T
z:
	W = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1+4+t)))
	if V&W != 0 {
		z = W
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+85))))
	z = int32(uint32(aH&64) >> 6)
A:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
B:
	*(*int32)(unsafe.Add(a, uint32(i+t+16))) = u
	Y = U + -1
	if Y != 0 {
		U = Y
		t = t + 4
		V = z
		goto z
	}
	if z == 0 {
		af = i
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+3836)))
	ab = aa + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = i + -8
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	ad = i + -4
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac | aI&3
	ae = Z + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = A
	g = i
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	i = y
	goto g
x:
	if 20 < uint32(f) {
		goto C
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	r = aD + f<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	if s == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))) = aF + -1
	Fn2196(m, s)
	a = m.M
	y = s
	goto h
D:
	S = Fn4136(m)
	a = m.M
	if S != 0 {
		i = S
		goto g
	}
	goto f
i:
	R = Fn4221(m, 20217248, f)
	a = m.M
	if R != 0 {
		y = R
		goto h
	}
	goto f
C:
	if 536870907 < uint32(f) {
		goto D
	}
	goto i
t:
	ai = 0
	goto u
}
func Fn5127(m *base.Module) int32 {
	a := m.M
	var l, E, n, F, G, g, H, c, I, o, J, K, L, N, O, h int32
	var f, P, p, Q, R, S, T, U, i, q, e, r, b, s, t, V int32
	var W, u, X, j, v, w, x, y, Y, Z, z, aa, k, A, B, ab int32
	var C, D, d int32
	_, _ = O, U
	l = 0
	E = m.G0
	n = E - 256
	m.G0 = n
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = Fn2541(m, F, 20539608, 20430128, l)
	a = m.M
	if l <= G {
		goto e
	}
	d = 0
a:
	m.G0 = n + 256
	return d
e:
	g = 20539608
	H = m.G0
	c = H - 32
	m.G0 = c
	I = Fn2607(m, g)
	a = m.M
	o = Fn1800(m, I, 20295972)
	a = m.M
	if o != 0 {
		goto f
	}
	J = Fn4116(m)
	a = m.M
	if J != 0 {
		b = 0
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c))) = 20295972
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	O = Fn4102(m, N, 16860175, c)
	a = m.M
	b = L
b:
	m.G0 = c + 32
	if b == 0 {
		d = 0
		goto a
	}
	s = 16956645
	t = Fn12684(m, s)
	a = m.M
	if -1 < t {
		goto g
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, W, 16901505)
	a = m.M
	j = V
h:
	if j != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v <= 1073741823 {
		goto j
	}
	d = 0
	goto a
f:
	h = 0
	f = Fn1655(m, o)
	a = m.M
	if f < h {
		b = h
		goto b
	}
	P = Fn2607(m, g)
	a = m.M
	p = Fn1800(m, P, 20296004)
	a = m.M
	if p != 0 {
		goto k
	}
	Q = Fn4116(m)
	a = m.M
	if Q != 0 {
		b = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20296004
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	U = Fn4102(m, T, 16860175, c+16)
	a = m.M
	b = S
	goto b
k:
	i = 0
	q = Fn1655(m, p)
	a = m.M
	if q < i {
		b = i
		goto b
	}
	e = Fn4221(m, g, f)
	a = m.M
	if e == 0 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = q
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	if f == 0 {
		goto c
	}
	r = f << 2
	if r == 0 {
		goto c
	}
	base.MemoryFill(m, e+16, int32(0), r)
c:
	b = e
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	ab = m.G0
	C = ab - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	m.G0 = C + 16
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = D + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20199788
	d = b
	goto a
d:
	Fn2143(m, b)
	a = m.M
	d = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	x = 16785172
	y = Fn12684(m, x)
	a = m.M
	if -1 < y {
		goto n
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, Z, 16901505)
	a = m.M
	k = Y
o:
	if k != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 1073741823 {
		goto p
	}
	d = 0
	goto a
g:
	u = 0
	X = Fn3049(m, s, t, 1, u, u)
	a = m.M
	j = X
	goto h
j:
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		goto d
	}
	d = 0
	goto a
n:
	z = 0
	aa = Fn3049(m, x, y, 1, z, z)
	a = m.M
	k = aa
	goto o
p:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto d
	}
	d = 0
	goto a
}
func Fn5411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, e, p, q, r, s, b, O, P, Q, t, d, R, S, f int32
	var u, g, v, h, T, w, x, U, i, j, y, V, z, W, A, B int32
	var C, k, D, l, E, X, Y, F, G, n, H, I, J, K, o, c int32
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	e = N & 16777216
	if e == 0 {
		goto h
	}
	b = l2
i:
	if b != 0 {
		goto j
	}
	Fn4146(m, 16961948, 763)
	a = m.M
b:
	i = -1
d:
	j = i
k:
	if j != -1 {
		goto e
	}
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if z == y {
		A = y
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = W
l:
	if A == 0 {
		goto e
	}
	B = -1
	if e != 0 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	k = -1
	D = C + k
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		o = k
		goto c
	}
	c = k
a:
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
m:
	q = Fn506(m, l2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s != 0 {
		goto f
	}
	Fn2143(m, l2)
	a = m.M
f:
	if q != 0 {
		b = q
		goto i
	}
	return -1
c:
	Fn2143(m, b)
	a = m.M
	c = o
	goto a
e:
	l = 0
	if l1 < l {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < X {
		goto o
	}
n:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4115(m, Y, 16930464)
	a = m.M
	F = -1
	if e != 0 {
		c = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = F
		goto a
	}
	n = -1
	H = G + n
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == 0 {
		o = n
		goto c
	}
	c = n
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, Q, 16952475)
		a = m.M
		goto b
	}
	t = 8
	d = *(*int32)(unsafe.Add(a, uint32(b+t)))
	if !(uint32(t) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(b+12)))
		j = R * (1 - d&3)
		goto k
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4115(m, S, 16791257)
		a = m.M
		goto b
	}
	f = int32(uint32(d) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(b+f<<2+8)))
	if uint32(d) < 16 {
		i = u
		goto d
	}
	g = f<<2 + b + 4
	v = f + -1
	h = u
p:
	if 3 < uint32(h) {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	w = T | h<<30
	x = v + -1
	if 0 < x {
		g = g + -4
		v = x
		h = w
		goto p
	}
	i = w
	goto d
q:
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, U, 16901973)
	a = m.M
	goto b
g:
	if e != 0 {
		c = l
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = l
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = 0
	if J != 0 {
		c = K
		goto a
	}
	o = K
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(E+l1<<2))) = j
	goto g
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, e, p, q, r, s, b, O, P, Q, t, d, R, S, f int32
	var u, g, v, h, T, w, x, U, i, j, y, V, z, W, A, B int32
	var C, k, D, l, E, X, Y, F, G, n, H, I, J, K, o, c int32
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	e = N & 16777216
	if e == 0 {
		goto h
	}
	b = l2
i:
	if b != 0 {
		goto j
	}
	Fn4146(m, 16961948, 763)
	a = m.M
b:
	i = -1
d:
	j = i
k:
	if j != -1 {
		goto e
	}
	y = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if z == y {
		A = y
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = W
l:
	if A == 0 {
		goto e
	}
	B = -1
	if e != 0 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	k = -1
	D = C + k
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		o = k
		goto c
	}
	c = k
a:
	return c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
m:
	q = Fn506(m, l2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s != 0 {
		goto f
	}
	Fn2143(m, l2)
	a = m.M
f:
	if q != 0 {
		b = q
		goto i
	}
	return -1
c:
	Fn2143(m, b)
	a = m.M
	c = o
	goto a
e:
	l = 0
	if l1 < l {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < X {
		goto o
	}
n:
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4115(m, Y, 16930464)
	a = m.M
	F = -1
	if e != 0 {
		c = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = F
		goto a
	}
	n = -1
	H = G + n
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == 0 {
		o = n
		goto c
	}
	c = n
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, Q, 16952475)
		a = m.M
		goto b
	}
	t = 8
	d = *(*int32)(unsafe.Add(a, uint32(b+t)))
	if !(uint32(t) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(b+12)))
		j = R * (1 - d&3)
		goto k
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4115(m, S, 16791257)
		a = m.M
		goto b
	}
	f = int32(uint32(d) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(b+f<<2+8)))
	if uint32(d) < 16 {
		i = u
		goto d
	}
	g = f<<2 + b + 4
	v = f + -1
	h = u
p:
	if 3 < uint32(h) {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	w = T | h<<30
	x = v + -1
	if 0 < x {
		g = g + -4
		v = x
		h = w
		goto p
	}
	i = w
	goto d
q:
	U = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, U, 16901973)
	a = m.M
	goto b
g:
	if e != 0 {
		c = l
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		c = l
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = 0
	if J != 0 {
		c = K
		goto a
	}
	o = K
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(E+l1<<2))) = j
	goto g
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, J, e, k, l, n, o, b, K, f, L, N, O, p, q, P int32
	var r, s, t, Q, u, R, v, S, w, x, y, g, z, h, A, T int32
	var U, B, C, i, D, E, F, G, j, c int32
	var V, H, d int64
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	e = J & 16777216
	if e == 0 {
		goto g
	}
	b = l2
h:
	K = m.G0
	f = K - 16
	m.G0 = f
	if b != 0 {
		goto i
	}
	Fn4146(m, 16961948, 1635)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	if d != -1 {
		goto d
	}
	u = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if v == u {
		w = u
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = S
j:
	if w == 0 {
		goto d
	}
	x = -1
	if e != 0 {
		c = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		c = x
		goto a
	}
	g = -1
	z = y + g
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		j = g
		goto c
	}
	c = g
a:
	return c
g:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
k:
	l = Fn506(m, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto e
	}
	Fn2143(m, l2)
	a = m.M
e:
	if l != 0 {
		b = l
		goto h
	}
	return -1
c:
	Fn2143(m, b)
	a = m.M
	c = j
	goto a
d:
	h = 0
	if l1 < h {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < T {
		goto m
	}
l:
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4115(m, U, 16930464)
	a = m.M
	B = -1
	if e != 0 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = B
		goto a
	}
	i = -1
	D = C + i
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		j = i
		goto c
	}
	c = i
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&1 == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, O, 16952475)
		a = m.M
		d = -1
		goto b
	}
	p = 8
	q = *(*int32)(unsafe.Add(a, uint32(b+p)))
	if !(uint32(p) < uint32(q&-5)) {
		P = *(*int32)(unsafe.Add(a, uint32(b+12)))
		d = base.I64_extend_i32_u(P * (1 - q&3))
		goto b
	}
	r = 8
	s = 1
	t = 0
	Q = Fn1663(m, b, f+r, r, s, t, s)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if Q < t {
		goto n
	}
	H = V
o:
	d = H
	goto b
n:
	H = -1
	goto o
f:
	if e != 0 {
		c = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = 0
	if F != 0 {
		c = G
		goto a
	}
	j = G
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(A+l1<<3))) = d
	goto f
}
func Fn5436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, v, b, w, x, y, z, n, A, h, i, j, B, C, k, c int32
	var D, E, F, G, H, I, J, K, L, N, o, O, p, q, r, P int32
	var s, l, t, Q, u, R, e, S, T, d, U int32
	var f int64
	_ = R
	g = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	w = Fn515(m, l1, b, g)
	a = m.M
	if w != 0 {
		d = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 1 {
		goto g
	}
	Fn514(m, b)
	a = m.M
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, z, 16952443)
	a = m.M
	d = y
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto h
	}
	Fn514(m, b)
	a = m.M
h:
	m.G0 = b + 48
	return d
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = *(*int32)(unsafe.Add(a, uint32(A+4)))
	i = base.I32_div_s(n, h)
	j = i * h
	if n-j != 0 {
		Fn514(m, b)
		a = m.M
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, C, 16908624)
		a = m.M
		d = B
		goto a
	}
	if i < 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k^2147483647 < i {
		goto i
	}
	c = k + i
	D = base.I32_div_s(int32(2147483647), h)
	if c <= D {
		goto j
	}
i:
	Fn514(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn1131(m, E)
	a = m.M
	d = F
	goto a
c:
	Fn514(m, b)
	a = m.M
	d = 20199788
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if G < 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4115(m, I, 16811542)
	a = m.M
	e = -1
b:
	if e == -1 {
		Fn514(m, b)
		a = m.M
		d = g
		goto a
	}
	if j == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, S+k*h, T, j)
	goto c
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if J < c {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+16 <= K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		e = 0
		goto b
	}
e:
	if c == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2364(m, N)
		a = m.M
		o = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		e = o
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	r = 7
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < P {
		goto k
	}
	s = 3
l:
	l = c>>(uint(p)%32) + c + s
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(q)*base.I64_extend_i32_u(l))>>32)) != 0 {
		goto f
	}
	t = l * q
	if t < 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn2363(m, Q, t)
	a = m.M
	if u != 0 {
		goto m
	}
f:
	R = Fn4136(m)
	a = m.M
	e = -1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	e = 0
	goto b
k:
	s = r
	goto l
}
func Fn5437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, c, d, N, O, P, n, e, Q, R, S, T, U, V int32
	var W, o, X, p, q, r, Y, s, g, t, Z, u, aa, f, v, w int32
	var h, x, y, ab, ac, ad, z, A, B, C, D, E, F, G, H, I int32
	var i, ae, J, af, K, L, j int32
	_ = aa
	b = Fn570(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	k = Fn571(m, b)
	a = m.M
	if k == 0 {
		goto c
	}
	l = l0 + 20
	c = k
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, -1, c)
	a = m.M
	if P < 0 {
		goto d
	}
	n = 1
	e = d + n
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Q < n {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == R {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4115(m, S, 16811542)
	a = m.M
	f = -1
a:
	if f == -1 {
		goto d
	}
	v = d << 1
	w = 0
	if w < v {
		goto l
	}
	h = w
m:
	if h < d {
		goto n
	}
	x = d
o:
	if d < 0 {
		goto p
	}
	y = d
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, c)
	a = m.M
	if ad == 0 {
		goto r
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	B = -1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		j = B
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		j = B
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return -1
b:
	return j
c:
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
	i = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if J == i {
		K = i
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = af
s:
	if K != 0 {
		goto t
	}
	L = i
u:
	j = L
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
h:
	G = Fn571(m, b)
	a = m.M
	if G != 0 {
		c = G
		goto k
	}
	goto c
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T < e {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d+17 <= U {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if V != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
		f = 0
		goto a
	}
i:
	if e == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2364(m, W)
		a = m.M
		o = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		f = o
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(X+p)))
	r = 7
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < Y {
		goto v
	}
	s = 3
w:
	g = e>>(uint(p)%32) + e + s
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(q)*base.I64_extend_i32_u(g))>>32)) != 0 {
		goto j
	}
	t = g * q
	if t < 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = Fn2363(m, Z, t)
	a = m.M
	if u != 0 {
		goto x
	}
j:
	aa = Fn4136(m)
	a = m.M
	f = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	f = 0
	goto a
v:
	s = r
	goto w
l:
	h = v
	goto m
n:
	x = h
	goto o
p:
	y = x
	goto q
t:
	L = -1
	goto u
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, Y, Z, b, aa, ab, ac, h, ad, v, w, x, y, ae, n, o int32
	var z, af, i, A, B, ag, C, j, D, E, F, ah, G, ai, H, k int32
	var p, aj, ak, I, e, al, am, an, c, q, ao, ap, aq, J, d, ar int32
	var as, at, au, av, aw, ax, K, ay, L, N, O, az, P, r, Q, aA int32
	var R, aB, f, S, T, U, l, g, aC, s, V, W, aD, aE, aF, X int32
	var t int32
	_, _, _ = aj, an, aB
	if l2 == 2 {
		goto l
	}
	u = 2
	Y = Fn4244(m, 16789772, l2, u, u)
	a = m.M
	if Y == 0 {
		return 0
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, Z)
	a = m.M
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto n
	}
	Fn4146(m, 16961948, 714)
	a = m.M
c:
	C = -1
o:
	j = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	if j != -1 {
		k = j
		goto f
	}
m:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == F {
		H = F
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
p:
	if H == 0 {
		goto q
	}
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p != 0 {
		goto r
	}
	aj = 0
	ak = m.G0
	I = 16
	e = ak - I
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = 16962461
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 867
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, _consts[12]))
	an = Fn4107(m, al, am, 16881121, e)
	a = m.M
	m.G0 = e + I
	return 0
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, ac, 16952475)
		a = m.M
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(h)) {
		ad = *(*int32)(unsafe.Add(a, uint32(b+12)))
		j = ad * (1 - h&3)
		goto d
	}
	v = 3
	w = int32(uint32(h) >> (uint(v) % 32))
	x = h & v
	y = w<<2 + b
	ae = *(*int32)(unsafe.Add(a, uint32(y+8)))
	n = ae
	o = y + 4
	z = w + -1
s:
	if 3 < uint32(n) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	i = af | n<<30
	A = z + -1
	if 0 < A {
		n = i
		o = o + -4
		z = A
		goto s
	}
	if i < 0 {
		goto t
	}
	j = i * (1 - x)
	goto d
b:
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ag, 16803312)
	a = m.M
	goto c
t:
	if uint32(x) < 2 {
		goto b
	}
	B = -2147483648
	if i == B {
		C = B
		goto o
	}
	goto b
q:
	k = -1
	goto f
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, -1, p)
	a = m.M
	if aq < q {
		t = q
		goto g
	}
	J = 1
	d = c + J
	ar = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ar < J {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == as {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4115(m, at, 16811542)
	a = m.M
	f = -1
a:
	if f == -1 {
		t = q
		goto g
	}
	S = c + k
	T = 0
	if T < S {
		goto u
	}
	U = T
v:
	if k < 0 {
		goto w
	}
	l = k
x:
	if l < c {
		goto y
	}
	g = c
z:
	if c <= l {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	V = s * (c - g)
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, W+s*(g+1), W+s*g, V)
i:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, p)
	a = m.M
	if aF != 0 {
		goto A
	}
	X = 20199788
B:
	t = X
g:
	return t
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if au < d {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c+17 <= av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
		f = 0
		goto a
	}
j:
	if d == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2364(m, ax)
		a = m.M
		K = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = K
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		f = K
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = 4
	N = *(*int32)(unsafe.Add(a, uint32(ay+L)))
	O = 7
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O < az {
		goto C
	}
	P = 3
D:
	r = d>>(uint(L)%32) + d + P
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(N)*base.I64_extend_i32_u(r))>>32)) != 0 {
		goto k
	}
	Q = r * N
	if Q < 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = Fn2363(m, aA, Q)
	a = m.M
	if R != 0 {
		goto E
	}
k:
	aB = Fn4136(m)
	a = m.M
	f = -1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = R
	f = 0
	goto a
C:
	P = O
	goto D
u:
	U = S
	goto v
w:
	l = U
	goto x
y:
	g = l
	goto z
A:
	X = 0
	goto B
}
func Fn5527(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, c, j, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20199196 {
		goto g
	}
	B = Fn2626(m, i, 20199196)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4135(m)
	a = m.M
	b = 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	l = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	p = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	s = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	v = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	y = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, y, d, b, j, e, k, c, l, n, o, p, q, r int32
	var s, z, f, t, A, u, v, w, x, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < g {
		goto c
	}
	w = 16930708
	x = 20163732
d:
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn4115(m, B, w)
	a = m.M
e:
	return -1
c:
	if !(l1 < l2) {
		return 0
	}
	h = l0 + 12
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	d = l2
	b = y
	j = i
f:
	e = (d + -1) >> 1
	k = e << 2
	c = *(*int32)(unsafe.Add(a, uint32(j+k)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
h:
	o = Fn2161(m, b, c, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if o < 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == z {
		goto i
	}
	w = 16882650
	x = 20163476
	goto d
j:
	return 0
i:
	if o == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	t = f + k
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	u = f + d<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	if l1 < e {
		d = e
		b = v
		j = f
		goto f
	}
k:
	goto j
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, y, d, b, j, e, k, c, l, n, o, p, q, r int32
	var s, z, f, t, A, u, v, w, x, B int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < g {
		goto c
	}
	w = 16930708
	x = 20163732
d:
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn4115(m, B, w)
	a = m.M
e:
	return -1
c:
	if !(l1 < l2) {
		return 0
	}
	h = l0 + 12
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	d = l2
	b = y
	j = i
f:
	e = (d + -1) >> 1
	k = e << 2
	c = *(*int32)(unsafe.Add(a, uint32(j+k)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
h:
	o = Fn2161(m, c, b, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if o < 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == z {
		goto i
	}
	w = 16882650
	x = 20163476
	goto d
j:
	return 0
i:
	if o == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	t = f + k
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	u = f + d<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	if l1 < e {
		d = e
		b = v
		j = f
		goto f
	}
k:
	goto j
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, p, g, q, r, b, s, t, h, i, u, j, v, w, c int32
	var x, y, k, l, z, n, A, B, d, C, D, E, o int32
	if !(1 <= l2) {
		return 2
	}
	switch l1 + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	h = l0
	i = 2
	u = l2
h:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	v = j + -8
	if 26 < uint32(v) {
		goto i
	}
	if int32(1)<<(uint(v)%32)&67108919 != 0 {
		c = 2
		goto b
	}
i:
	if j == 92 {
		c = 2
		goto b
	}
	if uint32(j) < 32 {
		goto j
	}
	w = 1
k:
	c = w
b:
	if c^2147483647 < i {
		goto a
	}
	x = c + i
	y = u + -1
	if y != 0 {
		h = h + 4
		i = x
		u = y
		goto h
	}
	o = x
c:
	return o
a:
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, E, 16919994)
	a = m.M
	return -1
g:
	k = l0
	l = l1
	z = l2
l:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	A = n + -8
	if 26 < uint32(A) {
		goto m
	}
	if int32(1)<<(uint(A)%32)&67108919 != 0 {
		d = 2
		goto d
	}
m:
	if n == 92 {
		d = 2
		goto d
	}
	if uint32(n) < 32 {
		goto n
	}
	B = 1
o:
	d = B
d:
	if d^2147483647 < l {
		goto a
	}
	C = d + l
	D = z + -1
	if D != 0 {
		k = k + 2
		l = C
		z = D
		goto l
	}
	o = C
	goto c
f:
	e = l0
	f = 2
	p = l2
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = g + -8
	if 26 < uint32(q) {
		goto q
	}
	if int32(1)<<(uint(q)%32)&67108919 != 0 {
		b = 2
		goto e
	}
q:
	if g == 92 {
		b = 2
		goto e
	}
	if uint32(g) < 32 {
		goto r
	}
	r = 1
s:
	b = r
e:
	if b^2147483647 < f {
		goto a
	}
	s = b + f
	t = p + -1
	if t != 0 {
		e = e + 1
		f = s
		p = t
		goto p
	}
	o = s
	goto c
r:
	r = 6
	goto s
j:
	w = 6
	goto k
n:
	B = 6
	goto o
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, j, ar, n, as, at, au, h, av, aw, ax, D, ay, az, c, aA int32
	var aB, aC, o, aD, E, F, G, H, aE, x, y, I, aF, p, J, K int32
	var aG, L, q, N, O, P, aH, Q, aI, R, S, T, aJ, U, V, k int32
	var d, e, aK, r, s, aL, aM, l, aN, W, t, X, Y, i, aO, Z int32
	var aa, z, A, ab, b, ac, ad, aP, u, v, aQ, aR, ae, af, ag, B int32
	var ah, ai, g, aS, aT, aU, aV, aj, ak, al, am, C, an, aW, ao, aX int32
	var w, ap, f int32
	_, _, _ = ay, aN, aO
	aq = m.G0
	j = aq - 16
	m.G0 = j
	if l2&-2 == 2 {
		goto e
	}
	ar = Fn4244(m, 16902592, l2, 2, 3)
	a = m.M
	if ar != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = j + 16
	return f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(n+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&16 != 0 {
		goto k
	}
	au = m.G0
	h = au - 16
	m.G0 = h
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	if n != 20199788 {
		goto l
	}
	D = 16921210
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(h))) = 16902592
	ay = Fn4102(m, av, 16849158, h)
	a = m.M
	m.G0 = h + 16
	f = 0
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn506(m, az)
	a = m.M
	if c == 0 {
		goto n
	}
	if c != 0 {
		goto o
	}
	Fn4146(m, 16961948, 714)
	a = m.M
f:
	L = -1
p:
	q = L
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
h:
	if q != -1 {
		S = q
		goto i
	}
n:
	P = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if Q == P {
		R = P
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aI
q:
	if R == 0 {
		goto r
	}
	f = 0
	goto a
l:
	aw = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	D = ax
	goto m
i:
	if l2 < 3 {
		V = 1
		goto s
	}
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	U = Fn2162(m, aJ)
	a = m.M
	if U < T {
		f = T
		goto a
	}
	V = U
s:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	k = 0
	d = Fn5563(m, n, S, V, j+12)
	a = m.M
	if d == k {
		f = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1029 < uint32(e+5) {
		goto t
	}
	b = e<<4 + 20253584
b:
	if b != 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		f = k
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		f = k
		goto a
	}
	Fn2143(m, d)
	a = m.M
	f = k
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, aC, 16952475)
		a = m.M
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(o)) {
		aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
		q = aD * (1 - o&3)
		goto g
	}
	E = 3
	F = int32(uint32(o) >> (uint(E) % 32))
	G = o & E
	H = F<<2 + c
	aE = *(*int32)(unsafe.Add(a, uint32(H+8)))
	x = aE
	y = H + 4
	I = F + -1
v:
	if 3 < uint32(x) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	p = aF | x<<30
	J = I + -1
	if 0 < J {
		x = p
		y = y + -4
		I = J
		goto v
	}
	if p < 0 {
		goto w
	}
	q = p * (1 - G)
	goto g
d:
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aG, 16803312)
	a = m.M
	goto f
w:
	if uint32(G) < 2 {
		goto d
	}
	K = -2147483648
	if p == K {
		L = K
		goto p
	}
	goto d
r:
	S = -1
	goto i
u:
	aP = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	if v == aP {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85]))) = aR + -1
	Fn2196(m, v)
	a = m.M
	g = v
y:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = b
	*(*int32)(unsafe.Add(a, uint32(g+16))) = d
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+85))))
	if aT&64 != 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+85))))
	if aV&64 == 0 {
		w = g
		goto c
	}
z:
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	C = g + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	an = g + -4
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | aW&3
	ao = aj + 3824
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	ap = g
A:
	f = ap
	goto a
t:
	if 2147483646 < uint32(e+1073741823) {
		goto B
	}
	aK = 0
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	if s == aK {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))) = aM + -1
	Fn2196(m, s)
	a = m.M
	t = s
D:
	X = e >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = e ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(t+Y))) = int32(uint32(e)>>30)&2 | Y
	b = t
	goto b
B:
	i = Fn2371(m, 20)
	a = m.M
	if i != 0 {
		goto E
	}
	aO = Fn4136(m)
	a = m.M
	b = 0
	goto b
C:
	l = Fn2371(m, 16)
	a = m.M
	if l == 0 {
		aN = Fn4136(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20190420
	W = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = W + 1
F:
	Fn2196(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	t = l
	goto D
E:
	Z = e >> 31
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aa + 1
G:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = int32(uint32(e)>>30)&2 | 16
	z = i + 12
	A = e ^ Z - Z
H:
	*(*int32)(unsafe.Add(a, uint32(z))) = A & 1073741823
	ab = int32(uint32(A) >> 30)
	if ab != 0 {
		z = z + 4
		A = ab
		goto H
	}
	b = i
	goto b
c:
	ap = w
	goto A
x:
	ae = Fn4221(m, 20217248, 2)
	a = m.M
	if ae != 0 {
		g = ae
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto j
	}
	Fn2143(m, d)
	a = m.M
j:
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		w = B
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		w = B
		goto c
	}
	Fn2143(m, b)
	a = m.M
	w = B
	goto c
}
func Fn5567(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, x, g, y, z int32
	h = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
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
	k = l0 + 16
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	o = l0 + 20
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	r = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	u = l0 + 28
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	x = l0 + 32
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5578(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, x, g, y, z int32
	h = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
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
	k = l0 + 12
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	o = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	r = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	u = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	x = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5635(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, H, I, o, c, J, K, g, p, L, q, r, h, e, s, k int32
	var t, u, N, O, v, w, b, x, P, y, z, A, l, j, Q, B int32
	var C, D, E, F, R, G, S, n int32
	var f, i int64
	_, _ = I, K
	d = Fn2361(m, 16)
	a = m.M
	if d == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		I = Fn1131(m, H)
		a = m.M
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 7
	o = 8
	*(*int32)(unsafe.Add(a, uint32(d+o))) = o
	c = Fn2361(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	if c == 0 {
		Fn2364(m, d)
		a = m.M
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = Fn1131(m, J)
		a = m.M
		return 0
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	g = Fn2371(m, 4113)
	a = m.M
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = p + 1
d:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 4096
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = uint8(L)
	r = g
e:
	h = r
f:
	if h == 0 {
		Fn2364(m, d)
		a = m.M
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(e+84)))
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if k&4 == s {
		w = t
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+444)))
	N = *(*int32)(unsafe.Add(a, uint32(u+16)))
	O = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = N + O
	w = t + v<<2 + (v+3)&-4 + 4
g:
	b = Fn4220(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
h:
	Fn2196(m, b)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if P&4 == 0 {
		goto b
	}
	Fn1892(m, b, e)
	a = m.M
b:
	if b != 0 {
		goto i
	}
	Fn2364(m, d)
	a = m.M
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		n = y
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		n = y
		goto a
	}
	Fn2143(m, h)
	a = m.M
	return 0
c:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		r = q
		goto e
	}
	h = 0
	goto f
a:
	return n
i:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b+12))) = i
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int64)(unsafe.Add(a, uint32(b+20))) = i
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	*(*int64)(unsafe.Add(a, uint32(b+60))) = i
	*(*int64)(unsafe.Add(a, uint32(b+52))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b+44))) = i
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int64)(unsafe.Add(a, uint32(b+68))) = i
	*(*int64)(unsafe.Add(a, uint32(b+76))) = i
	*(*int32)(unsafe.Add(a, uint32(b+84))) = l
	j = b + -8
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == l {
		goto j
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = b
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[17]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	F = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | R&3
	G = B + 3824
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	goto k
}
func Fn5649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, C, s, D, E, F, i, j, t, G, H, u, k, l, n int32
	var v, ak, al, am, an, ao, ap, I, J, aq, o, ar, as, at, e, au int32
	var p, av, q, aw, r, ax, w, f, K, L, N, O, x, P, Q, R int32
	var y, S, T, ay, h, U, g, az, aA, aB, aC, aD, c, V, aE, W int32
	var aF, X, Y, z, Z, aa, aG, aH, aI, ab, aJ, aK, d, A, ac, ad int32
	var aL, aM, ae, aN, aO, aP, aQ, af, aR, aS, aT, aU, ag, aV, aW, aX int32
	var aY, aZ, a0, a1, ah, a2, B, ai int32
	_, _, _ = ak, as, aH
	aj = m.G0
	b = aj - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = *(*int32)(unsafe.Add(a, uint32(C+12)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 3
	F = l1 >> (uint(E) % 32)
	i = D & F
	j = *(*int32)(unsafe.Add(a, uint32(s+i<<(uint(E)%32))))
	if j != 0 {
		goto h
	}
	l = j
	n = i
d:
	if l == 0 {
		goto i
	}
	v = s + n<<3 + 4
	if v != 0 {
		goto j
	}
i:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[88]))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4106(m, am, al, l1)
	a = m.M
	ai = -1
k:
	m.G0 = b + 48
	return ai
h:
	if j == l1 {
		l = j
		n = i
		goto d
	}
	t = F
	G = i
l:
	H = t + G*5 + 1
	u = H & D
	k = *(*int32)(unsafe.Add(a, uint32(s+u<<3)))
	if k == 0 {
		l = k
		n = u
		goto d
	}
	if k != l1 {
		t = int32(uint32(t) >> 5)
		G = H
		goto l
	}
	l = k
	n = u
	goto d
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if an != 0 {
		goto m
	}
	ao = 103
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	I = 16
	J = b + I | 1
	aq = m.G0
	o = aq - I
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = Fn12660(m, J, 29, 17056728, ar)
	a = m.M
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(J+28))) = uint8(at)
	m.G0 = o + 16
	e = b + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if au != 0 {
		goto n
	}
	U = e - e
o:
	c = U
e:
	V = b + 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aE != 0 {
		goto p
	}
	Y = 0
	z = c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aa = Z + z
	aG = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aa <= aG {
		goto f
	}
	if Z < 1073741823-z {
		goto r
	}
	aH = Fn4136(m)
	a = m.M
	B = -1
g:
	ai = B >> 31
	goto k
m:
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if 255 < g {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(g)
	az = 104
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(az)
	c = 2
	goto e
c:
	U = h - e
	goto o
b:
	K = f + -5
	L = f + -4
t:
	N = 4
	O = K + N
	x = L + N
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = x
		goto t
	}
	R = O
	y = x
u:
	S = 1
	T = R + S
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ay != 0 {
		R = T
		y = y + S
		goto u
	}
	h = T
	goto c
n:
	p = b + 17
	if p&3 == 0 {
		f = p
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av == 0 {
		h = p
		goto c
	}
	q = b + 18
	if q&3 == 0 {
		f = q
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aw == 0 {
		h = q
		goto c
	}
	r = b + 19
	if r&3 == 0 {
		f = r
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax == 0 {
		h = r
		goto c
	}
	w = b + 20
	if w&3 != 0 {
		h = w
		goto c
	}
	f = w
	goto b
s:
	aA = 106
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(g)
	aB = int32(uint32(g) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aB)
	aC = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aC)
	aD = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aD)
	c = 5
	goto e
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aF = base.B2i32(W == -1)
	if W == -1 {
		goto v
	}
	X = c
w:
	Y = aF
	z = X
	goto q
v:
	X = c + 9
	goto w
f:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d = aK + 16
	if Y == 0 {
		goto x
	}
	A = l0 + 36
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = ac
	ad = d + ac
	aL = -2
	*(*uint8)(unsafe.Add(a, uint32(ad)+8)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(ad))) = -72340172838076674
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aM + 9
x:
	if 7 < c {
		goto y
	}
	if c < 1 {
		goto a
	}
	ae = l0 + 36
	aN = *(*int32)(unsafe.Add(a, uint32(ae)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(d+aN))) = uint8(aO)
	if c == 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	*(*uint8)(unsafe.Add(a, uint32(d+aP+1))) = uint8(aQ)
	if c == 2 {
		goto a
	}
	af = l0 + 36
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	*(*uint8)(unsafe.Add(a, uint32(d+aR+2))) = uint8(aS)
	if c == 3 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	*(*uint8)(unsafe.Add(a, uint32(d+aT+3))) = uint8(aU)
	if c == 4 {
		goto a
	}
	ag = l0 + 36
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	*(*uint8)(unsafe.Add(a, uint32(d+aV+4))) = uint8(aW)
	if c == 5 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX+5))) = uint8(aY)
	if c == 6 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ+6))) = uint8(a0)
a:
	ah = l0 + 36
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2 + c
	B = c
	goto g
r:
	aI = base.I32_div_s(aa, int32(2))
	ab = aI * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ab
	aJ = Fn779(m, l0+32, ab)
	a = m.M
	if 0 <= aJ {
		goto f
	}
	B = -1
	goto g
y:
	if c == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, d+a1, V, c)
	goto a
}
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, c, A, B, C, j, D, k, E, l, F, f, n, o, G int32
	var H, p, I, J, K, q, r, s, t, L, g, d, u, h, v, N int32
	var w, e, x, y, z int32
	i = 8
	b = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	c = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if c < l2 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if A < l2 {
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if C != 0 {
		goto d
	}
	j = 16785995
e:
	Fn4115(m, B, j)
	a = m.M
	return -1
c:
	if (c-l2)&1 == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4115(m, D, 16979340)
	a = m.M
	return -1
d:
	j = 16945581
	goto e
f:
	k = l2 + 1
	if c <= k {
		g = b
		d = c
		u = 0
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = l2 << 2
	F = *(*int32)(unsafe.Add(a, uint32(E+l+-4)))
	f = l
	n = k
h:
	o = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	p = H + f
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(p+4)))
	K = Fn509(m, F, I, J)
	a = m.M
	if K <= o {
		r = o
		goto i
	}
	q = n + 2
	if q < c {
		f = f + 8
		n = q
		goto h
	}
	r = 0
i:
	s = 8
	t = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	L = *(*int32)(unsafe.Add(a, uint32(t+s)))
	g = t
	d = L
	u = r
g:
	if d <= l2 {
		goto j
	}
	h = d<<2 + -4
	v = d + -1
k:
	N = *(*int32)(unsafe.Add(a, uint32(g+12)))
	w = N + h
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	z = v + -1
	if l2 <= z {
		h = h + -4
		v = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l2
j:
	return u
}
func Fn5762(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, z, l, b, c, d, n, A, B, o, C, p, e, f int32
	var g, q, D, E, r, s, t, u, F, G, H, h, v, w, x, y int32
	i = l0 + 12
	j = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 624 {
		h = k
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		l = z
		b = 0
		for {
			c = l0 + b
			d = *(*int32)(unsafe.Add(a, uint32(c+16)))
			n = 1
			A = *(*int32)(unsafe.Add(a, uint32(d&n<<2)+uint32(_consts[89])))
			B = *(*int32)(unsafe.Add(a, uint32(c+1600)))
			*(*int32)(unsafe.Add(a, uint32(c+12))) = A ^ B ^ int32(uint32(l&-2147483648|d&2147483646)>>(uint(n)%32))
			o = b + 4
			if o != 908 {
				l = d
				b = o
				continue
			}
			break
			break
		}
		C = *(*int32)(unsafe.Add(a, uint32(l0+920)))
		p = C
		e = 0
		for {
			f = l0 + e
			g = *(*int32)(unsafe.Add(a, uint32(f+924)))
			q = 1
			D = *(*int32)(unsafe.Add(a, uint32(g&q<<2)+uint32(_consts[89])))
			E = *(*int32)(unsafe.Add(a, uint32(f+12)))
			*(*int32)(unsafe.Add(a, uint32(f+920))) = D ^ E ^ int32(uint32(p&-2147483648|g&2147483646)>>(uint(q)%32))
			r = e + 4
			if r != 1584 {
				p = g
				e = r
				continue
			}
			break
			break
		}
		s = l0 + 2504
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		u = 1
		F = *(*int32)(unsafe.Add(a, uint32(t&u<<2)+uint32(_consts[89])))
		G = *(*int32)(unsafe.Add(a, uint32(l0+1596)))
		H = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = F ^ G ^ int32(uint32(t&2147483646|H&-2147483648)>>(uint(u)%32))
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(i+h<<2)))
	w = int32(uint32(v)>>11) ^ v
	x = w<<7&-1658038656 ^ w
	y = x<<15&-272236544 ^ x
	return int32(uint32(y)>>18) ^ y
}
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, e, q, z, f, A, i, B, r, s, j, t, u, C, k int32
	var D, v, E, F, G, H, l, I, J, K, g, w, L, N, n, O int32
	var P, o, x, c, h, p, Q, R, S, T, U, V, d int32
	_, _, _, _ = H, P, R, V
	y = m.G0
	b = y - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 20443664
	z = m.G0
	f = z - 16
	m.G0 = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if A&2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if i == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if B == q {
		l = i
		goto c
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(e+172)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s < 2 {
		goto b
	}
	j = r + 20
	t = s + -1
f:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if C&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(u+448)))
	if k == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if D == q {
		l = k
		goto c
	}
d:
	v = t + -1
	if v != 0 {
		j = j + 4
		t = v
		goto f
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	H = Fn4102(m, G, 16924376, f)
	a = m.M
	l = F
c:
	m.G0 = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I != 0 {
		goto g
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, K, 16948360)
	a = m.M
	d = J
a:
	m.G0 = b + 48
	return d
g:
	g = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if l2 < 0 {
		goto h
	}
	w = 8
	L = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	c = l2
	h = L
	p = N
i:
	if h <= p-c {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + c
	R = Fn4102(m, Q, 17035087, b+32)
	a = m.M
	d = 0
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	V = Fn4102(m, U, 16872610, b+16)
	a = m.M
	d = 0
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(n+l2 < 1) {
		O = *(*int32)(unsafe.Add(a, uint32(g+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		P = Fn4102(m, O, 16939151, b)
		a = m.M
		d = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = o + l2
	if x <= -1 {
		goto k
	}
	c = x
	h = n
	p = o
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn5781(m, l0, S+c, g)
	a = m.M
	d = T
	goto a
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, f, u, g, c, j, h, k, v, e, l, n, w, b, d, x int32
	var y, z, o, p, q, r, A, s, i int32
	t = m.G0
	f = t - 16
	m.G0 = f
	if l4 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	g = u + l3
c:
	c = 0
	j = Fn4243(m, l2, l3, c, l4, 20446216, 1, 2, c, c, f+8)
	a = m.M
	if j == c {
		i = c
		goto d
	}
	h = j
	k = g
f:
	if k == 1 {
		e = 20199788
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	e = v
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if b == n {
		goto a
	}
	d = Fn2152(m, l)
	a = m.M
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	z = Fn5905(m, y, b, l)
	a = m.M
	if z == 0 {
		goto h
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
	Fn2143(m, d)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	i = 0
d:
	m.G0 = f + 16
	return i
e:
	if l2 == 0 {
		g = l3
		goto c
	}
	if 2 <= uint32(l3+-1) {
		g = l3
		goto c
	}
	h = l2
	k = l3
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(b+101))) = uint8(A)
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	i = b
	goto d
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, c, f, k, g, x, l, n, y, o, p, z, A, q, r, B int32
	var C, s, t, b, h, d, u, D, E, F, v, G, i, j, H, w int32
	var I int32
	if l5 == 0 {
		goto b
	}
	if uint32(l4) < 2 {
		goto e
	}
	e = l0
	c = 0
	f = 2
f:
	k = e + 4
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	if x == 0 {
		b = c
		goto a
	}
	l = g << 2
	n = l2 + l
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y != 0 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3+p))))
	if z != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+p<<2)))
	q = o - A
	if q != 0 {
		t = q
		goto h
	}
g:
	if uint32(l5+-1) <= uint32(g) {
		b = c
		goto a
	}
	if uint32(l4) <= uint32(f) {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3+r))))
	if B != 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+r<<2)))
	s = o - C
	if s == 0 {
		b = c
		goto a
	}
	t = s
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	b = c + 1
a:
	if uint32(l4) <= uint32(f) {
		goto i
	}
	if l5 != b {
		e = k
		c = b
		f = f + 1
		goto f
	}
i:
	if uint32(l5) <= uint32(b) {
		goto b
	}
e:
	if l5 == 1 {
		j = 0
		goto j
	}
	h = 0
	d = l2
k:
	u = l3 + h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3600
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if F == 0 {
		goto d
	}
	v = d + 4
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 3600
d:
	i = h + 2
	if l5&-2 != i {
		h = i
		d = d + 8
		goto k
	}
	if l5&1 == 0 {
		goto b
	}
	j = i
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3+j))))
	if H == 0 {
		goto b
	}
	w = l2 + j<<2
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 3600
b:
	return
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, f, t, O, P, c, l, u, n, v, b, w, Q, h, R, S int32
	var T, x, U, V, y, W, z, X, A, B, Y, C, Z, D, E, F int32
	var aa, i, o, ab, ac, j, ad, G, g, H, I, k int32
	var p, ae, af, ag, d, J, e, q, r, K, s float64
	var L int64
	N = m.G0
	f = N - 128
	m.G0 = f
	if l2 < 17 {
		goto h
	}
	t = Fn2361(m, l2<<3)
	a = m.M
	if t != 0 {
		c = t
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = Fn1131(m, O)
	a = m.M
	k = P
b:
	m.G0 = f + 128
	return k
f:
	I = 0
	if c == f {
		k = I
		goto b
	}
	Fn2364(m, c)
	a = m.M
	k = I
	goto b
c:
	aa = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	if o == aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = ac + -1
	g = o
g:
	Fn2196(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = s
	H = g
j:
	k = H
	goto b
e:
	l = l1
	p = float64(0)
	u = 0
	n = c
	v = l2
k:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w != 20184012 {
		goto l
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b+8)))
	e = ae
d:
	q = base.F64_abs(e)
	*(*float64)(unsafe.Add(a, uint32(n))) = q
	if base.F64_gt(q, p) != 0 {
		goto m
	}
	r = p
n:
	E = u | base.F64_ne(e, e)
	F = v + -1
	if F != 0 {
		l = l + 4
		p = r
		u = E
		n = n + 8
		v = F
		goto k
	}
	K = Fn5941(m, l2, c, r, E)
	a = m.M
	if c == f {
		s = K
		goto c
	}
	Fn2364(m, c)
	a = m.M
	s = K
	goto c
h:
	if 1 <= l2 {
		c = f
		goto e
	}
	s = float64(0)
	goto c
l:
	if w != 20190420 {
		goto o
	}
	Q = m.G0
	h = Q - 16
	m.G0 = h
	if b != 0 {
		goto p
	}
	Fn4146(m, 16961948, 3573)
	a = m.M
	d = float64(-1)
a:
	m.G0 = h + 16
	if base.F64_ne(d, float64(-1)) != 0 {
		e = d
		goto d
	}
	y = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if z == y {
		A = y
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = X
q:
	if A != 0 {
		goto f
	}
r:
	e = float64(-1)
	goto d
o:
	J = Fn1340(m, b)
	a = m.M
	if base.F64_ne(J, float64(-1)) != 0 {
		e = J
		goto d
	}
	B = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if C == B {
		D = B
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Z
s:
	if D != 0 {
		goto f
	}
	goto r
p:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if S&1 == 0 {
		T = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, T, 16952475)
		a = m.M
		d = float64(-1)
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(x)) {
		U = *(*int32)(unsafe.Add(a, uint32(b+12)))
		d = base.F64_convert_i32_s(U * (1 - x&3))
		goto a
	}
	af = Fn1694(m, b, h+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if !(L < 1025) {
		V = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4115(m, V, 16802109)
		a = m.M
		d = float64(-1)
		goto a
	}
	ag = Fn12582(m, af, base.I32_wrap_i64(L))
	a = m.M
	d = ag
	goto a
m:
	r = q
	goto n
i:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		ad = Fn4136(m)
		a = m.M
		H = ad
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20184012
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	if 1073741823 < G {
		g = j
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = G + 1
	g = j
	goto g
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, al, b, am, I, J, an, f, K, L, v, c, w, ao, l, ap int32
	var aq, N, ar, as, at, O, au, P, av, aw, ax, ay, az, g, Q, aA int32
	var aB, R, n, aC, d, S, x, o, y, T, z, U, e, h, p, q int32
	var A, V, W, X, aD, aE, aF, aG, aH, i, r, j, Y, Z, B, aa int32
	var s, ab, C, aI, D, aJ, E, F, ac, ad, ae, af, ag, ah, ai, aj int32
	var aK, ak, aL, G, t, aM, aN int32
	var k, aO, aP, aQ, aR, aS, u int64
	_ = az
	H = 0
	al = m.G0
	b = al - 112
	m.G0 = b
	if l3 == H {
		I = H
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	I = am
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	an = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aO = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	if l1 == J {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		v = l1
		goto j
	}
d:
	f = 0
	K = 1
	L = Fn4243(m, l1, l2, f, l3, 20449604, K, K, f, f, b+104)
	a = m.M
	if L == f {
		t = f
		goto b
	}
	v = L
j:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = b + 56
	ao = m.G0
	l = ao - 16
	m.G0 = l
	if c != 0 {
		goto k
	}
	Fn514(m, w)
	a = m.M
	g = 1
a:
	m.G0 = l + 16
	if g != 0 {
		goto l
	}
	t = 0
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM == 0 {
		goto m
	}
	Fn514(m, b+56)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto n
	}
	Fn514(m, b+8)
	a = m.M
n:
	m.G0 = b + 112
	return t
l:
	if I+l2 == 1 {
		goto o
	}
	Q = 0
	aA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = Fn515(m, aA, b+8, Q)
	a = m.M
	if aB != 0 {
		t = Q
		goto b
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = m.G0
	d = aC - 32
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if S == 0 {
		goto p
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
p:
	x = 0
	o = Fn744(m, int32(uint32(n)>>1))
	a = m.M
	if o == x {
		G = x
		goto e
	}
	y = Fn753(m, o)
	a = m.M
	if n == 0 {
		ak = y
		goto f
	}
	if S == 0 {
		goto q
	}
	T = 0
	z = R
	U = n
	e = y
	h = T
	p = T
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[99]))))
	if uint32(A) < 16 {
		goto s
	}
	V = int32(1) << (uint(q&7) % 32)
	W = d + int32(uint32(q)>>3)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if V&X != 0 {
		i = e
		r = h
		j = p
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aF = Fn12673(m, aD, q, aE)
	a = m.M
	if aF == 0 {
		goto g
	}
	aG = int32(int64(X) | int64(V))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aG)
	i = e
	r = h
	j = p
c:
	Y = U + -1
	if Y != 0 {
		z = z + 1
		U = Y
		e = i
		h = r
		p = j
		goto r
	}
	af = i
	ag = j
t:
	if ag == 0 {
		ak = af
		goto f
	}
	ah = Fn2109(m, l0)
	a = m.M
	if ah == 0 {
		goto h
	}
	ai = ah
	aj = 16808077
u:
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn4115(m, aK, aj)
	a = m.M
h:
	Fn746(m, o)
	a = m.M
	G = x
e:
	m.G0 = d + 32
	t = G
	goto b
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if N&64 != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, as, 16810890)
	a = m.M
	g = ar
	goto a
v:
	P = 0
	av = Fn515(m, c, w, P)
	a = m.M
	if av != 0 {
		goto x
	}
	g = 131072
	goto a
w:
	if N&32 == 0 {
		goto y
	}
	O = c + 20
z:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = au
	g = 1
	goto a
y:
	at = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = at
	goto z
x:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = Fn4102(m, ay, 17046521, l)
	a = m.M
	g = P
	goto a
f:
	aL = Fn747(m, o, ak)
	a = m.M
	G = aL
	goto e
g:
	ae = Fn2109(m, l0)
	a = m.M
	if ae == 0 {
		goto h
	}
	ai = ae
	aj = 16945150
	goto u
q:
	Z = 0
	B = R
	aa = n
	s = y
	ab = Z
	C = Z
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[99]))))
	if 15 < uint32(D) {
		goto g
	}
	if ab != 0 {
		goto B
	}
	E = s
	F = 1
	ac = D
C:
	ad = aa + -1
	if ad != 0 {
		B = B + 1
		aa = ad
		s = E
		ab = F
		C = ac
		goto A
	}
	af = E
	ag = F
	goto t
s:
	if p == 0 {
		i = e
		r = A
		j = 1
		goto c
	}
	aH = A | h<<4
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aH)
	i = e + 1
	r = h
	j = 0
	goto c
B:
	aJ = D | C<<4
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aJ)
	E = s + 1
	F = 0
	ac = C
	goto C
}
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, K, b, L, s, t, d, u, f, v, N, O, w, x, g, P int32
	var c, Q, R, S, h, T, y, z, A, B, U, o, p, C, V, i int32
	var D, E, W, F, j, G, H, q, X, I, Y, J, k, l, Z, aa int32
	var ab, n, ac int32
	var e int64
	r = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = L
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = l2 + -1
	if l3 != 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if uint32(t) < 3 {
		f = l1
		goto i
	}
d:
	d = 0
	u = Fn4243(m, l1, l2, d, l3, 20449684, 1, 3, d, d, b+52)
	a = m.M
	if u == d {
		n = d
		goto b
	}
	f = u
i:
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = Fn515(m, N, b+8, v)
	a = m.M
	if O != 0 {
		n = v
		goto b
	}
	w = 1
	x = t + s
	if x != 0 {
		goto j
	}
	k = 0
	l = w
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn5198(m, Z, aa, k, l, 1)
	a = m.M
	n = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto k
	}
	Fn514(m, b+8)
	a = m.M
k:
	m.G0 = b + 64
	return n
j:
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if g == 0 {
		goto l
	}
	if x == 1 {
		k = g
		l = w
		goto c
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = Fn506(m, P)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4146(m, 16961948, 714)
	a = m.M
e:
	F = -1
o:
	j = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	if j != -1 {
		k = g
		l = j
		goto c
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if I == q {
		J = q
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = Y
p:
	if J != 0 {
		n = q
		goto b
	}
	k = g
	l = -1
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, S, 16952475)
		a = m.M
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(h)) {
		T = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = T * (1 - h&3)
		goto f
	}
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	A = h & y
	B = z<<2 + c
	U = *(*int32)(unsafe.Add(a, uint32(B+8)))
	o = U
	p = B + 4
	C = z + -1
q:
	if 3 < uint32(o) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	i = V | o<<30
	D = C + -1
	if 0 < D {
		o = i
		p = p + -4
		C = D
		goto q
	}
	if i < 0 {
		goto r
	}
	j = i * (1 - A)
	goto f
a:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, W, 16803312)
	a = m.M
	goto e
r:
	if uint32(A) < 2 {
		goto a
	}
	E = -2147483648
	if i == E {
		F = E
		goto o
	}
	goto a
	goto a
}
func Fn6051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, K, b, L, s, t, d, u, f, v, N, O, w, x, g, P int32
	var c, Q, R, S, h, T, y, z, A, B, U, o, p, C, V, i int32
	var D, E, W, F, j, G, H, q, X, I, Y, J, k, l, Z, aa int32
	var ab, n, ac int32
	var e int64
	r = 0
	K = m.G0
	b = K - 64
	m.G0 = b
	if l3 == r {
		s = r
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = L
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	t = l2 + -1
	if l3 != 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if uint32(t) < 3 {
		f = l1
		goto i
	}
d:
	d = 0
	u = Fn4243(m, l1, l2, d, l3, 20449764, 1, 3, d, d, b+52)
	a = m.M
	if u == d {
		n = d
		goto b
	}
	f = u
i:
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = Fn515(m, N, b+8, v)
	a = m.M
	if O != 0 {
		n = v
		goto b
	}
	w = 1
	x = t + s
	if x != 0 {
		goto j
	}
	k = 0
	l = w
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = Fn5198(m, Z, aa, k, l, 1)
	a = m.M
	n = ab
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto k
	}
	Fn514(m, b+8)
	a = m.M
k:
	m.G0 = b + 64
	return n
j:
	g = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if g == 0 {
		goto l
	}
	if x == 1 {
		k = g
		l = w
		goto c
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = Fn506(m, P)
	a = m.M
	if c == 0 {
		goto m
	}
	if c != 0 {
		goto n
	}
	Fn4146(m, 16961948, 714)
	a = m.M
e:
	F = -1
o:
	j = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	if j != -1 {
		k = g
		l = j
		goto c
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if I == q {
		J = q
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = Y
p:
	if J != 0 {
		n = q
		goto b
	}
	k = g
	l = -1
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, S, 16952475)
		a = m.M
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(h)) {
		T = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = T * (1 - h&3)
		goto f
	}
	y = 3
	z = int32(uint32(h) >> (uint(y) % 32))
	A = h & y
	B = z<<2 + c
	U = *(*int32)(unsafe.Add(a, uint32(B+8)))
	o = U
	p = B + 4
	C = z + -1
q:
	if 3 < uint32(o) {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	i = V | o<<30
	D = C + -1
	if 0 < D {
		o = i
		p = p + -4
		C = D
		goto q
	}
	if i < 0 {
		goto r
	}
	j = i * (1 - A)
	goto f
a:
	W = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, W, 16803312)
	a = m.M
	goto e
r:
	if uint32(A) < 2 {
		goto a
	}
	E = -2147483648
	if i == E {
		F = E
		goto o
	}
	goto a
	goto a
}
func Fn6052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, al, b, am, I, J, an, f, K, L, v, c, w, ao, l, ap int32
	var aq, N, ar, as, at, O, au, P, av, aw, ax, ay, az, g, Q, aA int32
	var aB, R, n, aC, d, S, x, o, y, T, z, U, e, h, p, q int32
	var A, V, W, X, aD, aE, aF, aG, aH, i, r, j, Y, Z, B, aa int32
	var s, ab, C, aI, D, aJ, E, F, ac, ad, ae, af, ag, ah, ai, aj int32
	var aK, ak, aL, G, t, aM, aN int32
	var k, aO, aP, aQ, aR, aS, u int64
	_ = az
	H = 0
	al = m.G0
	b = al - 112
	m.G0 = b
	if l3 == H {
		I = H
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	I = am
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	an = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	aO = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	aP = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	if l1 == J {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		v = l1
		goto j
	}
d:
	f = 0
	K = 1
	L = Fn4243(m, l1, l2, f, l3, 20449836, K, K, f, f, b+104)
	a = m.M
	if L == f {
		t = f
		goto b
	}
	v = L
j:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = b + 56
	ao = m.G0
	l = ao - 16
	m.G0 = l
	if c != 0 {
		goto k
	}
	Fn514(m, w)
	a = m.M
	g = 1
a:
	m.G0 = l + 16
	if g != 0 {
		goto l
	}
	t = 0
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM == 0 {
		goto m
	}
	Fn514(m, b+56)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto n
	}
	Fn514(m, b+8)
	a = m.M
n:
	m.G0 = b + 112
	return t
l:
	if I+l2 == 1 {
		goto o
	}
	Q = 0
	aA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aB = Fn515(m, aA, b+8, Q)
	a = m.M
	if aB != 0 {
		t = Q
		goto b
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aC = m.G0
	d = aC - 32
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if S == 0 {
		goto p
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
p:
	x = 0
	o = Fn744(m, int32(uint32(n)>>1))
	a = m.M
	if o == x {
		G = x
		goto e
	}
	y = Fn753(m, o)
	a = m.M
	if n == 0 {
		ak = y
		goto f
	}
	if S == 0 {
		goto q
	}
	T = 0
	z = R
	U = n
	e = y
	h = T
	p = T
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[99]))))
	if uint32(A) < 16 {
		goto s
	}
	V = int32(1) << (uint(q&7) % 32)
	W = d + int32(uint32(q)>>3)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if V&X != 0 {
		i = e
		r = h
		j = p
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aF = Fn12673(m, aD, q, aE)
	a = m.M
	if aF == 0 {
		goto g
	}
	aG = int32(int64(X) | int64(V))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aG)
	i = e
	r = h
	j = p
c:
	Y = U + -1
	if Y != 0 {
		z = z + 1
		U = Y
		e = i
		h = r
		p = j
		goto r
	}
	af = i
	ag = j
t:
	if ag == 0 {
		ak = af
		goto f
	}
	ah = Fn2109(m, l0)
	a = m.M
	if ah == 0 {
		goto h
	}
	ai = ah
	aj = 16808077
u:
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	Fn4115(m, aK, aj)
	a = m.M
h:
	Fn746(m, o)
	a = m.M
	G = x
e:
	m.G0 = d + 32
	t = G
	goto b
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if N&64 != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, as, 16810890)
	a = m.M
	g = ar
	goto a
v:
	P = 0
	av = Fn515(m, c, w, P)
	a = m.M
	if av != 0 {
		goto x
	}
	g = 131072
	goto a
w:
	if N&32 == 0 {
		goto y
	}
	O = c + 20
z:
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = au
	g = 1
	goto a
y:
	at = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = at
	goto z
x:
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = Fn4102(m, ay, 17046521, l)
	a = m.M
	g = P
	goto a
f:
	aL = Fn747(m, o, ak)
	a = m.M
	G = aL
	goto e
g:
	ae = Fn2109(m, l0)
	a = m.M
	if ae == 0 {
		goto h
	}
	ai = ae
	aj = 16945150
	goto u
q:
	Z = 0
	B = R
	aa = n
	s = y
	ab = Z
	C = Z
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[99]))))
	if 15 < uint32(D) {
		goto g
	}
	if ab != 0 {
		goto B
	}
	E = s
	F = 1
	ac = D
C:
	ad = aa + -1
	if ad != 0 {
		B = B + 1
		aa = ad
		s = E
		ab = F
		C = ac
		goto A
	}
	af = E
	ag = F
	goto t
s:
	if p == 0 {
		i = e
		r = A
		j = 1
		goto c
	}
	aH = A | h<<4
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aH)
	i = e + 1
	r = h
	j = 0
	goto c
B:
	aJ = D | C<<4
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aJ)
	E = s + 1
	F = 0
	ac = C
	goto C
}
func Fn6113(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, c, j, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20199196 {
		goto g
	}
	B = Fn2626(m, i, 20199196)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4135(m)
	a = m.M
	b = 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	l = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	p = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	s = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	v = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	y = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, A, B, b, e, f, g, h, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, c int32
	_ = A
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	z = Fn2626(m, d, 20199196)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn4135(m)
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
	p = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if p == 0 {
		goto i
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		c = q
		goto a
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if r == 0 {
		goto j
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if t == 0 {
		goto k
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		c = u
		goto a
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if v == 0 {
		goto l
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		c = w
		goto a
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if x == 0 {
		goto m
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		c = y
		goto a
	}
m:
	c = 0
a:
	return c
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = B
	goto c
}
func Fn6305(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, am, b, q, g, r, D, E, j, F, k, l, an, G, s, t int32
	var H, I, J, u, K, ao, L, v, w, N, O, ap, aq, x, P, Q int32
	var e, R, ar, S, h, T, U, V, W, y, X, as, Y, at, Z, aa int32
	var au, av, n, o, aw, ax, ab, c, ac, ad, ae, af, ag, z, ah, ay int32
	var ai, az, A, f, B, aA, aB, aC, aD, C, p, aj, ak, al, d int32
	_, _ = aq, ar
	i = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	q = b + 12
	g = Fn3051(m, 16962792)
	a = m.M
	if g != 0 {
		goto j
	}
	if q == 0 {
		j = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	F = -1
k:
	if F < 0 {
		d = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if l == 20194384 {
		e = k
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if an&536870912 != 0 {
		e = k
		goto c
	}
	G = 20194384
	s = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if s != 0 {
		goto m
	}
	t = l
n:
	if t != G {
		goto o
	}
	w = 1
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		e = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = 0
	ap = *(*int32)(unsafe.Add(a, _consts[14]))
	aq = Fn4102(m, ap, 16974406, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		d = O
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q == 0 {
		al = x
		goto g
	}
	d = O
a:
	m.G0 = b + 16
	return d
b:
	F = j
	goto k
j:
	r = Fn1821(m, l0, g, q)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		j = r
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		j = r
		goto b
	}
	Fn2143(m, g)
	a = m.M
	j = r
	goto b
g:
	Fn2143(m, al)
	a = m.M
	d = 0
	goto a
d:
	if f == 0 {
		d = i
		goto a
	}
	if f == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l0 == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if aA&536870912 != 0 {
		goto q
	}
p:
	if B == 20194384 {
		goto r
	}
	aB = Fn2626(m, B, 20194384)
	a = m.M
	if aB == 0 {
		goto h
	}
r:
	aC = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, aC, 16792923)
	a = m.M
	C = -1
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C <= -1 {
		goto s
	}
	d = p
	goto a
l:
	av = 0
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	if o == av {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))) = ax + -1
	Fn2196(m, o)
	a = m.M
	c = o
u:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	z = c + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	ah = c + -4
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | ay&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ac
	ai = ad + 3824
	az = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = z
	A = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	f = A
	goto d
c:
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if R == 20194384 {
		goto w
	}
	ar = Fn2626(m, R, 20194384)
	a = m.M
w:
	S = 0
	h = Fn1843(m, e, S)
	a = m.M
	if h == S {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	y = h + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	X = h + -4
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | as&3
	Y = T + 3824
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = y
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		f = h
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto y
	}
	Fn2143(m, e)
	a = m.M
y:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = au
	goto d
e:
	w = v
	goto f
m:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if J < 1 {
		v = I
		goto e
	}
	u = s + 16
	K = J
z:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if ao == G {
		goto A
	}
	L = K + -1
	if L == 0 {
		v = I
		goto e
	}
	u = u + 4
	K = L
	goto z
B:
	v = 0
	goto e
o:
	H = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if H != 0 {
		t = H
		goto n
	}
	goto B
A:
	w = 1
	goto f
t:
	ab = Fn4219(m, 20191392)
	a = m.M
	if ab != 0 {
		c = ab
		goto u
	}
	Fn1776(m, 20194596)
	a = m.M
	A = 0
	goto v
q:
	aD = Fn1824(m, f, l0, 1, 0)
	a = m.M
	C = aD
	goto i
h:
	Fn4146(m, 16961811, 4369)
	a = m.M
	C = -1
	goto i
s:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		d = i
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		d = i
		goto a
	}
	al = p
	goto g
}
func Fn6510(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, b, j, c, k, l, d, n, o, p, e, q, r int32
	var s, f, t, u, v, g, w, x, y, h, z, A int32
	_ = C
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20199196 {
		goto g
	}
	B = Fn2626(m, i, 20199196)
	a = m.M
	if B != 0 {
		goto g
	}
	C = Fn4135(m)
	a = m.M
	b = 0
h:
	j = b + 16
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	p = b + 4
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	s = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	v = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	y = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = D
	goto h
}
func Fn6540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, o, D, E, F, f, G, H, I, p, J, K, i, q, L int32
	var N, O, P, Q, R, r, g, S, s, T, t, U, j, u, V, W int32
	var X, Y, Z, e, v, aa, ab, ac, w, ad, x, d, ae, h, l, af int32
	var ag, y, z, A, ah, k, B, ai, aj, ak, al, am, n, c int32
	var an int64
	_, _, _ = J, Y, am
	C = m.G0
	b = C - 32
	m.G0 = b
	o = 4
	D = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&o != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20190420
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
		K = m.G0
		i = K - 16
		m.G0 = i
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
		q = 4
		L = *(*int32)(unsafe.Add(a, uint32(l1+q)))
		N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
		if N&q != 0 {
			Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			R = Fn4229(m, l1, l1+16, Q, 16792090, i+12, 0)
			a = m.M
			r = R
		} else {
			O = 0
			P = *(*int32)(unsafe.Add(a, _consts[12]))
			Fn4115(m, P, 16925506)
			a = m.M
			r = O
		}
		m.G0 = i + 16
		if r != 0 {
			g = 0
			S = *(*int32)(unsafe.Add(a, uint32(b)+24))
			s = 1
			T = Fn1663(m, S, b+16, 8, s, g, s)
			a = m.M
			if T < g {
				c = g
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(b)+28))
				U = m.G0
				j = U - 16
				m.G0 = j
				u = *(*int32)(unsafe.Add(a, uint32(t+4)))
				V = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
				if V&8 != 0 {
					Z = *(*int32)(unsafe.Add(a, uint32(t+8)))
					e = Z
				} else {
					W = *(*int32)(unsafe.Add(a, uint32(u+12)))
					*(*int32)(unsafe.Add(a, uint32(j))) = W
					X = *(*int32)(unsafe.Add(a, _consts[14]))
					Y = Fn4102(m, X, 16945462, j)
					a = m.M
					e = -1
				}
				m.G0 = j + 16
				if e == -1 {
					c = g
				} else {
					if e < 9 {
						A = *(*int32)(unsafe.Add(a, uint32(b)+28))
						ah = m.G0
						k = ah - 16
						m.G0 = k
						B = *(*int32)(unsafe.Add(a, uint32(A+4)))
						ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
						if ai&8 != 0 {
							n = A + 16
						} else {
							aj = *(*int32)(unsafe.Add(a, uint32(B+12)))
							*(*int32)(unsafe.Add(a, uint32(k))) = aj
							ak = 0
							al = *(*int32)(unsafe.Add(a, _consts[14]))
							am = Fn4102(m, al, 16945462, k)
							a = m.M
							n = ak
						}
						m.G0 = k + 16
						if n == 0 {
							c = g
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
							if e == 0 {
							} else {
								base.MemoryCopy(m, l0+24, n, e)
							}
							an = *(*int64)(unsafe.Add(a, uint32(b)+16))
							*(*int64)(unsafe.Add(a, uint32(l0+12))) = an
							c = 20199788
						}
					} else {
						v = 0
						aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
						w = 16
						ad = m.G0
						x = 32
						d = ad - x
						m.G0 = d
						*(*int32)(unsafe.Add(a, uint32(d+w))) = e
						*(*int32)(unsafe.Add(a, uint32(d+20))) = 16930250
						*(*int32)(unsafe.Add(a, uint32(d))) = ab
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac + w
						*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
						*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
						ae = *(*int32)(unsafe.Add(a, _consts[102]))
						h = Fn866(m, ae, 16836846, d)
						a = m.M
						m.G0 = d + x
						if h == 0 {
							c = v
						} else {
							l = 0
							af = *(*int32)(unsafe.Add(a, _consts[102]))
							ag = *(*int32)(unsafe.Add(a, _consts[0]))
							Fn4106(m, ag, af, h)
							a = m.M
							y = *(*int32)(unsafe.Add(a, uint32(h)))
							if 1073741823 < y {
								c = l
							} else {
								z = y + -1
								*(*int32)(unsafe.Add(a, uint32(h))) = z
								if z != 0 {
									c = l
								} else {
									Fn2143(m, h)
									a = m.M
									c = l
								}
							}
						}
					}
				}
			}
		} else {
			c = 0
		}
	} else {
		F = m.G0
		f = F - 16
		m.G0 = f
		G = *(*int32)(unsafe.Add(a, _consts[14]))
		if l1 != 20199788 {
			H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			I = *(*int32)(unsafe.Add(a, uint32(H+12)))
			p = I
		} else {
			p = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16926131
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(f))) = 16915147
		J = Fn4102(m, G, 16849158, f)
		a = m.M
		m.G0 = f + 16
		c = 0
	}
	m.G0 = b + 32
	return c
}
func Fn6653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, D, b, r, E, i, s, F, G, H, I, J, K, t, j, L int32
	var N, k, O, P, Q, R, S, u, v, T, w, c, U, l, n, V int32
	var W, e, X, x, o, y, z, d, Y, A, B, p, q, C, f, g int32
	var Z int64
	_, _ = X, Y
	h = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	r = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 60
	E = m.G0
	i = E - r
	m.G0 = i
	if l1 == h {
		goto c
	}
	s = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&s == 0 {
		goto c
	}
	if l2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	I = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if I&536870912 == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4234(m, l1+16, J, l2, 0, 16876691, 20464912, i+12)
	a = m.M
	t = K
f:
	m.G0 = i + 16
	if t == 0 {
		g = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto g
	}
	Fn514(m, b+16)
	a = m.M
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, N, 16876707)
	a = m.M
	g = L
a:
	m.G0 = b + 80
	return g
c:
	Fn4146(m, 16962332, 1435)
	a = m.M
	t = 0
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		goto h
	}
	if k < j {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = j
	v = P
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	Z = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	T = Fn6646(m, l0, 0, 3252, b+64, Z)
	a = m.M
	if T <= -1 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if -1 < w {
		c = w
		goto d
	}
k:
	Fn514(m, b+16)
	a = m.M
	g = 0
	goto a
d:
	Fn514(m, b+16)
	a = m.M
	if 1029 < uint32(c+5) {
		goto l
	}
	f = c<<4 + 20253584
b:
	g = f
	goto a
m:
	c = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = k
	v = S
	goto j
i:
	Fn514(m, b+16)
	a = m.M
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, R, 16842970)
	a = m.M
	g = Q
	goto a
l:
	if 2147483646 < uint32(c+1073741823) {
		goto n
	}
	U = 0
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	if n == U {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = W + -1
	Fn2196(m, n)
	a = m.M
	o = n
p:
	y = c >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(o+z))) = int32(uint32(c)>>30)&2 | z
	f = o
	goto b
n:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto q
	}
	Y = Fn4136(m)
	a = m.M
	f = 0
	goto b
o:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		X = Fn4136(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = x + 1
r:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto p
q:
	A = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = B + 1
s:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	p = d + 12
	q = c ^ A - A
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = q & 1073741823
	C = int32(uint32(q) >> 30)
	if C != 0 {
		p = p + 4
		q = C
		goto t
	}
	f = d
	goto b
}
func Fn6772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, e, X, Y, Z, f, aa, ab, u, ac, ad, o, p, v, w, ae int32
	var af, x, q, y, ag, g, z, A, ah, h, ai, i, j, aj, ak, B int32
	var d, C, r, D, E, F, k, al, am, s, G, H, I, J, K, L int32
	var t, N, an, O, ao, b, P, Q, l, ap, R, aq, ar, as, S, n int32
	var T, U, V, c int32
	W = m.G0
	e = W - 16
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if X != 0 {
		goto e
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, Z, 17031241)
	a = m.M
	c = Y
a:
	m.G0 = e + 16
	return c
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if f != 0 {
		goto f
	}
	u = 0
g:
	if u == 0 {
		ac = 0
		ad = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, ad, 16928965)
		a = m.M
		c = ac
		goto a
	}
	o = 0
	p = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l1 == o {
		goto h
	}
	w = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&w != 0 {
		goto i
	}
h:
	Fn4146(m, 16962061, 557)
	a = m.M
	g = 0
j:
	if g == 0 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if l2 != 0 {
		goto k
	}
	z = 20199788
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	A = 3
	ah = m.G0
	h = ah - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ai = 0
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	if j == ai {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = ak + -1
	Fn2196(m, j)
	a = m.M
	d = j
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	C = A
	r = d + 16
	D = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E + 4
	F = 1
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if D&F != 0 {
		s = F
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+85))))
	s = int32(uint32(am&64) >> 6)
p:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	H = C + -1
	if H != 0 {
		C = H
		r = r + 4
		D = s
		goto o
	}
	if s == 0 {
		b = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = d + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = t
	N = d + -4
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | an&3
	O = I + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = t
	b = d
b:
	m.G0 = h + 16
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
c:
	if b == 0 {
		c = o
		goto a
	}
	l = 0
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	R = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	aq = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&2 != 0 {
		goto r
	}
	Fn4146(m, 16961758, 534)
	a = m.M
	S = -1
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if -1 < S {
		goto t
	}
	if 1073741823 < n {
		c = l
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		c = l
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = l
	goto a
f:
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+64)))
	u = base.B2i32(ab != 0)
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v < x {
		goto u
	}
	q = x
v:
	if p < q {
		goto w
	}
	y = p
x:
	ag = Fn2574(m, l1+20, y-p)
	a = m.M
	g = ag
	goto j
u:
	q = v
	goto v
w:
	y = q
	goto x
k:
	z = l2
	goto l
y:
	b = 0
	goto b
m:
	B = Fn4221(m, 20217248, A)
	a = m.M
	if B != 0 {
		d = B
		goto n
	}
	goto y
r:
	as = Fn1564(m, R, l, b)
	a = m.M
	S = as
	goto s
t:
	if 1073741823 < n {
		goto d
	}
	U = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
z:
	c = f
	goto a
}
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, ap, aq, ar, i, as, at, au, j, F, av, G, aw, H, ax, c int32
	var ay, az, aA, k, aB, I, J, K, L, aC, t, u, N, aD, l, O int32
	var P, aE, Q, n, R, S, T, aF, U, aG, V, o, W, p, aH, f int32
	var aI, aJ, X, Y, e, Z, aK, aa, v, aL, ab, ac, ad, ae, aM, af int32
	var aN, ag, w, aO, aP, b, x, y, aQ, aR, ah, ai, aS, d, z, aT int32
	var aU, aj, A, aV, g, aW, aX, h, B, ak, aY, aZ, a0, a1, a2, a3 int32
	var C, al, a4, a5, q, am, an, r, a6, a7, a8, D int32
	var a9, ao, s int64
	_, _ = aP, a5
	if l2 == 3 {
		goto t
	}
	E = 3
	ap = Fn4244(m, 16956639, l2, E, E)
	a = m.M
	if ap == 0 {
		return 0
	}
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = m.G0
	i = ar - 16
	m.G0 = i
	as = Fn1652(m, aq, i+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if at == 0 {
		j = as
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, au, 16791302)
	a = m.M
	j = -1
u:
	m.G0 = i + 16
	if j != -1 {
		goto v
	}
	F = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if G == F {
		H = F
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aw
w:
	if H != 0 {
		return 0
	}
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn506(m, ax)
	a = m.M
	if c == 0 {
		goto x
	}
	if c != 0 {
		goto y
	}
	Fn4146(m, 16961948, 714)
	a = m.M
e:
	Q = -1
z:
	n = Q
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	if n != -1 {
		o = n
		goto h
	}
x:
	T = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if U == T {
		V = T
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aG
A:
	if V == 0 {
		goto B
	}
	return 0
h:
	W = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aH = m.G0
	f = aH - 16
	m.G0 = f
	if p != 0 {
		goto C
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	s = -1
i:
	m.G0 = f + 16
	ae = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(aM+88)))
	if af == ae {
		ag = ae
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = aN
D:
	if ag != 0 {
		D = W
		goto a
	}
	if -1 < o {
		goto E
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	aP = Fn4138(m, aO, w, w)
	a = m.M
	return w
y:
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4115(m, aA, 16952475)
		a = m.M
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(k)) {
		aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = aB * (1 - k&3)
		goto f
	}
	I = 3
	J = int32(uint32(k) >> (uint(I) % 32))
	K = k & I
	L = J<<2 + c
	aC = *(*int32)(unsafe.Add(a, uint32(L+8)))
	t = aC
	u = L + 4
	N = J + -1
F:
	if 3 < uint32(t) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	l = aD | t<<30
	O = N + -1
	if 0 < O {
		t = l
		u = u + -4
		N = O
		goto F
	}
	if l < 0 {
		goto G
	}
	n = l * (1 - K)
	goto f
b:
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aE, 16803312)
	a = m.M
	goto e
G:
	if uint32(K) < 2 {
		goto b
	}
	P = -2147483648
	if l == P {
		Q = P
		goto z
	}
	goto b
B:
	o = -1
	goto h
C:
	aI = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	X = aJ & 16777216
	if X != 0 {
		e = p
		goto j
	}
	Y = Fn506(m, p)
	a = m.M
	if Y != 0 {
		e = Y
		goto j
	}
	s = -1
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(Z) {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(aK * (1 - Z&3))
	ab = 0
I:
	if X != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		goto J
	}
	ao = a9
K:
	s = ao
	goto i
H:
	aa = 8
	v = 1
	aL = Fn1663(m, e, f+aa, aa, v, v, v)
	a = m.M
	ab = int32(uint32(aL) >> 31)
	goto I
J:
	ao = -1
	goto K
a:
	return D
E:
	b = Fn742(m, o, 0)
	a = m.M
	if b == 0 {
		D = W
		goto a
	}
L:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if y == 0 {
		ah = b
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aQ == 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y+20)))
	ai = aR
N:
	aS = m.G0
	d = aS - 48
	m.G0 = d
	if -1 < s {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	g = -1
l:
	m.G0 = d + 48
	if x != 0 {
		goto P
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a8 = Fn743(m, b, g)
	a = m.M
	D = a8
	goto a
m:
	if b == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if q == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto d
	}
	Fn2143(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	if a6 != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = b
S:
	return 0
o:
	if -1 < g {
		goto Q
	}
	al = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[77]))
	a5 = Fn4138(m, a4, al, al)
	a = m.M
	goto m
k:
	ai = ah
	goto N
M:
	ah = y + 16
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ai
	z = Fn12350(m, j, d+40, 1, s, d+36)
	a = m.M
	if z == 0 {
		goto T
	}
	if z != 76 {
		A = z
		goto p
	}
	aT = Fn12345(m, j, d+8)
	a = m.M
	if aT != 0 {
		A = 76
		goto p
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aU&2 != 0 {
		goto U
	}
	aj = 8
V:
	A = aj
p:
	*(*int32)(unsafe.Add(a, _consts[10])) = A
	g = -1
	goto l
T:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	g = aV
	goto l
U:
	aj = 70
	goto V
W:
	if -1 < g {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	if aW != 27 {
		goto o
	}
	aX = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	B = h + 12
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if ak&16 == aX {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aY & -17
	Fn4218(m, h)
	a = m.M
X:
	if ak&8 == 0 {
		goto q
	}
	aZ = Fn4281(m, h)
	a = m.M
	if 0 <= aZ {
		goto q
	}
	C = -1
r:
	if C == 0 {
		goto L
	}
	goto m
P:
	Fn4780(m, x)
	a = m.M
	goto W
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	a1 = Fn4828(m)
	a = m.M
	if a1 == 0 {
		goto s
	}
	a2 = Fn4808(m)
	a = m.M
	if a0 != a2 {
		goto s
	}
	a3 = Fn6923(m, h)
	a = m.M
	if !(0 <= a3) {
		C = -1
		goto r
	}
s:
	C = 0
	goto r
n:
	goto S
R:
	Fn2364(m, b)
	a = m.M
	goto n
}
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ao, ap, aq, k, ar, as, at, l, G, au, H, av, I, s, n int32
	var aw, g, ax, ay, J, K, b, L, az, N, t, aA, O, P, Q, R int32
	var aB, S, aC, T, o, aD, h, aE, aF, U, V, c, W, aG, X, u int32
	var aH, Y, Z, aa, ab, aI, ac, aJ, ad, ae, aK, aL, p, aM, aN, aO int32
	var v, w, aP, x, aQ, q, af, i, y, ag, aR, aS, aT, aU, aV, aW int32
	var z, ah, aX, ai, aY, aj, A, aZ, B, a0, r, ak, j, C, al, a1 int32
	var a2, a3, a4, a5, a6, D, E, a7, a8, d int32
	var a9, am, e, ba, an, f int64
	_ = a8
	if l2 == 4 {
		goto o
	}
	F = 4
	ao = Fn4244(m, 16916671, l2, F, F)
	a = m.M
	if ao == 0 {
		return 0
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = m.G0
	k = aq - 16
	m.G0 = k
	ar = Fn1652(m, ap, k+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		l = ar
		goto p
	}
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, at, 16791302)
	a = m.M
	l = -1
p:
	m.G0 = k + 16
	if l != -1 {
		goto q
	}
	G = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if H == G {
		I = G
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = av
r:
	if I != 0 {
		return 0
	}
q:
	s = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = m.G0
	g = aw - 16
	m.G0 = g
	if n != 0 {
		goto s
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	e = -1
d:
	m.G0 = g + 16
	R = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if S == R {
		T = R
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aC
t:
	if T != 0 {
		d = s
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aD = m.G0
	h = aD - 16
	m.G0 = h
	if o != 0 {
		goto u
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	f = -1
e:
	m.G0 = h + 16
	ab = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if ac == ab {
		ad = ab
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aJ
v:
	if ad != 0 {
		d = s
		goto a
	}
	ae = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	aL = m.G0
	p = aL - 16
	m.G0 = p
	aM = Fn1652(m, aK, p+ae)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aN == 0 {
		v = aM
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aO, 16791302)
	a = m.M
	v = -1
w:
	m.G0 = p + 16
	if v == -1 {
		goto x
	}
y:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, w)
	a = m.M
	if 0 <= f|e {
		goto z
	}
	x = 28
A:
	if w != 0 {
		goto B
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	J = ay & 16777216
	if J != 0 {
		b = n
		goto f
	}
	K = Fn506(m, n)
	a = m.M
	if K != 0 {
		b = K
		goto f
	}
	e = -1
	goto d
f:
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(L) {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_s(az * (1 - L&3))
	O = 0
D:
	if J != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if O != 0 {
		goto E
	}
	am = a9
F:
	e = am
	goto d
C:
	N = 8
	t = 1
	aA = Fn1663(m, b, g+N, N, t, t, t)
	a = m.M
	O = int32(uint32(aA) >> 31)
	goto D
E:
	am = -1
	goto F
a:
	return d
u:
	aE = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	U = aF & 16777216
	if U != 0 {
		c = o
		goto g
	}
	V = Fn506(m, o)
	a = m.M
	if V != 0 {
		c = V
		goto g
	}
	f = -1
	goto e
g:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(W) {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(aG * (1 - W&3))
	Y = 0
H:
	if U != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	ba = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if Y != 0 {
		goto I
	}
	an = ba
J:
	f = an
	goto e
G:
	X = 8
	u = 1
	aH = Fn1663(m, c, h+X, X, u, u, u)
	a = m.M
	Y = int32(uint32(aH) >> 31)
	goto H
I:
	an = -1
	goto J
h:
	E = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[77]))
	a8 = Fn4138(m, a7, E, E)
	a = m.M
	d = E
	goto a
x:
	ah = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ai == ah {
		aj = ah
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = aY
K:
	if aj != 0 {
		d = s
		goto a
	}
L:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, A)
	a = m.M
	if 0 <= f|e {
		goto M
	}
	B = 28
N:
	if A != 0 {
		goto O
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[10])) = q
	goto h
z:
	aP = Fn12342(m, l, e, f, v&255)
	a = m.M
	x = aP
	goto A
Q:
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == -1 {
		goto R
	}
	q = x
S:
	if q == 27 {
		goto T
	}
	if q != 0 {
		goto P
	}
	return 20199788
B:
	Fn4780(m, w)
	a = m.M
	goto Q
T:
	af = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	y = i + 12
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if ag&16 == af {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aR & -17
	Fn4218(m, i)
	a = m.M
U:
	if ag&8 == 0 {
		goto i
	}
	aS = Fn4281(m, i)
	a = m.M
	if 0 <= aS {
		goto i
	}
	z = -1
j:
	if z == 0 {
		goto y
	}
	d = af
	goto a
R:
	q = aQ
	goto S
i:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aU = Fn4828(m)
	a = m.M
	if aU == 0 {
		goto k
	}
	aV = Fn4808(m)
	a = m.M
	if aT != aV {
		goto k
	}
	aW = Fn6923(m, i)
	a = m.M
	if !(0 <= aW) {
		z = -1
		goto j
	}
k:
	z = 0
	goto j
V:
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	goto h
M:
	aZ = Fn12342(m, l, e, f, 255)
	a = m.M
	B = aZ
	goto N
W:
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if B == -1 {
		goto X
	}
	r = B
Y:
	if r == 27 {
		goto Z
	}
	if r != 0 {
		goto V
	}
	return 20199788
O:
	Fn4780(m, A)
	a = m.M
	goto W
Z:
	ak = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	C = j + 12
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al&16 == ak {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a1 & -17
	Fn4218(m, j)
	a = m.M
aa:
	if al&8 == 0 {
		goto l
	}
	a2 = Fn4281(m, j)
	a = m.M
	if 0 <= a2 {
		goto l
	}
	D = -1
m:
	if D == 0 {
		goto L
	}
	d = ak
	goto a
X:
	r = a0
	goto Y
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a4 = Fn4828(m)
	a = m.M
	if a4 == 0 {
		goto n
	}
	a5 = Fn4808(m)
	a = m.M
	if a3 != a5 {
		goto n
	}
	a6 = Fn6923(m, j)
	a = m.M
	if !(0 <= a6) {
		D = -1
		goto m
	}
n:
	D = 0
	goto m
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	a := m.M
	var J, K, af, o, x, ag, ah, p, ai, L, g, y, aj, q, r, ak int32
	var al, h, am, N, s, z, O, P, A, t, B, i, e, an, u, v int32
	var ao, ap, j, aq, Q, w, R, f, ar, S, C, D, T, b, as, E int32
	var U, at, k, F, G, V, W, l, n, X, Y, Z, aa, c, ab, H int32
	var d, ac, ad, I, ae int64
	_, _, _ = am, aq, ar
	J = -1
	K = Fn1668(m, l5)
	a = m.M
	if K == 0 {
		H = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2+16))) = K
	af = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	if x == af {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = ah + -1
	g = x
f:
	Fn2196(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_u(l6), float64(1e-09)), base.F64_convert_i64_s(l5))
	y = g
k:
	if y == 0 {
		H = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1+l3<<2+16))) = y
	if 18446744071 < uint64(l5+9223372036) {
		goto l
	}
	d = l5*1000000000 + base.I64_extend_i32_u(l6)
	if 1029 < uint64(d+5) {
		goto m
	}
	i = base.I32_wrap_i64(d)<<4 + 20253584
a:
	c = i
b:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1+l4<<2+16))) = c
	}
	if c != 0 {
		goto n
	}
	ab = -1
o:
	H = ab
e:
	return H
j:
	p = Fn2371(m, 16)
	a = m.M
	if p == 0 {
		ai = Fn4136(m)
		a = m.M
		y = ai
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20184012
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	if 1073741823 < L {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = L + 1
	g = p
	goto f
l:
	e = Fn1668(m, l5)
	a = m.M
	if 1024 < uint32(l6) {
		goto p
	}
	b = l6<<4 + 20253584
c:
	if e == 0 {
		goto g
	}
	if b == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn531(m, e, as)
	a = m.M
	if E != 0 {
		goto q
	}
	U = 0
	F = U
	G = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto i
	}
	Fn2143(m, e)
	a = m.M
i:
	l = G
	n = F
r:
	if b == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if n == 0 {
		c = l
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = l
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		c = l
		goto b
	}
	Fn2143(m, n)
	a = m.M
	c = l
	goto b
m:
	if 2147483646 < uint64(d+1073741823) {
		goto s
	}
	aj = 0
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	if r == aj {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19]))) = al + -1
	Fn2196(m, r)
	a = m.M
	s = r
u:
	z = base.I32_wrap_i64(d)
	O = z >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = z ^ O - O
	P = 8
	*(*int32)(unsafe.Add(a, uint32(s+P))) = int32(uint32(z)>>30)&2 | P
	i = s
	goto a
s:
	ac = d >> 63
	ad = d ^ ac - ac
	if uint64(ad) < 1152921504606846976 {
		goto v
	}
	A = 3
w:
	t = Fn1645(m, A)
	a = m.M
	if t != 0 {
		goto x
	}
	i = 0
	goto a
t:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		am = Fn4136(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = N + 1
y:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	s = h
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = A<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	B = t + 12
	I = ad
z:
	*(*int32)(unsafe.Add(a, uint32(B))) = base.I32_wrap_i64(I) & 1073741823
	ae = int64(uint64(I) >> 30)
	if ae != 0 {
		B = B + 4
		I = ae
		goto z
	}
	i = t
	goto a
v:
	A = 2
	goto w
p:
	if 1073741823 < uint32(l6) {
		goto A
	}
	an = 0
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if v == an {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = ap + -1
	Fn2196(m, v)
	a = m.M
	w = v
C:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = l6
	R = 8
	*(*int32)(unsafe.Add(a, uint32(w+R))) = R
	b = w
	goto c
A:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto D
	}
	ar = Fn4136(m)
	a = m.M
	b = 0
	goto c
B:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		aq = Fn4136(m)
		a = m.M
		b = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20190420
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = Q + 1
E:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	w = j
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = S + 1
F:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	C = l6
	D = f + 12
G:
	*(*int32)(unsafe.Add(a, uint32(D))) = C & 1073741823
	T = int32(uint32(C) >> 30)
	if T != 0 {
		C = T
		D = D + 4
		goto G
	}
	b = f
	goto c
g:
	k = 0
	if e == k {
		l = k
		n = k
		goto r
	}
	F = k
	G = k
	goto h
q:
	at = Fn530(m, E, b)
	a = m.M
	F = E
	G = at
	goto h
n:
	ab = 0
	goto o
}
func Fn6921(m *base.Module) {
	a := m.M
	var c, f, b, g, q, r, h, s, t, u, i, j, k, d, l, n int32
	var e, o, p int32
	_ = u
	c = 20245380
	f = 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if b == 0 {
		goto e
	}
	if b == 20199788 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[108]))
	if g == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if q != 20190420 {
		goto f
	}
	r = Fn2161(m, b, g, 2)
	a = m.M
	if r == 1 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	if h == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 20190420 {
		goto g
	}
	t = Fn2161(m, b, h, 2)
	a = m.M
	if t == 1 {
		goto a
	}
g:
	u = Fn8061(m, f, 0)
	a = m.M
a:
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
	k = f + 1
	if k != 65 {
		c = c + 8
		f = k
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[108]))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, _consts[109]))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	return
e:
	if b == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, g, p, b, j, q, r, s, k, t, u, v, l, w, n int32
	var x, y, h, z, A, B, i, C, d, o, D, f int32
	_, _, _ = s, v, B
	c = l0
	e = l1
	g = l2
	p = m.G0
	b = p - 48
	m.G0 = b
	j = -10000
	if uint32(j) < uint32(c+j) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = Fn4102(m, r, 16958025, b)
	a = m.M
	f = q
a:
	m.G0 = b + 48
	return f
d:
	k = -13
	if !(uint32(k) < uint32(e+k)) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[2]))
		v = Fn4102(m, u, 16958056, b+16)
		a = m.M
		f = t
		goto a
	}
	if e != 2 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	l = c & 65535
	w = base.I32_rem_u_s(l, int32(400))
	n = 29
	x = base.I32_rem_u_s(l, int32(100))
	if x != 0 {
		h = n
		goto c
	}
	if w == 0 {
		h = n
		goto c
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[110])))
	h = y
c:
	if g < 1 {
		goto e
	}
	if g <= h {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn4102(m, A, 16899529, b+32)
	a = m.M
	f = z
	goto a
f:
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3+152)))
	d = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l3, i)
	a = m.M
	if d == i {
		f = i
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d+15))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(d+14))) = uint8(c)
	o = 8
	D = int32(uint32(c) >> (uint(o) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d+o))) = -1
	f = d
	goto a
}
func Fn6987(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, k, c, l, n, o, g, p, q, r, s, d, h, t, u, v int32
	var w, i, e, y, z, A, B, j, C, b, f int32
	_ = A
	x = m.G0
	k = 16
	c = x - k
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = 0 - o
	if 1000000 <= uint32(g) {
		goto b
	}
	d = 0 - l
	h = g
c:
	if 86400 <= uint32(d) {
		goto d
	}
	i = d
	e = 0 - n
e:
	if uint32(e+999999999) < 1999999999 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 999999999
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	A = Fn4102(m, z, 16959679, c)
	a = m.M
	f = y
a:
	m.G0 = c + 16
	return f
b:
	p = 1000000
	q = base.I32_div_s(g, p)
	r = q*-1000000 - o
	s = r >> 31
	d = q - l + s
	h = s&p + r
	goto c
d:
	t = 86400
	u = base.I32_div_s(d, t)
	v = u*-86400 + d
	w = v >> 31
	i = w&t + v
	e = u - n + w
	goto e
f:
	if e|h|i != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	if B == 20476112 {
		f = 20476420
		goto a
	}
g:
	j = 0
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	b = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 20476112, j)
	a = m.M
	if b == j {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	f = b
	goto a
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, o, e, p, q, y, z, A, r, B, C, h, i, s, D int32
	var E, t, u, v, f, g, F, G, H, I, J, K, L, N, O, P int32
	var Q, j, k, l, R, d, S, T, w, n, U, V, c int32
	_, _, _ = I, L, Q
	x = m.G0
	b = x - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	if 4294957297 <= uint32(l1+-10000) {
		goto e
	}
	g = -4
d:
	switch g + 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l0 != 20476976 {
		goto i
	}
	R = Fn6952(m, l, k, j, 20476976)
	a = m.M
	c = R
a:
	m.G0 = b + 64
	return c
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = Fn4102(m, P, 17037759, b+48)
	a = m.M
	c = O
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = Fn4102(m, K, 16959810, b+32)
	a = m.M
	c = J
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42945377992705
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn4102(m, H, 16958025, b+16)
	a = m.M
	c = G
	goto a
e:
	o = -53
	if uint32(o) < uint32(l2+o) {
		goto b
	}
	if l2 == 53 {
		goto j
	}
	g = -2
	goto d
c:
	g = f
	goto d
b:
	if 4294967289 <= uint32(l3+-8) {
		goto k
	}
	g = -3
	goto d
j:
	e = -2
	p = l1 + -1
	q = p & 65535
	y = base.I32_div_u_s(q, int32(100))
	z = base.I32_div_u_s(q, int32(400))
	A = base.I32_rem_s(l1*365+int32(uint32(p)>>2)-y+z+-358, int32(7))
	switch A + e {
	case 0:
	case 1:
		goto b
	default:
		f = e
		goto c
	}
	if l1&3 != 0 {
		f = e
		goto c
	}
	r = l1 & 65535
	B = base.I32_rem_u_s(r, int32(400))
	C = base.I32_rem_u_s(r, int32(100))
	if C != 0 {
		goto b
	}
	if B != 0 {
		f = e
		goto c
	}
	goto b
k:
	h = 7
	i = l1 + -1
	s = i & 65535
	D = base.I32_div_u_s(s, int32(100))
	E = base.I32_div_u_s(s, int32(400))
	t = int32(uint32(i)>>2) + i*365 - D + E
	u = base.I32_rem_s(t+h, h)
	if 3 < u {
		goto l
	}
	v = 1
m:
	Fn6971(m, l2*h+l3+(t-u+v)+-8, b+60, b+52, b+56)
	a = m.M
	f = 0
	goto c
l:
	v = 8
	goto m
i:
	if l0 == 20479068 {
		d = 0
		S = Fn6953(m, l, k, j, d, d, d, d, 20199788, d, 20479068)
		a = m.M
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	T = m.G0
	w = 16
	n = T - w
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = Fn867(m, U, l0, 16899128, b)
	a = m.M
	m.G0 = n + w
	c = V
	goto a
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var l, G, b, e, g, t, u, n, h, o, v, w, f, x, y, z int32
	var A, B, c, d, H, C, I, J, j, p, K, L, N, O, D, P int32
	var Q, i, q, R, r, S, s, E, F, k int32
	_ = H
	l = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	e = Fn3051(m, 16922286)
	a = m.M
	if e == l {
		c = l
		goto a
	}
	g = Fn3051(m, 16922162)
	a = m.M
	if g != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		c = l
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	n = 0
	if u == n {
		B = n
		goto f
	}
	c = n
a:
	if c != 0 {
		goto j
	}
	k = 0
c:
	m.G0 = b + 48
	return k
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[113])))
	H = base.B2i32(uint32(l1) < 3)
	if uint32(l1) < 3 {
		j = d
		goto d
	}
	if l0&3 != 0 {
		goto g
	}
	C = l0 & 65535
	I = base.I32_rem_u_s(C, int32(100))
	if I == 0 {
		goto k
	}
	j = d + 1
d:
	p = l0 + -1
	K = base.I32_div_s(p, int32(4))
	L = base.I32_div_s(p, int32(-100))
	N = base.I32_div_s(p, int32(400))
	O = base.I32_rem_s(l0*365+K+L+N+l2+j+-359, int32(7))
	if uint32(l1) < 3 {
		i = d
		goto b
	}
	if l0&3 != 0 {
		i = d
		goto b
	}
	D = l0 & 65535
	P = base.I32_rem_u_s(D, int32(100))
	if P == 0 {
		goto l
	}
	i = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = O
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l5
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b+q))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i + l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	R = m.G0
	r = R - q
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn867(m, S, c, 17040121, b)
	a = m.M
	m.G0 = r + q
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		k = s
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		k = s
		goto c
	}
	Fn2143(m, c)
	a = m.M
	k = s
	goto c
f:
	Fn2143(m, e)
	a = m.M
	c = B
	goto a
i:
	h = Fn4395(m, e)
	a = m.M
	if h != 0 {
		goto m
	}
	f = 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto h
	}
	Fn2143(m, g)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		c = f
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		c = f
		goto a
	}
	B = f
	goto f
m:
	o = Fn2166(m, h, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		f = o
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		f = o
		goto e
	}
	Fn2143(m, h)
	a = m.M
	f = o
	goto e
g:
	j = d
	goto d
k:
	J = base.I32_rem_u_s(C, int32(400))
	if J != 0 {
		goto g
	}
	j = d + 1
	goto d
l:
	Q = base.I32_rem_u_s(D, int32(400))
	if Q != 0 {
		i = d
		goto b
	}
	i = d + 1
	goto b
}
func Fn7097(m *base.Module, l0 int64) int32 {
	a := m.M
	var j, z, e, A, h, B, C, D, E, q, k, i, r, s, t, u int32
	var l, n, F, o, G, c, d, H, I, J, f, p, v, w, b, x int32
	var y, g int32
	_ = E
	j = 0
	z = m.G0
	e = z - 48
	m.G0 = e
	A = m.G0
	h = A - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = l0
	B = Fn12522(m, h+8, e)
	a = m.M
	if B != 0 {
		q = j
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if C != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
d:
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	E = Fn4140(m, D)
	a = m.M
	q = -1
c:
	m.G0 = h + 16
	if q != 0 {
		g = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+40))
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if 86400 <= uint32(i) {
		goto e
	}
	l = i
	n = 0
f:
	if n|l != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[112]))
	if F == 20476112 {
		d = 20476420
		goto h
	}
g:
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 20476112, o)
	a = m.M
	if c == o {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int32)(unsafe.Add(a, uint32(c+12))) = n
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	d = c
h:
	if k != 0 {
		goto i
	}
	H = Fn7057(m, d, 0)
	a = m.M
	b = H
b:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		g = b
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		g = b
		goto a
	}
	Fn2143(m, d)
	a = m.M
	g = b
a:
	m.G0 = e + 48
	return g
e:
	r = 86400
	s = base.I32_div_s(i, r)
	t = s*-86400 + i
	u = t >> 31
	l = u&r + t
	n = u + s
	goto f
i:
	I = Fn12684(m, k)
	a = m.M
	J = Fn3038(m, 16919915)
	a = m.M
	f = Fn3104(m, k, I, J, 1)
	a = m.M
	if f == 0 {
		b = 0
		goto b
	}
	p = Fn7057(m, d, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		b = p
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		b = p
		goto b
	}
	Fn2143(m, f)
	a = m.M
	b = p
	goto b
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, d, W, h, X, Y, Z, e, aa, ab, ac, B, ad, u, C, i int32
	var ae, af, b, ag, k, ah, l, ai, D, n, aj, v, g, E, F, G int32
	var H, w, I, J, K, x, L, N, ak, j, O, al, am, an, f, ao int32
	var ap, aq, P, ar, o, as, at, p, au, av, aw, y, Q, ax, R, ay int32
	var S, q, r, T, az, U, z, aA, c, s, aB, aC, aD, t, A int32
	_, _ = ad, ar
	V = m.G0
	d = V - 16
	m.G0 = d
	if uint32(l2+-1) < 3 {
		goto h
	}
	W = Fn4244(m, 16935289, l2, 1, 3)
	a = m.M
	if W == 0 {
		goto a
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 != 0 {
		goto i
	}
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if h != 20199788 {
		goto j
	}
	B = 16921210
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935289
	ad = Fn4102(m, aa, 16849158, e)
	a = m.M
	m.G0 = e + 16
a:
	A = 0
f:
	m.G0 = d + 16
	return A
d:
	T = Fn3096(m, h, q, r)
	a = m.M
	if T == 0 {
		A = u
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = 16891808
	z = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	s = Fn4647(m, U, z)
	a = m.M
	if s < z {
		t = z
		goto e
	}
	if s != 0 {
		goto l
	}
	t = 20199788
e:
	m.G0 = c + 16
	A = t
	goto f
i:
	u = 0
	if l2 < 2 {
		q = u
		r = u
		goto d
	}
	C = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 20199788 {
		o = C
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto m
	}
	b = Fn3113(m, i, d+12)
	a = m.M
	if b == 0 {
		goto a
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 0 {
		goto n
	}
	O = b - b
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == al {
		o = b
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, am, 16868217)
	a = m.M
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	B = ac
	goto k
g:
	if l2 == 2 {
		q = o
		r = C
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = m.G0
	p = at - 16
	m.G0 = p
	au = Fn1652(m, as, p+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av == 0 {
		y = au
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aw, 16791302)
	a = m.M
	y = -1
p:
	m.G0 = p + 16
	if y == -1 {
		goto q
	}
	q = o
	r = y
	goto d
m:
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if i != 20199788 {
		goto r
	}
	P = 16921210
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935289
	ar = Fn4102(m, ao, 16849158, f)
	a = m.M
	m.G0 = f + 16
	goto a
c:
	O = j - b
	goto o
b:
	E = g + -5
	F = g + -4
t:
	G = 4
	H = E + G
	w = F + G
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = w
		goto t
	}
	K = H
	x = w
u:
	L = 1
	N = K + L
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 0 {
		K = N
		x = x + L
		goto u
	}
	j = N
	goto c
n:
	k = b + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		j = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		j = l
		goto c
	}
	D = 3
	n = b + D
	if n&D == 0 {
		g = n
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj == 0 {
		j = n
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		j = v
		goto c
	}
	g = v
	goto b
r:
	ap = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	P = aq
	goto s
q:
	Q = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if R == Q {
		S = Q
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = ay
v:
	if S == 0 {
		q = o
		r = -1
		goto d
	}
	goto a
l:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	if s == 1 {
		aC = Fn4648(m, c+8, c+4)
		a = m.M
		t = aC
		goto e
	}
	aD = Fn4649(m, c+8, c+4, 0, s)
	a = m.M
	t = aD
	goto e
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, d, W, h, X, Y, Z, e, aa, ab, ac, B, ad, u, C, i int32
	var ae, af, b, ag, k, ah, l, ai, D, n, aj, v, g, E, F, G int32
	var H, w, I, J, K, x, L, N, ak, j, O, al, am, an, f, ao int32
	var ap, aq, P, ar, o, as, at, p, au, av, aw, y, Q, ax, R, ay int32
	var S, q, r, T, az, U, z, aA, c, s, aB, aC, aD, t, A int32
	_, _ = ad, ar
	V = m.G0
	d = V - 16
	m.G0 = d
	if uint32(l2+-1) < 3 {
		goto h
	}
	W = Fn4244(m, 16935303, l2, 1, 3)
	a = m.M
	if W == 0 {
		goto a
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 != 0 {
		goto i
	}
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	if h != 20199788 {
		goto j
	}
	B = 16921210
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935303
	ad = Fn4102(m, aa, 16849158, e)
	a = m.M
	m.G0 = e + 16
a:
	A = 0
f:
	m.G0 = d + 16
	return A
d:
	T = Fn3097(m, h, q, r)
	a = m.M
	if T == 0 {
		A = u
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = 16891808
	z = 0
	aA = m.G0
	c = aA - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	s = Fn4647(m, U, z)
	a = m.M
	if s < z {
		t = z
		goto e
	}
	if s != 0 {
		goto l
	}
	t = 20199788
e:
	m.G0 = c + 16
	A = t
	goto f
i:
	u = 0
	if l2 < 2 {
		q = u
		r = u
		goto d
	}
	C = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 20199788 {
		o = C
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 == 0 {
		goto m
	}
	b = Fn3113(m, i, d+12)
	a = m.M
	if b == 0 {
		goto a
	}
	if b&3 == 0 {
		g = b
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 0 {
		goto n
	}
	O = b - b
o:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == al {
		o = b
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, am, 16868217)
	a = m.M
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	B = ac
	goto k
g:
	if l2 == 2 {
		q = o
		r = C
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = m.G0
	p = at - 16
	m.G0 = p
	au = Fn1652(m, as, p+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if av == 0 {
		y = au
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, aw, 16791302)
	a = m.M
	y = -1
p:
	m.G0 = p + 16
	if y == -1 {
		goto q
	}
	q = o
	r = y
	goto d
m:
	an = m.G0
	f = an - 16
	m.G0 = f
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if i != 20199788 {
		goto r
	}
	P = 16921210
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935303
	ar = Fn4102(m, ao, 16849158, f)
	a = m.M
	m.G0 = f + 16
	goto a
c:
	O = j - b
	goto o
b:
	E = g + -5
	F = g + -4
t:
	G = 4
	H = E + G
	w = F + G
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = w
		goto t
	}
	K = H
	x = w
u:
	L = 1
	N = K + L
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 0 {
		K = N
		x = x + L
		goto u
	}
	j = N
	goto c
n:
	k = b + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		j = k
		goto c
	}
	l = b + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == 0 {
		j = l
		goto c
	}
	D = 3
	n = b + D
	if n&D == 0 {
		g = n
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aj == 0 {
		j = n
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		j = v
		goto c
	}
	g = v
	goto b
r:
	ap = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	P = aq
	goto s
q:
	Q = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if R == Q {
		S = Q
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = ay
v:
	if S == 0 {
		q = o
		r = -1
		goto d
	}
	goto a
l:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	if s == 1 {
		aC = Fn4648(m, c+8, c+4)
		a = m.M
		t = aC
		goto e
	}
	aD = Fn4649(m, c+8, c+4, 0, s)
	a = m.M
	t = aD
	goto e
}
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, d, S, h, T, U, V, e, W, X, Y, y, Z, z, A, i int32
	var aa, ab, b, ac, k, ad, l, ae, B, n, af, r, g, C, D, E int32
	var F, s, G, H, I, t, J, K, ag, j, L, ah, ai, aj, f, ak int32
	var al, am, N, an, u, ao, v, o, O, P, ap, Q, w, aq, c, p int32
	var ar, as, at, q, x int32
	_, _ = Z, an
	R = m.G0
	d = R - 16
	m.G0 = d
	if uint32(l2+-1) < 3 {
		goto h
	}
	S = Fn4244(m, 16935141, l2, 1, 3)
	a = m.M
	if S == 0 {
		goto c
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		goto i
	}
	V = m.G0
	e = V - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if h != 20199788 {
		goto j
	}
	y = 16921210
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(e))) = 16935141
	Z = Fn4102(m, W, 16849158, e)
	a = m.M
	m.G0 = e + 16
c:
	x = 0
f:
	m.G0 = d + 16
	return x
d:
	if o == 20199788 {
		goto l
	}
	O = o
m:
	P = Fn3143(m, h, O, v)
	a = m.M
	if P == 0 {
		x = z
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = 16891808
	w = 0
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	p = Fn4647(m, Q, w)
	a = m.M
	if p < w {
		q = w
		goto e
	}
	if p != 0 {
		goto n
	}
	q = 20199788
e:
	m.G0 = c + 16
	x = q
	goto f
g:
	if l2 == 2 {
		v = u
		o = A
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = u
	o = ao
	goto d
i:
	z = 0
	if l2 < 2 {
		v = z
		o = 20199788
		goto d
	}
	A = 20199788
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != A {
		goto o
	}
	u = 0
	goto g
j:
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	y = Y
	goto k
o:
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto p
	}
	b = Fn3113(m, i, d+12)
	a = m.M
	if b == 0 {
		goto c
	}
	if b&3 == 0 {
		g = b
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac != 0 {
		goto q
	}
	L = b - b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == ah {
		u = b
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ai, 16868217)
	a = m.M
	goto c
p:
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	if i != 20199788 {
		goto s
	}
	N = 16921210
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16920454
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(f))) = 16935141
	an = Fn4102(m, ak, 16849158, f)
	a = m.M
	m.G0 = f + 16
	goto c
b:
	L = j - b
	goto r
a:
	C = g + -5
	D = g + -4
u:
	E = 4
	F = C + E
	s = D + E
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = s
		goto u
	}
	I = F
	t = s
v:
	J = 1
	K = I + J
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag != 0 {
		I = K
		t = t + J
		goto v
	}
	j = K
	goto b
q:
	k = b + 1
	if k&3 == 0 {
		g = k
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		j = k
		goto b
	}
	l = b + 2
	if l&3 == 0 {
		g = l
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		j = l
		goto b
	}
	B = 3
	n = b + B
	if n&B == 0 {
		g = n
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		j = n
		goto b
	}
	r = b + 4
	if r&3 != 0 {
		j = r
		goto b
	}
	g = r
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(i+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	N = am
	goto t
l:
	O = 0
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	if p == 1 {
		as = Fn4648(m, c+8, c+4)
		a = m.M
		q = as
		goto e
	}
	at = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = at
	goto e
}
func Fn7192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, R, S, T, f, e, i, s, t, u, v, g, d, k int32
	var w, x, y, h, b, U, V, W, X, z, Y, A, B, C, Z, D int32
	var aa, E, l, ab, ac, F, ad, G, ae, H, af, I, j, J, K, L int32
	var N, O, n, P, Q, o, c int32
	if l0 != l1 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if R != 0 {
		g = p
		goto b
	}
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4114(m, q, T, 16921545)
	a = m.M
	d = S
e:
	if d != 0 {
		goto j
	}
	return 0
a:
	return c
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = 0
	b = Fn570(m, l1)
	a = m.M
	if b == h {
		c = h
		goto a
	}
	if y != 0 {
		goto k
	}
	U = Fn7206(m, b)
	a = m.M
	return U
j:
	k = Fn7192(m, l0, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		c = k
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		c = k
		goto a
	}
	Fn2143(m, d)
	a = m.M
	return k
b:
	d = g
	goto e
h:
	f = 0
	e = Fn1557(m, f)
	a = m.M
	if e == f {
		g = f
		goto b
	}
	i = Fn1574(m, e, l1)
	a = m.M
	if i != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		g = f
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		g = f
		goto b
	}
	Fn2143(m, e)
	a = m.M
	d = 0
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto f
	}
	Fn2143(m, i)
	a = m.M
f:
	g = e
	goto b
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 1
m:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+112)))
n:
	z = m.T0[X].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if z == 0 {
		goto o
	}
	Y = Fn7207(m, l0, z, y)
	a = m.M
	if Y != -1 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = h
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		o = h
		goto d
	}
	c = h
	goto a
d:
	Fn2143(m, b)
	a = m.M
	c = o
	goto a
o:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
p:
	if E == 0 {
		goto c
	}
	l = 0
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if F == l {
		G = l
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ad
q:
	ae = Fn4117(m, G, ab)
	a = m.M
	if ae == 0 {
		goto r
	}
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if j == H {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(L <= 1073741823) {
		return 20199788
	}
	P = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = 20199788
	if P != 0 {
		c = Q
		goto a
	}
	o = Q
	goto d
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = l
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	n = 0
	if O == n {
		o = n
		goto d
	}
	c = n
	goto a
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, J, l, n, h, f, c, i, o, p, q, r, s, t, u int32
	var v, j, w, x, y, b, K, L, N, O, P, Q, R, z, A, B int32
	var C, D, E, F, G, S, T, d, e, k, H int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(uint32(l1) < uint32(g)) {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4115(m, J, 16930652)
		a = m.M
		return I
	}
	if l1 != 0 {
		goto b
	}
	F = 12
	G = 20
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	d = S
	e = T
a:
	k = *(*int32)(unsafe.Add(a, uint32(d+e<<2+4)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
d:
	return k
b:
	l = g + -1
	if l1 == l {
		F = 16
		G = 24
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = n + l1
	f = h & 63
	c = int32(uint32(h) >> 6)
	if g>>1 <= l1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		d = i
		e = f
		goto a
	}
	o = c & 7
	if o == 0 {
		j = i
		w = c
		goto f
	}
	p = o
	q = i
	r = c
g:
	s = -1
	t = r + s
	u = *(*int32)(unsafe.Add(a, uint32(q+260)))
	v = p + s
	if v != 0 {
		p = v
		q = u
		r = t
		goto g
	}
	j = u
	w = t
f:
	if uint32(h) < 512 {
		d = j
		e = f
		goto a
	}
	x = w + 8
	y = j
h:
	b = 260
	K = *(*int32)(unsafe.Add(a, uint32(y+b)))
	L = *(*int32)(unsafe.Add(a, uint32(K+b)))
	N = *(*int32)(unsafe.Add(a, uint32(L+b)))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)))
	P = *(*int32)(unsafe.Add(a, uint32(O+b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+b)))
	z = *(*int32)(unsafe.Add(a, uint32(R+b)))
	A = x + -8
	if 8 < A {
		x = A
		y = z
		goto h
	}
	d = z
	e = f
	goto a
e:
	B = int32(uint32(n+l)>>6) - c + 1
	C = l0 + 16
i:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = B + -1
	if 0 < E {
		B = E
		C = D
		goto i
	}
	d = D
	e = f
	goto a
}
func Fn7231(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, ab, d, ac, b, n, z, A, ad, ae, B, af, C, o, D, p int32
	var ag, E, q, ah, j, r, ai, s, F, aj, G, ak, g, t, H, I int32
	var u, J, K, al, am, L, an, N, O, ao, ap, aq, ar, P, h, as int32
	var at, v, au, w, k, av, Q, aw, e, R, S, x, ax, T, U, V int32
	var ay, f, W, az, aA, l, X, Y, Z, aa, y, c int32
	_ = aw
	i = 0
	ab = m.G0
	d = ab - 16
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, _consts[115]))
	b = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if n != 0 {
		goto g
	}
	z = 16921210
	A = Fn12684(m, z)
	a = m.M
	if -1 < A {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, ae, 16901505)
	a = m.M
	C = ad
i:
	e = C
e:
	if e != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		c = i
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	x = 0
	if S == x {
		y = x
		goto d
	}
	c = x
a:
	m.G0 = d + 16
	return c
d:
	Fn2143(m, b)
	a = m.M
	c = y
	goto a
g:
	o = Fn4795(m)
	a = m.M
	if o != 0 {
		goto k
	}
	t = 0
l:
	if t == 0 {
		goto m
	}
	if -1 < t {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = i
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	u = 0
	if I == u {
		y = u
		goto d
	}
	c = u
	goto a
h:
	B = 0
	af = Fn3049(m, z, A, 1, B, B)
	a = m.M
	C = af
	goto i
m:
	O = l0 + 32
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = Fn2152(m, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = Fn4124(m)
	a = m.M
	P = Fn4795(m)
	a = m.M
	if P == 0 {
		goto b
	}
	h = Fn1800(m, P, 20277544)
	a = m.M
	if h == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if v+-1 < 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(h+12)))
	w = v<<2 + au + -4
	k = v
o:
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if av == aq {
		goto p
	}
	Q = k + -1
	if Q < 1 {
		goto b
	}
	w = w + -4
	k = Q
	goto o
k:
	D = Fn1800(m, o, 20277544)
	a = m.M
	if D != 0 {
		j = D
		goto q
	}
	p = -1
	ag = Fn4116(m)
	a = m.M
	if ag != 0 {
		g = p
		goto c
	}
	E = 0
	q = Fn1557(m, E)
	a = m.M
	if q == E {
		g = p
		goto c
	}
	ah = Fn1803(m, o, 20277544, q)
	a = m.M
	if ah < 0 {
		g = p
		goto c
	}
	j = q
q:
	r = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if r+-1 < 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = r<<2 + ai + -4
	F = r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if aj == n {
		g = 1
		goto c
	}
	G = F + -1
	if 1 <= G {
		s = s + -4
		F = G
		goto s
	}
r:
	ak = Fn1566(m, j, n)
	a = m.M
	g = ak >> 31
c:
	t = g
	goto l
n:
	J = 17020534
	K = Fn12684(m, J)
	a = m.M
	if -1 < K {
		goto t
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4115(m, am, 16901505)
	a = m.M
	N = al
u:
	e = N
	goto e
t:
	L = 0
	an = Fn3049(m, J, K, 1, L, L)
	a = m.M
	N = an
	goto u
v:
	e = ap
	goto e
b:
	Fn4104(m, ar)
	a = m.M
	goto v
p:
	aw = Fn1572(m, h, k+-1, k, 0)
	a = m.M
	goto b
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	U = Fn12691(m, T, 46)
	a = m.M
	if U != 0 {
		goto w
	}
	V = T
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ay = m.G0
	f = ay - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	W = f + 12
	Fn2993(m, W)
	a = m.M
	az = Fn3064(m, W, 17037995, d)
	a = m.M
	if -1 < az {
		goto y
	}
	Fn2997(m, f+12)
	a = m.M
	l = 0
z:
	m.G0 = f + 48
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto f
	}
	Fn2143(m, e)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		c = l
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = l
		goto a
	}
	y = l
	goto d
w:
	V = U + 1
	goto x
y:
	aA = Fn3010(m, f+12)
	a = m.M
	l = aA
	goto z
}
func Fn7387(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var an, e, ao, o, p, ap, aq, i, ar, E, q, x, F, G, y, r int32
	var z, c, j, H, I, J, K, L, N, as, d, s, O, at, au, av int32
	var P, aw, k, ax, Q, A, t, ay, R, az, S, B, u, aA, T, v int32
	var aB, U, b, V, W, X, Y, Z, aC, w, h, aa, aD, aE, aF, aG int32
	var aH, aI, aJ, ab, ac, ad, ae, af, aK, ag, aL, ah, aM, aN int32
	var l, ai, aj, C, ak, al, am, n, g, D, f int64
	_, _, _ = ar, aJ, aN
	an = m.G0
	e = an - 32
	m.G0 = e
	l = -1
	if 1029 < uint64(l1+5) {
		goto l
	}
	c = base.I32_wrap_i64(l1)<<4 + 20253584
c:
	if c == 0 {
		f = l
		goto a
	}
	j = Fn1647(m, l2)
	a = m.M
	if j != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = l
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		f = l
		goto a
	}
	Fn2143(m, c)
	a = m.M
	f = l
a:
	m.G0 = e + 32
	return f
l:
	if 2147483646 < uint64(l1+1073741823) {
		goto n
	}
	ao = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	if p == ao {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19]))) = aq + -1
	Fn2196(m, p)
	a = m.M
	q = p
p:
	x = base.I32_wrap_i64(l1)
	F = x >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = x ^ F - F
	G = 8
	*(*int32)(unsafe.Add(a, uint32(q+G))) = int32(uint32(x)>>30)&2 | G
	c = q
	goto c
n:
	ai = l1 >> 63
	aj = l1 ^ ai - ai
	if uint64(aj) < 1152921504606846976 {
		goto q
	}
	y = 3
r:
	r = Fn1645(m, y)
	a = m.M
	if r != 0 {
		goto s
	}
	c = 0
	goto c
o:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		ar = Fn4136(m)
		a = m.M
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = E + 1
t:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	q = i
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = y<<3 | base.I32_wrap_i64(int64(uint64(l1)>>62))&2
	z = r + 12
	C = aj
u:
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(C) & 1073741823
	ak = int64(uint64(C) >> 30)
	if ak != 0 {
		z = z + 4
		C = ak
		goto u
	}
	c = r
	goto c
q:
	y = 2
	goto r
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	L = 16
	N = e + L
	as = m.G0
	d = as - L
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if J == K {
		goto v
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J | P
	aw = Fn2178(m, s, d+12, 20299716, d+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < aw {
		goto w
	}
	if k&1 != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto f
	}
	Fn2143(m, k)
	a = m.M
f:
	A = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t&1 != 0 {
		b = A
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	R = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	if R != 0 {
		b = A
		goto b
	}
	Fn2143(m, t)
	a = m.M
	b = A
b:
	m.G0 = d + 16
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto h
	}
	Fn2143(m, j)
	a = m.M
h:
	if b == 0 {
		f = l
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = m.G0
	w = aC - 16
	m.G0 = w
	h = Fn506(m, b)
	a = m.M
	if h != 0 {
		goto x
	}
	g = -1
d:
	m.G0 = w + 16
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	D = -1
	if D < g {
		goto y
	}
	af = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ag == af {
		ah = af
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aL
z:
	if ah != 0 {
		f = D
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	aM = *(*int32)(unsafe.Add(a, _consts[77]))
	aN = Fn4102(m, aM, 16946447, e)
	a = m.M
	f = D
	goto a
v:
	O = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if O == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if at != 0 {
		b = 0
		goto b
	}
A:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4114(m, s, av, 16921545)
	a = m.M
	b = au
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	S = -2
	B = Fn874(m, s, az&S, k&S, N)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u&1 != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	T = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	if T != 0 {
		goto j
	}
	Fn2143(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v&1 != 0 {
		b = B
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	U = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		b = B
		goto b
	}
	Fn2143(m, v)
	a = m.M
	b = B
	goto b
x:
	al = Fn1670(m, h)
	a = m.M
	if al != -1 {
		n = al
		goto k
	}
	aa = Fn4116(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	aF = Fn4117(m, aa, aE)
	a = m.M
	if aF == aD {
		goto e
	}
	Fn4126(m)
	a = m.M
	if Z != 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG&3 == 2 {
		goto C
	}
	am = 9223372036854775807
D:
	n = am
k:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		g = n
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		g = n
		goto d
	}
	Fn2143(m, h)
	a = m.M
	g = n
	goto d
e:
	n = -1
	goto k
B:
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	aJ = Fn4102(m, Z, 16872241, w)
	a = m.M
	goto e
C:
	am = int64(-9223372036854775807 - 1)
	goto D
y:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = g
	f = g
	goto a
}
func Fn7417(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, A, i, j, k, l, n, B, C, o, D, E, b, F int32
	var p, c, q, r, s, d, t, u, v, e, w, x, G, y, z int32
	g = 0
	h = -4
	f = l0 + h
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	i = A & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = 4
	n = k + l
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	o = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if F == g {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	p = l0 + 8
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 12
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 16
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
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
	} else {
		z = y + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = z
		if z != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, d, i, v, w, l, n, x, y, z, A, B, e, C, f, g int32
	var o, p, h, c, j, q, D, r, k, s, t, b int32
	u = m.G0
	d = u - 16
	m.G0 = d
	if uint32(l2) < 2 {
		goto c
	}
	i = 0
	v = Fn4244(m, 16916216, l2, i, 1)
	a = m.M
	if v == i {
		b = i
		goto a
	}
c:
	if 1 <= l2 {
		goto d
	}
	l = 20199788
e:
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n < x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16801249)
	a = m.M
	b = n
a:
	m.G0 = d + 16
	return b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = w
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != 0 {
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, B, 16955208)
		a = m.M
		b = A
		goto a
	}
	e = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	g = Fn872(m, 20291276, f+12, -2147483647, e)
	a = m.M
	if g != 0 {
		goto g
	}
	h = -1
b:
	m.G0 = f + 16
	if h < 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto h
	}
	j = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j < D {
		goto i
	}
	Fn4115(m, q, 16801249)
	a = m.M
	b = j
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		h = e
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		h = e
		goto b
	}
	Fn2143(m, g)
	a = m.M
	h = e
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	k = Fn872(m, 20302340, d+8, -2147483646, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		b = k
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		b = k
		goto a
	}
	Fn2143(m, c)
	a = m.M
	b = k
	goto a
i:
	Fn4115(m, q, 16955208)
	a = m.M
	b = j
	goto a
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, i, c, G, f, j, k, e, t, l, u, H, g, I, n, J int32
	var b, v, w, o, x, y, z, K, h, L, p, N, A, B, q, C int32
	var D, O, r, P, E, Q, R, S, T, s, U, d int32
	_ = T
	F = m.G0
	i = F - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	j = l1 + 16
	k = G + c
b:
	e = 0
	t = Fn4243(m, j, c, l2, e, 20493064, 1, 2, e, e, i+8)
	a = m.M
	if t == e {
		d = e
		goto a
	}
	l = t
	u = k
g:
	if u == 1 {
		g = 20199788
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	g = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	if b == n {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	w = Fn570(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = w
	if w != 0 {
		goto j
	}
	o = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		d = o
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		d = o
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = o
a:
	m.G0 = i + 16
	return d
f:
	f = l1 + 16
	if f == 0 {
		j = f
		k = c
		goto b
	}
	if 2 <= uint32(c+-1) {
		j = f
		k = c
		goto b
	}
	l = f
	u = c
	goto g
j:
	z = 20490988
	K = m.G0
	h = K - 16
	m.G0 = h
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if L&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if p == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if N == z {
		s = p
		goto d
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto c
	}
	q = A + 20
	C = B + -1
l:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if O&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if r == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if P == z {
		s = r
		goto d
	}
e:
	E = C + -1
	if E != 0 {
		q = q + 4
		C = E
		goto l
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = Fn4102(m, S, 16924376, h)
	a = m.M
	s = R
d:
	m.G0 = h + 16
	U = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = U
	d = b
	goto a
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, ah, f, ai, l, aj, A, B, n, C, D, ak, o, al, E, am int32
	var an, ao, ap, p, aq, g, F, ar, as, at, h, G, au, av, aw, ax int32
	var ay, i, H, I, az, J, K, q, aA, aB, j, r, s, L, N, O int32
	var t, P, aC, Q, u, v, w, aD, R, aE, aF, aG, aH, d, aI, aJ int32
	var aK, S, aL, e, x, aM, c, T, y, U, V, aN, aO, W, X, b int32
	var Y, aP, Z, aa, k, aQ, ab, ac, ad, ae, af, aR, ag, aS int32
	_, _, _ = ap, ay, aL
	z = 20490988
	ah = m.G0
	f = ah - 16
	m.G0 = f
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ai&2 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if l == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if aj == z {
		p = l
		goto e
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto d
	}
	n = A + 20
	C = B + -1
m:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if ak&2 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o+44)))
	if al == z {
		p = o
		goto e
	}
f:
	E = C + -1
	if E != 0 {
		n = n + 4
		C = E
		goto m
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = Fn4102(m, ao, 16924376, f)
	a = m.M
	p = an
e:
	m.G0 = f + 16
	aq = *(*int32)(unsafe.Add(a, uint32(p+12)))
	g = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	if l0 == g {
		goto n
	}
	if l2 == 0 {
		goto a
	}
	F = 148
	ar = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	as = *(*int32)(unsafe.Add(a, uint32(g+F)))
	if ar == as {
		goto g
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if H == 2 {
		goto h
	}
	I = 2
	az = Fn4244(m, 16868797, H, I, I)
	a = m.M
	if az != 0 {
		goto h
	}
	return 0
g:
	at = m.G0
	h = at - 16
	m.G0 = h
	G = 1
	if l2 == 0 {
		i = G
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if au == 20191392 {
		goto o
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	i = 0
b:
	m.G0 = h + 16
	if i != 0 {
		goto a
	}
	return 0
n:
	if l2 == 0 {
		goto a
	}
	goto g
o:
	av = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if av == 0 {
		i = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16868797
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = Fn4102(m, ax, 16806929, h)
	a = m.M
	i = aw
	goto b
h:
	J = l1 + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+448)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	j = *(*int32)(unsafe.Add(a, uint32(aB+40)))
	if q == j {
		e = K
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto p
	}
	s = q
q:
	if s != j {
		goto r
	}
	v = 1
j:
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	if v != 0 {
		e = w
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+448)))
	R = 12
	aE = *(*int32)(unsafe.Add(a, uint32(aD+R)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+40)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+R)))
	aH = m.G0
	d = aH - 16
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[14]))
	if w != 20199788 {
		goto s
	}
	S = 16921210
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(d))) = 16868797
	aL = Fn4102(m, aI, 16849158, d)
	a = m.M
	m.G0 = d + 16
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aM = *(*int32)(unsafe.Add(a, uint32(e+32)))
	c = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	T = 0
	y = *(*int32)(unsafe.Add(a, uint32(c+84)))
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if y&4 == T {
		X = U
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+444)))
	aN = *(*int32)(unsafe.Add(a, uint32(V+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(V+12)))
	W = aN + aO
	X = U + W<<2 + (W+3)&-4 + 4
u:
	b = Fn4220(m, X, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != T))<<3)
	a = m.M
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
v:
	Fn2196(m, b)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aP&4 == 0 {
		goto k
	}
	Fn1892(m, b, c)
	a = m.M
k:
	if b != 0 {
		goto w
	}
	return 0
c:
	v = u
	goto j
p:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if O < 1 {
		u = N
		goto c
	}
	t = r + 16
	P = O
x:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if aC == j {
		goto y
	}
	Q = P + -1
	if Q == 0 {
		u = N
		goto c
	}
	t = t + 4
	P = Q
	goto x
z:
	u = base.B2i32(j == 20218840)
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if L != 0 {
		s = L
		goto q
	}
	goto z
y:
	v = 1
	goto j
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	S = aK
	goto t
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = b
	*(*int32)(unsafe.Add(a, uint32(b+12))) = x
	k = b + -8
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aQ == 0 {
		goto C
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	return b
C:
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	af = b + -4
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aR&3
	ag = ab + 3824
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = k
	goto D
}
func Fn7857(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, i, j, k, d, l, n, o, e, p, q, r, f, s, t int32
	var u, g, v, w, x, h, y, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
	k = b + 4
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
	o = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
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
	}
	r = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			if t != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	u = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = w
			if w != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	x = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var t, k, l, n, f, a, g, u, v, w, x, y, z, A, B, o int32
	var h, C, i, j, D, p, q, c, r, s, d, e int32
	_ = D
	if l2-l1 < 1 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 45 {
		d = l1
		e = 0
		goto a
	}
	k = 1
	l = l1 + k
	n = l2 - l
	if n < k {
		goto c
	}
	f = 0
	a = l
	g = n
d:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+u))))
	switch v {
	case 0, 1, 8:
		d = a
		e = f
		goto a
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 27:
		goto h
	}
	c = a + 1
b:
	r = l2 - c
	if 0 < r {
		a = c
		g = r
		goto d
	}
c:
	s = -1
i:
	return s
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	return e
h:
	o = 1
	h = a + o
	if l2-h < o {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if C != 45 {
		c = h
		goto b
	}
	i = a + 2
	if l2-i < 1 {
		s = -1
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	D = base.B2i32(j == 62)
	if j == 62 {
		goto j
	}
	p = i
k:
	if j == 62 {
		goto l
	}
	q = 0
m:
	d = p
	e = q
	goto a
g:
	if 4 <= uint32(g) {
		goto n
	}
	return -2
f:
	if 3 <= uint32(g) {
		goto o
	}
	return -2
e:
	if g == 1 {
		return -2
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if x != 0 {
		d = a
		e = f
		goto a
	}
	c = a + 2
	goto b
o:
	y = *(*int32)(unsafe.Add(b, uint32(l0+356)))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if z != 0 {
		d = a
		e = f
		goto a
	}
	c = a + 3
	goto b
n:
	A = *(*int32)(unsafe.Add(b, uint32(l0+360)))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, a)
	b = m.M
	if B != 0 {
		d = a
		e = f
		goto a
	}
	c = a + 4
	goto b
j:
	p = a + 3
	goto k
l:
	q = 13
	goto m
}
func Fn8593(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, h, G, l, H, I, J, K, g, i, n, L, o, p, q int32
	var r, s, t, N, j, k, u, v, w, O, P, Q, x, d, R, S int32
	var y, T, U, z, A, V, c, B, W, f, X, Y, C, D, Z, aa int32
	var e int32
	var ab, ac, ad, ae, E int64
	_ = L
	F = m.G0
	b = F - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = G
	I = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if I == H {
		goto f
	}
	J = 0
	K = m.G0
	g = K - 16
	m.G0 = g
	i = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if i == 1 {
		goto g
	}
	n = i
h:
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(n)
	if i != 1 {
		goto b
	}
	L = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(o)
	if o == p {
		goto i
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[120]))
	if r == q {
		goto j
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = s
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(s)
	j = q
k:
	k = *(*int32)(unsafe.Add(a, uint32(t+j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	w = j + 4
	if r<<2 != w {
		j = w
		goto k
	}
	if N == 0 {
		goto b
	}
	Fn12724(m, t)
	a = m.M
b:
	m.G0 = g + 16
f:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if P == 3 {
		y = 20515712
		goto l
	}
	Q = m.G0
	x = 16
	d = Q - x
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19606444
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8568(m, b+40, 20515672, 4619, 19579686, 21, d+4)
	a = m.M
	m.G0 = d + x
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = S
l:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn8594(m, b+40, 20218840, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z != 0 {
		goto o
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn4780(m, l)
	a = m.M
	goto e
g:
	n = J
	goto h
j:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(O)
	goto b
i:
	Fn10196(m, g+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = m.G0
	e = aa - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579686
	Fn11407(m, b+48)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8589(m, 16964439, e+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
	if X < Y {
		goto p
	}
	Fn8596(m, f)
	a = m.M
a:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	m.G0 = b + 80
	return 1
n:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	A = 8
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19576948
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + A
	E = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(E)%64) | base.I64_extend_i32_u(c+A)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(E)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19583060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
	goto a
}
func Fn8633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, f, c, p, q, g, r, h, d, i, j int32
	var s, t, u, v, k, w, x, y, z, A, B, C, D, E, F, e int64
	l = m.G0
	b = l - 80
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if n == 3 {
		g = 20513768
		goto c
	}
	o = m.G0
	f = 16
	c = o - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602764
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19602564
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+40, 20513728, 4634, 19579611, 22, c+4)
	a = m.M
	m.G0 = c + f
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = q
c:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 0
	d = Fn3049(m, 19579611, 22, 1, h, h)
	a = m.M
	if d == 0 {
		goto e
	}
	Fn8538(m, b, l1, d, r)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	k = 1
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	if w != k {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	e = k
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 80
	return
e:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	goto a
f:
	Fn8555(m, b+40, 20505576, l1)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if B == 1 {
		C = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
		e = 1
		goto b
	}
	e = 0
	goto b
}
func Fn8803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, k, l, d, n, o, p, q, u, g, e, v, w int32
	var x, h, c, f, i, j int32
	var y, z, A, B int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if t&16 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = k + 1
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
e:
	d = Fn12722(m, 8)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20226624
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	j = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 48
	return
g:
	Fn8566(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11116(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p = Fn3113(m, l1, b+44)
	a = m.M
	if p != 0 {
		goto h
	}
	q = b + 8
	u = m.G0
	g = u - 16
	m.G0 = g
	e = Fn4124(m)
	a = m.M
	if e == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, _consts[124]))
	if w == 2 {
		goto j
	}
	Fn8559(m, g+15)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if v == x {
		goto k
	}
	Fn8560(m, q, e)
	a = m.M
l:
	m.G0 = g + 16
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	h = b + 16
	z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	j = 1
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto m
	}
	i = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = 0
	goto a
k:
	Fn8565(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8561(m, q)
	a = m.M
	goto l
m:
	f = Fn12722(m, c)
	a = m.M
	if f == 0 {
		goto g
	}
	if c == 0 {
		i = f
		goto b
	}
	base.MemoryCopy(m, f, p, c)
	i = f
	goto b
}
func Fn8829(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, h, I, J, K, b, L, ae, N, O, P, n, l, af, ag, i int32
	var e, Q, z, r, A, ah, ai, aj, o, R, B, f, s, t, u, S int32
	var ak, al, C, am, D, T, U, an, v, E, V, ao, F, ap, G, aq int32
	var H, p, w, ar, W, q, as, x, at, c, au, k, X, av, j int32
	var Y, g, d, y, Z, aa, ab, aw, ac int64
	ad = m.G0
	h = ad - 32
	m.G0 = h
	I = 3
	J = base.I32_div_u_s(l2, I)
	K = J << 2
	if l2-J*I != 0 {
		goto l
	}
	b = K
m:
	if b <= -1 {
		goto n
	}
	if b != 0 {
		goto o
	}
	L = 1
	ae = Fn9192(m, l1, l2, L, 0)
	a = m.M
	i = ae
	e = L
p:
	if uint32(b) < uint32(i) {
		goto q
	}
	Q = 0
	z = (Q - i) & 3
	if z == Q {
		goto d
	}
	r = b - i
	if b == i {
		goto e
	}
	A = e + i
	ah = 61
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	if z == 1 {
		goto d
	}
	if r == 1 {
		goto e
	}
	ai = 61
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(ai)
	if z == 2 {
		goto d
	}
	if r == 2 {
		goto e
	}
	aj = 61
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(aj)
d:
	o = h + 12
	if b == 0 {
		goto i
	}
	R = b + -7
	if uint32(b) < uint32(R) {
		goto r
	}
	B = R
s:
	f = 0
t:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	t = base.I32_extend8_s(s)
	if t < 0 {
		goto u
	}
	if ((e+3)&-4-e-f)&3 != 0 {
		goto v
	}
	if uint32(B) <= uint32(f) {
		p = f
		goto j
	}
	u = f
w:
	S = e + u
	ak = *(*int32)(unsafe.Add(a, uint32(S+4)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if (ak|al)&-2139062144 != 0 {
		p = u
		goto j
	}
	C = u + 8
	if uint32(C) < uint32(B) {
		u = C
		goto w
	}
	p = C
j:
	if uint32(b) <= uint32(p) {
		q = p
		goto b
	}
	w = p
x:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e+w))))
	if ar < 0 {
		q = w
		goto b
	}
	W = w + 1
	if b != W {
		w = W
		goto x
	}
i:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as != 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		m.G0 = h + 32
		return
	}
	aw = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	X = 12
	av = m.G0
	j = av - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(j))) = 19581372
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19581356
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h + X
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ac)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ac)%64) | base.I64_extend_i32_u(j)
	Fn8589(m, 16780435, j+16, 19581384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G0
	k = au - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	ab = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ab | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ab | base.I64_extend_i32_u(k+12)
	Fn8589(m, 16778292, k+16, 19579096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	x = 19579112
	at = m.G0
	c = at - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto z
	}
	if uint32(b) < uint32(b) {
		goto A
	}
	y = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(i) <= uint32(b) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8566(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8589(m, 19760164, 35, 19625136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b = K + 4
	goto m
o:
	N = 1
	if b != 0 {
		goto D
	}
	n = 0
k:
	l = Fn12722(m, n)
	a = m.M
	if l == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+-4))))
	if af&3 == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryFill(m, l, int32(0), n)
f:
	if l == 0 {
		goto C
	}
	ag = Fn9192(m, l1, l2, l, b)
	a = m.M
	i = ag
	e = l
	goto p
D:
	Y = base.I64_extend_i32_u(b) * base.I64_extend_i32_u(N)
	O = base.I32_wrap_i64(Y)
	if uint32(N|b) < 65536 {
		n = O
		goto k
	}
	if base.I32_wrap_i64(int64(uint64(Y)>>32)) != 0 {
		goto E
	}
	P = O
F:
	n = P
	goto k
E:
	P = -1
	goto F
r:
	B = 0
	goto s
b:
	if uint32(q) < uint32(b) {
		f = q
		goto t
	}
	goto i
v:
	q = f + 1
	goto b
u:
	g = 1103806595072
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[126]))))
	switch am + -2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		d = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = d | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto y
g:
	q = H + 1
	goto b
c:
	G = f + 2
	if uint32(b) <= uint32(G) {
		d = 0
		goto a
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e+G))))
	if aq <= -65 {
		H = G
		goto g
	}
	d = 2203318222848
	goto a
J:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e+U))))
	switch s + -240 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	}
	if 2 < uint32((t+15)&255) {
		d = g
		goto a
	}
	if E < -64 {
		goto h
	}
	d = g
	goto a
M:
	v = int32(*(*int8)(unsafe.Add(a, uint32(e+T))))
	switch s + -224 {
	case 0:
		goto N
	default:
	case 13:
		goto O
	}
	if uint32((t+31)&255) < 12 {
		goto P
	}
	if t&-2 != -18 {
		d = g
		goto a
	}
	if v < -64 {
		goto c
	}
	d = g
	goto a
Q:
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+D))))
	if -65 < an {
		d = g
		goto a
	}
	H = D
	goto g
I:
	U = f + 1
	if uint32(U) < uint32(b) {
		goto J
	}
	d = 0
	goto a
H:
	T = f + 1
	if uint32(T) < uint32(b) {
		goto M
	}
	d = 0
	goto a
G:
	D = f + 1
	if uint32(D) < uint32(b) {
		goto Q
	}
	d = 0
	goto a
O:
	if -97 < v {
		d = g
		goto a
	}
	goto c
N:
	if v&-32 == -96 {
		goto c
	}
	d = g
	goto a
P:
	if v < -64 {
		goto c
	}
	d = g
	goto a
h:
	V = f + 2
	if uint32(V) < uint32(b) {
		goto R
	}
	d = 0
	goto a
L:
	if -113 < E {
		d = g
		goto a
	}
	goto h
K:
	if uint32((E+112)&255) < 48 {
		goto h
	}
	d = g
	goto a
R:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e+V))))
	if !(ao <= -65) {
		d = 2203318222848
		goto a
	}
	F = f + 3
	if uint32(b) <= uint32(F) {
		d = 0
		goto a
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e+F))))
	if ap < -64 {
		H = F
		goto g
	}
	d = 3302829850624
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	Z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, e, d, f, l, g, h, b, n, o, i, y, z, j, p, k int32
	var q, r, s, A, B, t, u, v, w, C, c, D int32
	var E, F, G, H int64
	x = m.G0
	e = x - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto e
	}
	f = 0
	t = f
	u = 19768400
	v = f
	w = f
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	m.G0 = e + 16
	return
b:
	Fn11116(m, b, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19644138
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19644168
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = d + 1
	if 536870911 < uint32(l) {
		goto a
	}
	g = l << 3
	h = d + 9
	b = g + h
	if uint32(b) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(b) {
		goto a
	}
	if b != 0 {
		goto g
	}
	p = 8
h:
	k = p + g
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto i
	}
	base.MemoryCopy(m, k, q, h)
i:
	r = d<<3 + 8
	if r == 0 {
		goto j
	}
	s = (d ^ -1) << 3
	base.MemoryCopy(m, k+s, q+s, r)
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = d
	u = k
	v = B
	w = A
	goto f
g:
	if 7 < uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		o = 28
		goto c
	}
	if uint32(b) <= 4294967224 {
		goto l
	}
	i = 48
d:
	if i != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = y
m:
	if j == 0 {
		goto b
	}
	p = j
	goto h
k:
	z = Fn12722(m, b)
	a = m.M
	j = z
	goto m
c:
	i = o
	goto d
n:
	if n != 0 {
		goto o
	}
	i = 48
	goto d
l:
	n = Fn12730(m, 16, b)
	a = m.M
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = n
	o = 0
	goto c
}
func Fn8918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, c, z, n, A, B, o, h, C, D, E, F, d, p, q, G int32
	var H, I, J, i, r, K, s, b, L, t, e, j, u, k, v, N int32
	var O, P, g, Q, w, x, f, l int32
	var R, S, T, U, V, W, X, Y int64
	y = m.G0
	c = y - 48
	m.G0 = c
	if l3&255 != 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn585(m, z, l2, l1)
	a = m.M
	if -1 < n {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	o = B + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = *(*int32)(unsafe.Add(a, _consts[124]))
	if D == 2 {
		goto g
	}
	E = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = E
	q = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	if G != 2 {
		goto h
	}
	Fn4272(m, q)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = p
	I = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if I == H {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = d + 16
g:
	J = *(*int32)(unsafe.Add(a, _consts[125]))
	if C == J {
		goto i
	}
	i = c + 8
	r = 0
	K = m.G0
	s = 48
	b = K - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
	Fn11410(m, b+36, b+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = U
	m.G0 = b + s
j:
	k = c + 8
	V = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	l = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = c + 48
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if O&4 != 0 {
		goto k
	}
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741824 <= g {
		f = P
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = g + 1
	if g == 1073741823 {
		f = Q
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = g
	if g != 0 {
		f = w
		goto a
	}
	Fn2143(m, 20217248)
	a = m.M
	f = w
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	l = 0
	goto d
i:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if n == 1 {
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	l = v
	goto d
f:
	t = 8
	e = c + t
	j = Fn12721(m, t)
	a = m.M
	if j != 0 {
		goto l
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11405(m, d+4)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19766508
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		f = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
	f = l2
	goto a
}
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, i, d, z, j, e, c, A, k, l, g, n, B, f, o int32
	var p, q, r, s, C, t, D, u, h, E, v, w, b int32
	_ = x
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = i
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if z != 4660 {
		goto f
	}
	j = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if e != 0 {
		goto h
	}
	k = 0
	l = 4660
i:
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if k != 0 {
		f = g
		goto b
	}
	if g == 0 {
		n = l
		goto c
	}
	f = g
b:
	if f != 0 {
		b = f
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto j
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto k
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if C&1 != 0 {
		goto l
	}
	b = 0
a:
	*(*int32)(unsafe.Add(a, _consts[116])) = y
	return b
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if o != 0 {
		d = o
		goto e
	}
	goto d
c:
	B = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = B
	goto b
m:
	if c == 0 {
		goto d
	}
	n = c
	goto c
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if A&2 != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
	l = c
	goto i
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c == 4660 {
		j = e
		goto g
	}
	goto n
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		b = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = t << 2
	h = D
o:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
	w = u + -4
	if w != 0 {
		u = w
		h = h + 4
		goto o
	}
	b = 0
	goto a
}
func Fn9170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c, x, U, i, V, j, W, y, X, g, z, Y, A, Z, B int32
	var C, D, aa, d, E, ab, b, ac, ad, k, l, ae, e, o, F, G int32
	var af, H, I, p, q, ag, ah, ai, aj, J, ak, al, am, an, h, ao int32
	var K, ap, f, r, L, N, aq, O, P, s, t, ar, as, at, au, av int32
	var n, aw, u, v, Q, R int32
	var ax, ay, az, aA, S, w int64
	T = m.G0
	c = T - 48
	m.G0 = c
	x = c + 8
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = m.G0
	j = V - 16
	m.G0 = j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+198)))
	if W != 0 {
		goto h
	}
	Fn9141(m, x, U, l2, i)
	a = m.M
i:
	m.G0 = j + 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 1 {
		goto j
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	w = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if R != 0 {
		goto c
	}
	Fn2143(m, v)
	a = m.M
c:
	m.G0 = c + 48
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(i)+180))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(X)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	Y = Fn8686(m, y, l2, j+12)
	a = m.M
	A = Y & 255
	if A != 39 {
		B = A
		goto l
	}
	Z = Fn8687(m, y, l2)
	a = m.M
	B = Z & 255
l:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	Fn9142(m, x, B, l2, i)
	a = m.M
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ac != 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != k {
		goto e
	}
	l = 1
	ae = m.G0
	e = ae - 16
	m.G0 = e
	o = l + k
	if uint32(l) <= uint32(o) {
		goto n
	}
	F = 0
	Fn8629(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) <= uint32(ao-h) {
		goto o
	}
	K = 1
	ap = m.G0
	f = ap - 16
	m.G0 = f
	r = d + h
	if uint32(d) <= uint32(r) {
		goto p
	}
	L = 0
	Fn8629(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = an
	goto f
e:
	J = k + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = 44
	*(*uint8)(unsafe.Add(a, uint32(ak+k))) = uint8(al)
	h = J
	goto f
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 8
	I = G << 1
	if uint32(o) < uint32(I) {
		goto q
	}
	p = o
r:
	if uint32(p) < uint32(H) {
		goto s
	}
	q = p
t:
	Fn8631(m, e+4, G, af, q, l, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ag != 1 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8629(m, ah, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	p = I
	goto r
s:
	q = H
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	m.G0 = e + 16
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + d
	S = 0
	if ab < 1 {
		w = S
		goto b
	}
	Fn12725(m, E)
	a = m.M
	w = S
	goto b
g:
	if d == 0 {
		u = n
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, aw+n, E, d)
	u = n
	goto a
o:
	if d == 0 {
		u = h
		goto a
	}
	n = h
	goto g
v:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = av
	goto g
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 8
	P = N << 1
	if uint32(r) < uint32(P) {
		goto w
	}
	s = r
x:
	if uint32(s) < uint32(O) {
		goto y
	}
	t = s
z:
	Fn8631(m, f+4, N, aq, t, K, K)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ar != 1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	s = P
	goto x
y:
	t = O
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	m.G0 = f + 16
	goto v
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, c, k, o, p, q, l, r, d, n, s, D, E, t, g, F int32
	var G, H, I, e, u, v, J, K, L, N, h, w, O, x, b, P int32
	var f, i, y, j, z, A, B int32
	var Q, R, S, T, U, V, W, X int64
	C = m.G0
	c = C - 64
	m.G0 = c
	if l3 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o < 1073741824 {
		l = k
		r = o
		goto a
	}
	d = k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	s = Fn872(m, l2, c+8, -2147483646, n)
	a = m.M
	if s == n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	z = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	m.G0 = c + 64
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	d = l
	goto b
e:
	p = 20199788
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < q {
		d = p
		goto b
	}
	l = p
	r = q
	goto a
f:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	t = E + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	if g == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	if G == 2 {
		goto i
	}
	H = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = H
	v = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 63
	J = *(*int32)(unsafe.Add(a, _consts[124]))
	if J != 2 {
		goto j
	}
	Fn4272(m, v)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = u
	L = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if L == K {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = e + 16
i:
	N = *(*int32)(unsafe.Add(a, _consts[125]))
	if F == N {
		goto k
	}
	h = c + 24
	w = 0
	O = m.G0
	x = 48
	b = O - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(P)
	Fn11410(m, b+36, b+47)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	m.G0 = b + x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
l:
	j = c + 24
	U = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	z = 1
	goto g
k:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	f = c + 24
	i = Fn12721(m, 8)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11405(m, e+4)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(y)
	goto l
}
func Fn9197(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, k, K, al, f, L, i, am, an, l, ao, ap, c, n, N int32
	var g, O, P, Q, aq, o, p, R, ar, q, S, as, at, r, s, T int32
	var au, t, U, av, aw, u, v, V, ax, w, W, ay, x, az, aA, aB int32
	var aC, y, X, j, aD, d, z, Y, h, Z, aa, ab, aE, A, B, ac int32
	var aF, C, ad, aG, aH, D, E, ae, aI, F, af, aJ, aK, G, H, ag int32
	var aL, I, ah, aM, J, aN, aO, aP, aQ, ai, aj, aR, aS, aT, aU, aV int32
	var e int32
	var aW int64
	ak = m.G0
	b = ak - 48
	m.G0 = b
	k = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)+12))
	am = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, 4)
	a = m.M
	if am != 0 {
		e = k
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if an&128 != 0 {
		goto e
	}
	l = 1
	ao = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, l)
	a = m.M
	if ao != 0 {
		e = l
		goto a
	}
	ap = m.G0
	c = ap - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N&33554432 != 0 {
		goto f
	}
	if N&67108864 != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(g) < 10 {
		o = 3
		p = g
		goto h
	}
	O = 1
	P = 100
	Q = base.I32_div_u_s(g, P)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((g-Q*P)&255<<(uint(O)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aq)
	o = O
	p = Q
h:
	if g == 0 {
		goto i
	}
	if p == 0 {
		q = o
		goto j
	}
i:
	R = o + -1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+R))) = uint8(ar)
	q = R
j:
	S = 1
	as = Fn9158(m, l1, S, S, 0, c+11+q, q^3)
	a = m.M
	x = as
b:
	m.G0 = c + 16
	if x != 0 {
		e = l
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	ai = az
	aj = aB
k:
	aR = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19777040, 1)
	a = m.M
	e = aR
a:
	m.G0 = b + 48
	return e
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, aS, 20103655, 4)
	a = m.M
	e = aV
	goto a
e:
	aC = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if aC != 0 {
		e = k
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	X = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + X
	j = b + 32
	aD = m.G0
	d = aD - X
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y&33554432 != 0 {
		goto l
	}
	if Y&67108864 != 0 {
		goto m
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(h) < 10 {
		A = 3
		B = h
		goto n
	}
	Z = 1
	aa = 100
	ab = base.I32_div_u_s(h, aa)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32((h-ab*aa)&255<<(uint(Z)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aE)
	A = Z
	B = ab
n:
	if h == 0 {
		goto o
	}
	if B == 0 {
		C = A
		goto p
	}
o:
	ac = A + -1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ac))) = uint8(aF)
	C = ac
p:
	ad = 1
	aG = Fn9158(m, j, ad, ad, 0, d+11+C, C^3)
	a = m.M
	J = aG
c:
	m.G0 = d + 16
	if J != 0 {
		e = y
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aN, 19631421, 2)
	a = m.M
	if aQ != 0 {
		e = y
		goto a
	}
	ai = f
	aj = i
	goto k
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = 3
	v = aw
q:
	V = 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v&V)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+u+-2))) = uint8(ax)
	w = u + -1
	W = int32(uint32(v)>>4) & V
	if W != 0 {
		u = w
		v = W
		goto q
	}
	ay = Fn9158(m, l1, 1, 20107708, 2, c+14+w+-1, 3-w)
	a = m.M
	x = ay
	goto b
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 3
	s = at
r:
	T = 15
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s&T)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+r+-2))) = uint8(au)
	t = r + -1
	U = int32(uint32(s)>>4) & T
	if U != 0 {
		r = t
		s = U
		goto r
	}
	av = Fn9158(m, l1, 1, 20107708, 2, c+9+t+-1, 3-t)
	a = m.M
	x = av
	goto b
m:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	G = 3
	H = aK
s:
	ag = 15
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(H&ag)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+G+-2))) = uint8(aL)
	I = G + -1
	ah = int32(uint32(H)>>4) & ag
	if ah != 0 {
		G = I
		H = ah
		goto s
	}
	aM = Fn9158(m, j, 1, 20107708, 2, d+14+I+-1, 3-I)
	a = m.M
	J = aM
	goto c
l:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	D = 3
	E = aH
t:
	ae = 15
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E&ae)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+D+-2))) = uint8(aI)
	F = D + -1
	af = int32(uint32(E)>>4) & ae
	if af != 0 {
		D = F
		E = af
		goto t
	}
	aJ = Fn9158(m, j, 1, 20107708, 2, d+9+F+-1, 3-F)
	a = m.M
	J = aJ
	goto c
}
func Fn9208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, f, d, h, e, j, k, l, n, o, p, q, r, s, t int32
	var g, u, v, w, x, y, z, A, b int32
	i = m.G0
	c = i - 16
	m.G0 = c
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19619724, 21)
	a = m.M
	if j != 0 {
		b = f
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if k&128 != 0 {
			t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631418, 3)
			a = m.M
			if t != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				u = Fn9209(m, c, 20111546, 7)
				a = m.M
				if u != 0 {
					b = g
				} else {
					v = Fn9209(m, c, 19777334, 2)
					a = m.M
					if v != 0 {
						b = g
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						y = Fn9155(m, w, x, c, 19631696)
						a = m.M
						if y != 0 {
							b = g
						} else {
							z = Fn9209(m, c, 19631421, 2)
							a = m.M
							if z != 0 {
								b = 1
							} else {
								A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776083, 1)
								a = m.M
								b = A
							}
						}
					}
				}
			}
		} else {
			l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631415, 3)
			a = m.M
			if l != 0 {
				b = f
			} else {
				n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20111546, 7)
				a = m.M
				if n != 0 {
					b = f
				} else {
					o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777334, 2)
					a = m.M
					if o != 0 {
						b = f
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						r = Fn9155(m, p, q, d, h)
						a = m.M
						if r != 0 {
							b = f
						} else {
							s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631645, 2)
							a = m.M
							b = s
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn9274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, i, P, C, f, D, g, Q, R, j, S, T, d, k, E int32
	var U, V, l, n, W, o, F, X, Y, p, q, Z, r, G, aa, s int32
	var ab, ac, ad, ae, t, H, h, af, e, u, I, ag, ah, v, w, ai int32
	var x, J, aj, ak, y, z, al, A, K, am, B, an, ao, ap, aq, L int32
	var N, ar, as, at, au, av, c int32
	var aw int64
	O = m.G0
	b = O - 48
	m.G0 = b
	i = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != i {
		goto d
	}
	C = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + C
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, C)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if R&128 != 0 {
		goto e
	}
	j = 1
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, j)
	a = m.M
	if S != 0 {
		c = j
		goto a
	}
	T = m.G0
	d = T - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto f
	}
	if E&67108864 != 0 {
		goto g
	}
	U = Fn8893(m, k, l1)
	a = m.M
	s = U
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	L = ab
	N = ad
h:
	ar = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, L, 19777040, 1)
	a = m.M
	c = ar
a:
	m.G0 = b + 48
	return c
d:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 20103655, 4)
	a = m.M
	c = av
	goto a
e:
	ae = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if ae != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	H = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + H
	h = b + 32
	af = m.G0
	e = af - H
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if I&33554432 != 0 {
		goto i
	}
	if I&67108864 != 0 {
		goto j
	}
	ag = Fn8893(m, u, h)
	a = m.M
	B = ag
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19631421, 2)
	a = m.M
	if aq != 0 {
		c = t
		goto a
	}
	L = f
	N = g
	goto h
g:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = Y
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(Z)
	r = p + -1
	G = int32(uint32(q) >> 4)
	if G != 0 {
		p = r
		q = G
		goto k
	}
	aa = Fn9158(m, l1, 1, 20107708, 2, d+8+r+-1, 9-r)
	a = m.M
	s = aa
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = V
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(W)
	o = l + -1
	F = int32(uint32(n) >> 4)
	if F != 0 {
		l = o
		n = F
		goto l
	}
	X = Fn9158(m, l1, 1, 20107708, 2, d+8+o+-1, 9-o)
	a = m.M
	s = X
	goto b
j:
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = ak
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(al)
	A = y + -1
	K = int32(uint32(z) >> 4)
	if K != 0 {
		y = A
		z = K
		goto m
	}
	am = Fn9158(m, h, 1, 20107708, 2, e+8+A+-1, 9-A)
	a = m.M
	B = am
	goto c
i:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = ah
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(ai)
	x = v + -1
	J = int32(uint32(w) >> 4)
	if J != 0 {
		v = x
		w = J
		goto n
	}
	aj = Fn9158(m, h, 1, 20107708, 2, e+8+x+-1, 9-x)
	a = m.M
	B = aj
	goto c
}
func Fn9323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, i, d, j, e, p, q, f, r, s, t, u, v int32
	var w, g, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn9293(m, b+12, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = t
	l = v
d:
	C = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777040, 1)
	a = m.M
	c = C
a:
	m.G0 = b + 48
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 20103655, 4)
	a = m.M
	c = G
	goto a
c:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	x = Fn9293(m, b+12, b+32)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, e, H, I, q, J, K, L, c, l, n, N, O, r, P, Q int32
	var R, d, S, o, T, U, V, s, t, W, p, X, Y, u, h, Z int32
	var aa, ab, ac, f, v, w, ad, ae, af, ag, i, x, ah, y, b, ai int32
	var z, g, j, A, k, B, C, D, E int32
	var aj, ak, al, am, an, ao, ap, aq, F int64
	G = m.G0
	e = G - 48
	m.G0 = e
	if -1 < l3 {
		goto g
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, I, 16908986)
	a = m.M
	c = H
a:
	if c == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if -1 < n {
		goto i
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, O, 16908986)
	a = m.M
	d = N
b:
	if d == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S != 0 {
		Fn12725(m, l)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if T&32 != 0 {
		goto k
	}
	if o == 20194384 {
		goto l
	}
	U = Fn2626(m, o, 20194384)
	a = m.M
	if U == 0 {
		goto m
	}
l:
	V = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, V, 16792923)
	a = m.M
	p = -1
c:
	if -1 < p {
		F = 0
		goto n
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Y + 88
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if h == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[124]))
	if aa == 2 {
		goto p
	}
	ab = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = ab
	w = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 47
	ad = *(*int32)(unsafe.Add(a, _consts[124]))
	if ad != 2 {
		goto q
	}
	Fn4272(m, w)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	af = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if af == ae {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = f + 16
p:
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	if Z == ag {
		goto r
	}
	i = e + 8
	x = 0
	ah = m.G0
	y = 48
	b = ah - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(x)
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ai)
	Fn11410(m, b+36, b+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = am
	m.G0 = b + y
s:
	k = e + 8
	an = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	F = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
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
		q = 0
		J = Fn3049(m, l2, l3, 1, q, q)
		a = m.M
		c = J
		goto a
	}
	if l3 == 0 {
		c = 20276568
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, L, 16909038)
	a = m.M
	c = K
	goto a
i:
	if l != 0 {
		r = 0
		P = Fn3049(m, l, n, 1, r, r)
		a = m.M
		d = P
		goto b
	}
	if n == 0 {
		d = 20276568
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, R, 16909038)
	a = m.M
	d = Q
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
u:
	W = Fn1791(m, l1, c, d)
	a = m.M
	p = W
	goto c
m:
	Fn4146(m, 16961811, 2799)
	a = m.M
	p = -1
	goto c
o:
	z = 8
	g = e + z
	j = Fn12721(m, z)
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
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	goto s
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, b, v, ad, f, w, ae, af, ag, A, B, h, ah, C, D, ai int32
	var E, aj, F, G, ak, H, I, J, al, k, K, L, N, l, n, o int32
	var d, am, e, an, ao, O, P, p, Q, R, S, x, g, q, y, z int32
	var ap, aq, ar, T, r, as, at, au, av, i, U, V, aw, ax, ay, az int32
	var s, W, aA, X, c, aB, j, t, Y, u, aC, Z, aa, ab int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	var aT int64
	_ = ak
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	v = b + 44
	ad = m.G0
	f = ad - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w == 20194384 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if ae&536870912 != 0 {
		goto b
	}
	af = Fn2626(m, w, 20194384)
	a = m.M
	if af != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	o = -1
e:
	m.G0 = f + 16
	if o < 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	am = m.G0
	e = am - 48
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&16 != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = O + 1
m:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
n:
	p = Fn12721(m, 8)
	a = m.M
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 20226624
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767084
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	z = R
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	m.G0 = e + 48
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto p
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	Z = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
r:
	Fn8565(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	aT = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	Z = 0
	goto q
k:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
j:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	T = ar + 88
	r = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	if r == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	at = *(*int32)(unsafe.Add(a, _consts[124]))
	if at == 2 {
		goto t
	}
	au = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	U = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = au
	V = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 95
	aw = *(*int32)(unsafe.Add(a, _consts[124]))
	if aw != 2 {
		goto u
	}
	Fn4272(m, V)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = U
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if ay == ax {
		goto g
	}
	Fn8558(m)
	a = m.M
g:
	m.G0 = i + 16
t:
	az = *(*int32)(unsafe.Add(a, _consts[125]))
	if as == az {
		goto r
	}
	s = b + 56
	W = 0
	aA = m.G0
	X = 48
	c = aA - X
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(W)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aB)
	Fn11410(m, c+36, c+47)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = aO
	m.G0 = c + X
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 56
	aP = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	goto a
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ag != 20226624 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if A != -1 {
		J = A
		goto h
	}
w:
	B = Fn2164(m, l2)
	a = m.M
	if B != -1 {
		J = B
		goto h
	}
	h = Fn4124(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	if ah == C {
		goto x
	}
	Fn4104(m, h)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	o = -1
	goto e
h:
	al = Fn1780(m, l1, l2, J, f+12)
	a = m.M
	if al != -3 {
		goto y
	}
	l = 0
	n = -1
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	o = n
	goto e
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 20194384 {
		goto z
	}
	F = 17038132
	G = C
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	ak = Fn4102(m, G, F, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
	goto c
z:
	ai = Fn2626(m, D, 20194384)
	a = m.M
	if ai != 0 {
		goto B
	}
	E = 17038173
C:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	F = E
	G = aj
	goto A
B:
	E = 17038132
	goto C
y:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		K = 0
		l = K
		n = K
		goto d
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		l = k
		n = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	l = k
	n = L
	goto d
D:
	Fn8629(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	S = Fn3113(m, d, e+44)
	a = m.M
	if S == 0 {
		Fn8611(m, e+8)
		a = m.M
		aD = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
		x = e + 16
		aE = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
		aF = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
		aG = *(*int64)(unsafe.Add(a, uint32(x)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
		z = 1
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if g != 0 {
		goto E
	}
	y = 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	z = 0
	goto f
E:
	q = Fn12721(m, g)
	a = m.M
	if q == 0 {
		goto D
	}
	if g == 0 {
		y = q
		goto i
	}
	base.MemoryCopy(m, q, S, g)
	y = q
	goto i
s:
	j = b + 56
	t = Fn12721(m, 8)
	a = m.M
	if t != 0 {
		goto F
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11405(m, i+4)
	a = m.M
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19766508
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	goto v
}
func Fn9483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, j, x, aa, d, y, ab, ac, ad, A, B, e, ae, C, D int32
	var af, E, ag, F, G, ah, H, I, J, ai, k, K, L, N, o, p int32
	var q, O, f, P, z, aj, l, r, s, ak, Q, R, S, al, am, T int32
	var t, an, ao, ap, aq, g, U, V, ar, as, at, au, u, W, av, X int32
	var b, aw, h, v, Y, w, i, n int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF int64
	_ = ah
	Z = m.G0
	c = Z - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = c + 8
	aa = m.G0
	d = aa - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 20194384 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if ab&536870912 != 0 {
		goto b
	}
	ac = Fn2626(m, y, 20194384)
	a = m.M
	if ac != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	q = -1
e:
	m.G0 = d + 16
	if q < 0 {
		goto h
	}
	if q != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4721))<<32 | base.I64_extend_i32_u(c+4)
	O = 8
	f = l0 + O
	P = 16780778
	z = c + O
	aj = m.G0
	l = aj - 16
	m.G0 = l
	if z&1 == 0 {
		goto j
	}
	r = Fn12721(m, 8)
	a = m.M
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = int32(uint32(z) >> 1)
	Q = 19579160
	R = r
l:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
m:
	Fn8565(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n < 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
h:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	T = am + 88
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = al
	if t == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[124]))
	if ao == 2 {
		goto p
	}
	ap = 0
	aq = m.G0
	g = aq - 16
	m.G0 = g
	U = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = ap
	V = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 63
	ar = *(*int32)(unsafe.Add(a, _consts[124]))
	if ar != 2 {
		goto q
	}
	Fn4272(m, V)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = U
	at = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if at == as {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = g + 16
p:
	au = *(*int32)(unsafe.Add(a, _consts[125]))
	if an == au {
		goto m
	}
	u = c + 24
	W = 0
	av = m.G0
	X = 48
	b = av - X
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(W)
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aw)
	Fn11410(m, b+36, b+47)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = aB
	m.G0 = b + X
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	w = c + 24
	aC = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ad != 20226624 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if A != -1 {
		J = A
		goto g
	}
s:
	B = Fn2164(m, j)
	a = m.M
	if B != -1 {
		J = B
		goto g
	}
	e = Fn4124(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	if ae == C {
		goto t
	}
	Fn4104(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	q = -1
	goto e
g:
	ai = Fn1780(m, l1, j, J, d+12)
	a = m.M
	if ai != -3 {
		goto u
	}
	o = 0
	p = -1
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	q = p
	goto e
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 20194384 {
		goto v
	}
	F = 17038132
	G = C
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ah = Fn4102(m, G, F, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
	goto c
v:
	af = Fn2626(m, D, 20194384)
	a = m.M
	if af != 0 {
		goto x
	}
	E = 17038173
y:
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	F = E
	G = ag
	goto w
x:
	E = 17038132
	goto y
u:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		K = 0
		o = K
		p = K
		goto d
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		o = k
		p = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	o = k
	p = L
	goto d
z:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8586(m, l+4, P, z)
	a = m.M
	s = Fn12721(m, 12)
	a = m.M
	if s == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ak
	ax = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(s))) = ax
	Q = 19579176
	R = s
	goto l
o:
	h = c + 24
	v = Fn12721(m, 8)
	a = m.M
	if v != 0 {
		goto A
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11405(m, g+4)
	a = m.M
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19766508
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Y)
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
	if n == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	if n != 0 {
		goto a
	}
	Fn2143(m, i)
	a = m.M
	goto a
}
func Fn9485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, f, w, x, j, k, l, e, n, g, o, d, p, q, h, y int32
	var z, i, A, b, B, C, c, D, r, s, t int32
	var E, F, u int64
	_ = w
	v = m.G0
	f = v - 16
	m.G0 = f
	if l2 != 0 {
		goto d
	}
	w = 0
	E = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
e:
	m.G0 = f + 16
	return
d:
	if uint32(l2) < 15 {
		goto f
	}
	if 536870911 < uint32(l2) {
		goto g
	}
	x = base.I32_div_u_s(l2<<3, int32(7))
	e = int32(1) << (uint(32-base.I32_clz(x+-1)) % 32)
h:
	u = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
		goto a
	}
	n = base.I32_wrap_i64(u)
	if 4294967288 < uint32(n) {
		goto a
	}
	g = e + 8
	o = (n + 7) & -8
	d = g + o
	if uint32(d) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(d) {
		goto a
	}
	if 7 < uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(2))) {
		q = 28
		goto b
	}
	if uint32(d) <= 4294967224 {
		goto j
	}
	h = 48
c:
	if h != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = y
l:
	if i != 0 {
		goto m
	}
k:
	Fn11116(m, d, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	r = i + o
	if g == 0 {
		goto n
	}
	base.MemoryFill(m, r, int32(255), g)
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if uint32(e) < 9 {
		goto o
	}
	t = int32(uint32(e)>>3) * 7
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	goto e
g:
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19644138
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19644168
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 4
	k = 8
	if uint32(l2) < uint32(j) {
		goto q
	}
	l = l2&k + k
r:
	e = l
	goto h
q:
	l = j
	goto r
a:
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19644138
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19644168
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	z = Fn12722(m, d)
	a = m.M
	i = z
	goto l
b:
	h = q
	goto c
s:
	if p != 0 {
		goto t
	}
	h = 48
	goto c
j:
	p = Fn12730(m, 16, d)
	a = m.M
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = p
	q = 0
	goto b
o:
	t = s
	goto p
}
func Fn9568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, p, h, q, f, i, r, s, t, g, u, j int32
	var k, v, c int32
	var w, x, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = o
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	p = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if p == 0 {
		d = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if q != 0 {
		goto e
	}
	f = 20151784
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r + -1
h:
	m.G0 = b + 48
	return
i:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	s = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if s != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	g = Fn12722(m, 12)
	a = m.M
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto h
c:
	h = d + 1
	goto d
e:
	f = 20151768
	goto f
}
func Fn9642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, h, g, i, p, j, d, q, r, C, b, k, e, s, l int32
	var t, u, v, D, c, n, w, x, y, z, E int32
	var A, B int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto c
	}
	y = f
	z = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(y)
	E = z & 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(h) {
		goto e
	}
	g = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f - g
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + g
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = p << 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((d+-65)&255) < 6 {
		goto h
	}
	if uint32((d+-97)&255) < 6 {
		goto i
	}
	q = d + -48
	if uint32(q&255) < 10 {
		k = q
		goto a
	}
	l = d
	t = j
j:
	u = 255
	*(*int32)(unsafe.Add(a, uint32(o))) = l & u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t&u | j&-256
	w = l
	x = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p + 1
	y = w
	z = x
	goto d
e:
	g = f
	goto f
b:
	w = n | k<<4
	x = 1
	goto k
l:
	v = 1
	D = m.G0
	c = D - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	B = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+12)
	Fn8589(m, 16778292, c+16, 19582760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = e + -87
	goto b
n:
	n = e + -55
	goto b
a:
	if g == 1 {
		goto l
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((e+-65)&255) < 6 {
		goto n
	}
	if uint32((e+-97)&255) < 6 {
		goto m
	}
	s = e + -48
	if uint32(s&255) < 10 {
		n = s
		goto b
	}
	l = e
	t = j | 1
	goto j
h:
	k = d + -55
	goto a
g:
	r = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	A = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+12)
	Fn8589(m, 16778292, b+16, 19582744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = d + -87
	goto a
}
func Fn9784(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
		goto a
	}
	Fn11667(m, b+8)
	a = m.M
	if b == -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -1
	if d != 1 {
		goto a
	}
	Fn12724(m, b)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn12725(m, f)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	switch g + 1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	Fn12725(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+632))
		Fn12725(m, j)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if k != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+644))
		Fn12725(m, l)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if n != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+660))
		Fn12725(m, o)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	if p != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+680))
		Fn12725(m, q)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+692))
		Fn12725(m, s)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+708))
		Fn12725(m, u)
		a = m.M
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	switch v + 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	Fn12725(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+740))
		Fn12725(m, y)
		a = m.M
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if !(z < 1) {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+604))
		Fn12725(m, A)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if B == 2 {
		goto f
	}
	Fn9789(m, l0+216)
	a = m.M
	Fn9789(m, l0+408)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if C == 2 {
		goto g
	}
	Fn9789(m, l0+24)
	a = m.M
g:
	return
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, f, E, g, R, S, j, T, U, d, k int32
	var F, V, W, l, n, X, o, G, Y, Z, p, q, aa, r, H, ab int32
	var s, ac, ad, ae, af, t, I, h, ag, e, u, J, ah, ai, v, w int32
	var aj, x, K, ak, al, y, z, am, A, L, an, B, ao, ap, aq, ar int32
	var N, O, as, at, au, av, aw, c int32
	var ax int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, D)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 != 0 {
		goto e
	}
	j = 1
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, j)
	a = m.M
	if T != 0 {
		c = j
		goto a
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	V = Fn8893(m, k, l1)
	a = m.M
	s = V
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	N = ac
	O = ae
h:
	as = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, 19777040, 1)
	a = m.M
	c = as
a:
	m.G0 = b + 48
	return c
d:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 20103655, 4)
	a = m.M
	c = aw
	goto a
e:
	af = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if af != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ag = m.G0
	e = ag - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ah = Fn8893(m, u, h)
	a = m.M
	B = ah
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19631421, 2)
	a = m.M
	if ar != 0 {
		c = t
		goto a
	}
	N = f
	O = g
	goto h
g:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = Z
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(aa)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ab = Fn9158(m, l1, 1, 20107708, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ab
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = W
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(X)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, d+8+o+-1, 9-o)
	a = m.M
	s = Y
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = al
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(am)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	an = Fn9158(m, h, 1, 20107708, 2, e+8+A+-1, 9-A)
	a = m.M
	B = an
	goto c
i:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = ai
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(aj)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	ak = Fn9158(m, h, 1, 20107708, 2, e+8+x+-1, 9-x)
	a = m.M
	B = ak
	goto c
}
func Fn9913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19620430, 5)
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
	r = Fn9914(m, b+12, l1)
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
	m.G0 = b + 48
	return c
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, 19620425, 5)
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
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	w = Fn9914(m, b+12, b+32)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
func Fn9914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, f, E, g, R, S, j, T, U, d, k int32
	var F, V, W, l, n, X, o, G, Y, Z, p, q, aa, r, H, ab int32
	var s, ac, ad, ae, af, t, I, h, ag, e, u, J, ah, ai, v, w int32
	var aj, x, K, ak, al, y, z, am, A, L, an, B, ao, ap, aq, ar int32
	var N, O, as, at, au, av, aw, c int32
	var ax int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, D)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 != 0 {
		goto e
	}
	j = 1
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, j)
	a = m.M
	if T != 0 {
		c = j
		goto a
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	V = Fn9706(m, k, l1)
	a = m.M
	s = V
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	N = ac
	O = ae
h:
	as = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, 19777040, 1)
	a = m.M
	c = as
a:
	m.G0 = b + 48
	return c
d:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 20103655, 4)
	a = m.M
	c = aw
	goto a
e:
	af = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if af != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ag = m.G0
	e = ag - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ah = Fn9706(m, u, h)
	a = m.M
	B = ah
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19631421, 2)
	a = m.M
	if ar != 0 {
		c = t
		goto a
	}
	N = f
	O = g
	goto h
g:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = Z
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(aa)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ab = Fn9158(m, l1, 1, 20107708, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ab
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = W
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(X)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, d+8+o+-1, 9-o)
	a = m.M
	s = Y
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = al
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(am)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	an = Fn9158(m, h, 1, 20107708, 2, e+8+A+-1, 9-A)
	a = m.M
	B = an
	goto c
i:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = ai
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(aj)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	ak = Fn9158(m, h, 1, 20107708, 2, e+8+x+-1, 9-x)
	a = m.M
	B = ak
	goto c
}
func Fn9951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, B, C, f, D, g, P, Q, i, R, S, d, j, E, T int32
	var k, U, l, V, n, W, o, X, p, Y, Z, aa, ab, q, F, h int32
	var ac, e, r, G, ad, s, ae, t, af, u, ag, v, ah, w, ai, aj int32
	var ak, al, H, I, am, an, ao, ap, aq, c int32
	var ar, as, x, J, at, y, K, au, av, z, L, aw, A, N int64
	O = m.G0
	b = O - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int64)(unsafe.Add(a, uint32(B)))
	if ar != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 8
	C = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(D)+12))
	P = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, 4)
	a = m.M
	if P != 0 {
		c = C
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto e
	}
	i = 1
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, i)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E&33554432 != 0 {
		goto f
	}
	if E&67108864 != 0 {
		goto g
	}
	T = Fn9291(m, j, l1)
	a = m.M
	p = T
b:
	m.G0 = d + 16
	if p != 0 {
		c = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	H = Y
	I = aa
h:
	am = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, H, 19777040, 1)
	a = m.M
	c = am
a:
	m.G0 = b + 48
	return c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 20103655, 4)
	a = m.M
	c = aq
	goto a
e:
	ab = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if ab != 0 {
		c = C
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	F = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + F
	h = b + 32
	ac = m.G0
	e = ac - F
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	ad = Fn9291(m, r, h)
	a = m.M
	w = ad
c:
	m.G0 = e + 16
	if w != 0 {
		c = q
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19631421, 2)
	a = m.M
	if al != 0 {
		c = q
		goto a
	}
	H = f
	I = g
	goto h
g:
	at = *(*int64)(unsafe.Add(a, uint32(j)))
	n = 17
	y = at
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n+-2))) = uint8(W)
	o = n + -1
	K = int64(uint64(y) >> 4)
	if K != 0 {
		n = o
		y = K
		goto k
	}
	X = Fn9158(m, l1, 1, 20107708, 2, d+o+-1, 17-o)
	a = m.M
	p = X
	goto b
f:
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 17
	x = as
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+k+-2))) = uint8(U)
	l = k + -1
	J = int64(uint64(x) >> 4)
	if J != 0 {
		k = l
		x = J
		goto l
	}
	V = Fn9158(m, l1, 1, 20107708, 2, d+l+-1, 17-l)
	a = m.M
	p = V
	goto b
j:
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	u = 17
	A = aw
m:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(ag)
	v = u + -1
	N = int64(uint64(A) >> 4)
	if N != 0 {
		u = v
		A = N
		goto m
	}
	ah = Fn9158(m, h, 1, 20107708, 2, e+v+-1, 17-v)
	a = m.M
	w = ah
	goto c
i:
	av = *(*int64)(unsafe.Add(a, uint32(r)))
	s = 17
	z = av
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+s+-2))) = uint8(ae)
	t = s + -1
	L = int64(uint64(z) >> 4)
	if L != 0 {
		s = t
		z = L
		goto n
	}
	af = Fn9158(m, h, 1, 20107708, 2, e+t+-1, 17-t)
	a = m.M
	w = af
	goto c
}
func Fn9952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, B, f, C, g, O, P, i, Q, R, d, j, D, S, k int32
	var T, l, U, n, V, o, W, p, X, Y, Z, aa, q, E, h, ab int32
	var e, r, F, ac, s, ad, t, ae, u, af, v, ag, w, ah, ai, aj int32
	var ak, G, H, al, am, an, ao, ap, c int32
	var aq, ar, x, I, as, y, J, at, au, z, K, av, A, L int64
	N = m.G0
	b = N - 48
	m.G0 = b
	aq = *(*int64)(unsafe.Add(a, uint32(l0)))
	if aq != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	O = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, 4)
	a = m.M
	if O != 0 {
		c = B
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto e
	}
	i = 1
	Q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto f
	}
	if D&67108864 != 0 {
		goto g
	}
	S = Fn9291(m, j, l1)
	a = m.M
	p = S
b:
	m.G0 = d + 16
	if p != 0 {
		c = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	G = X
	H = Z
h:
	al = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, G, 19777040, 1)
	a = m.M
	c = al
a:
	m.G0 = b + 48
	return c
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 20103655, 4)
	a = m.M
	c = ap
	goto a
e:
	aa = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if aa != 0 {
		c = B
		goto a
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	E = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + E
	h = b + 32
	ab = m.G0
	e = ab - E
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F&33554432 != 0 {
		goto i
	}
	if F&67108864 != 0 {
		goto j
	}
	ac = Fn9291(m, r, h)
	a = m.M
	w = ac
c:
	m.G0 = e + 16
	if w != 0 {
		c = q
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19631421, 2)
	a = m.M
	if ak != 0 {
		c = q
		goto a
	}
	G = f
	H = g
	goto h
g:
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	n = 17
	y = as
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+n+-2))) = uint8(V)
	o = n + -1
	J = int64(uint64(y) >> 4)
	if J != 0 {
		n = o
		y = J
		goto k
	}
	W = Fn9158(m, l1, 1, 20107708, 2, d+o+-1, 17-o)
	a = m.M
	p = W
	goto b
f:
	ar = *(*int64)(unsafe.Add(a, uint32(j)))
	k = 17
	x = ar
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+k+-2))) = uint8(T)
	l = k + -1
	I = int64(uint64(x) >> 4)
	if I != 0 {
		k = l
		x = I
		goto l
	}
	U = Fn9158(m, l1, 1, 20107708, 2, d+l+-1, 17-l)
	a = m.M
	p = U
	goto b
j:
	av = *(*int64)(unsafe.Add(a, uint32(r)))
	u = 17
	A = av
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(A)&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+u+-2))) = uint8(af)
	v = u + -1
	L = int64(uint64(A) >> 4)
	if L != 0 {
		u = v
		A = L
		goto m
	}
	ag = Fn9158(m, h, 1, 20107708, 2, e+v+-1, 17-v)
	a = m.M
	w = ag
	goto c
i:
	au = *(*int64)(unsafe.Add(a, uint32(r)))
	s = 17
	z = au
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(z)&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+s+-2))) = uint8(ad)
	t = s + -1
	K = int64(uint64(z) >> 4)
	if K != 0 {
		s = t
		z = K
		goto n
	}
	ae = Fn9158(m, h, 1, 20107708, 2, e+t+-1, 17-t)
	a = m.M
	w = ae
	goto c
}
func Fn10093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, r, V, d, s, W, X, Y, t, u, e, Z, v, w, aa int32
	var x, ab, y, z, ac, A, B, C, ad, h, D, E, F, i, j, k int32
	var l, ae, af, ag, G, n, ah, ai, aj, ak, f, H, I, al, am, an int32
	var ao, o, J, ap, K, c, aq, g, p, L, q, N, O int32
	var P, ar, as, at, au, av, aw, ax, ay, Q, az, aA, aB, R, S, T int64
	_ = ac
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	r = b + 8
	V = m.G0
	d = V - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 20194384 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if W&536870912 != 0 {
		goto b
	}
	X = Fn2626(m, s, 20194384)
	a = m.M
	if X != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9699(m, b+8, l)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 0 {
		goto j
	}
	R = P
	S = 0
	T = 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto a
	}
	Fn2143(m, l)
	a = m.M
a:
	m.G0 = b + 96
	return
l:
	Fn8565(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = aB
	S = 1
	T = P
	goto k
i:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto a
h:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ag + 88
	n = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = af
	if n == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ai = *(*int32)(unsafe.Add(a, _consts[124]))
	if ai == 2 {
		goto n
	}
	aj = 0
	ak = m.G0
	f = ak - 16
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = aj
	I = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 95
	al = *(*int32)(unsafe.Add(a, _consts[124]))
	if al != 2 {
		goto o
	}
	Fn4272(m, I)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = H
	an = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if an == am {
		goto f
	}
	Fn8558(m)
	a = m.M
f:
	m.G0 = f + 16
n:
	ao = *(*int32)(unsafe.Add(a, _consts[125]))
	if ah == ao {
		goto l
	}
	o = b + 56
	J = 0
	ap = m.G0
	K = 48
	c = ap - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aq)
	Fn11410(m, c+36, c+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = au
	m.G0 = c + K
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	q = b + 56
	av = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y != 20226624 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if t != -1 {
		C = t
		goto g
	}
q:
	u = Fn2164(m, l2)
	a = m.M
	if u != -1 {
		C = u
		goto g
	}
	e = Fn4124(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	if Z == v {
		goto r
	}
	Fn4104(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	k = -1
	goto e
g:
	ad = Fn1780(m, l1, l2, C, d+12)
	a = m.M
	if ad != -3 {
		goto s
	}
	i = 0
	j = -1
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	k = j
	goto e
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w != 20194384 {
		goto t
	}
	y = 17038132
	z = v
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ac = Fn4102(m, z, y, d)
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
	Fn2143(m, e)
	a = m.M
	goto c
t:
	aa = Fn2626(m, w, 20194384)
	a = m.M
	if aa != 0 {
		goto v
	}
	x = 17038173
w:
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	y = x
	z = ab
	goto u
v:
	x = 17038132
	goto w
s:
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
m:
	g = b + 56
	p = Fn12721(m, 8)
	a = m.M
	if p != 0 {
		goto x
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11405(m, f+4)
	a = m.M
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19766508
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(L)
	goto p
}
func Fn10124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, b, w, aa, e, x, ab, ac, ad, A, B, f, ae, C, D, af int32
	var E, ag, F, G, ah, H, I, J, ai, i, K, L, N, k, l, n int32
	var o, aj, c, p, q, ak, al, am, j, y, an, ao, r, ap, O, P int32
	var z, aq, ar, as, Q, s, at, au, av, aw, g, R, S, ax, ay, az int32
	var aA, t, T, aB, U, d, aC, h, u, V, aD, v, aE, aF, W, X int32
	var Y int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX int64
	_ = ah
	Z = m.G0
	b = Z - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	w = b + 44
	aa = m.G0
	e = aa - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20194384 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if ab&536870912 != 0 {
		goto b
	}
	ac = Fn2626(m, x, 20194384)
	a = m.M
	if ac != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	n = -1
e:
	m.G0 = e + 16
	if n < 0 {
		goto j
	}
	if n == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aj = m.G0
	c = aj - 96
	m.G0 = c
	p = Fn1653(m, o)
	a = m.M
	if p != -1 {
		goto l
	}
	q = Fn4124(m)
	a = m.M
	if q != 0 {
		goto m
	}
	y = 19643150
f:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 64
	an = Fn8808(m, c+76, y, 38)
	a = m.M
	if an != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	aK = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aK
	r = Fn12721(m, 12)
	a = m.M
	if r == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ap
	aL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aL
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767068
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	P = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	z = P
g:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(z)
	m.G0 = c + 96
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aq == 0 {
		goto p
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	W = 1
q:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto a
	}
	Fn2143(m, o)
	a = m.M
a:
	m.G0 = b + 96
	return
r:
	Fn8565(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aE)
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aF)
	W = 0
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = as + 88
	s = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	if s == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = *(*int32)(unsafe.Add(a, _consts[124]))
	if au == 2 {
		goto t
	}
	av = 0
	aw = m.G0
	g = aw - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = av
	S = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	if ax != 2 {
		goto u
	}
	Fn4272(m, S)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = R
	az = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if az == ay {
		goto h
	}
	Fn8558(m)
	a = m.M
h:
	m.G0 = g + 16
t:
	aA = *(*int32)(unsafe.Add(a, _consts[125]))
	if at == aA {
		goto r
	}
	t = b + 56
	T = 0
	aB = m.G0
	U = 48
	d = aB - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aC)
	Fn11410(m, d+36, d+47)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = aT
	m.G0 = d + U
v:
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aD)
	v = b + 56
	aU = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	goto a
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ad != 20226624 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if A != -1 {
		J = A
		goto i
	}
w:
	B = Fn2164(m, l2)
	a = m.M
	if B != -1 {
		J = B
		goto i
	}
	f = Fn4124(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	if ae == C {
		goto x
	}
	Fn4104(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	n = -1
	goto e
i:
	ai = Fn1780(m, l1, l2, J, e+12)
	a = m.M
	if ai != -3 {
		goto y
	}
	k = 0
	l = -1
d:
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	n = l
	goto e
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 20194384 {
		goto z
	}
	F = 17038132
	G = C
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	ah = Fn4102(m, G, F, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
	goto c
z:
	af = Fn2626(m, D, 20194384)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 17038173
C:
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	F = E
	G = ag
	goto A
B:
	E = 17038132
	goto C
y:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		K = 0
		k = K
		l = K
		goto d
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		k = i
		l = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	k = i
	l = L
	goto d
o:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8595(m, 20090972, 55, c+95, 19766616, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(p)
	z = 0
	goto g
E:
	Fn8565(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if 0 <= p {
		goto F
	}
	y = 19643150
	goto f
m:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	al = *(*int32)(unsafe.Add(a, _consts[124]))
	if al == 2 {
		goto G
	}
	Fn8559(m, c+95)
	a = m.M
G:
	am = *(*int32)(unsafe.Add(a, _consts[125]))
	if ak == am {
		goto E
	}
	j = c + 32
	Fn8560(m, j, q)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	z = 1
	goto g
F:
	if uint32(p) <= 65535 {
		goto D
	}
	y = 19643112
	goto f
s:
	h = b + 56
	u = Fn12721(m, 8)
	a = m.M
	if u != 0 {
		goto H
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11405(m, g+4)
	a = m.M
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19766508
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	goto v
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, i, j, k, D, l, n, E, o, c, f, e, F, G, H int32
	var p, I, J, K, g, q, L, r, N, s, O, t, P, u, Q, v int32
	var R, w, S, x, T, y, h, d, U, z, A, B int32
	var V, W, X, Y, Z int64
	C = m.G0
	b = C - 48
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if i == 2 {
		goto h
	}
	j = i
i:
	k = 1
	Fn10336(m, b+8, l3, j&k, l2&k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == -1 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
b:
	m.G0 = b + 48
	return
h:
	j = l1
	goto i
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch E {
	default:
	case 1:
		goto k
	case 2:
		o = l
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != -2 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f < 1073741824 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(o)
	goto e
k:
	if l&255 != 0 {
		goto e
	}
	o = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if F == 0 {
		goto n
	}
	if -1 < e {
		goto o
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, H, 16908986)
	a = m.M
	g = G
c:
	if g != 0 {
		A = g
		goto f
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	if 4294967293 < uint32(n+B) {
		goto b
	}
	Fn12725(m, c)
	a = m.M
	goto b
n:
	if uint32(e+-2) < 62 {
		goto p
	}
	q = Fn3048(m, c, e)
	a = m.M
	if q != 0 {
		z = q
		goto g
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if c != 0 {
		p = 0
		I = Fn3049(m, c, e, 1, p, p)
		a = m.M
		g = I
		goto c
	}
	if e == 0 {
		g = 20276568
		goto c
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, K, 16909038)
	a = m.M
	g = J
	goto c
q:
	A = z
	goto f
r:
	Fn8566(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto q
p:
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = L
	if r != 0 {
		d = r
		goto a
	}
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = N
	if s != 0 {
		d = s
		goto a
	}
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = O
	if t != 0 {
		d = t
		goto a
	}
	P = 0
	u = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = P
	if u != 0 {
		d = u
		goto a
	}
	Q = 0
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = Q
	if v != 0 {
		d = v
		goto a
	}
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = R
	if w != 0 {
		d = w
		goto a
	}
	S = 0
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = S
	if x != 0 {
		d = x
		goto a
	}
	T = 0
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = T
	if y != 0 {
		d = y
		goto a
	}
	h = Fn12721(m, 40)
	a = m.M
	if h == 0 {
		goto r
	}
	Fn11345(m, h)
	a = m.M
	d = h
a:
	U = Fn11346(m, d, c, e, 0)
	a = m.M
	Fn11296(m, d)
	a = m.M
	z = U
	goto g
}
func Fn10381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, f, i, j, U, V, u, d, v, w, x, y, z, q, A int32
	var W, B, X, e, Y, r, C, s, Z, aa, D, ab, ac, ad, c, t int32
	var ae, af, ag, E, F, ah, k, ai, aj, G, l, ak, al, am, an, g int32
	var H, I, ao, ap, aq, ar, J, h, n, K, o, L, as, N, b, at int32
	var O, P, p, Q, R int32
	var au, av, aw, ax, ay, az, aA, aB int64
	S = 0
	T = m.G0
	f = T - 48
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, _consts[17]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if j == S {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = V + -1
	Fn2196(m, j)
	a = m.M
	d = j
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	A = d + -4
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | W&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = v
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = v
	B = w + 3824
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	e = d
i:
	if e == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if -1 < s {
		goto k
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, aa, 16908986)
	a = m.M
	c = Z
a:
	if c == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if ae&32 != 0 {
		goto m
	}
	if t == 20194384 {
		goto n
	}
	af = Fn2626(m, t, 20194384)
	a = m.M
	if af == 0 {
		goto o
	}
n:
	ag = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4115(m, ag, 16792923)
	a = m.M
	k = -1
d:
	if -1 < k {
		goto b
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aj + 88
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	if l == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, _consts[124]))
	if al == 2 {
		goto q
	}
	am = 0
	an = m.G0
	g = an - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = am
	I = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 47
	ao = *(*int32)(unsafe.Add(a, _consts[124]))
	if ao != 2 {
		goto r
	}
	Fn4272(m, I)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = H
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if aq == ap {
		goto e
	}
	Fn8558(m)
	a = m.M
e:
	m.G0 = g + 16
q:
	ar = *(*int32)(unsafe.Add(a, _consts[125]))
	if ak != ar {
		goto s
	}
	Fn8565(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8539(m, 19764444)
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
g:
	u = Fn4219(m, 20191392)
	a = m.M
	if u != 0 {
		d = u
		goto h
	}
	Fn1776(m, 20194596)
	a = m.M
	e = 0
	goto i
k:
	if C != 0 {
		D = 0
		ab = Fn3049(m, C, s, 1, D, D)
		a = m.M
		c = ab
		goto a
	}
	if s == 0 {
		c = 20276568
		goto a
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, ad, 16909038)
	a = m.M
	c = ac
	goto a
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	if -1 < k {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = f + 8
	ay = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	m.G0 = f + 48
	return
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
v:
	ah = Fn1791(m, e, c, r)
	a = m.M
	k = ah
	goto d
o:
	Fn4146(m, 16961811, 2799)
	a = m.M
	k = -1
	goto d
s:
	o = f + 8
	L = 0
	as = m.G0
	N = 48
	b = as - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(L)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(at)
	Fn11410(m, b+36, b+47)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ax
	m.G0 = b + N
	goto b
p:
	J = 8
	h = f + J
	n = Fn12721(m, J)
	a = m.M
	if n != 0 {
		goto w
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11405(m, g+4)
	a = m.M
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19766508
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto c
}
func Fn10497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, b, i, j, k, D, l, n, E, o, c, f, e, F, G, H int32
	var p, I, J, K, g, q, L, r, N, s, O, t, P, u, Q, v int32
	var R, w, S, x, T, y, h, d, U, z, A, B int32
	var V, W, X, Y, Z int64
	C = m.G0
	b = C - 48
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if i == 2 {
		goto h
	}
	j = i
i:
	k = 1
	Fn10572(m, b+8, l3, j&k, l2&k)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == -1 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
b:
	m.G0 = b + 48
	return
h:
	j = l1
	goto i
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch E {
	default:
	case 1:
		goto k
	case 2:
		o = l
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != -2 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f < 1073741824 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(o)
	goto e
k:
	if l&255 != 0 {
		goto e
	}
	o = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if F == 0 {
		goto n
	}
	if -1 < e {
		goto o
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, H, 16908986)
	a = m.M
	g = G
c:
	if g != 0 {
		A = g
		goto f
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	if 4294967293 < uint32(n+B) {
		goto b
	}
	Fn12725(m, c)
	a = m.M
	goto b
n:
	if uint32(e+-2) < 62 {
		goto p
	}
	q = Fn3048(m, c, e)
	a = m.M
	if q != 0 {
		z = q
		goto g
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if c != 0 {
		p = 0
		I = Fn3049(m, c, e, 1, p, p)
		a = m.M
		g = I
		goto c
	}
	if e == 0 {
		g = 20276568
		goto c
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, K, 16909038)
	a = m.M
	g = J
	goto c
q:
	A = z
	goto f
r:
	Fn8566(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto q
p:
	L = 0
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = L
	if r != 0 {
		d = r
		goto a
	}
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = N
	if s != 0 {
		d = s
		goto a
	}
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = O
	if t != 0 {
		d = t
		goto a
	}
	P = 0
	u = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = P
	if u != 0 {
		d = u
		goto a
	}
	Q = 0
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = Q
	if v != 0 {
		d = v
		goto a
	}
	R = 0
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = R
	if w != 0 {
		d = w
		goto a
	}
	S = 0
	x = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = S
	if x != 0 {
		d = x
		goto a
	}
	T = 0
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = T
	if y != 0 {
		d = y
		goto a
	}
	h = Fn12721(m, 40)
	a = m.M
	if h == 0 {
		goto r
	}
	Fn11345(m, h)
	a = m.M
	d = h
a:
	U = Fn11346(m, d, c, e, 0)
	a = m.M
	Fn11296(m, d)
	a = m.M
	z = U
	goto g
}
func Fn10644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, f, g, r, j, s, t, c, u, v, w, x, y, z int32
	var A, B, C, e, i, k, D, E, F, h, G, l, n, H, d int32
	var I, J, K, L, N, o int64
	_, _, _ = u, x, A
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = q
b:
	if f == -1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	r = base.B2i32(g == f)
	if g == f {
		goto d
	}
	j = g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j
	if r == 0 {
		f = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	t = m.G0
	c = t - 16
	m.G0 = c
	switch s & 255 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	u = 0
	I = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = I
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if v == 2 {
		e = 20511844
		goto a
	}
	w = Fn8644(m, 20511840, c)
	a = m.M
	e = w
a:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = c + 16
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D + -1
i:
	m.G0 = b + 48
	return
j:
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766616
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 47
	o = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(o)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(o)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19767312
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	E = Fn8808(m, b+28, 19767397, 24)
	a = m.M
	if E != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	h = Fn12722(m, 12)
	a = m.M
	if h == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto i
d:
	j = f + 1
	goto e
g:
	A = 0
	K = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	B = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if B == 2 {
		e = 20511828
		goto a
	}
	C = Fn8644(m, 20511824, c)
	a = m.M
	e = C
	goto a
f:
	x = 0
	J = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = J
	y = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if y == 2 {
		e = 20511812
		goto a
	}
	z = Fn8644(m, 20511808, c)
	a = m.M
	e = z
	goto a
}
func Fn10764(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, l, A, B, c, p, f, q, e, C, D, r, s, h, E int32
	var k, n, F, o, t, G, H, d, u, v, i, g, I, w, x, J int32
	var j, K, y int32
	var L, N, O, P, Q, R, S, T int64
	z = m.G0
	b = z - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= uint32(l) {
		y = 0
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(B+l<<2+16)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l + q
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != q {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r = D + 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(s) < uint32(r) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != -1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		j = c
		goto a
	}
	Fn2143(m, c)
	a = m.M
	j = c
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + 1
	y = j
d:
	m.G0 = b + 80
	return y
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h != 0 {
		goto j
	}
	n = 1
b:
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = Fn12721(m, 72)
	a = m.M
	if d != 0 {
		u = -1
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = u
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(d))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
		goto h
	}
	Fn8566(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8629(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn12721(m, h)
	a = m.M
	if k == 0 {
		goto l
	}
	if h == 0 {
		n = k
		goto b
	}
	base.MemoryCopy(m, k, E, h)
	n = k
	goto b
i:
	g = b + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = P
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == -1 {
		goto m
	}
	Fn9630(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = T
	j = 0
	goto a
}
func Fn10967(m *base.Module, l0 int32) {
	a := m.M
	var n, f, o, g, N, p, q, O, P, Q, r, R, S, h, T, s int32
	var U, V, W, d, i, t, X, u, v, w, x, y, z, Y, j, k int32
	var A, B, C, Z, aa, D, e, E, F, G, c, H, I, J, K, L int32
	var ab, ac, ad, l, ae, b int32
	_, _ = X, ab
	n = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto f
	}
	o = -4
	g = l0 + o
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	p = N & o
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	q = f + 4
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O&3 | p
	P = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[17]))
	r = Q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + -1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S & 1
f:
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	if h <= -1 {
		goto g
	}
	T = 0
	s = h + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	U = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if U == T {
		D = s
		goto h
	}
	V = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if i == 1 {
		goto i
	}
	t = i
j:
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(t)
	if i != 1 {
		goto a
	}
	X = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(u)
	if u == v {
		goto k
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	if x == w {
		goto l
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[121]))
	Y = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = y
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(y)
	j = w
m:
	k = *(*int32)(unsafe.Add(a, uint32(z+j)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	C = j + 4
	if x<<2 != C {
		j = C
		goto m
	}
	if Y == 0 {
		goto a
	}
	Fn12724(m, z)
	a = m.M
a:
	m.G0 = d + 16
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	D = aa
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < D {
		goto n
	}
	Fn8596(m, e)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < G {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = G + 1
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if H == 0 {
		goto q
	}
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, _consts[148])) = L
	if L != 0 {
		goto e
	}
	Fn2143(m, 20218840)
	a = m.M
e:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = ac + -1
	return
q:
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(b))) = 19766780
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8589(m, 16780778, b+8, 19766820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = m.G0
	l = ad - 16
	m.G0 = l
	if h != -1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, l+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = V
	goto j
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(Z)
	goto a
k:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
	goto b
r:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10997(m *base.Module, l0 int32) {
	a := m.M
	var G, c, H, I, J, d, n, o, K, L, N, O, P, p, Q, R int32
	var h, S, q, r, T, U, V, W, f, i, s, X, t, u, v, w int32
	var x, y, Y, j, k, z, A, B, Z, aa, g, C, l, ab, ac, ad int32
	var D, ae, af, ag, e, E, ah, b int32
	var F int64
	_, _, _, _ = O, S, X, aa
	G = m.G0
	c = G - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 100
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	if H == 2 {
		goto f
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = I
	o = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 8
	K = *(*int32)(unsafe.Add(a, _consts[149]))
	if K != 2 {
		goto g
	}
	Fn4272(m, o)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = n
	N = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if N == L {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = d + 16
f:
	O = 0
	P = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(p)
	if P != p {
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = Q
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, h)
	a = m.M
	S = 0
	q = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	if q == r {
		goto h
	}
	if h != 0 {
		goto i
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = m.G0
	b = ah - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	F = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+12)
	Fn8589(m, 16778292, b+16, 19579304)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = m.G0
	e = ag - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 17064835
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 15
	E = 20103944
	Fn9153(m, 0, e+8, E, e+12, E, 20104814, 65, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
g:
	Fn11433(m, d+4)
	a = m.M
	goto d
b:
	aa = 0
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	C = g + 1
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(C) < uint32(l) {
		goto k
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if ad&16384 != 0 {
		goto l
	}
	D = 137
m:
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
n:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = R
	U = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if U == T {
		goto b
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if i == 1 {
		goto o
	}
	s = i
p:
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(s)
	if i != 1 {
		goto c
	}
	X = 0
	t = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(t)
	if t == u {
		goto q
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	if w == v {
		goto r
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	Y = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, _consts[122])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[120])) = x
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(x)
	j = v
s:
	k = *(*int32)(unsafe.Add(a, uint32(y+j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, k)
	a = m.M
e:
	B = j + 4
	if w<<2 != B {
		j = B
		goto s
	}
	if Y == 0 {
		goto c
	}
	Fn12724(m, y)
	a = m.M
c:
	m.G0 = f + 16
	goto b
i:
	Fn4780(m, h)
	a = m.M
	goto n
o:
	s = V
	goto p
r:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(Z)
	goto c
q:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if uint32(l) <= uint32(g) {
		goto j
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(af+g<<2))) = l0
	*(*int32)(unsafe.Add(a, _consts[151])) = C
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(ae)
	goto a
l:
	D = 362
	goto m
}
func Fn11040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, z, b, d, i, j, o, A, B, f, C, c, k, p, D, q int32
	var l, r, E, F, G, H, I, n, s, t, u, v, J, K, L, N int32
	var O, P, w, x, y, e, Q, R, S, T, U, V, W, X, Y, g int32
	var Z, aa int32
	h = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	d = h
	i = 4
	j = h
d:
	o = l0 + j
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == 0 {
		t = d
		u = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != B {
		n = i
		goto c
	}
	f = b + 12
	C = m.G0
	c = C - 16
	m.G0 = c
	k = 4
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = p << 1
	if uint32(k) < uint32(q) {
		goto e
	}
	l = k
f:
	r = 4
	Fn11023(m, c+k, p, D, l, r, r)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19624784, 15)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	P = Fn8674(m, b+24, 20088386, 3, b+12, 4922)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	y = w | x
	if w != 1 {
		g = y
		goto a
	}
	if x&1 != 0 {
		g = y
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if Q&128 != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19631645, 2)
	a = m.M
	g = U
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12725(m, aa)
		a = m.M
	}
	m.G0 = b + 32
	return g & 1
b:
	v = j + 1
	if v != 256 {
		d = t
		i = u
		j = v
		goto d
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2))) = o
	s = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = s
	u = n
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = I
	goto c
e:
	l = q
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	m.G0 = c + 16
	goto j
i:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 19776083, 1)
	a = m.M
	g = Y
	goto a
}
func Fn11142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, i, C, Q, D, f, E, g, R, S, j, T, U, d, k int32
	var F, V, W, l, n, X, o, G, Y, Z, p, q, aa, r, H, ab int32
	var s, ac, ad, ae, af, t, I, h, ag, e, u, J, ah, ai, v, w int32
	var aj, x, K, ak, al, y, z, am, A, L, an, B, ao, ap, aq, ar int32
	var N, O, as, at, au, av, aw, c int32
	var ax int64
	P = m.G0
	b = P - 48
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q != i {
		goto d
	}
	D = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + D
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, D)
	a = m.M
	if R != 0 {
		c = i
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if S&128 != 0 {
		goto e
	}
	j = 1
	T = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, j)
	a = m.M
	if T != 0 {
		c = j
		goto a
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F&33554432 != 0 {
		goto f
	}
	if F&67108864 != 0 {
		goto g
	}
	V = Fn8893(m, k, l1)
	a = m.M
	s = V
b:
	m.G0 = d + 16
	if s != 0 {
		c = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	N = ac
	O = ae
h:
	as = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, N, 19777040, 1)
	a = m.M
	c = as
a:
	m.G0 = b + 48
	return c
d:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, 20103655, 4)
	a = m.M
	c = aw
	goto a
e:
	af = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if af != 0 {
		c = i
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	I = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + I
	h = b + 32
	ag = m.G0
	e = ag - I
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if J&33554432 != 0 {
		goto i
	}
	if J&67108864 != 0 {
		goto j
	}
	ah = Fn8893(m, u, h)
	a = m.M
	B = ah
c:
	m.G0 = e + 16
	if B != 0 {
		c = t
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, 19631421, 2)
	a = m.M
	if ar != 0 {
		c = t
		goto a
	}
	N = f
	O = g
	goto h
g:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	p = 9
	q = Z
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+p+-2))) = uint8(aa)
	r = p + -1
	H = int32(uint32(q) >> 4)
	if H != 0 {
		p = r
		q = H
		goto k
	}
	ab = Fn9158(m, l1, 1, 20107708, 2, d+8+r+-1, 9-r)
	a = m.M
	s = ab
	goto b
f:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	l = 9
	n = W
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+l+-2))) = uint8(X)
	o = l + -1
	G = int32(uint32(n) >> 4)
	if G != 0 {
		l = o
		n = G
		goto l
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, d+8+o+-1, 9-o)
	a = m.M
	s = Y
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 9
	z = al
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+y+-2))) = uint8(am)
	A = y + -1
	L = int32(uint32(z) >> 4)
	if L != 0 {
		y = A
		z = L
		goto m
	}
	an = Fn9158(m, h, 1, 20107708, 2, e+8+A+-1, 9-A)
	a = m.M
	B = an
	goto c
i:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 9
	w = ai
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(aj)
	x = v + -1
	K = int32(uint32(w) >> 4)
	if K != 0 {
		v = x
		w = K
		goto n
	}
	ak = Fn9158(m, h, 1, 20107708, 2, e+8+x+-1, 9-x)
	a = m.M
	B = ak
	goto c
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, o, d, b, p, g, h, i, j, k, q, l, e, f, r, c int32
	if l2 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(n) <= 48 {
		goto d
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(o)
	d = base.I32_extend16_s(l3)
	if d < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = l1
	b = l3 & 65535
	if uint32(b) < uint32(l2) {
		goto f
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = b - l2
	if l4 != 0 {
		goto g
	}
	c = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	return
d:
	Fn8589(m, 19633256, 63, 19633288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8589(m, 19633204, 67, 19633240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = f
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+36)) = uint16(r)
	c = 4
	goto a
f:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = 19632793
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = b
	e = l2 - b
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1 + b
	if uint32(e) < uint32(l4) {
		goto h
	}
	c = 3
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = 19632793
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(q)
	f = l4
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(g)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 19631336
	i = h - d
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = i
	j = 3
	if uint32(l4) <= uint32(l2) {
		c = j
		goto a
	}
	k = l4 - l2
	if uint32(k) <= uint32(i) {
		c = j
		goto a
	}
	f = k + d
	goto b
h:
	f = l4 - e
	goto b
}
func Fn11172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64) {
	a := m.M
	var u, v, h, w, x, i, y, z, j, A, B int64
	var k, l, I, b, f, C, s, J, K, L, D, N, E, F, t, n int32
	var e, g, o, p, O, c, q, r, P, d, G, H int32
	if uint64(l7) <= uint64(l8) {
		goto e
	}
	if uint64(l7-l8) <= uint64(l8) {
		goto f
	}
	if uint64(l7-l6) <= uint64(l6) {
		goto g
	}
	u = 1
	if uint64(l8<<(uint(u)%64)) <= uint64(l7-l6<<(uint(u)%64)) {
		goto h
	}
g:
	if uint64(l6) <= uint64(l8) {
		goto b
	}
	v = l6 - l8
	if uint64(v) < uint64(l7-v) {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		goto i
	}
	k = 0
	l = 19643028
	I = m.G0
	b = I - 32
	m.G0 = b
	if uint32(l2) < uint32(k) {
		goto j
	}
	if uint32(l2) < uint32(l3) {
		goto k
	}
	h = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(k) <= uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
m:
	q = 0
	r = 19643012
	P = m.G0
	d = P - 32
	m.G0 = d
	if uint32(l2) < uint32(q) {
		goto n
	}
	if uint32(l2) < uint32(e) {
		goto o
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(q) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778123, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
h:
	if uint32(l3) <= uint32(l2) {
		G = l3
		H = l4
		goto c
	}
	o = 0
	p = 19643044
	O = m.G0
	c = O - 32
	m.G0 = c
	if uint32(l2) < uint32(o) {
		goto q
	}
	if uint32(l2) < uint32(l3) {
		goto r
	}
	i = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(o) <= uint32(l3) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = l3
t:
	if f == 0 {
		goto u
	}
	C = f + -1
	s = C + l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J == 57 {
		f = C
		goto t
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = K + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	D = l3 - f
	if D == 0 {
		e = l3
		g = l4
		goto a
	}
	base.MemoryFill(m, l1+f, int32(48), D)
	e = l3
	g = l4
a:
	if uint32(l2) < uint32(e) {
		goto m
	}
	G = e
	H = g
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	x = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	w = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l3 != 0 {
		goto v
	}
	t = 49
d:
	n = base.I32_extend16_s(l4 + 1)
	if n <= base.I32_extend16_s(l5) {
		e = l3
		g = n
		goto a
	}
	if uint32(l2) <= uint32(l3) {
		e = l3
		g = n
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+l3))) = uint8(t)
	e = l3 + 1
	g = n
	goto a
v:
	N = 49
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(N)
	E = 48
	F = l3 + -1
	if F == 0 {
		t = E
		goto d
	}
	base.MemoryFill(m, l1+1, int32(48), F)
	t = E
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	y = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778798, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	B = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778798, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	A = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A | base.I64_extend_i32_u(d+8)
	Fn8589(m, 16778741, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, f, b, n, r, D, Q, aq, g, s, ar, R, h, E, F, G int32
	var as, aU, aV, S, aW, T, at, au, aX, H, U, av, aY, V, aZ, W int32
	var a0, X, t, I, a1, aw, u, a2, a3, Y, ax, i, v, ay, Z, j int32
	var J, K, L, az, a4, a5, aa, a6, ab, aA, aB, a7, N, ac, aC, a8 int32
	var ad, a9, ae, ba, af, w, O, bb, aD, x, bc, aE, bd, q, o, be int32
	var y, z, bf, aF, ag, bg, aG, bh, A, B, bi, bj, e, P, ah, aH int32
	var bk, ai, aI, bl, aj, aJ, bm, ak, aK, bn, al, aL, bo, am, aM, bp int32
	var an, aN, aO, bq, ao, aP, br, ap, aQ, bs, aR, aS, bt, bu, C, p int32
	var k, c, l, d int64
	aT = m.G0
	f = aT - 32
	m.G0 = f
	if uint32(l1) <= uint32(l2) {
		goto d
	}
	b = l0 + l2
	n = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if n <= -1 {
		goto u
	}
	e = n & 255
v:
	if 255 < uint32(e) {
		goto w
	}
	P = 1
	if uint32((e+-97)&255) < 26 {
		C = P
		goto e
	}
	if e == 95 {
		C = P
		goto e
	}
	if uint32((e+-48)&255) < 10 {
		C = P
		goto e
	}
	if uint32(e+-65) < 26 {
		C = P
		goto e
	}
w:
	if uint32(e) < 63744 {
		goto x
	}
	ah = 398
y:
	aH = ah + 199
	bk = *(*int32)(unsafe.Add(a, uint32(aH<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bk) {
		goto z
	}
	ai = aH
A:
	aI = ai + 99
	bl = *(*int32)(unsafe.Add(a, uint32(aI<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bl) {
		goto B
	}
	aj = aI
C:
	aJ = aj + 50
	bm = *(*int32)(unsafe.Add(a, uint32(aJ<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bm) {
		goto D
	}
	ak = aJ
E:
	aK = ak + 25
	bn = *(*int32)(unsafe.Add(a, uint32(aK<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bn) {
		goto F
	}
	al = aK
G:
	aL = al + 12
	bo = *(*int32)(unsafe.Add(a, uint32(aL<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bo) {
		goto H
	}
	am = aL
I:
	aM = am + 6
	bp = *(*int32)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bp) {
		goto J
	}
	an = aM
K:
	aN = 3
	aO = an + aN
	bq = *(*int32)(unsafe.Add(a, uint32(aO<<(uint(aN)%32))+uint32(_consts[154])))
	if uint32(e) < uint32(bq) {
		goto L
	}
	ao = aO
M:
	aP = ao + 2
	br = *(*int32)(unsafe.Add(a, uint32(aP<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(br) {
		goto N
	}
	ap = aP
O:
	aQ = ap + 1
	bs = *(*int32)(unsafe.Add(a, uint32(aQ<<3)+uint32(_consts[154])))
	if uint32(e) < uint32(bs) {
		goto P
	}
	aR = aQ
Q:
	aS = aR << 3
	bt = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[154])))
	bu = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[155])))
	C = base.B2i32(uint32(bt) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(bu))
e:
	p = C&255 ^ 1
c:
	m.G0 = f + 32
	return p
d:
	p = 1
	goto c
R:
	Fn8668(m, 19632748, 43, 19775572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	r = 0
	if uint32(n) < 4294967232 {
		p = r
		goto c
	}
	D = l1 - l2
	if 4294967264 <= uint32(n) {
		goto S
	}
	Q = 2
T:
	if uint32(Q) <= uint32(D) {
		g = Q
		goto o
	}
	p = r
	goto c
o:
	s = f + 12
	if g == 0 {
		goto p
	}
	ar = g + -7
	if uint32(g) < uint32(ar) {
		goto U
	}
	R = ar
V:
	h = 0
W:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	F = base.I32_extend8_s(E)
	if F < 0 {
		goto X
	}
	if ((b+3)&-4-b-h)&3 != 0 {
		goto Y
	}
	if uint32(R) <= uint32(h) {
		t = h
		goto q
	}
	G = h
Z:
	as = b + G
	aU = *(*int32)(unsafe.Add(a, uint32(as+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if (aU|aV)&-2139062144 != 0 {
		t = G
		goto q
	}
	S = G + 8
	if uint32(S) < uint32(R) {
		G = S
		goto Z
	}
	t = S
q:
	if uint32(g) <= uint32(t) {
		u = t
		goto f
	}
	I = t
aa:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b+I))))
	if a1 < 0 {
		u = I
		goto f
	}
	aw = I + 1
	if g != aw {
		I = aw
		goto aa
	}
p:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a2 != 0 {
		p = r
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a3 == 0 {
		goto ac
	}
	if 4294967264 <= uint32(n) {
		goto ad
	}
	Y = 2
ae:
	if uint32(Y) <= uint32(D) {
		i = Y
		goto r
	}
	goto d
af:
	if 4294967287 < uint32(n) {
		p = r
		goto c
	}
	aq = 4
	if uint32(D) < uint32(aq) {
		p = r
		goto c
	}
	g = aq
	goto o
S:
	if 4294967280 <= uint32(n) {
		goto af
	}
	Q = 3
	goto T
U:
	R = 0
	goto V
f:
	if uint32(u) < uint32(g) {
		h = u
		goto W
	}
	goto p
Y:
	u = h + 1
	goto f
X:
	k = 1103806595072
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[126]))))
	switch aW + -2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		c = k
	}
a:
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto ab
k:
	u = X + 1
	goto f
g:
	W = h + 2
	if uint32(g) <= uint32(W) {
		c = 0
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(b+W))))
	if a0 <= -65 {
		X = W
		goto k
	}
	c = 2203318222848
	goto a
aj:
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+au))))
	switch E + -240 {
	case 0:
		goto ak
	default:
	case 4:
		goto al
	}
	if 2 < uint32((F+15)&255) {
		c = k
		goto a
	}
	if U < -64 {
		goto l
	}
	c = k
	goto a
am:
	H = int32(*(*int8)(unsafe.Add(a, uint32(b+at))))
	switch E + -224 {
	case 0:
		goto an
	default:
	case 13:
		goto ao
	}
	if uint32((F+31)&255) < 12 {
		goto ap
	}
	if F&-2 != -18 {
		c = k
		goto a
	}
	if H < -64 {
		goto g
	}
	c = k
	goto a
aq:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(b+T))))
	if -65 < aX {
		c = k
		goto a
	}
	X = T
	goto k
ai:
	au = h + 1
	if uint32(au) < uint32(g) {
		goto aj
	}
	c = 0
	goto a
ah:
	at = h + 1
	if uint32(at) < uint32(g) {
		goto am
	}
	c = 0
	goto a
ag:
	T = h + 1
	if uint32(T) < uint32(g) {
		goto aq
	}
	c = 0
	goto a
ao:
	if -97 < H {
		c = k
		goto a
	}
	goto g
an:
	if H&-32 == -96 {
		goto g
	}
	c = k
	goto a
ap:
	if H < -64 {
		goto g
	}
	c = k
	goto a
l:
	av = h + 2
	if uint32(av) < uint32(g) {
		goto ar
	}
	c = 0
	goto a
al:
	if -113 < U {
		c = k
		goto a
	}
	goto l
ak:
	if uint32((U+112)&255) < 48 {
		goto l
	}
	c = k
	goto a
ar:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b+av))))
	if !(aY <= -65) {
		c = 2203318222848
		goto a
	}
	V = h + 3
	if uint32(g) <= uint32(V) {
		c = 0
		goto a
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b+V))))
	if aZ < -64 {
		X = V
		goto k
	}
	c = 3302829850624
	goto a
r:
	v = f + 12
	if i == 0 {
		goto s
	}
	ay = i + -7
	if uint32(i) < uint32(ay) {
		goto as
	}
	Z = ay
at:
	j = 0
au:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	K = base.I32_extend8_s(J)
	if K < 0 {
		goto av
	}
	if ((b+3)&-4-b-j)&3 != 0 {
		goto aw
	}
	if uint32(Z) <= uint32(j) {
		w = j
		goto t
	}
	L = j
ax:
	az = b + L
	a4 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if (a4|a5)&-2139062144 != 0 {
		w = L
		goto t
	}
	aa = L + 8
	if uint32(aa) < uint32(Z) {
		L = aa
		goto ax
	}
	w = aa
t:
	if uint32(i) <= uint32(w) {
		x = w
		goto h
	}
	O = w
ay:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(b+O))))
	if bb < 0 {
		x = O
		goto h
	}
	aD = O + 1
	if i != aD {
		O = aD
		goto ay
	}
s:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
az:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bc != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aE + bd
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aE
	q = f + 24
	o = *(*int32)(unsafe.Add(a, uint32(q)))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if o != be {
		goto aA
	}
	A = 0
	B = 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi != 1 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bj
	goto v
aB:
	if 4294967287 < uint32(n) {
		goto d
	}
	ax = 4
	if uint32(D) < uint32(ax) {
		goto d
	}
	i = ax
	goto r
ad:
	if 4294967280 <= uint32(n) {
		goto aB
	}
	Y = 3
	goto ae
ac:
	Fn8668(m, 19632748, 43, 19775572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Z = 0
	goto at
h:
	if uint32(x) < uint32(i) {
		j = x
		goto au
	}
	goto s
aw:
	x = j + 1
	goto h
av:
	l = 1103806595072
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[126]))))
	switch a6 + -2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		d = l
	}
b:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = d | base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto az
m:
	x = af + 1
	goto h
j:
	ae = j + 2
	if uint32(i) <= uint32(ae) {
		d = 0
		goto b
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(b+ae))))
	if ba <= -65 {
		af = ae
		goto m
	}
	d = 2203318222848
	goto b
aF:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+aB))))
	switch J + -240 {
	case 0:
		goto aG
	default:
	case 4:
		goto aH
	}
	if 2 < uint32((K+15)&255) {
		d = l
		goto b
	}
	if ac < -64 {
		goto n
	}
	d = l
	goto b
aI:
	N = int32(*(*int8)(unsafe.Add(a, uint32(b+aA))))
	switch J + -224 {
	case 0:
		goto aJ
	default:
	case 13:
		goto aK
	}
	if uint32((K+31)&255) < 12 {
		goto aL
	}
	if K&-2 != -18 {
		d = l
		goto b
	}
	if N < -64 {
		goto j
	}
	d = l
	goto b
aM:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+ab))))
	if -65 < a7 {
		d = l
		goto b
	}
	af = ab
	goto m
aE:
	aB = j + 1
	if uint32(aB) < uint32(i) {
		goto aF
	}
	d = 0
	goto b
aD:
	aA = j + 1
	if uint32(aA) < uint32(i) {
		goto aI
	}
	d = 0
	goto b
aC:
	ab = j + 1
	if uint32(ab) < uint32(i) {
		goto aM
	}
	d = 0
	goto b
aK:
	if -97 < N {
		d = l
		goto b
	}
	goto j
aJ:
	if N&-32 == -96 {
		goto j
	}
	d = l
	goto b
aL:
	if N < -64 {
		goto j
	}
	d = l
	goto b
n:
	aC = j + 2
	if uint32(aC) < uint32(i) {
		goto aN
	}
	d = 0
	goto b
aH:
	if -113 < ac {
		d = l
		goto b
	}
	goto n
aG:
	if uint32((ac+112)&255) < 48 {
		goto n
	}
	d = l
	goto b
aN:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+aC))))
	if !(a8 <= -65) {
		d = 2203318222848
		goto b
	}
	ad = j + 3
	if uint32(i) <= uint32(ad) {
		d = 0
		goto b
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(b+ad))))
	if a9 < -64 {
		af = ad
		goto m
	}
	d = 3302829850624
	goto b
aA:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = o + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if -1 < base.I32_extend8_s(z) {
		A = y
		B = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = o + 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aF = bf & 63
	ag = z & 31
	if !(223 < uint32(z)) {
		A = y
		B = ag<<6 | aF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = o + 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	aG = aF<<6 | bg&63
	if !(240 <= uint32(z)) {
		A = y
		B = aG | ag<<12
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = o + 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	A = y
	B = aG<<6 | bh&63 | ag<<18&1835008
	goto i
x:
	ah = 0
	goto y
z:
	ai = ah
	goto A
B:
	aj = ai
	goto C
D:
	ak = aj
	goto E
F:
	al = ak
	goto G
H:
	am = al
	goto I
J:
	an = am
	goto K
L:
	ao = an
	goto M
N:
	ap = ao
	goto O
P:
	aR = ap
	goto Q
}
func Fn11607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, C, e, c, i, j, k, l, n, o, W, d, p, q, r, s int32
	var t, D, E, F, G, H, f, u, v, X, I, Y, Z, aa, g, b int32
	var J, ab, w, x, y, z, A, K, L, N, O, P, h, B, ac, Q int32
	var R, S, ad, ae, T, U int32
	var af, ag int64
	V = m.G0
	C = 16
	e = V - C
	m.G0 = e
	i = l0
	k = l0 + C
	n = 0
	c = i
	j = k
	l = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(p) {
		goto d
	}
	q = p
e:
	r = 0
	if q == r {
		f = r
		goto a
	}
	s = o
	t = W
	D = q
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E != F {
		goto g
	}
	G = 1
	H = D + -1
	if H != 0 {
		s = s + G
		t = t + G
		D = H
		goto f
	}
	f = r
a:
	if f != 0 {
		goto h
	}
	u = d - p
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if u != 0 {
		goto j
	}
	I = base.B2i32(uint32(v) < uint32(X))
k:
	if I != 1 {
		goto l
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+29)))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = l
m:
	b = l0 + g
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = ag
	if g == 0 {
		goto n
	}
	J = g + -16
	ab = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	w = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if uint32(d) < uint32(w) {
		goto o
	}
	x = w
p:
	y = 0
	if x == y {
		h = y
		goto b
	}
	z = o
	A = ab
	K = x
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if L != N {
		goto r
	}
	O = 1
	P = K + -1
	if P != 0 {
		z = z + O
		A = A + O
		K = P
		goto q
	}
	h = y
b:
	if h != 0 {
		goto s
	}
	B = d - w
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if B != 0 {
		goto u
	}
	Q = base.B2i32(uint32(v) < uint32(ac))
v:
	if Q != 0 {
		g = J
		goto m
	}
	R = l0 + J + 16
w:
	*(*int32)(unsafe.Add(a, uint32(R))) = aa
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+4))) = o
	S = b + 13
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(ae)
l:
	T = 16
	U = j + T
	if U != l0+l1<<4 {
		i = j
		k = U
		n = l + T
		c = i
		j = k
		l = n
		goto c
	}
	m.G0 = e + 16
	return
d:
	q = d
	goto e
g:
	f = E - F
	goto a
h:
	u = f
	goto i
j:
	I = base.B2i32(u < 0)
	goto k
n:
	R = l0
	goto w
o:
	x = d
	goto p
r:
	h = L - N
	goto b
s:
	B = h
	goto t
u:
	Q = base.B2i32(B < 0)
	goto v
}
func Fn11608(m *base.Module, l0 int32) {
	a := m.M
	var u, g, v, d, i, b, j, U, w, V, k, l, n, x, y, z int32
	var A, B, o, C, W, D, X, E, F, Y, G, c, e, p, f, Z int32
	var H, aa, q, r, s, I, J, K, L, N, t, O, ab, P, ac, Q int32
	var ad, h, R, S, T int32
	var ae, af int64
	u = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(u) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = u
	i = 0
g:
	b = v + i
	j = *(*int32)(unsafe.Add(a, uint32(b+24)))
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j != U {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	k = 0
	if j == k {
		o = k
		goto c
	}
	l = w
	n = V
	x = j
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != z {
		goto i
	}
	A = 1
	B = x + -1
	if B != 0 {
		l = l + A
		n = n + A
		x = B
		goto h
	}
	o = k
c:
	if o != 0 {
		goto b
	}
	C = b + 28
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = b + 12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if W == X {
		goto j
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(E)
j:
	F = d + -1
	Y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Y != 0 {
		Fn12725(m, w)
		a = m.M
	}
	if uint32(g) <= uint32(d+0) {
		T = F
		goto k
	}
	G = g - d
	c = b + 32
	e = F
l:
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = v + e<<4
	Z = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if p != Z {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	q = 0
	if p == q {
		t = q
		goto e
	}
	r = H
	s = aa
	I = p
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J != K {
		goto n
	}
	L = 1
	N = I + -1
	if N != 0 {
		r = r + L
		s = s + L
		I = N
		goto m
	}
	t = q
e:
	if t != 0 {
		goto d
	}
	O = c + 12
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = f + -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ab == ac {
		goto o
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Q)
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad == 0 {
		h = e
		goto f
	}
	Fn12725(m, H)
	a = m.M
	h = e
f:
	R = G + -1
	if R != 0 {
		G = R
		c = c + 16
		e = h
		goto l
	}
	T = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
a:
	return
b:
	S = i + 16
	if g<<4+-16 != S {
		d = d + 1
		i = S
		goto g
	}
	goto a
i:
	o = y - z
	goto c
d:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = af
	h = e + 1
	goto f
n:
	t = J - K
	goto e
}
func Fn11745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, i, d, j, e, p, q, f, r, s, t, u, v int32
	var w, g, x, y, z, A, B, k, l, C, D, E, F, G, c int32
	var H int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20103659, 4)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn9869(m, b+12, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = t
	l = v
d:
	C = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777040, 1)
	a = m.M
	c = C
a:
	m.G0 = b + 48
	return c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 20103655, 4)
	a = m.M
	c = G
	goto a
c:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	x = Fn9869(m, b+12, b+32)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19631421, 2)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	k = d
	l = e
	goto d
}
func Fn11746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var g, w, x, y, z, A, j, k, B, C, D, E, F, c int32
	var G int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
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
	r = Fn9869(m, b+12, l1)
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
	m.G0 = b + 48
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
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	w = Fn9869(m, b+12, b+32)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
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
func Fn11798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, k, ak, f, K, i, al, am, l, an, ao, c, n, L, g int32
	var N, O, P, ap, o, p, Q, aq, q, R, ar, as, r, s, S, at int32
	var t, T, au, av, u, v, U, aw, w, V, ax, x, ay, az, aA, aB int32
	var y, W, j, aC, d, z, X, h, Y, Z, aa, aD, A, B, ab, aE int32
	var C, ac, aF, aG, D, E, ad, aH, F, ae, aI, aJ, G, H, af, aK int32
	var I, ag, aL, J, aM, aN, aO, aP, ah, ai, aQ, aR, aS, aT, aU, e int32
	var aV int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	k = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+12))
	al = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 20103659, 4)
	a = m.M
	if al != 0 {
		e = k
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto e
	}
	l = 1
	an = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631423, l)
	a = m.M
	if an != 0 {
		e = l
		goto a
	}
	ao = m.G0
	c = ao - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto f
	}
	if L&67108864 != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(g) < 10 {
		o = 3
		p = g
		goto h
	}
	N = 1
	O = 100
	P = base.I32_div_u_s(g, O)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((g-P*O)&255<<(uint(N)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ap)
	o = N
	p = P
h:
	if g == 0 {
		goto i
	}
	if p == 0 {
		q = o
		goto j
	}
i:
	Q = o + -1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Q))) = uint8(aq)
	q = Q
j:
	R = 1
	ar = Fn9158(m, l1, R, R, 0, c+11+q, q^3)
	a = m.M
	x = ar
b:
	m.G0 = c + 16
	if x != 0 {
		e = l
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ah = ay
	ai = aA
k:
	aQ = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19777040, 1)
	a = m.M
	e = aQ
a:
	m.G0 = b + 48
	return e
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, aR, 20103655, 4)
	a = m.M
	e = aU
	goto a
e:
	aB = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, 19631424, 2)
	a = m.M
	if aB != 0 {
		e = k
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19631696
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + W
	j = b + 32
	aC = m.G0
	d = aC - W
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X&33554432 != 0 {
		goto l
	}
	if X&67108864 != 0 {
		goto m
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(h) < 10 {
		A = 3
		B = h
		goto n
	}
	Y = 1
	Z = 100
	aa = base.I32_div_u_s(h, Z)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32((h-aa*Z)&255<<(uint(Y)%32))+uint32(_consts[130]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aD)
	A = Y
	B = aa
n:
	if h == 0 {
		goto o
	}
	if B == 0 {
		C = A
		goto p
	}
o:
	ab = A + -1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[131]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aE)
	C = ab
p:
	ac = 1
	aF = Fn9158(m, j, ac, ac, 0, d+11+C, C^3)
	a = m.M
	J = aF
c:
	m.G0 = d + 16
	if J != 0 {
		e = y
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 19631421, 2)
	a = m.M
	if aP != 0 {
		e = y
		goto a
	}
	ah = f
	ai = i
	goto k
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	u = 3
	v = av
q:
	U = 15
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v&U)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+u+-2))) = uint8(aw)
	w = u + -1
	V = int32(uint32(v)>>4) & U
	if V != 0 {
		u = w
		v = V
		goto q
	}
	ax = Fn9158(m, l1, 1, 20107708, 2, c+14+w+-1, 3-w)
	a = m.M
	x = ax
	goto b
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 3
	s = as
r:
	S = 15
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s&S)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+r+-2))) = uint8(at)
	t = r + -1
	T = int32(uint32(s)>>4) & S
	if T != 0 {
		r = t
		s = T
		goto r
	}
	au = Fn9158(m, l1, 1, 20107708, 2, c+9+t+-1, 3-t)
	a = m.M
	x = au
	goto b
m:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	G = 3
	H = aJ
s:
	af = 15
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H&af)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+G+-2))) = uint8(aK)
	I = G + -1
	ag = int32(uint32(H)>>4) & af
	if ag != 0 {
		G = I
		H = ag
		goto s
	}
	aL = Fn9158(m, j, 1, 20107708, 2, d+14+I+-1, 3-I)
	a = m.M
	J = aL
	goto c
l:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	D = 3
	E = aG
t:
	ad = 15
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E&ad)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+D+-2))) = uint8(aH)
	F = D + -1
	ae = int32(uint32(E)>>4) & ad
	if ae != 0 {
		D = F
		E = ae
		goto t
	}
	aI = Fn9158(m, j, 1, 20107708, 2, d+9+F+-1, 3-F)
	a = m.M
	J = aI
	goto c
}
func Fn11827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, i, e, j, f, o, p, g, q, r, k, s, t, u int32
	var v, h, l, w, x, y, z, A, B, C, D, E, F, G, H, c int32
	var I int64
	n = m.G0
	b = n - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	o = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19776802, 11)
	a = m.M
	if o != 0 {
		c = i
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	g = 1
	q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19631423, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+80))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r+(s+-1)&-8+8, l1)
	a = m.M
	if u == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19777040, 1)
	a = m.M
	c = H
	goto a
c:
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, 19631424, 2)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19631696
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	y = *(*int32)(unsafe.Add(a, uint32(l)+80))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, x+(w+-1)&-8+8, b+16)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, 19631421, 2)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn11829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, e, q, f, r, g, s, t, h, u, i, v, c int32
	var w, x, j, y, d, z int32
	var k, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if p != 2 {
		goto b
	}
	e = Fn12722(m, 2)
	a = m.M
	if e == 0 {
		goto c
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c))) = 19768272
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	k = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(k)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(k)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19768320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	l = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(l)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4956))<<(uint(l)%64) | base.I64_extend_i32_u(b+8)
	y = m.G0
	d = y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16778523
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767584
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h != 1 {
		j = 0
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	j = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 48
	return
b:
	f = 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+72))
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b+f, r+(s+-1)&-8+f, b+24)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = u
	goto d
}
func Fn11830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, f, p, e, q, g, r, h, s, t, i, u, j, v, c int32
	var w, x, k, y, d, z int32
	var l, n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(f)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if p != f {
		goto b
	}
	e = Fn12722(m, 2)
	a = m.M
	if e == 0 {
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	j = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c))) = 19768272
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	l = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19768320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(n)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4956))<<(uint(n)%64) | base.I64_extend_i32_u(b+8)
	y = m.G0
	d = y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16778523
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767584
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i != 1 {
		k = 0
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 48
	return
b:
	g = 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)+72))
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b+g, r+(s+-1)&-8+g, b+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = u
	goto d
}
func Fn11878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, l, f, g, n, h, i, o, p, q, e, r, s, t int32
	var c int32
	var u, j int64
	k = m.G0
	b = k - 48
	m.G0 = b
	if l2 != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == l {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
d:
	m.G0 = b + 48
	return
e:
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 20090956
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	j = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(j)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		goto f
	}
	f = d&63 | -128
	g = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
	n = g | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	e = 2
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 20090932
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	r = Fn8808(m, b+28, b+12, e)
	a = m.M
	if r != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto d
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	e = 1
	goto a
g:
	h = int32(uint32(d) >> 12)
	i = g&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
		o = h | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
		e = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
	p = h&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
	q = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	e = 4
	goto a
}
func Fn12015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, K, i, e, d, f, x, L, l, N, r, s, t, y, z, A int32
	var B, C, u, D, n, O, b, E, v, P, Q, R, S, w, F, o int32
	var T, c, U, g, V, W, h, X, j int32
	var p, G, H, q, I, J int64
	k = 0
	K = m.G0
	i = K - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(e) < uint32(d) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L == 0 {
		goto c
	}
	if uint32(f) < uint32(e) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(e-d) < uint32(l) {
		j = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = 0
	if l == r {
		u = r
		goto b
	}
	s = N
	t = x + d
	y = l
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if z != A {
		goto f
	}
	B = 1
	C = y + -1
	if C != 0 {
		s = s + B
		t = t + B
		y = C
		goto e
	}
	u = r
b:
	if u != 0 {
		j = k
		goto a
	}
	D = l + d
	if uint32(D) < uint32(l) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
h:
	j = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = i + 16
	return
i:
	W = m.G0
	h = W - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19768424
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11141(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = m.G0
	g = U - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19768424
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11141(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(f) < uint32(e) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	E = e - d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(E) < uint32(v) {
		j = k
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l1, i+8, x+d, E, P, v)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&1 == 0 {
		j = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = S + d
	F = w + v
	if uint32(F) < uint32(w) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto h
d:
	n = 19777932
	O = m.G0
	b = O - 32
	m.G0 = b
	if uint32(f) < uint32(d) {
		goto k
	}
	if uint32(f) < uint32(e) {
		goto l
	}
	p = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = z - A
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	G = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	o = 19777908
	T = m.G0
	c = T - 32
	m.G0 = c
	if uint32(f) < uint32(d) {
		goto n
	}
	if uint32(f) < uint32(e) {
		goto o
	}
	q = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778123, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778798, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+8)
	Fn8589(m, 16778741, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, b, ah, h, o, C, ai, d, aj, w, p, ak, N, D, al, O int32
	var am, q, x, c, an, i, r, E, ao, y, s, ap, P, F, aq, Q int32
	var ar, j, R, z, S, T, as, at, k, t, G, au, e, av, A, u int32
	var aw, U, H, ax, V, ay, v, W, az, l, X, n, Y, I, aA, Z int32
	var aa, ab, J, ac, K, f, L, aB, aC, B, aD, aE, aF, ad, aG, ae int32
	var af, aH, g, aI int32
	var aJ, aK int64
	ag = m.G0
	b = ag - 32
	m.G0 = b
	ah = m.G0
	h = ah - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(o) {
		goto l
	}
	if d == o {
		goto b
	}
m:
	Fn8630(m, C, o, d, o, 19781052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(x)+80))
	an = m.G0
	i = an - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(r) {
		goto o
	}
	if c == r {
		goto c
	}
p:
	Fn8630(m, E, r, c, r, 19781052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if d == o {
		goto q
	}
	w = C + d
	p = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if p <= -1 {
		goto r
	}
	q = p & 255
d:
	m.G0 = h + 16
	goto n
l:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(C+d))))
	if aj < -64 {
		goto m
	}
	goto b
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	q = O<<6 | am&63 | D<<18&1835008
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(h+4)
	Fn8589(m, 16778016, h+8, 19781068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	N = ak & 63
	D = p & 31
	if !(4294967263 < uint32(p)) {
		q = D<<6 | N
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	O = N<<6 | al&63
	if 4294967280 <= uint32(p) {
		goto s
	}
	q = O | D<<12
	goto d
e:
	S = z + c
	if uint32(S) < uint32(z) {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if T == -1 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+84))
	at = m.G0
	k = at - 16
	m.G0 = k
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(au)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	if e == 0 {
		goto f
	}
	if uint32(e) < uint32(t) {
		goto v
	}
	if e == t {
		goto f
	}
w:
	Fn8630(m, G, t, e, t, 19781052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if 2048 <= uint32(j) {
		goto y
	}
	z = 2
	goto e
z:
	if 128 <= uint32(j) {
		goto x
	}
	z = 1
	goto e
c:
	if c == r {
		goto A
	}
	y = E + c
	s = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if s <= -1 {
		goto B
	}
	j = s & 255
g:
	m.G0 = i + 16
	goto z
o:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(E+c))))
	if ao < -64 {
		goto p
	}
	goto c
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	j = Q<<6 | ar&63 | F<<18&1835008
	goto g
A:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(i+4)
	Fn8589(m, 16778016, i+8, 19781068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	P = ap & 63
	F = s & 31
	if !(4294967263 < uint32(s)) {
		j = F<<6 | P
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	Q = P<<6 | aq&63
	if 4294967280 <= uint32(s) {
		goto C
	}
	j = Q | F<<12
	goto g
y:
	if uint32(j) < 65536 {
		goto D
	}
	R = 4
E:
	z = R
	goto e
D:
	R = 3
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	af = 20
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4747))<<32 | base.I64_extend_i32_u(b+af)
	aH = m.G0
	g = aH - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 17052137
	aI = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19782268
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11141(m, g+af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8668(m, 19632748, 43, 19781256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8668(m, 19632748, 43, 19781272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	W = x + 80
	az = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aJ = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == n {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+88))
	I = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aA = Fn11567(m, l1)
	a = m.M
	if aA != 10 {
		goto G
	}
	if I == -1 {
		goto H
	}
	Z = 1
	aa = Z
	ab = I + Z
I:
	J = Fn11567(m, l1)
	a = m.M
	if 128 <= uint32(J) {
		goto J
	}
	K = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ab
	f = K + X
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto h
	}
	if uint32(f) < uint32(n) {
		goto K
	}
	if f == n {
		goto h
	}
L:
	Fn8630(m, L, n, f, n, 19780988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e == t {
		goto M
	}
	A = G + e
	u = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if u <= -1 {
		goto N
	}
	v = u & 255
i:
	m.G0 = k + 16
	goto F
v:
	av = int32(*(*int8)(unsafe.Add(a, uint32(G+e))))
	if av < -64 {
		goto w
	}
	goto f
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	v = V<<6 | ay&63 | H<<18&1835008
	goto i
M:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(k+4)
	Fn8589(m, 16778016, k+8, 19781068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	U = aw & 63
	H = u & 31
	if !(4294967263 < uint32(u)) {
		v = H<<6 | U
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	V = U<<6 | ax&63
	if 4294967280 <= uint32(u) {
		goto O
	}
	v = V | H<<12
	goto i
P:
	B = q + -68
	if 52 <= uint32(B) {
		goto j
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2392541597564929))>>(uint(base.I64_extend_i32_u(B))%64)))&1 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aF)
	ad = 1
	aG = base.B2i32(v == 10)
	if v == 10 {
		goto Q
	}
	ae = T + ad
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = as + aG
	m.G0 = b + 32
	return
a:
	goto P
H:
	Fn8619(m, 19780972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if Y != -1 {
		aa = Y + 1
		ab = I
		goto I
	}
	Fn8619(m, 19781004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if !(2048 <= uint32(J)) {
		K = 2
		goto k
	}
	if uint32(J) < 65536 {
		goto S
	}
	ac = 4
T:
	K = ac
	goto k
S:
	ac = 3
	goto T
h:
	if f == n {
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(L+f))))
	if -1 < aC {
		goto a
	}
	goto a
K:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(L+f))))
	if aB < -64 {
		goto L
	}
	goto h
Q:
	ae = ad
	goto R
}
func Fn12239(m *base.Module) int32 {
	a := m.M
	var E, F, b, i, G, H, I, J, j, k, c, l, K, L, n, o int32
	var N, O, p, P, q, Q, r, R, S, T, U, s, t, d, u, V int32
	var W, v, w, X, Y, x, Z, y, aa, ab, ac, g, ad, z, ae, af int32
	var ag, A, ah, e, ai, f, B, aj, ak, al, h, am, C, an, D int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = H, J, N, S, U, X, ab, ac, af, ai, ak, al, an
	E = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	G = *(*int32)(unsafe.Add(a, _consts[159]))
	if G == 20542480 {
		goto d
	}
	H = Fn12479(m, 20542480)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	if I != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = 20541408
e:
	J = Fn12514(m, 20541920)
	a = m.M
	if i != 0 {
		goto f
	}
	j = 5760
g:
	k = *(*int32)(unsafe.Add(a, _consts[161]))
	c = k
h:
	l = c << 2
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	if K != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162]))) = j
	L = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = c
	o = L
j:
	N = Fn12511(m, 20541920)
	a = m.M
	if o == 0 {
		goto k
	}
	Fn12213(m, b+4, b+15, 20105894, 95)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O != 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[P].(func(*base.Module, int32))(m, p)
	a = m.M
a:
	Fn12221(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		e = q
		goto b
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[159]))
	if R == 20542480 {
		goto l
	}
	S = Fn12479(m, 20542480)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, _consts[160]))
	if T != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[160])) = 20541408
m:
	U = Fn12514(m, 20541920)
	a = m.M
	if r != 0 {
		goto n
	}
	s = 5760
o:
	t = *(*int32)(unsafe.Add(a, _consts[161]))
	d = t
p:
	u = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	if V != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162]))) = s
	W = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = d
	w = W
r:
	X = Fn12511(m, 20541920)
	a = m.M
	if w == 0 {
		goto s
	}
	Fn12213(m, b+4, b+15, 20105894, 95)
	a = m.M
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y != 3 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	Fn12221(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = i
	goto g
t:
	o = 6
	goto j
i:
	n = (c + 1) & 127
	if n != k {
		c = n
		goto h
	}
	goto t
c:
	m.G0 = b + 16
	return D
b:
	ai = 0
	f = *(*int32)(unsafe.Add(a, _consts[163]))
	if f != 0 {
		goto u
	}
	B = e
v:
	*(*int32)(unsafe.Add(a, _consts[163])) = B
	if f != 0 {
		goto w
	}
	D = e
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, _consts[159]))
	if aa == 20542480 {
		goto x
	}
	ab = Fn12479(m, 20542480)
	a = m.M
x:
	ac = Fn12514(m, 20541920)
	a = m.M
	Fn12481(m)
	a = m.M
	g = 20542480
y:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(ad+0))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != 20542480 {
		g = z
		goto y
	}
	Fn12481(m)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[162])) = ae
	af = Fn12511(m, 20541920)
	a = m.M
	if y != 0 {
		e = y
		goto b
	}
	Fn12213(m, b+4, b+15, 20104544, 155)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag != 3 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.T0[ah].(func(*base.Module, int32))(m, A)
	a = m.M
	Fn12221(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	s = r
	goto o
z:
	w = 6
	goto r
q:
	v = (d + 1) & 127
	if v != t {
		d = v
		goto p
	}
	goto z
u:
	B = f
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, _consts[159]))
	if aj == 20542480 {
		goto A
	}
	ak = Fn12479(m, 20542480)
	a = m.M
A:
	al = Fn12514(m, 20541920)
	a = m.M
	Fn12481(m)
	a = m.M
	h = 20542480
B:
	am = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(am+e<<2))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C != 20542480 {
		h = C
		goto B
	}
	Fn12481(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[162]))) = 0
	an = Fn12511(m, 20541920)
	a = m.M
	D = f
	goto c
}
func Fn12244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, o, h, c, z, f, k, p, A, d, B, l, q, C, D int32
	var E, F, r, n, G, i, H, b, s, I, t, J, g int32
	var j, u, v, w, x int64
	y = m.G0
	e = y - 16
	m.G0 = e
	if l2&1 == 0 {
		goto d
	}
	o = int32(uint32(l2) >> 1)
	if o != 0 {
		goto e
	}
	g = 0
a:
	m.G0 = e + 16
	return g
b:
	w = *(*int64)(unsafe.Add(a, uint32(s)))
	x = 255
	if w&x != x {
		goto f
	}
	g = 0
	goto a
g:
	i = 20106152
	H = m.G0
	b = H - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto h
	}
	if uint32(c) < uint32(c) {
		goto i
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(c) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = Fn8793(m, l0, 20104160, l1, l2)
	a = m.M
	g = G
	goto a
e:
	h = l1
	c = o
k:
	z = m.G0
	f = z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	k = Fn12359(m, 2, f+8, 1, f+4)
	a = m.M
	if k == 0 {
		goto l
	}
	if k == 76 {
		goto m
	}
	p = k
n:
	*(*int32)(unsafe.Add(a, _consts[10])) = p
	d = -1
o:
	m.G0 = f + 16
	if d != -1 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, _consts[164]))
	if B == 20104424 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 20104424
q:
	l = 0
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(l)
	C = *(*int32)(unsafe.Add(a, _consts[164]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if E != 0 {
		r = h
		n = c
		goto c
	}
	s = e + 8
	goto b
r:
	g = 0
	goto a
c:
	if n != 0 {
		h = r
		c = n
		goto k
	}
	goto r
p:
	F = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto s
	}
	s = 20105664
	goto b
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = A
	goto o
m:
	p = 8
	goto n
s:
	if uint32(c) < uint32(d) {
		goto g
	}
	r = h + d
	n = c - d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 3 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.T0[J].(func(*base.Module, int32))(m, t)
	a = m.M
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	g = 1
	goto a
}
func Fn12299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, ay, c, az, aA, aB, Q, t, aC, d, aD, aE, aF, R, A, S int32
	var aG, u, T, f, U, V, B, C, D, aH, aI, aJ, h, i, v, aK int32
	var aL, aM, aN, W, j, k, X, E, Y, aO, w, Z, g, aa, ab, x int32
	var F, l, G, H, b, I, ac, ad, y, ae, J, K, af, ag, aP, ah int32
	var e, ai, aj, ak, aQ, al, aR, am, an, n, ao, aS, ap, aq, ar, aT int32
	var aU, o, p, z, L, N, O, as, at, au, av, aw, P, aV, aW, aX int32
	var ax, q, r int32
	s = 0
	ay = m.G0
	c = ay - 16
	m.G0 = c
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if az == s {
		goto h
	}
	q = s
	r = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = c + 16
	return
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if aA != 0 {
		goto i
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(aB)
	Q = c + 8
	t = 0
	aC = m.G0
	d = aC - 16
	m.G0 = d
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aD == t {
		goto j
	}
	j = t
	k = t
b:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	m.G0 = d + 16
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		Y = s
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 0 {
		q = X
		r = E
		goto a
	}
	Y = E
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aO == 1 {
		q = 0
		r = Y
		goto a
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(Z) < uint32(g) {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = l1 + 20
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	F = x + -1
	l = w + g
	G = Z
l:
	if uint32(aa) < uint32(G) {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ab+F))))
	b = G - g
	I = (l+3)&-4 - l
	if uint32(b) < uint32(I) {
		y = b
		ae = b
		goto m
	}
	ac = (b - I) & 7
	ad = b - ac
	if uint32(b) < uint32(ac) {
		goto n
	}
	y = ad
	ae = I
m:
	J = b - y
	K = b + l + -1
o:
	if J == 0 {
		goto p
	}
	af = -1
	ag = J + af
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aP != H&255 {
		J = ag
		K = K + af
		goto o
	}
	ap = ag + y
q:
	aq = ap
	ar = 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 1 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = aU + g
	if uint32(o) < uint32(F) {
		goto d
	}
	p = o - F
	z = p + x
	if uint32(z) < uint32(p) {
		goto d
	}
	if uint32(aa) < uint32(z) {
		goto d
	}
	L = 0
	if x == L {
		P = L
		goto g
	}
	N = w + p
	O = ab
	as = x
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if at != au {
		goto u
	}
	av = 1
	aw = as + -1
	if aw != 0 {
		N = N + av
		O = O + av
		as = aw
		goto t
	}
	P = L
g:
	if P != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p
	q = w + z
	r = aV - z
	goto a
j:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if aE != 0 {
		goto v
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(aF)
	Fn12299(m, d+8, l1)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		S = t
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != 0 {
		j = R
		k = A
		goto b
	}
	S = A
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aG == 1 {
		j = 0
		k = S
		goto b
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(T) < uint32(f) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = l1 + 20
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	C = B + -1
	D = T
x:
	if uint32(U) < uint32(D) {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(V+C))))
	Fn11167(m, d, aH, u+f, D-f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI != 1 {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = aJ + f
	if uint32(h) < uint32(C) {
		goto f
	}
	i = h - C
	v = i + B
	if uint32(v) < uint32(i) {
		goto f
	}
	if uint32(U) < uint32(v) {
		goto f
	}
	aK = Fn12674(m, u+i, V, B)
	a = m.M
	if aK != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	j = u + v
	k = aL - v
	goto b
e:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = u + W
	k = aN - W
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	if uint32(f) <= uint32(h) {
		D = h
		goto x
	}
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	goto e
c:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = w + ax
	r = aX - ax
	goto a
z:
	Fn8613(m, 0, e, b, 19633052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8613(m, ad, b, b, 19633068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = H & 255 * 16843009
	e = y
A:
	if uint32(e) <= uint32(ae) {
		goto B
	}
	ai = -8
	aj = 16843008
	ak = l + e
	aQ = *(*int32)(unsafe.Add(a, uint32(ak+ai)))
	al = aQ ^ ah
	aR = *(*int32)(unsafe.Add(a, uint32(ak+-4)))
	am = aR ^ ah
	an = -2139062144
	if (aj-al|al)&(aj-am|am)&an == an {
		e = e + ai
		goto A
	}
B:
	if uint32(b) < uint32(e) {
		goto z
	}
	n = e
C:
	if n == 0 {
		aq = n
		ar = 0
		goto r
	}
	ao = n + -1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1+n))))
	if aS == H&255 {
		ap = ao
		goto q
	}
	n = ao
	goto C
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o
	if uint32(g) <= uint32(o) {
		G = o
		goto l
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
	goto c
u:
	P = at - au
	goto g
}
func Fn12569(m *base.Module, l0 float64) float64 {
	var c int64
	var d, b int32
	var a, e, f, g, h float64
	c = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(c) >> 32))
	b = d & 2147483647
	if !(uint32(b) < 2146435072) {
		return base.F64_add(base.F64_div(float64(1), l0), base.F64_convert_i32_u(int32(uint32(d)>>30)&2))
	}
	if 1072365567 < uint32(b) {
		goto a
	}
	if 1013972991 < uint32(b) {
		goto b
	}
	return base.F64_sub(float64(1), l0)
a:
	if 1077673983 < uint32(b) {
		goto c
	}
	f = Fn12568(m, b, l0)
	if -1 < c {
		goto d
	}
	g = base.F64_sub(float64(2), f)
e:
	return g
b:
	a = base.F64_mul(l0, l0)
	e = base.F64_div(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-2.3763016656650163e-05)), float64(-0.005770270296489442))), float64(-0.02848174957559851))), float64(-0.3250421072470015))), float64(0.12837916709551256)), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-3.960228278775368e-06)), float64(0.00013249473800432164))), float64(0.005081306281875766))), float64(0.0650222499887673))), float64(0.39791722395915535))), float64(1)))
	if c < 0 {
		goto f
	}
	if 1070596095 < uint32(b) {
		goto g
	}
f:
	return base.F64_sub(float64(1), base.F64_add(base.F64_mul(l0, e), l0))
g:
	return base.F64_sub(float64(0.5), base.F64_add(base.F64_mul(l0, e), base.F64_add(l0, float64(-0.5))))
c:
	if -1 < c {
		goto h
	}
	h = float64(2)
i:
	return h
d:
	g = f
	goto e
h:
	h = float64(0)
	goto i
}
func Fn12601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 20542768
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[165]))
	if l != 0 {
		o = l
		goto n
	}
	n = 20541344
	*(*int32)(unsafe.Add(a, _consts[165])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[166])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
