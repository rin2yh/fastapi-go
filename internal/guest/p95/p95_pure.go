//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94"
	"math"
	"unsafe"
)

func Fn94(m *base.Module, l0 int32) {
	a := m.M
	var O, b, P, Q, n, o, R, S, p, c, q, i, r, T, s, U int32
	var V, W, t, X, Y, u, v, Z, w, aa, x, d, j, k, y, z int32
	var ab, ac, ad, l, A, B, ae, e, C, D, E, af, F, ag, G, ah int32
	var ai, f, H, I, g, J, K, h, L, N, aj, ak, al, am int32
	_ = ae
	O = m.G0
	b = O - 48
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+456)))
	if Q != 0 {
		goto a
	}
	n = b + 44
	o = b + 36
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	p = S + 88
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	if c != 0 {
		goto g
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(o))) = q
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if s != 0 {
		t = s
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V<<2+-4)))
	t = W
i:
	X = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn451(m, Y, b+4)
	a = m.M
	if u == 0 {
		goto b
	}
	if u != 67 {
		goto j
	}
	v = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if w == v {
		x = v
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = aa
k:
	if x != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d+480)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+j<<2+680)))
	if X <= k {
		goto b
	}
	y = j + -1
	z = *(*int32)(unsafe.Add(a, uint32(d+y<<2+1484)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d+y+484))))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = m.G0
	l = ad - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	A = -5
	if z == A {
		goto l
	}
	B = z + 1
m:
	ae = Fn89(m, l0, ac, k, B, k, 0, 16950761, b)
	a = m.M
	m.G0 = l + 16
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	E = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if F == E {
		G = E
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ag
n:
	if G == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if 0 < ai {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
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
	Fn2144(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = b + 48
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	T = Fn1098(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	goto h
l:
	B = A
	goto m
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4101(m, am, aj, ak, al)
	a = m.M
	goto a
	goto a
}
func Fn238(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, b, o, p, d, g, q, r, U, s, t, u, v, V, W, w int32
	var X, x, y, Y, Z, aa, z, ab, ac, A, e, ad, B, ae, af, C int32
	var h, D, ag, ah, E, ai, i, j, F, G, aj, ak, al, k, am, an int32
	var ao, ap, aq, ar, H, as, I, at, J, au, K, av, aw, ax, L, ay int32
	var N, l, n, az, c, O, aA, P, aB, Q, aC, R, aD, aE, S, aF int32
	var aG, f int32
	T = m.G0
	b = T - 16
	m.G0 = b
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto k
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		goto l
	}
	w = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + -1
	f = 0
a:
	m.G0 = b + 16
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, V, 16915269)
	a = m.M
	goto d
k:
	g = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(d+788)))
	r = 8192
	if uint32(q+r) < uint32(g) {
		v = 0
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if U != 0 {
		t = 1
		u = q
		goto n
	}
	Fn3722(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	t = base.B2i32(uint32(g) <= uint32(s+r))
	u = s
n:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(g))
m:
	m.G0 = g
	if v == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = 12
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != Y {
		z = y
		goto o
	}
	Z = Fn64(m, l0)
	a = m.M
	if Z < 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = aa
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+z<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if A == 0 {
		goto e
	}
	e = A
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if ad != 1187 {
		goto r
	}
	B = 8
	ae = *(*int32)(unsafe.Add(a, uint32(e+B)))
	*(*int32)(unsafe.Add(a, uint32(l0+B))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(b+x))) = af
	h = 1
f:
	if h == 0 {
		goto s
	}
	D = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + -1
t:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aG
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah == 0 {
		goto u
	}
	E = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + -1
	f = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = -1
	goto f
e:
	h = 0
	goto f
r:
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != 0 {
		e = C
		goto q
	}
	goto e
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Fn244(m, l0)
	a = m.M
	if j == 0 {
		goto b
	}
	F = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	if G != aj {
		k = G
		goto v
	}
	ak = Fn64(m, l0)
	a = m.M
	if ak < 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = al
v:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != F {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		goto b
	}
	aq = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if aq == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		n = j
		goto h
	}
	H = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if I == H {
		J = H
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = at
x:
	if J != 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = au
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn4698(m, az, 16)
	a = m.M
	if c != 0 {
		goto z
	}
A:
	S = l0 + 88
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + -1
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aw == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax == 0 {
		goto B
	}
	L = l0 + 88
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + -1
	f = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = l0 + 88
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + -1
	f = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = l
	goto h
i:
	l = 0
	goto j
B:
	N = Fn245(m, l0)
	a = m.M
	if N != 0 {
		l = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto i
z:
	O = 4
	*(*int32)(unsafe.Add(a, uint32(c+O))) = n
	aA = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = aA + i<<2
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 28
	aC = *(*int32)(unsafe.Add(a, uint32(aB+Q)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = 1187
	R = 8
	aD = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	*(*int32)(unsafe.Add(a, uint32(c+R))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(aE+Q))) = c
	goto A
}
func Fn297(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, e, j, y, z, am, A, B, C, D, an, f, ao, k, ap int32
	var aq, ar, as, E, F, G, H, I, at, au, av, l, aw, J, ax, K int32
	var L, N, ay, az, aA, n, aB, O, aC, P, Q, o, R, p, aD, q int32
	var S, r, T, U, g, V, aE, aF, aG, aH, aI, d, h, aJ, W, aK int32
	var X, aL, Y, aM, Z, aN, aO, aP, s, aQ, aa, aR, ab, ac, aS, aT int32
	var ad, t, aU, u, ae, v, af, ag, i, ah, aV, aW, aX, b, aY, ai int32
	var aZ, aj, a0, ak, c, al, a1 int32
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto k
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
a:
	al = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto e
k:
	j = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(e+788)))
	z = 8192
	if uint32(y+z) < uint32(j) {
		D = 0
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if am != 0 {
		B = 1
		C = y
		goto n
	}
	Fn3722(m, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = base.B2i32(uint32(j) <= uint32(A+z))
	C = A
n:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(j))
m:
	m.G0 = j
	if D == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+k<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	G = 12
	H = *(*int32)(unsafe.Add(a, uint32(E+G)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if I != at {
		l = I
		goto o
	}
	au = Fn64(m, l0)
	a = m.M
	if au < 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = av
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aw+l<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if ax != 588 {
		K = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	K = J
q:
	L = K
r:
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != ay {
		n = N
		goto s
	}
	az = Fn64(m, l0)
	a = m.M
	if az < 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aA
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aB+n<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC != 650 {
		P = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	P = O
u:
	Q = P
v:
	if Q == 0 {
		goto c
	}
	o = Fn165(m, l0)
	a = m.M
	if o == 0 {
		goto c
	}
	R = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < R {
		g = R
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p<<2 + aD + -4
	S = p
w:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(T+-4) < 3 {
		goto x
	}
	if T != 0 {
		g = r
		goto g
	}
x:
	U = S + -1
	if 0 < U {
		q = q + -4
		S = U
		goto w
	}
	g = r
g:
	if g == 0 {
		c = f
		goto a
	}
	V = 20
	aE = *(*int32)(unsafe.Add(a, uint32(g+V)))
	aF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if o != 0 {
		goto y
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aI, 16891378)
	a = m.M
	h = aH
h:
	if h == 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		c = h
		goto a
	}
z:
	W = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if X == W {
		Y = W
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aL
A:
	if Y == 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = f
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		c = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != aN {
		s = Z
		goto B
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aP
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aQ+s<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR != 588 {
		ab = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ab = aa
D:
	ac = ab
E:
	if ac == 0 {
		goto i
	}
	aS = Fn192(m, l0)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		goto i
	}
	ad = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < ad {
		i = ad
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aU + -4
	ae = t
F:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(af+-4) < 3 {
		goto G
	}
	if af != 0 {
		i = v
		goto j
	}
G:
	ag = ae + -1
	if 0 < ag {
		u = u + -4
		ae = ag
		goto F
	}
	i = v
j:
	if i == 0 {
		c = f
		goto a
	}
	ah = 20
	aV = *(*int32)(unsafe.Add(a, uint32(i+ah)))
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	b = Fn4698(m, aX, 36)
	a = m.M
	if b == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aW
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = H
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aS
H:
	if b == 0 {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		c = b
		goto a
	}
I:
	ai = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aj == ai {
		ak = ai
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a0
J:
	if ak == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = 0
	goto v
y:
	d = Fn4698(m, aG, 36)
	a = m.M
	if d == 0 {
		h = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 15
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aF
	*(*int32)(unsafe.Add(a, uint32(d+28))) = aE
	*(*int32)(unsafe.Add(a, uint32(d+24))) = F
	*(*int32)(unsafe.Add(a, uint32(d+20))) = H
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	h = d
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto E
}
func Fn400(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, e, k, v, w, am, x, y, z, A, an, f, ao, n, ap int32
	var aq, ar, as, B, at, C, au, D, av, aw, ax, o, ay, d, az, aA int32
	var E, F, aB, aC, G, aD, aE, aF, aG, H, g, I, J, h, l, K int32
	var L, aH, N, O, P, Q, aI, aJ, R, aK, aL, aM, p, aN, S, aO int32
	var T, U, V, aP, W, aQ, X, aR, Y, Z, aS, aa, aT, ab, ac, q int32
	var aU, r, ad, s, ae, af, i, ag, ah, aV, aW, aX, aY, aZ, b, j int32
	var a0, ai, a1, aj, a2, ak, c, al, a3 int32
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto n
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao != 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != ap {
		goto f
	}
	aq = Fn64(m, l0)
	a = m.M
	if -1 < aq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
a:
	al = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a3 + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, an, 16915269)
	a = m.M
	goto e
n:
	k = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(e+788)))
	w = 8192
	if uint32(v+w) < uint32(k) {
		A = 0
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if am != 0 {
		y = 1
		z = v
		goto q
	}
	Fn3722(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e+788)))
	y = base.B2i32(uint32(k) <= uint32(x+w))
	z = x
q:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(k))
p:
	m.G0 = k
	if A == 0 {
		goto e
	}
	goto d
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(as+n<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(B+16)))
	C = 12
	au = *(*int32)(unsafe.Add(a, uint32(B+C)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if D != av {
		o = D
		goto r
	}
	aw = Fn64(m, l0)
	a = m.M
	if aw < 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = ax
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(ay+o<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 1 {
		H = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = Fn759(m, aA)
	a = m.M
	if E != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
b:
	if g == 0 {
		goto h
	}
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto u
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		c = f
		goto a
	}
	goto f
j:
	aa = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + ab
	ac = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q+ab < ac {
		i = ac
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = q<<2 + aU + -4
	ad = q
v:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ae+-4) < 3 {
		goto w
	}
	if ae != 0 {
		i = s
		goto k
	}
w:
	af = ad + -1
	if 0 < af {
		r = r + -4
		ad = af
		goto v
	}
	i = s
k:
	if i == 0 {
		c = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = 20
	aV = *(*int32)(unsafe.Add(a, uint32(i+ah)))
	aW = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	if ag != 0 {
		goto x
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aZ, 16899985)
	a = m.M
	j = aY
l:
	if j == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		c = j
		goto a
	}
y:
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if aj == ai {
		ak = ai
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a2
z:
	if ak == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	c = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto b
g:
	g = H
	goto b
t:
	F = Fn75(m, l0, E)
	a = m.M
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	G = 20
	aD = *(*int32)(unsafe.Add(a, uint32(d+G)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	aG = Fn3510(m, F, 1, aB, aC, aD, aE, aF)
	a = m.M
	H = aG
	goto g
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if R != aK {
		p = R
		goto A
	}
	aL = Fn64(m, l0)
	a = m.M
	if aL < 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aM
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aN+p<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if aO != 11 {
		T = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	T = S
C:
	U = T
D:
	if U == 0 {
		goto c
	}
	V = Fn269(m, l0)
	a = m.M
	if V == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		goto j
	}
	W = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if X == W {
		Y = W
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aR
E:
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	Z = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aI, 16915269)
	a = m.M
	goto m
u:
	l = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(h+788)))
	L = 8192
	if uint32(K+L) < uint32(l) {
		Q = 0
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aH != 0 {
		O = 1
		P = K
		goto G
	}
	Fn3722(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h+788)))
	O = base.B2i32(uint32(l) <= uint32(N+L))
	P = N
G:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(l))
F:
	m.G0 = l
	if Q == 0 {
		goto m
	}
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	U = 0
	goto D
x:
	b = Fn4698(m, aX, 28)
	a = m.M
	if b == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aW
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aV
	*(*int32)(unsafe.Add(a, uint32(b+16))) = at
	*(*int32)(unsafe.Add(a, uint32(b+12))) = au
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = V
	j = b
	goto l
}
func Fn417(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, e, k, y, z, ak, A, B, C, D, al, am, f, an, ao int32
	var ap, aq, E, F, G, H, ar, I, as, at, au, l, av, J, aw, K int32
	var L, n, N, o, ax, p, O, q, P, Q, g, R, ay, az, aA, aB int32
	var aC, b, S, h, aD, T, aE, U, aF, V, aG, W, aH, aI, aJ, r int32
	var aK, X, aL, Y, Z, s, aa, t, aM, u, ab, v, ac, ad, i, ae int32
	var aN, aO, aP, aQ, aR, c, af, j, aS, ag, aT, ah, aU, ai, d, aj int32
	var aV int32
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto l
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != an {
		goto e
	}
	ao = Fn64(m, l0)
	a = m.M
	if -1 < ao {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	d = 0
b:
	aj = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, al, 16915269)
	a = m.M
	goto d
l:
	k = m.G0
	y = *(*int32)(unsafe.Add(a, uint32(e+788)))
	z = 8192
	if uint32(y+z) < uint32(k) {
		D = 0
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if ak != 0 {
		B = 1
		C = y
		goto o
	}
	Fn3722(m, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e+788)))
	B = base.B2i32(uint32(k) <= uint32(A+z))
	C = A
o:
	D = B & base.B2i32(uint32(C+-16384) <= uint32(k))
n:
	m.G0 = k
	if D == 0 {
		goto d
	}
	goto c
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(aq+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(E+16)))
	G = *(*int32)(unsafe.Add(a, uint32(E+12)))
	H = Fn79(m, l0)
	a = m.M
	if H != 0 {
		d = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I != as {
		l = I
		goto p
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = au
p:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(av+l<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw != 14 {
		K = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	K = J
r:
	L = K
s:
	if L == 0 {
		goto f
	}
	n = Fn79(m, l0)
	a = m.M
	if n == 0 {
		goto f
	}
	N = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o+-1 < N {
		g = N
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = o<<2 + ax + -4
	O = o
t:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(P+-4) < 3 {
		goto u
	}
	if P != 0 {
		g = q
		goto g
	}
u:
	Q = O + -1
	if 0 < Q {
		p = p + -4
		O = Q
		goto t
	}
	g = q
g:
	if g == 0 {
		goto a
	}
	R = 20
	ay = *(*int32)(unsafe.Add(a, uint32(g+R)))
	az = *(*int32)(unsafe.Add(a, uint32(g+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if n != 0 {
		goto v
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aC, 16874915)
	a = m.M
	h = aB
h:
	if h == 0 {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD == 0 {
		d = h
		goto b
	}
w:
	T = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(aE+88)))
	if U == T {
		V = T
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = aF
x:
	if V == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if W != aH {
		r = W
		goto y
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aJ
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aK+r<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if aL != 15 {
		Y = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	Y = X
A:
	Z = Y
B:
	if Z == 0 {
		goto i
	}
	s = Fn79(m, l0)
	a = m.M
	if s == 0 {
		goto i
	}
	aa = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t+-1 < aa {
		i = aa
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = t<<2 + aM + -4
	ab = t
C:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(ac+-4) < 3 {
		goto D
	}
	if ac != 0 {
		i = v
		goto j
	}
D:
	ad = ab + -1
	if 0 < ad {
		u = u + -4
		ab = ad
		goto C
	}
	i = v
j:
	if i == 0 {
		goto a
	}
	ae = 20
	aN = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	aO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	if s != 0 {
		goto E
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aR, 16874915)
	a = m.M
	j = aQ
k:
	if j == 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == 0 {
		d = j
		goto b
	}
F:
	ag = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	if ah == ag {
		ai = ag
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aU
G:
	if ai == 0 {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto s
v:
	b = Fn4698(m, aA, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto h
	}
	S = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b+32))) = az
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ay
	*(*int32)(unsafe.Add(a, uint32(b+24))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = G
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	*(*int32)(unsafe.Add(a, uint32(b+S))) = 3
	h = b
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto B
E:
	c = Fn4698(m, aP, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto k
	}
	af = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c+32))) = aO
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aN
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(c+20))) = G
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+af))) = 4
	j = c
	goto k
}
func Fn419(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, k, r, O, P, a4, Q, R, S, T, a5, l, a6, s, a7 int32
	var a8, a9, ba, U, V, W, X, Y, bb, bc, bd, n, be, bf, bg, bh int32
	var Z, aa, ab, ac, bi, bj, ad, t, ae, bk, bl, bm, u, bn, bo, bp int32
	var bq, af, v, ag, br, bs, bt, w, bu, bv, e, ah, bw, ai, bx, by int32
	var bz, x, bA, aj, bB, ak, al, am, an, bC, bD, ao, bE, ap, bF, aq int32
	var y, bG, bH, g, ar, bI, as, z, bJ, A, at, B, au, av, o, aw int32
	var bK, bL, bM, bN, bO, bP, bQ, b, i, bR, ax, bS, ay, bT, az, bU int32
	var aA, aB, bV, bW, bX, p, bY, bZ, b0, b1, aC, aD, aE, aF, b2, b3 int32
	var aG, C, aH, b4, b5, b6, D, b7, b8, b9, ca, aI, E, aJ, cb, cc int32
	var cd, F, ce, cf, f, aK, cg, aL, ch, ci, cj, G, ck, aM, cl, aN int32
	var aO, aP, aQ, cm, cn, aR, co, aS, cp, aT, H, cq, cr, h, aU, cs int32
	var aV, I, ct, J, aW, K, aX, aY, q, aZ, cu, cv, cw, cx, cy, cz int32
	var cA, c, j, cB, a0, cC, a1, cD, a2, d, a3, cE int32
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto x
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		d = l
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != a7 {
		goto o
	}
	a8 = Fn64(m, l0)
	a = m.M
	if -1 < a8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	d = 0
a:
	a3 = l0 + 88
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cE + -1
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a5, 16915269)
	a = m.M
	goto n
x:
	r = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(k+788)))
	P = 8192
	if uint32(O+P) < uint32(r) {
		T = 0
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if a4 != 0 {
		R = 1
		S = O
		goto A
	}
	Fn3722(m, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k+788)))
	R = base.B2i32(uint32(r) <= uint32(Q+P))
	S = Q
A:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(r))
z:
	m.G0 = r
	if T == 0 {
		goto n
	}
	goto m
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(ba+s<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(U+16)))
	W = *(*int32)(unsafe.Add(a, uint32(U+12)))
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto B
	}
	bb = Fn4805(m)
	a = m.M
	bc = Fn3721(m, bb, 1)
	a = m.M
	if bc == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != be {
		goto p
	}
	bf = Fn64(m, l0)
	a = m.M
	if -1 < bf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	e = 0
d:
	ah = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + -1
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != bx {
		x = ai
		goto E
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = bz
E:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(bA+x<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB != 14 {
		ak = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	ak = aj
G:
	al = ak
H:
	if al == 0 {
		goto i
	}
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto I
	}
	bC = Fn4805(m)
	a = m.M
	bD = Fn3721(m, bC, 1)
	a = m.M
	if bD == 0 {
		goto J
	}
I:
	Fn95(m, l0)
	a = m.M
J:
	ao = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		g = ao
		goto f
	}
	ap = l0 + 8
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = Fn79(m, l0)
	a = m.M
	if aq == 0 {
		goto K
	}
	y = Fn130(m, l0, aq)
	a = m.M
	if y == 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG == 0 {
		g = y
		goto f
	}
L:
	bH = Fn4117(m)
	a = m.M
	if bH == 0 {
		g = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
f:
	ar = l0 + 88
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + -1
	if g == 0 {
		goto i
	}
	as = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z+-1 < as {
		o = as
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = z<<2 + bJ + -4
	at = z
M:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(au+-4) < 3 {
		goto N
	}
	if au != 0 {
		o = B
		goto q
	}
N:
	av = at + -1
	if 0 < av {
		A = A + -4
		at = av
		goto M
	}
	o = B
q:
	if o == 0 {
		d = l
		goto a
	}
	aw = 20
	bK = *(*int32)(unsafe.Add(a, uint32(o+aw)))
	bL = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	if e != 0 {
		goto O
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bO, 16875078)
	a = m.M
	i = bN
j:
	if i == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		d = i
		goto a
	}
P:
	ax = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if ay == ax {
		az = ax
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bT
Q:
	if az == 0 {
		d = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 != 0 {
		d = l
		goto a
	}
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU != 0 {
		d = l
		goto a
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto R
	}
	bV = Fn4805(m)
	a = m.M
	bW = Fn3721(m, bV, 1)
	a = m.M
	if bW == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != bY {
		goto r
	}
	bZ = Fn64(m, l0)
	a = m.M
	if -1 < bZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	f = 0
e:
	aK = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg + -1
	if f == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != ch {
		G = aL
		goto U
	}
	ci = Fn64(m, l0)
	a = m.M
	if ci < 0 {
		goto V
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cj
U:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(ck+G<<2)))
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cl != 15 {
		aN = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aN = aM
W:
	aO = aN
X:
	if aO == 0 {
		goto k
	}
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	if aQ == 4000 {
		goto Y
	}
	cm = Fn4805(m)
	a = m.M
	cn = Fn3721(m, cm, 1)
	a = m.M
	if cn == 0 {
		goto Z
	}
Y:
	Fn95(m, l0)
	a = m.M
Z:
	aR = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		h = aR
		goto g
	}
	aS = l0 + 8
	cp = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn79(m, l0)
	a = m.M
	if aT == 0 {
		goto aa
	}
	H = Fn130(m, l0, aT)
	a = m.M
	if H == 0 {
		goto ab
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cq == 0 {
		h = H
		goto g
	}
ab:
	cr = Fn4117(m)
	a = m.M
	if cr == 0 {
		h = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
g:
	aU = l0 + 88
	cs = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cs + -1
	if h == 0 {
		goto k
	}
	aV = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I+-1 < aV {
		q = aV
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = I<<2 + ct + -4
	aW = I
ac:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aX = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(aX+-4) < 3 {
		goto ad
	}
	if aX != 0 {
		q = K
		goto s
	}
ad:
	aY = aW + -1
	if 0 < aY {
		J = J + -4
		aW = aY
		goto ac
	}
	q = K
s:
	if q == 0 {
		d = l
		goto a
	}
	aZ = 20
	cu = *(*int32)(unsafe.Add(a, uint32(q+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(q+24)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	if f != 0 {
		goto ae
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cy, 16875078)
	a = m.M
	j = cx
l:
	if j == 0 {
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cB == 0 {
		d = j
		goto a
	}
af:
	a0 = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC+88)))
	if a1 == a0 {
		a2 = a0
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = cD
ag:
	if a2 == 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(bh+n<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	ac = Fn436(m, l0)
	a = m.M
	if ac != 0 {
		e = ac
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto b
	}
	bj = Fn70(m, l0, 14)
	a = m.M
	if bj == 0 {
		goto t
	}
	ad = Fn436(m, l0)
	a = m.M
	if ad == 0 {
		goto t
	}
	t = Fn76(m, l0)
	a = m.M
	if t == 0 {
		goto b
	}
	ae = 20
	bk = *(*int32)(unsafe.Add(a, uint32(t+ae)))
	bl = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	u = Fn3488(m, 3, ad, ab, aa, bk, bl, bm)
	a = m.M
	if u == 0 {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn == 0 {
		e = u
		goto d
	}
ah:
	bo = Fn4117(m)
	a = m.M
	if bo == 0 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		goto b
	}
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != 0 {
		goto b
	}
	bq = Fn70(m, l0, 15)
	a = m.M
	if bq == 0 {
		goto u
	}
	af = Fn436(m, l0)
	a = m.M
	if af == 0 {
		goto u
	}
	v = Fn76(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	ag = 20
	br = *(*int32)(unsafe.Add(a, uint32(v+ag)))
	bs = *(*int32)(unsafe.Add(a, uint32(v+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	w = Fn3488(m, 4, af, ab, aa, br, bs, bt)
	a = m.M
	if w == 0 {
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		e = w
		goto d
	}
ai:
	bv = Fn4117(m)
	a = m.M
	if bv == 0 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF
	g = ao
	goto f
O:
	if g == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bQ, 16875042)
		a = m.M
		i = bP
		goto j
	}
	b = Fn4698(m, bM, 36)
	a = m.M
	if b == 0 {
		i = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(b+24))) = V
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	i = b
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	goto h
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(b1+p<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aF = Fn436(m, l0)
	a = m.M
	if aF != 0 {
		f = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b2 != 0 {
		goto c
	}
	b3 = Fn70(m, l0, 14)
	a = m.M
	if b3 == 0 {
		goto v
	}
	aG = Fn436(m, l0)
	a = m.M
	if aG == 0 {
		goto v
	}
	C = Fn76(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aH = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(C+aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	D = Fn3488(m, 3, aG, aE, aD, b4, b5, b6)
	a = m.M
	if D == 0 {
		goto aj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		f = D
		goto e
	}
aj:
	b8 = Fn4117(m)
	a = m.M
	if b8 == 0 {
		f = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		goto c
	}
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 != 0 {
		goto c
	}
	ca = Fn70(m, l0, 15)
	a = m.M
	if ca == 0 {
		goto w
	}
	aI = Fn436(m, l0)
	a = m.M
	if aI == 0 {
		goto w
	}
	E = Fn76(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	aJ = 20
	cb = *(*int32)(unsafe.Add(a, uint32(E+aJ)))
	cc = *(*int32)(unsafe.Add(a, uint32(E+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	F = Fn3488(m, 4, aI, aE, aD, cb, cc, cd)
	a = m.M
	if F == 0 {
		goto ak
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce == 0 {
		f = F
		goto e
	}
ak:
	cf = Fn4117(m)
	a = m.M
	if cf == 0 {
		f = F
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto X
aa:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cp
	h = aR
	goto g
ae:
	if h == 0 {
		cz = 0
		cA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, cA, 16875042)
		a = m.M
		j = cz
		goto l
	}
	c = Fn4698(m, cw, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = cv
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cu
	*(*int32)(unsafe.Add(a, uint32(c+24))) = V
	*(*int32)(unsafe.Add(a, uint32(c+20))) = W
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	j = c
	goto l
}
func Fn434(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, h, o, C, D, aF, E, F, G, H, aG, aH, i, aI, aJ int32
	var aK, aL, I, J, K, L, N, aM, aN, O, aO, P, aP, Q, p, aQ int32
	var aR, f, R, aS, aT, S, aU, aV, aW, q, aX, T, aY, U, V, W int32
	var X, aZ, a0, Y, a1, Z, a2, aa, r, a3, a4, d, ab, a5, ac, s int32
	var a6, t, ad, u, ae, af, j, ag, a7, a8, a9, ba, bb, b, ah, k int32
	var bc, ai, bd, aj, be, ak, bf, al, bg, bh, bi, v, bj, am, bk, an int32
	var ao, ap, aq, bl, bm, ar, bn, as, bo, at, w, bp, bq, e, au, br int32
	var av, x, bs, y, aw, z, ax, ay, l, az, bt, bu, bv, bw, bx, c int32
	var aA, n, by, aB, bz, aC, bA, aD, g, aE, bB int32
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != aI {
		goto h
	}
	aJ = Fn64(m, l0)
	a = m.M
	if -1 < aJ {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	g = 0
b:
	aE = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB + -1
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aG, 16915269)
	a = m.M
	goto g
o:
	o = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(h+788)))
	D = 8192
	if uint32(C+D) < uint32(o) {
		H = 0
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aF != 0 {
		F = 1
		G = C
		goto r
	}
	Fn3722(m, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h+788)))
	F = base.B2i32(uint32(o) <= uint32(E+D))
	G = E
r:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(o))
q:
	m.G0 = o
	if H == 0 {
		goto g
	}
	goto f
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(aL+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(I+16)))
	K = *(*int32)(unsafe.Add(a, uint32(I+12)))
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto s
	}
	aM = Fn4805(m)
	a = m.M
	aN = Fn3721(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto t
	}
s:
	Fn95(m, l0)
	a = m.M
t:
	O = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		f = O
		goto c
	}
	P = l0 + 8
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = Fn79(m, l0)
	a = m.M
	if Q == 0 {
		goto u
	}
	p = Fn132(m, l0, Q)
	a = m.M
	if p == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		f = p
		goto c
	}
v:
	aR = Fn4117(m)
	a = m.M
	if aR == 0 {
		f = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
c:
	R = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aS + -1
	if f != 0 {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aU {
		q = S
		goto w
	}
	aV = Fn64(m, l0)
	a = m.M
	if aV < 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aW
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if aY != 14 {
		U = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
y:
	V = U
z:
	if V == 0 {
		goto i
	}
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto A
	}
	aZ = Fn4805(m)
	a = m.M
	a0 = Fn3721(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	Y = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		d = Y
		goto d
	}
	Z = l0 + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = Fn79(m, l0)
	a = m.M
	if aa == 0 {
		goto C
	}
	r = Fn132(m, l0, aa)
	a = m.M
	if r == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		d = r
		goto d
	}
D:
	a4 = Fn4117(m)
	a = m.M
	if a4 == 0 {
		d = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	ab = l0 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + -1
	if d == 0 {
		goto i
	}
	ac = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < ac {
		j = ac
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + a6 + -4
	ad = s
E:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ae+-4) < 3 {
		goto F
	}
	if ae != 0 {
		j = u
		goto j
	}
F:
	af = ad + -1
	if 0 < af {
		t = t + -4
		ad = af
		goto E
	}
	j = u
j:
	if j == 0 {
		goto a
	}
	ag = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(j+ag)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if d != 0 {
		goto G
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bb, 16874915)
	a = m.M
	k = ba
k:
	if k == 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		g = k
		goto b
	}
H:
	ai = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(bd+88)))
	if aj == ai {
		ak = ai
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = be
I:
	if ak == 0 {
		g = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
p:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		goto a
	}
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	f = O
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bg {
		v = al
		goto J
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bi
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bj+v<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != 15 {
		an = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	an = am
L:
	ao = an
M:
	if ao == 0 {
		goto l
	}
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto N
	}
	bl = Fn4805(m)
	a = m.M
	bm = Fn3721(m, bl, 1)
	a = m.M
	if bm == 0 {
		goto O
	}
N:
	Fn95(m, l0)
	a = m.M
O:
	ar = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bn != 0 {
		e = ar
		goto e
	}
	as = l0 + 8
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	at = Fn79(m, l0)
	a = m.M
	if at == 0 {
		goto P
	}
	w = Fn132(m, l0, at)
	a = m.M
	if w == 0 {
		goto Q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		e = w
		goto e
	}
Q:
	bq = Fn4117(m)
	a = m.M
	if bq == 0 {
		e = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
e:
	au = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = br + -1
	if e == 0 {
		goto l
	}
	av = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x+-1 < av {
		l = av
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = x<<2 + bs + -4
	aw = x
R:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(ax+-4) < 3 {
		goto S
	}
	if ax != 0 {
		l = z
		goto m
	}
S:
	ay = aw + -1
	if 0 < ay {
		y = y + -4
		aw = ay
		goto R
	}
	l = z
m:
	if l == 0 {
		goto a
	}
	az = 20
	bt = *(*int32)(unsafe.Add(a, uint32(l+az)))
	bu = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if e != 0 {
		goto T
	}
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bx, 16874915)
	a = m.M
	n = bw
n:
	if n == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by == 0 {
		g = n
		goto b
	}
U:
	aB = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if aC == aB {
		aD = aB
		goto V
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bA
V:
	if aD == 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2
	d = Y
	goto d
G:
	b = Fn4698(m, a9, 36)
	a = m.M
	if b == 0 {
		k = 0
		goto k
	}
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b+32))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+28))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+24))) = J
	*(*int32)(unsafe.Add(a, uint32(b+20))) = K
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+ah))) = 3
	k = b
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	e = ar
	goto e
T:
	c = Fn4698(m, bv, 36)
	a = m.M
	if c == 0 {
		n = 0
		goto n
	}
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bu
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bt
	*(*int32)(unsafe.Add(a, uint32(c+24))) = J
	*(*int32)(unsafe.Add(a, uint32(c+20))) = K
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	*(*int32)(unsafe.Add(a, uint32(c+aA))) = 4
	n = c
	goto n
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, o, h, i, f, b, d, k, B, p, C, q, D, e, g int32
	var E, F, G, j, r, H, s, t, u, v, I, w, x, y, J, z int32
	var l, n int32
	A = m.G0
	c = A - 32
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 0 {
		goto f
	}
	n = 1
d:
	m.G0 = c + 32
	return n
f:
	h = l0
	i = l2
	f = o
	b = l0
g:
	if -1 < base.I32_extend8_s(f) {
		j = 1
		goto c
	}
	d = f & 255
	if 223 < uint32(d) {
		goto h
	}
	if uint32(d) < 194 {
		goto a
	}
	e = 2
	g = 0
b:
	E = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < E {
		goto a
	}
	if uint32(d) < 224 {
		j = e
		goto c
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < F {
		goto a
	}
	if g != 0 {
		j = e
		goto c
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	if -65 < G {
		goto a
	}
	j = e
c:
	r = 1
	H = base.B2i32(f&255 == 10)
	if f&255 == 10 {
		goto i
	}
	s = h
j:
	t = b + j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		h = s
		i = i + H
		f = u
		b = t
		goto g
	}
	n = r
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1+2708))) = h
	*(*int32)(unsafe.Add(a, uint32(l1+464))) = i
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1+2284)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	w = 17063712
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	if v != 0 {
		goto k
	}
	x = w
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = b - h + 1
	J = m.G0
	z = 16
	l = J - z
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	Fn485(m, l1, 16837047, y, y, c)
	a = m.M
	m.G0 = l + z
	n = 0
	goto d
h:
	if 239 < uint32(d) {
		goto m
	}
	k = 3
	switch d + -224 {
	case 0:
		goto n
	default:
		e = k
		g = 1
		goto b
	case 13:
		goto o
	}
e:
	e = 4
	g = 0
	goto b
n:
	q = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	if 160 <= uint32(D) {
		e = k
		g = q
		goto b
	}
	goto a
o:
	p = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if 159 < uint32(C) {
		goto a
	}
	e = k
	g = p
	goto b
m:
	if 244 < uint32(d) {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 143 < uint32(B) {
		goto p
	}
	if d == 240 {
		goto a
	}
	goto e
p:
	if d != 244 {
		goto e
	}
	goto a
i:
	s = b + r
	goto j
k:
	x = 17052385
	goto l
}
func Fn507(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, p, q, r, O, s, P, f, t, u, j, Q, v, w, x int32
	var R, S, T, U, c, y, V, k, W, X, z, A, l, B, C, Y int32
	var n, g, o, Z, D, E, h, F, G, e, H, I, i, J, K, L int32
	var b int32
	_, _ = U, X
	N = m.G0
	d = N - 48
	m.G0 = d
	if l0 != 0 {
		goto f
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if r == p {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if O != 0 {
		b = p
		goto a
	}
g:
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	f = Fn3052(m, 16920368)
	a = m.M
	if f == s {
		goto b
	}
	Fn4107(m, q, P, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	b = s
a:
	m.G0 = d + 48
	return b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if Q&1 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		b = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+132)))
	if x != 0 {
		goto j
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = Fn4103(m, T, 16870175, d)
	a = m.M
	b = S
	goto a
j:
	c = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if y == 20189268 {
		b = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if V&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	k = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4103(m, W, 16973070, d+16)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		L = k
		goto e
	}
	b = k
	goto a
e:
	Fn2144(m, c)
	a = m.M
	b = L
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = d + 32
	Y = m.G0
	n = Y - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	g = Fn3064(m, 17010318, C)
	a = m.M
	if g != 0 {
		goto l
	}
	i = -1
c:
	m.G0 = n + 16
	if i == 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = l
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		b = l
		goto a
	}
	L = l
	goto e
l:
	o = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if B != 0 {
		goto m
	}
	D = Z
n:
	E = 0
	h = Fn3416(m, g, D, 1, E, E)
	a = m.M
	if h != 0 {
		goto o
	}
	e = -1
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		i = e
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		i = e
		goto c
	}
	Fn2144(m, g)
	a = m.M
	i = e
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		e = o
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		e = o
		goto d
	}
	Fn2144(m, h)
	a = m.M
	e = o
	goto d
m:
	D = B
	goto n
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, J, K, f, l, L, N, O, P, Q, g, n, o, R, d int32
	var e, S, T, p, U, V, W, X, q, h, i, Y, Z, r, s, j int32
	var t, u, aa, ab, v, w, c, x, ac, b, y, z, A, B, C, D int32
	var k, E, ad, F, ae, G int32
	_ = Q
	if l0 == 20156008 {
		goto f
	}
	if l2 == 0 {
		goto a
	}
	H = 148
	I = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	if I == J {
		goto c
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n == 2 {
		goto d
	}
	o = 2
	R = Fn4245(m, 16943614, n, o, o)
	a = m.M
	if R != 0 {
		goto d
	}
	return 0
c:
	K = m.G0
	f = K - 16
	m.G0 = f
	l = 1
	if l2 == 0 {
		g = l
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if L == 20190240 {
		goto g
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g != 0 {
		goto a
	}
	return 0
f:
	if l2 == 0 {
		goto a
	}
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if N == 0 {
		g = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16943614
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = Fn4103(m, P, 16806929, f)
	a = m.M
	g = O
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if e != 0 {
		goto h
	}
	p = 0
i:
	if p == 0 {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, V, 16927792)
		a = m.M
		return U
	}
	if d == 0 {
		goto j
	}
	if d != 20198636 {
		goto k
	}
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, X, 16919959)
	a = m.M
	return W
h:
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+64)))
	p = base.B2i32(T != 0)
	goto i
k:
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if i == q {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = Z + -1
	Fn2197(m, i)
	a = m.M
	b = i
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
o:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	E = b + -4
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | ad&3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 223
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	F = A + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	G = b
p:
	return G
l:
	r = 20156008
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if j&4 == s {
		w = t
		goto q
	}
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	aa = *(*int32)(unsafe.Add(a, uint32(u+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = aa + ab
	w = t + v<<2 + (v+3)&-4 + 4
q:
	c = Fn4221(m, w, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != s))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = x + 1
r:
	Fn2197(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ac&4 == 0 {
		goto e
	}
	Fn1893(m, c, r)
	a = m.M
e:
	if c == 0 {
		G = q
		goto p
	}
	b = c
	goto m
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, l, s, t, R, S, u, T, c, U, o, g, V, W, X int32
	var Y, v, Z, aa, ab, ac, ad, ae, d, w, e, x, af, y, p, k int32
	var z, f, A, ag, B, q, n, C, ah, D, E, h, i, r, j, F int32
	var G, H, I, J, K, L, N, O, P int32
	Q = m.G0
	b = Q - 64
	m.G0 = b
	l = 20309452
	s = 0
	t = Fn12685(m, l1)
	a = m.M
	if -1 < t {
		goto k
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, S, 16900328)
	a = m.M
	c = R
l:
	if c == 0 {
		goto e
	}
	U = 0
	o = Fn12685(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	if V == U {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	Y = Fn3050(m, l0, o, W, X, 0)
	a = m.M
	d = Y
f:
	if d == 0 {
		goto e
	}
	w = 8
	e = Fn2372(m, 25)
	a = m.M
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = x + 1
o:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = w
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(af)
	p = e
p:
	base.MemoryCopy(m, p+16, int32(17086986), w)
	k = p
q:
	if k == 0 {
		D = d
		goto g
	}
	z = 2
	f = Fn2372(m, 19)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = A + 1
s:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = z
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(f+18))) = uint8(ag)
	q = f
t:
	base.MemoryCopy(m, q+16, int32(17086994), z)
	n = q
u:
	if n != 0 {
		goto v
	}
	h = k
	i = d
	r = s
	j = 0
h:
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	if h == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	m.G0 = b + 64
	return r
g:
	E = 0
	h = E
	i = D
	r = s
	j = E
	goto h
e:
	D = 0
	goto g
k:
	u = 0
	T = Fn3050(m, l1, t, 1, u, u)
	a = m.M
	c = T
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	if v != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
		aa = Fn3079(m, l0, o, v, Z)
		a = m.M
		d = aa
		goto f
	}
	ab = Fn4789(m, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab+76)))
	ad = Fn3094(m, ac)
	a = m.M
	ae = Fn3105(m, l0, o, ad, 0)
	a = m.M
	d = ae
	goto f
w:
	k = 0
	goto q
n:
	y = Fn4137(m)
	a = m.M
	if y != 0 {
		p = y
		goto p
	}
	goto w
v:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = 20268832
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ah = Fn921(m, b)
	a = m.M
	h = k
	i = d
	r = ah
	j = n
	goto h
j:
	n = 0
	goto u
r:
	B = Fn4137(m)
	a = m.M
	if B != 0 {
		q = B
		goto t
	}
	goto j
	goto j
}
func Fn1075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, u, v, w, Z, aa, ab, d, x, h, c, y, z, i, A int32
	var B, C, D, E, F, G, ac, H, I, J, j, k, ad, l, ae, e int32
	var K, L, n, N, o, p, O, P, Q, q, R, af, S, r, s, T int32
	var U, f, g, V, W, X, t int32
	Y = m.G0
	b = Y - 32
	m.G0 = b
	if l0 != 0 {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if w == u {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if Z != 0 {
		h = u
		goto b
	}
i:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, v, ab, 16920368)
	a = m.M
	c = aa
j:
	if c != 0 {
		goto k
	}
	t = 0
d:
	m.G0 = b + 32
	return t
k:
	if l1 == 0 {
		goto l
	}
	if l1 != 20198636 {
		i = l1
		goto m
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto n
	}
	z = 20198636
o:
	i = z
m:
	if l2 == 0 {
		goto p
	}
	if l2 != 20198636 {
		C = l2
		goto q
	}
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != 0 {
		goto r
	}
	B = 20198636
s:
	C = B
q:
	if l3 == 0 {
		goto t
	}
	if l3 != 20198636 {
		F = l3
		goto u
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if D != 0 {
		goto v
	}
	E = 20198636
w:
	F = E
u:
	G = 20198636
	if i == G {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ac != 0 {
		J = G
		goto y
	}
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if H != 0 {
		goto z
	}
	I = 20198636
A:
	J = I
y:
	j = 0
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b+k))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ad = m.G0
	l = ad - k
	m.G0 = l
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	e = Fn875(m, ae, j, c, b)
	a = m.M
	m.G0 = l + k
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if e == 0 {
		t = j
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n == 20161212 {
		goto B
	}
	N = 20161212
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto C
	}
	p = n
D:
	if p != N {
		goto E
	}
	s = 1
f:
	if s == 0 {
		goto a
	}
B:
	T = 24
	U = e + T
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if g == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
g:
	*(*int32)(unsafe.Add(a, uint32(U))) = g
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	t = e
	goto d
b:
	c = h
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	h = d
	goto b
n:
	z = y
	goto o
r:
	B = A
	goto s
v:
	E = D
	goto w
z:
	I = H
	goto A
c:
	s = r
	goto f
C:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if Q < 1 {
		r = P
		goto c
	}
	q = o + 16
	R = Q
F:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af == N {
		goto G
	}
	S = R + -1
	if S == 0 {
		r = P
		goto c
	}
	q = q + 4
	R = S
	goto F
H:
	r = 0
	goto c
E:
	O = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if O != 0 {
		p = O
		goto D
	}
	goto H
G:
	s = 1
	goto f
}
func Fn1194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, f, g, an, ao, ap, d, aq, ar, j, k, as, at, C, D, s int32
	var h, E, F, G, H, I, t, J, au, K, av, b, L, aw, u, N int32
	var ax, v, O, w, P, ay, Q, x, R, S, c, l, T, U, az, i int32
	var aA, n, o, aB, aC, V, e, W, y, X, Y, Z, p, aD, aE, z int32
	var aa, ab, ac, ad, ae, af, A, ag, aF, ah, aG, B, ai, aj, aH, q int32
	var ak, al, r int32
	am = m.G0
	f = am - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an != 2 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if ao == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ap != 0 {
		goto i
	}
	d = 3
j:
	if d != 0 {
		goto k
	}
	b = 20309452
b:
	if b != 0 {
		goto l
	}
	r = 0
c:
	m.G0 = f + 16
	return r
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	U = 3
	az = m.G0
	i = az - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	aA = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	if o == aA {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = aC + -1
	Fn2197(m, o)
	a = m.M
	e = o
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	W = U
	y = e + 16
	X = 0
p:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y + 4
	Z = 1
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X&Z != 0 {
		z = Z
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+85))))
	z = int32(uint32(aE&64) >> 6)
q:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	ab = W + -1
	if ab != 0 {
		W = ab
		y = y + 4
		X = z
		goto p
	}
	if z == 0 {
		B = e
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	A = e + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	ag = e + -4
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aF&3
	ah = ac + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	B = e
e:
	m.G0 = i + 16
	q = B
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		r = q
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		r = q
		goto c
	}
	Fn2144(m, c)
	a = m.M
	r = q
	goto c
d:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
	goto a
l:
	L = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	u = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	v = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = w
	ay = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ay == 0 {
		c = b
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = Q + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 20198636
	x = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = x
	c = b
	goto a
i:
	d = 5
	goto j
k:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(d) {
		goto y
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	j = ar + d<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == aq {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = at + -1
	Fn2197(m, k)
	a = m.M
	s = k
z:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	h = s
A:
	E = d << 2
	if E == 0 {
		goto B
	}
	base.MemoryFill(m, h+16, int32(0), E)
B:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = h + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	J = h + -4
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | au&3
	K = F + 3824
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	b = h
	goto b
g:
	b = 0
	goto b
C:
	D = Fn4137(m)
	a = m.M
	if D != 0 {
		h = D
		goto A
	}
	goto g
f:
	C = Fn4222(m, 20216096, d)
	a = m.M
	if C != 0 {
		s = C
		goto z
	}
	goto g
y:
	if 536870907 < uint32(d) {
		goto C
	}
	goto f
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
E:
	aH = Fn2574(m, l, c)
	a = m.M
	q = aH
	goto s
h:
	B = 0
	goto e
n:
	V = Fn4222(m, 20216096, U)
	a = m.M
	if V != 0 {
		e = V
		goto o
	}
	goto h
	goto h
}
func Fn1204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, H, b, o, d, p, q, r, s, I, e, J, K, L, N, O int32
	var P, t, f, k, u, v, w, g, h, x, y, z, A, i, j, B int32
	var l, C, D, E, F, G, c int32
	n = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	s = 20309452
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&4 == 0 {
		goto d
	}
	if l2 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&536870912 == 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	P = Fn4235(m, 20309468, O, l2, 0, 16863550, 20171536, e+12)
	a = m.M
	t = P
k:
	m.G0 = e + 16
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	if t != 0 {
		goto l
	}
	if 1073741823 < f {
		c = -1
		goto a
	}
	k = -1
	u = f + k
	*(*int32)(unsafe.Add(a, _consts[23])) = u
	if u == 0 {
		F = s
		G = k
		goto e
	}
	c = k
a:
	m.G0 = b + 16
	return c
d:
	Fn4147(m, 16961155, 1435)
	a = m.M
	t = 0
	goto k
e:
	Fn2144(m, F)
	a = m.M
	c = G
	goto a
l:
	if 1073741823 < f {
		goto f
	}
	v = f + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = v
	if v != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	w = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	A = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	l = 0
	if i == l {
		c = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		c = l
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	E = 0
	if D != 0 {
		c = E
		goto a
	}
	F = i
	G = E
	goto e
}
func Fn1258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, e, q, y, z, g, A, Z, aa, B, ab, C, r, c, ac, ad int32
	var k, l, ae, af, D, E, s, i, F, G, H, I, J, t, K, ag int32
	var L, ah, d, u, n, N, O, ai, aj, P, ak, al, Q, v, am, b int32
	var o, an, ao, ap, j, w, R, S, x, T, f, U, aq, ar, V, as int32
	var W, p, X, h int32
	Y = m.G0
	e = Y - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	if l0 < 1 {
		goto e
	}
	q = 0
	y = l1
j:
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 0 {
		goto k
	}
	g = z
l:
	A = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < A {
		goto m
	}
	if A == 1 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	B = aa & -2
	ab = *(*int32)(unsafe.Add(a, uint32(B+120)))
	if uint32(B+ab<<1+128) <= uint32(Z) {
		goto f
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C != 0 {
		g = C
		goto l
	}
k:
	c = q + 1
n:
	if c != 0 {
		goto o
	}
	d = 20309452
b:
	if d != 0 {
		goto p
	}
	h = 0
a:
	m.G0 = e + 16
	return h
p:
	u = 0
	n = l1
q:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	O = N & -2
	ai = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aj = Fn926(m, O, ai-O+-128)
	a = m.M
	P = N & -2
	ak = *(*int32)(unsafe.Add(a, uint32(P+80)))
	al = *(*int32)(unsafe.Add(a, uint32(P+84)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	Q = 16984614
	v = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	o = Fn4648(m, Q, v)
	a = m.M
	if o < v {
		j = v
		goto c
	}
	if o != 0 {
		goto r
	}
	j = 20198636
c:
	m.G0 = b + 16
	if j != 0 {
		goto s
	}
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		h = w
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		h = w
		goto a
	}
	Fn2144(m, d)
	a = m.M
	h = w
	goto a
e:
	h = 20309452
	goto a
t:
	c = r
	goto n
f:
	r = q + 1
	if r < l0 {
		q = r
		y = g
		goto j
	}
	goto t
o:
	if !(-1 < c) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto b
	}
	if 20 < uint32(c) {
		goto u
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	k = ad + c<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == ac {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = af + -1
	Fn2197(m, l)
	a = m.M
	s = l
v:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	i = s
w:
	F = c << 2
	if F == 0 {
		goto x
	}
	base.MemoryFill(m, i+16, int32(0), F)
x:
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = i + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = i + -4
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ag&3
	L = G + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	d = i
	goto b
h:
	d = 0
	goto b
y:
	E = Fn4137(m)
	a = m.M
	if E != 0 {
		i = E
		goto w
	}
	goto h
g:
	D = Fn4222(m, 20216096, c)
	a = m.M
	if D != 0 {
		s = D
		goto v
	}
	goto h
u:
	if 536870907 < uint32(c) {
		goto y
	}
	goto g
z:
	h = d
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d+16+u<<2))) = j
	x = 0
	T = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if T == x {
		p = x
		goto d
	}
	f = T
A:
	U = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < U {
		goto i
	}
	if U != 1 {
		goto B
	}
	p = f
d:
	X = u + 1
	if X != c {
		u = X
		n = p
		goto q
	}
	goto z
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if o == 1 {
		ao = Fn4649(m, b+8, b+4)
		a = m.M
		j = ao
		goto c
	}
	ap = Fn4650(m, b+8, b+4, 0, o)
	a = m.M
	j = ap
	goto c
C:
	p = x
	goto d
i:
	W = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if W != 0 {
		f = W
		goto A
	}
	goto C
B:
	aq = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	V = ar & -2
	as = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(aq) < uint32(V+as<<1+128) {
		goto i
	}
	p = f
	goto d
}
func Fn1359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20182860 {
		goto k
	}
	z = 20182860
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20182860 {
		goto p
	}
	K = 20182860
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = ax + -1
	d = v
i:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_add(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < J {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = J + 1
	return 20199428
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, af, 16951298)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1695(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, ah, 16802109)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn12583(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < V {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = V + 1
	return 20199428
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aq, 16951298)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1695(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, as, 16802109)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn12583(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1132(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = W + 1
	d = h
	goto i
}
func Fn1360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20182860 {
		goto k
	}
	z = 20182860
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20182860 {
		goto p
	}
	K = 20182860
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = ax + -1
	d = v
i:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_sub(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < J {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = J + 1
	return 20199428
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, af, 16951298)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1695(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, ah, 16802109)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn12583(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < V {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = V + 1
	return 20199428
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aq, 16951298)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1695(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, as, 16802109)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn12583(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1132(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = W + 1
	d = h
	goto i
}
func Fn1361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, j, k, A, B, C, l, D, Z, E, n, o, aa, ab, ac int32
	var e, ad, ae, af, F, ag, ah, G, ai, H, aj, I, J, p, K, q int32
	var r, L, N, O, s, P, ak, Q, t, u, al, am, an, f, ao, ap int32
	var aq, R, ar, as, S, at, T, au, U, V, av, g, v, aw, ax, h int32
	var ay, az, W, d, w int32
	var aA, aB, aC, b, x, aD, aE, aF, c, y float64
	var X, Y int64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20182860 {
		goto k
	}
	z = 20182860
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != z {
		goto n
	}
	o = 1
e:
	if o == 0 {
		goto o
	}
k:
	aA = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	x = aA
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20182860 {
		goto p
	}
	K = 20182860
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != K {
		goto s
	}
	u = 1
g:
	if u == 0 {
		goto t
	}
p:
	aD = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	y = aD
h:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if v == av {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = ax + -1
	d = v
i:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = base.F64_mul(x, y)
	w = d
j:
	return w
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		goto v
	}
	ac = m.G0
	e = ac - 16
	m.G0 = e
	if l0 != 0 {
		goto w
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	b = float64(-1)
a:
	m.G0 = e + 16
	if base.F64_ne(b, float64(-1)) != 0 {
		x = b
		goto f
	}
	G = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if H == G {
		I = G
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aj
x:
	if I == 0 {
		x = float64(-1)
		goto f
	}
	return 0
c:
	o = n
	goto e
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z == z {
		goto z
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto y
A:
	n = 0
	goto c
n:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto m
	}
	goto A
z:
	o = 1
	goto e
v:
	J = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < J {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = J + 1
	return 20199428
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&1 == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, af, 16951298)
		a = m.M
		b = float64(-1)
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(F)) {
		ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		b = base.F64_convert_i32_s(ag * (1 - F&3))
		goto a
	}
	aB = Fn1695(m, l0, e+8)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if !(X < 1025) {
		ah = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, ah, 16802109)
		a = m.M
		b = float64(-1)
		goto a
	}
	aC = Fn12583(m, aB, base.I32_wrap_i64(X))
	a = m.M
	b = aC
	goto a
t:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		goto B
	}
	an = m.G0
	f = an - 16
	m.G0 = f
	if l1 != 0 {
		goto C
	}
	Fn4147(m, 16960771, 3573)
	a = m.M
	c = float64(-1)
b:
	m.G0 = f + 16
	if base.F64_ne(c, float64(-1)) != 0 {
		y = c
		goto h
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == S {
		U = S
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
D:
	if U == 0 {
		y = float64(-1)
		goto h
	}
	return 0
d:
	u = t
	goto g
q:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if O < 1 {
		t = N
		goto d
	}
	s = q + 16
	P = O
E:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak == K {
		goto F
	}
	Q = P + -1
	if Q == 0 {
		t = N
		goto d
	}
	s = s + 4
	P = Q
	goto E
G:
	t = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if L != 0 {
		r = L
		goto r
	}
	goto G
F:
	u = 1
	goto g
B:
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < V {
		w = 20199428
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = V + 1
	return 20199428
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aq, 16951298)
		a = m.M
		c = float64(-1)
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(R)) {
		ar = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		c = base.F64_convert_i32_s(ar * (1 - R&3))
		goto b
	}
	aE = Fn1695(m, l1, f+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if !(Y < 1025) {
		as = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, as, 16802109)
		a = m.M
		c = float64(-1)
		goto b
	}
	aF = Fn12583(m, aE, base.I32_wrap_i64(Y))
	a = m.M
	c = aF
	goto b
u:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[0]))
		az = Fn1132(m, ay)
		a = m.M
		return az
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	if 1073741823 < W {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = W + 1
	d = h
	goto i
}
func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, D, E, F, h, i, G, H, I, J, c, j, k, d, l, n int32
	var K, L, o, p, b, q, N, r, s, t, u, O, e, v, P, Q int32
	var w, x, y, z, f, A, R, B, S, C int32
	if l2 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if g == 20187136 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if D&268435456 != 0 {
		goto b
	}
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, F, 16921944)
	a = m.M
	return E
b:
	h = 0
	if l3 == 20198636 {
		c = h
		goto a
	}
	i = 0
	if l3 == i {
		c = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&20 != 0 {
		c = l3
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, J, 16924414)
	a = m.M
	return I
a:
	j = 20187136
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	l = *(*int32)(unsafe.Add(a, _consts[36]))
	if d&4 == k {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	K = *(*int32)(unsafe.Add(a, uint32(n+16)))
	L = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = K + L
	p = l + o<<2 + (o+3)&-4 + 4
g:
	b = Fn4221(m, p, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != k))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = j
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = q + 1
h:
	Fn2197(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N&4 == 0 {
		goto c
	}
	Fn1893(m, b, j)
	a = m.M
c:
	if b == 0 {
		C = h
		goto i
	}
	if l1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
e:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = u
	*(*int64)(unsafe.Add(a, uint32(b+20))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	if l0 == u {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = O & -2
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = (P - Q&-2 + -128) >> 1
k:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	A = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | R&3
	B = w + 3824
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	C = b
i:
	return C
}
func Fn1641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, C, as, at, l, D, E, f, F, au, av, G, aw, H, ax int32
	var I, ay, az, aA, J, K, aB, L, N, x, aC, c, n, aD, aE, aF int32
	var o, O, aG, aH, p, P, Q, g, R, aI, aJ, S, aK, T, aL, U int32
	var aM, aN, aO, V, W, aP, X, Y, Z, y, aQ, d, q, aR, aS, aT int32
	var r, k, aU, s, t, aV, aW, aa, ab, z, ac, ad, aX, aY, ae, af int32
	var h, ag, aZ, A, ah, ai, i, u, aj, ak, al, am, B, an, a0, ao int32
	var ap, a1, aq, a2, e, v, a3, a4, a5, w, j int32
	ar = m.G0
	b = ar - 48
	m.G0 = b
	if l1 == 0 {
		goto i
	}
	C = 20292644
	as = 0
	at = m.G0
	l = at - 16
	m.G0 = l
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(D+56)))
	if E == as {
		goto j
	}
	f = E
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < F {
		goto l
	}
	if F == 1 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+28)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	G = av & -2
	aw = *(*int32)(unsafe.Add(a, uint32(G+120)))
	if uint32(G+aw<<1+128) <= uint32(au) {
		goto e
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if H != 0 {
		f = H
		goto k
	}
j:
	ax = *(*int32)(unsafe.Add(a, uint32(D+8)))
	I = ax + 3844
m:
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	az = Fn508(m, ay, C, l+12)
	a = m.M
	if az != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4111(m, aA, C)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if K < 0 {
		k = J
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	L = 16890716
	N = b + 32
	x = 0
	aC = m.G0
	c = aC - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	n = Fn4648(m, L, x)
	a = m.M
	if n < x {
		o = x
		goto b
	}
	if n != 0 {
		goto o
	}
	o = 20198636
b:
	m.G0 = c + 16
	j = o
a:
	m.G0 = b + 48
	return j
f:
	aU = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	if t == aU {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41]))) = aW + -1
	Fn2197(m, t)
	a = m.M
	i = t
q:
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = i + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | a0&3
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = u
	*(*int64)(unsafe.Add(a, uint32(i+8))) = 0
	ap = aj + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aq = 17037768
	a2 = m.G0
	e = a2 - ao
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq
	v = Fn4648(m, aq, u)
	a = m.M
	if v < u {
		w = u
		goto c
	}
	if v != 0 {
		goto r
	}
	w = 20198636
c:
	m.G0 = e + 16
	j = w
	goto a
i:
	O = 20298208
	aG = 0
	aH = m.G0
	p = aH - 16
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+56)))
	if Q == aG {
		goto s
	}
	g = Q
t:
	R = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < R {
		goto u
	}
	if R == 1 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aJ & -2
	aK = *(*int32)(unsafe.Add(a, uint32(S+120)))
	if uint32(S+aK<<1+128) <= uint32(aI) {
		goto g
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if T != 0 {
		g = T
		goto t
	}
s:
	aL = *(*int32)(unsafe.Add(a, uint32(P+8)))
	U = aL + 3844
v:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = Fn508(m, aM, O, p+12)
	a = m.M
	if aN != 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4111(m, aO, O)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.G0 = p + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if W < 0 {
		k = V
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	X = 16890716
	Y = 16
	Z = b + Y
	y = 0
	aQ = m.G0
	d = aQ - Y
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	q = Fn4648(m, X, y)
	a = m.M
	if q < y {
		r = y
		goto d
	}
	if q != 0 {
		goto x
	}
	r = 20198636
d:
	m.G0 = d + 16
	j = r
	goto a
e:
	I = f + 16
	goto m
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	if n == 1 {
		aE = Fn4649(m, c+8, c+4)
		a = m.M
		o = aE
		goto b
	}
	aF = Fn4650(m, c+8, c+4, 0, n)
	a = m.M
	o = aF
	goto b
g:
	U = g + 16
	goto v
x:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	if q == 1 {
		aS = Fn4649(m, d+8, d+4)
		a = m.M
		r = aS
		goto d
	}
	aT = Fn4650(m, d+8, d+4, 0, q)
	a = m.M
	r = aT
	goto d
p:
	aa = 20187664
	ab = 0
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	ac = *(*int32)(unsafe.Add(a, _consts[43]))
	if z&4 == ab {
		af = ac
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aX + aY
	af = ac + ae<<2 + (ae+3)&-4 + 4
y:
	h = Fn4221(m, af, (int32(uint32(z)>>14)&1+base.B2i32(z&24 != ab))<<3)
	a = m.M
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aa
	ag = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = ag + 1
z:
	Fn2197(m, h)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if aZ&4 == 0 {
		goto h
	}
	Fn1893(m, h, aa)
	a = m.M
h:
	if h != 0 {
		i = h
		goto q
	}
	A = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		j = A
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		j = A
		goto a
	}
	Fn2144(m, k)
	a = m.M
	j = A
	goto a
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a3
	if v == 1 {
		a4 = Fn4649(m, e+8, e+4)
		a = m.M
		w = a4
		goto c
	}
	a5 = Fn4650(m, e+8, e+4, 0, v)
	a = m.M
	w = a5
	goto c
}
func Fn2001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, i, j, H, I, J, K, L, N, O, k, P, l, n int32
	var o, f, p, q, Q, R, r, s, b, t, S, e, u, v, w, x int32
	var g, y, T, z, A, U, V, B, C, h, D, E, W, X, Y, Z int32
	var aa, c int32
	_ = aa
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G != 20196468 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i&1 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if H&1 == 0 {
		goto e
	}
d:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, J, 16798968)
	a = m.M
	c = I
a:
	m.G0 = d + 16
	return c
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(O+80)))
	if k != 0 {
		goto f
	}
	l = 0
g:
	if l == 0 {
		goto h
	}
	n = 20195516
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	if f&4 == o {
		s = p
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	Q = *(*int32)(unsafe.Add(a, uint32(q+16)))
	R = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = Q + R
	s = p + r<<2 + (r+3)&-4 + 4
i:
	b = Fn4221(m, s, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != o))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = n
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = t + 1
j:
	Fn2197(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if S&4 == 0 {
		goto b
	}
	Fn1893(m, b, n)
	a = m.M
b:
	if b != 0 {
		goto k
	}
	c = 0
	goto a
e:
	if i&32 != 0 {
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, L, 16786173)
		a = m.M
		c = K
		goto a
	}
	N = Fn1996(m, j, l0+28)
	a = m.M
	c = N
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = Fn4103(m, Z, 17044581, d)
	a = m.M
	c = Y
	goto a
f:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	l = base.B2i32(P != 0)
	goto g
k:
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	y = b + -4
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | T&3
	z = b + 20
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	A = u + 3824
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	V = Fn516(m, l0, b+16, l1)
	a = m.M
	if -1 < V {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		c = e
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
	goto a
l:
	h = Fn1996(m, b, 0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = h
	goto a
}
func Fn2003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, S, u, v, w, T, x, i, d, y, j, k, l, e, z int32
	var f, g, A, c, U, B, b, V, C, W, X, n, o, p, D, Y int32
	var E, q, Z, r, aa, F, G, ab, H, ac, ad, ae, I, J, af, K int32
	var ag, ah, ai, aj, ak, L, N, O, P, h, Q, R, al, am, an, ao int32
	var ap, aq int32
	_ = aq
	s = 24
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 64
	v = t + base.B2i32(S == u)
	w = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = w + base.B2i32(T == u)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if d == 0 {
		f = i
		g = d
		goto b
	}
	if d != i&255 {
		f = i
		g = d
		goto b
	}
	y = 1
	j = v + y
	k = x + y
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e == 0 {
		f = l
		g = e
		goto b
	}
	z = 1
	if e == l&255 {
		j = j + z
		k = k + z
		goto e
	}
	f = l
	g = e
b:
	if g-f&255 != 0 {
		goto a
	}
	A = 12
	c = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	if c != U {
		goto a
	}
	B = 20
	b = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	V = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if b != V {
		goto a
	}
	if b < 1 {
		goto d
	}
	C = 28
	W = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	n = W
	o = b + -1
	p = X
f:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if D != Y {
		goto a
	}
	if D == 0 {
		goto d
	}
	E = 4
	if o != 0 {
		n = n + E
		o = o + -1
		p = p + E
		goto f
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if q == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+b<<2+-4)))
	if -1 < Z {
		goto c
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if r == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r+b<<2+-4)))
	if -1 < aa {
		goto c
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	G = b << 2
	ab = *(*int32)(unsafe.Add(a, uint32(F+G+-4)))
	if ab != c {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	ac = *(*int32)(unsafe.Add(a, uint32(H+G+-4)))
	if ac == c {
		L = q
		N = c
		O = b
		P = F
		h = 0
		Q = r
		R = H
		goto i
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+b<<2+-4)))
	I = Fn2362(m, c*ae)
	a = m.M
	if I == 0 {
		goto j
	}
	J = 36
	af = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 32
	ag = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = ah
	N = aj
	O = ak
	P = ai
	h = I
	Q = af
	R = ag
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2025(m, al, O, N, am, P, L, an, R, Q, h)
	a = m.M
	if h == 0 {
		goto k
	}
	Fn2365(m, h)
	a = m.M
k:
	return 0
j:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn1132(m, ap)
	a = m.M
	return -1
a:
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ao, 16842809)
	a = m.M
	return -1
}
func Fn2012(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, o, e, p, z, A, B, C, D, E, q, F, r, k, G, c int32
	var H, I, l, J, d, K, s, f, g, t, L, N, O, u, h, P int32
	var Q, n, R, S, T, i, U, V, v, W, j, w, X, x, Y, Z int32
	var aa, b int32
	_ = V
	y = m.G0
	o = 16
	e = y - o
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if p != -1 {
		b = p
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if z&1 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if B&1 == 0 {
		goto j
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, C, 16798968)
	a = m.M
	b = -1
a:
	m.G0 = e + 16
	return b
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, E, 16798929)
		a = m.M
		b = -1
		goto a
	}
	q = l0 + 28
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	k = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	c = r + base.B2i32(G == 64)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H + -63 {
	case 0, 3, 35, 36:
		d = 1
		goto b
	default:
		f = k
	case 9, 38, 41:
		goto k
	case 10, 13, 15, 17, 39, 42, 45, 47:
		goto l
	case 18, 37, 50:
		goto m
	case 27:
		goto n
	}
d:
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch t + -98 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if t != 66 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if L != 0 {
		goto c
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if u == 0 {
		goto q
	}
	h = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = Fn2165(m, u)
	a = m.M
	n = -1
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + n
	if Q == n {
		b = n
		goto a
	}
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if S&10 != 0 {
		j = F
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	i = Fn2362(m, T)
	a = m.M
	if i != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = Fn1132(m, U)
	a = m.M
	b = -1
	goto a
c:
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aa, 17048770)
	a = m.M
	b = -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	f = s
	goto d
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if K != 0 {
		f = k
		goto d
	}
	s = d
	goto g
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch I + -100 {
	case 0:
		goto s
	default:
		f = k
		goto d
	case 2:
		l = 8
		goto h
	}
m:
	d = 8
	goto b
l:
	d = 4
	goto b
k:
	d = 2
	goto b
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if J == 0 {
		s = l
		goto g
	}
	d = l
	goto b
s:
	l = 16
	goto h
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if O != 0 {
		goto c
	}
	goto e
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if N == 0 {
		goto e
	}
	goto c
f:
	w = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	x = Fn4703(m, j, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j == Y {
		b = x
		goto a
	}
	Fn2365(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	b = Z
	goto a
r:
	v = -1
	W = Fn2005(m, i, q, 67)
	a = m.M
	if v < W {
		j = i
		goto f
	}
	Fn2365(m, i)
	a = m.M
	b = v
	goto a
}
func Fn2017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, l, D, E, u, n, v, F, G, h, H, I, J, K, L int32
	var c, b, N, o, ak, al, am, e, an, O, P, w, g, p, Q, x int32
	var ao, ap, d, y, R, S, T, U, z, V, aq, W, ar, as, at, X int32
	var Y, A, au, av, B, i, r, Z, aa, q, s, ab, ac, aw, j, C int32
	var k, ad, ae, af, ag, ah, ai int32
	var aj int64
	_, _, _ = ap, as, av
	t = 0
	f = Fn3052(m, 16797969)
	a = m.M
	if f == t {
		c = t
		goto a
	}
	l = Fn3052(m, 16798058)
	a = m.M
	if l != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		c = t
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	u = 0
	if E == u {
		L = u
		goto j
	}
	c = u
a:
	if c == 0 {
		return 0
	}
	b = Fn2362(m, 16)
	a = m.M
	if b == 0 {
		goto q
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	N = 0
	o = Fn12685(m, l0)
	a = m.M
	if uint32(o) < 2147483631 {
		goto r
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, al, 16900434)
	a = m.M
	g = ak
c:
	if g == 0 {
		i = N
		goto d
	}
	p = Fn862(m, c, g)
	a = m.M
	if p == 0 {
		i = N
		goto d
	}
	Q = Fn2166(m, p, 16891345)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto s
	}
	q = p
b:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn2365(m, aw)
	a = m.M
	Fn2365(m, b)
	a = m.M
	j = g
	C = 0
	k = q
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	if j == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	return C
j:
	Fn2144(m, f)
	a = m.M
	c = L
	goto a
p:
	n = Fn4396(m, f)
	a = m.M
	if n != 0 {
		goto t
	}
	h = 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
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
	L = h
	goto j
t:
	v = Fn2167(m, n, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		h = v
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		h = v
		goto h
	}
	Fn2144(m, n)
	a = m.M
	h = v
	goto h
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 0 {
		q = i
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		q = i
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		q = i
		goto b
	}
	Fn2144(m, r)
	a = m.M
	q = i
	goto b
n:
	i = p
	goto d
q:
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn1132(m, au)
	a = m.M
	B = 0
	j = B
	C = B
	k = B
	goto k
r:
	switch o {
	case 0:
		w = 20268832
		goto i
	case 1:
		goto u
	default:
	}
	e = Fn2372(m, o+17)
	a = m.M
	if e != 0 {
		goto v
	}
	an = Fn4137(m)
	a = m.M
	g = an
	goto c
i:
	g = w
	goto c
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = am*24 + 20268852
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = O + 1
w:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = o
	P = o + 1
	if P == 0 {
		w = e
		goto i
	}
	base.MemoryCopy(m, e+16, l0, P)
	w = e
	goto i
s:
	x = Fn2362(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	if x == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		ap = Fn1132(m, ao)
		a = m.M
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	d = Fn4220(m, 20195516)
	a = m.M
	if d != 0 {
		goto x
	}
	A = 0
y:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = A
	if A == 0 {
		goto n
	}
	j = g
	C = b
	k = p
	goto k
x:
	y = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	V = d + -4
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aq&3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = y
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	W = R + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = z
	as = Fn518(m, d+16, y, x, l1, 0, 284)
	a = m.M
	at = Fn1996(m, d, y)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	A = at
	goto y
}
func Fn2037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, i, r, s, t, u, v, w, c, l, j, x, y, R, k int32
	var f, z, S, n, A, B, T, U, V, W, C, X, Y, Z, h, D int32
	var E, g, aa, F, o, ab, ac, ad, ae, af, p, G, H, ag, I, ah int32
	var J, ai, K, aj, L, ak, al, am, an, ao, q, N, O, ap, d, P int32
	var aq, ar, as, e int32
	_, _, _, _ = Z, ad, am, as
	Q = m.G0
	b = Q - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if r < i {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < 1 {
		e = s
		goto a
	}
	t = l0 + 28
	u = l0 + 32
	v = l0 + 36
	w = 0
	c = w
	l = s
	j = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1+16+c)))
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	R = m.G0
	k = R - 16
	m.G0 = k
	f = Fn507(m, x)
	a = m.M
	if f != 0 {
		goto h
	}
	g = -1
d:
	m.G0 = k + 16
	if g == -1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	F = *(*int32)(unsafe.Add(a, uint32(aa+c)))
	o = g>>31&F + g
	if o < 0 {
		goto j
	}
	if o < F {
		goto k
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 1
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[50]))
	ad = Fn4103(m, ac, 16957047, b+32)
	a = m.M
	e = ab
a:
	m.G0 = b + 48
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = Fn4103(m, ar, 16923772, b)
	a = m.M
	e = aq
	goto a
b:
	if d != 0 {
		goto l
	}
	e = 0
	goto a
i:
	I = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if J == I {
		K = I
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = ai
m:
	if K == 0 {
		goto n
	}
	e = 0
	goto a
h:
	z = Fn1656(m, f)
	a = m.M
	if z != -1 {
		h = z
		goto e
	}
	S = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if A == S {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if B == 0 {
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = Fn4118(m, B, U)
	a = m.M
	if V == T {
		goto c
	}
	Fn4109(m, n)
	a = m.M
	if y != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if W&3 == 2 {
		goto p
	}
	C = 2147483647
q:
	h = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = h
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = h
		goto d
	}
	Fn2144(m, f)
	a = m.M
	g = h
	goto d
c:
	h = -1
	goto e
o:
	X = *(*int32)(unsafe.Add(a, uint32(x+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	Z = Fn4108(m, n, y, 16871016, k)
	a = m.M
	goto c
p:
	C = -2147483648
	goto q
k:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+c)))
	p = l + af*o
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if G == 0 {
		d = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+c)))
	if H < 0 {
		d = p
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ag + H
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(aj+c)))
	if !(0 < L) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 1
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[50]))
		am = Fn4103(m, al, 16957047, b+16)
		a = m.M
		e = ak
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+c)))
	q = l + ao*(L+-1)
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N == 0 {
		d = q
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+c)))
	if O < 0 {
		d = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ap + O
	goto b
l:
	P = j + 1
	if i != P {
		c = c + 4
		l = d
		j = P
		goto g
	}
	e = d
	goto a
}
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, p, Y, q, d, z, r, s, A, h, Z, c, aa, ab, ac, i int32
	var ad, B, C, D, E, ae, t, u, F, af, j, G, H, ag, I, k int32
	var J, K, v, ah, L, ai, N, f, g, O, aj, ak, al, am, l, an int32
	var ao, ap, aq, ar, w, P, as, b, x, at, au, Q, R, av, aw, y int32
	var ax, ay, S, T, az, aA, U, n, V, W, o, aB, aC, e int32
	X = m.G0
	p = X - 16
	m.G0 = p
	if l3 == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = Y + l2
e:
	d = 0
	z = Fn4244(m, l1, l2, d, l3, 20196784, d, 2, d, d, p+8)
	a = m.M
	if z == d {
		e = d
		goto a
	}
	r = z
	s = q
m:
	if s != 0 {
		goto n
	}
	f = 0
	g = 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O&1 != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+8))))
	if ak&1 == 0 {
		goto p
	}
o:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, am, 16798968)
	a = m.M
	e = al
a:
	m.G0 = p + 16
	return e
l:
	if l1 == 0 {
		q = l2
		goto e
	}
	if 3 <= uint32(l2) {
		q = l2
		goto e
	}
	r = l1
	s = l2
	goto m
n:
	A = 1
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != A {
		goto q
	}
	if h != 0 {
		f = h
		g = A
		goto b
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn507(m, Z)
	a = m.M
	if c == 0 {
		goto r
	}
	if c != 0 {
		goto s
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	I = -1
t:
	k = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if k != -1 {
		f = h
		g = k
		goto b
	}
r:
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if L == v {
		N = v
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ai
u:
	if N != 0 {
		e = v
		goto a
	}
	f = h
	g = -1
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ac, 16951298)
		a = m.M
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(i)) {
		ad = *(*int32)(unsafe.Add(a, uint32(c+12)))
		k = ad * (1 - i&3)
		goto g
	}
	B = 3
	C = int32(uint32(i) >> (uint(B) % 32))
	D = i & B
	E = C<<2 + c
	ae = *(*int32)(unsafe.Add(a, uint32(E+8)))
	t = ae
	u = E + 4
	F = C + -1
v:
	if 3 < uint32(t) {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	j = af | t<<30
	G = F + -1
	if 0 < G {
		t = j
		u = u + -4
		F = G
		goto v
	}
	if j < 0 {
		goto w
	}
	k = j * (1 - D)
	goto g
c:
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, ag, 16803312)
	a = m.M
	goto f
w:
	if uint32(D) < 2 {
		goto c
	}
	H = -2147483648
	if j == H {
		I = H
		goto t
	}
	goto c
p:
	if O&10 != 0 {
		l = l0 + 24
		an = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
		ao = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		ap = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		aq = Fn5199(m, ao, ap, f, g, 0)
		a = m.M
		ar = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = ar + -1
		e = aq
		goto a
	}
	w = 0
	P = l0 + 36
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	b = Fn743(m, as, w)
	a = m.M
	if b == 0 {
		e = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if x == 0 {
		Q = b
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if at == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+20)))
	R = au
y:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = Fn2004(m, R, l0+28, av, 67)
	a = m.M
	if aw <= -1 {
		U = w
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if y == 0 {
		S = b
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y+20)))
	T = ay
B:
	az = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aA = Fn5199(m, T, az, f, g, 0)
	a = m.M
	U = aA
z:
	if b == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	if aB != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))) = b
D:
	e = U
	goto a
i:
	R = Q
	goto y
x:
	Q = x + 16
	goto i
j:
	T = S
	goto B
A:
	S = y + 16
	goto j
k:
	goto D
C:
	Fn2365(m, b)
	a = m.M
	goto k
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, k, K, L, N, o, p, c, O, q, r, P, s, Q, t int32
	var u, R, v, w, x, S, e, y, z, A, h, i, f, T, U, l int32
	var V, B, W, C, g, j, D, E, F, n, G, H, I, d int32
	_ = R
	J = m.G0
	b = J - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20193232 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if K&536870912 != 0 {
		goto b
	}
	L = Fn2627(m, k, 20193232)
	a = m.M
	if L != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
e:
	m.G0 = b + 16
	if f < 1 {
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U != 20187136 {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 20225472 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o != -1 {
		x = o
		goto f
	}
i:
	p = Fn2165(m, l1)
	a = m.M
	if p != -1 {
		x = p
		goto f
	}
	c = Fn4125(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if O == q {
		goto j
	}
	Fn4105(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
	goto e
f:
	S = Fn1781(m, l0, l1, x, b+12)
	a = m.M
	if S != -3 {
		goto k
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	f = i
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20193232 {
		goto l
	}
	t = 17036955
	u = q
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	R = Fn4103(m, u, t, b)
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
	goto c
l:
	P = Fn2627(m, r, 20193232)
	a = m.M
	if P != 0 {
		goto n
	}
	s = 17036996
o:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	t = s
	u = Q
	goto m
n:
	s = 17036955
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		y = 0
		h = y
		i = y
		goto d
	}
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		h = e
		i = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	h = e
	i = z
	goto d
h:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l+836)))
	if B != 0 {
		goto p
	}
	C = 0
q:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == 0 {
		goto r
	}
	j = 0
	if g == j {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		d = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		d = j
		goto a
	}
	Fn2144(m, g)
	a = m.M
	return 0
p:
	W = Fn2466(m, B, V)
	a = m.M
	C = W
	goto q
r:
	F = Fn1550(m, l, g, l1, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if F != 0 {
		goto s
	}
	I = -1
t:
	d = I
	goto a
s:
	I = 1
	goto t
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var N, b, O, P, k, g, r, l, Q, n, s, c, t, u, e, v int32
	var h, w, d, i, x, R, o, S, T, U, V, W, X, Y, Z, y int32
	var aa, z, A, B, j, C, D, p, f, E, F, q, G, H int32
	var I, J, K, L int64
	_ = Z
	N = m.G0
	b = N - 32
	m.G0 = b
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l6))) = I
	if uint32(l3+-4194305) < 4290772992 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if O == 1 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	k = P << 15
	if uint32(l0+k) <= uint32(l2) {
		goto a
	}
	g = l2 - l0
	if l1 != 0 {
		goto d
	}
	r = g
e:
	l = r & -32768
	Q = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	n = Q << 15
	if uint32(n) < uint32(l) {
		goto f
	}
	s = n
g:
	if uint32(g) < uint32(n) {
		goto h
	}
	c = s
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l0 + c
	if l1 != 0 {
		goto j
	}
	t = l3 + 32767
k:
	u = (g + t) & -32768
	if uint32(u) < uint32(k) {
		goto l
	}
	e = k
m:
	v = e - c
	if uint32(e) < uint32(v) {
		goto n
	}
	h = v
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	if uint32(e) <= uint32(c) {
		goto a
	}
	w = 15
	d = int32(uint32(h) >> (uint(w) % 32))
	i = int32(uint32(c) >> (uint(w) % 32))
	if uint32(d+i) < 129 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = h
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	x = 16
	*(*int32)(unsafe.Add(a, uint32(b+x))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	R = m.G0
	o = R - x
	m.G0 = o
	S = *(*int32)(unsafe.Add(a, _consts[53]))
	if S != 0 {
		goto q
	}
	Fn2216(m, 20205384)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	if U != 0 {
		goto r
	}
	Fn2216(m, 20205344)
	a = m.M
r:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[56]))
	if W == V {
		goto c
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[57]))
	if Y < X {
		goto b
	}
	Z = 0
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = y + 1
	aa = *(*int32)(unsafe.Add(a, _consts[57]))
	if aa < y {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	Fn2217(m, 17052964, 17053646, b)
	a = m.M
c:
	m.G0 = o + 16
p:
	if d == 0 {
		goto s
	}
	if d != 128 {
		goto t
	}
	J = -1
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l6))) = J
a:
	m.G0 = b + 32
	return
d:
	r = g + 32767
	goto e
f:
	s = l
	goto g
h:
	c = l
	goto i
j:
	t = l3
	goto k
l:
	e = u
	goto m
n:
	h = 0
	goto o
t:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l6))) = L
	z = l6 + int32(uint32(c)>>20)<<2
	A = -1
	B = 32 - i&31
	if uint32(d) < uint32(B) {
		goto u
	}
	j = B
v:
	if 31 < uint32(j) {
		goto w
	}
	C = int32(int64(A<<(uint(j)%32))^int64(int32(-1))) << (uint(i) % 32)
x:
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	D = d - j
	if D == 0 {
		goto a
	}
	p = z + 4
	f = D
y:
	E = -1
	F = 32
	if uint32(f) < uint32(F) {
		goto z
	}
	q = F
A:
	if 31 < uint32(f) {
		goto B
	}
	G = int32(int64(E<<(uint(q)%32)) ^ int64(int32(-1)))
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	H = f - q
	if H != 0 {
		p = p + 4
		f = H
		goto y
	}
	goto a
s:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l6))) = K
	goto a
u:
	j = d
	goto v
w:
	C = A
	goto x
z:
	q = f
	goto A
B:
	G = E
	goto C
}
func Fn2426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, g, J, K, L, N, o, p, q, h, O, r, P, d, Q, e int32
	var R, f, s, t, u, i, v, S, c, w, T, x, y, z, U, A int32
	var V, W, X, Y, Z, j, B, C, D, k, l, E, F, n, G, H int32
	var b int32
	_, _ = N, Z
	I = m.G0
	g = I - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J == 20189268 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = Fn4103(m, L, 16973200, g)
	a = m.M
	b = K
a:
	m.G0 = g + 16
	return b
f:
	o = 20252432
	p = 0
	q = Fn2162(m, l1, o, p)
	a = m.M
	if !(p <= q) {
		b = 0
		goto a
	}
	if q != 0 {
		d = o
		goto b
	}
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = Fn2162(m, O, l1, h)
	a = m.M
	if r < h {
		b = h
		goto a
	}
	if r == 0 {
		d = l1
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = P
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn532(m, d, Q)
	a = m.M
	if e == 0 {
		b = 0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn531(m, R, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	if f == 0 {
		b = 0
		goto a
	}
	u = 16
	i = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	S = m.G0
	c = S - u
	m.G0 = c
	w = Fn524(m, v, d, 4)
	a = m.M
	if w != 20199428 {
		j = w
		goto g
	}
	T = 0
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, 20199428)
	a = m.M
d:
	z = 4
	U = *(*int32)(unsafe.Add(a, uint32(d+z)))
	A = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+A)))
	W = *(*int32)(unsafe.Add(a, uint32(v+z)))
	X = *(*int32)(unsafe.Add(a, uint32(W+A)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = Fn4103(m, Y, 17045799, c)
	a = m.M
	j = T
g:
	m.G0 = c + 16
	if j != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 1073741823 {
		goto i
	}
	b = 0
	goto a
h:
	D = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	n = 20198636
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		b = n
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		b = n
		goto a
	}
	Fn2144(m, k)
	a = m.M
	b = n
	goto a
i:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		b = 0
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = 0
	goto a
}
func Fn2441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, ae, v, w, g, x, h, i, y, z, A, j, B, af, C int32
	var k, l, n, ag, ah, D, ai, E, aj, ak, al, F, c, am, G, an int32
	var ao, H, e, I, J, ap, K, o, L, N, aq, O, f, P, Q, p int32
	var R, S, q, T, U, V, W, r, X, s, Y, Z, aa, t, ab, ac int32
	var u, ar, d int32
	_ = ap
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 20225472 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if v != -1 {
		u = v
		goto b
	}
g:
	w = Fn2165(m, l1)
	a = m.M
	if w != -1 {
		u = w
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20213584 {
		goto h
	}
	x = 20213584
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto i
	}
	i = g
j:
	if i != x {
		goto k
	}
	l = 1
f:
	if l == 0 {
		goto l
	}
h:
	n = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if D == n {
		E = n
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ai
m:
	aj = Fn4118(m, E, ag)
	a = m.M
	if aj != 0 {
		goto n
	}
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	F = al + 88
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if am == G {
		goto o
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ao + 88
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if e == an {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	ar = Fn2442(m, l0, l1, u, b+12)
	a = m.M
	d = ar
	goto a
n:
	N = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aq + 88
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if f == N {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	S = p + R<<3
	if uint32(S) < uint32(p) {
		r = n
		goto p
	}
	q = p
	T = 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(q+4)))
	V = (U^U<<16^89869747)*-650169129 ^ T
	W = q + 8
	if uint32(W) <= uint32(S) {
		q = W
		T = V
		goto q
	}
	r = V
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if (X+R)&1 != 0 {
		goto r
	}
	s = r ^ -444359339
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if (X-Y)&1 != 0 {
		goto t
	}
	Z = s
u:
	aa = 1927868237
	t = Z ^ (Y*aa + aa)
	ab = (int32(uint32(t)>>11)^int32(uint32(t)>>25)^t)*69069 + 907133923
	if ab == -1 {
		goto v
	}
	ac = ab
w:
	u = ac
	goto b
e:
	l = k
	goto f
i:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if A < 1 {
		k = z
		goto e
	}
	j = h + 16
	B = A
x:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af == x {
		goto y
	}
	C = B + -1
	if C == 0 {
		k = z
		goto e
	}
	j = j + 4
	B = C
	goto x
z:
	k = 0
	goto e
k:
	y = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if y != 0 {
		i = y
		goto j
	}
	goto z
y:
	l = 1
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ap = Fn4103(m, G, 17037031, b)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = -1
		goto a
	}
	o = -1
	L = K + o
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		d = o
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = o
	goto a
r:
	s = r
	goto s
t:
	Z = s ^ 1827548628
	goto u
v:
	ac = 590923713
	goto w
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, h, z, al, am, an, ao, o, p, A, ap, f, i, q, B, C int32
	var D, E, aq, ar, F, G, as, at, H, r, s, au, d, av, I, j int32
	var aw, ax, b, J, t, ay, K, az, aA, aB, L, aC, aD, aE, k, N int32
	var O, P, Q, R, S, T, u, U, aF, V, aG, l, v, W, X, Y int32
	var Z, aH, aI, aa, ab, aJ, aK, ac, w, x, aL, e, aM, ad, n, aN int32
	var aO, c, aP, ae, af, ag, ah, y, ai, aQ, aj, aR, g int32
	_ = ao
	if l3 == 0 {
		goto g
	}
	ak = m.G0
	h = ak - 16
	m.G0 = h
	z = 1
	if l3 == 0 {
		o = z
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if al == 0 {
		o = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16797689
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = Fn4103(m, an, 16806973, h)
	a = m.M
	o = am
d:
	m.G0 = h + 16
	if o == 0 {
		return 0
	}
g:
	p = l2 & 2147483647
	if uint32(p) < 2 {
		goto h
	}
	A = 0
	ap = Fn4245(m, 16797689, p, A, 1)
	a = m.M
	if ap != 0 {
		goto e
	}
	g = A
a:
	return g
i:
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	W = 1
	X = int32(uint32(v)>>14)&W + base.B2i32(v&24 != l)
	Y = 3
	Z = X << (uint(Y) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = (aH + aI*W + Y) & -4
	if v&4 == l {
		w = aa
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = aJ + aK
	w = aa + ac<<2 + (ac+3)&-4 + 4
j:
	x = Fn2372(m, w+Z)
	a = m.M
	if x != 0 {
		goto k
	}
	aL = Fn4137(m)
	a = m.M
	c = aL
l:
	if c == 0 {
		g = l
		goto a
	}
	aP = 0
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	y = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	ai = c + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aQ&3
	*(*int32)(unsafe.Add(a, uint32(c+96))) = aP
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	aj = ae + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	g = c
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	B = 1
	C = int32(uint32(q)>>14)&B + base.B2i32(q&24 != i)
	D = 3
	E = C << (uint(D) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = (aq + ar*B + D) & -4
	if q&4 == i {
		r = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	as = *(*int32)(unsafe.Add(a, uint32(G+16)))
	at = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = as + at
	r = F + H<<2 + (H+3)&-4 + 4
m:
	s = Fn2372(m, r+E)
	a = m.M
	if s != 0 {
		goto n
	}
	au = Fn4137(m)
	a = m.M
	b = au
o:
	if b == 0 {
		g = i
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = J
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if f == J {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t == 20213584 {
		goto b
	}
	if t == 20214160 {
		goto b
	}
	ay = Fn2627(m, t, 20213584)
	a = m.M
	if ay != 0 {
		goto b
	}
	K = f + 4
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = Fn2627(m, az, 20214160)
	a = m.M
	if aA == 0 {
		goto p
	}
b:
	aB = Fn2476(m, b, f)
	a = m.M
	k = aB
c:
	if k == 0 {
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		g = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = N
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
h:
	if p == 0 {
		goto i
	}
	goto e
n:
	if C == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
q:
	d = s + E
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if av&64 == 0 {
		goto r
	}
	Fn4218(m, d)
	a = m.M
r:
	I = r + -8
	if I == 0 {
		goto s
	}
	base.MemoryFill(m, d+8, int32(0), I)
s:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aw != 0 {
		goto t
	}
	if 1073741823 < j {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
u:
	Fn2197(m, d)
	a = m.M
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if ax&4 == 0 {
		goto w
	}
	Fn1893(m, d, l0)
	a = m.M
w:
	b = d
	goto o
t:
	if 1073741823 < j {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
x:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	goto v
f:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = b + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	U = b + -4
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aF&3
	V = Q + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	return b
p:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 20190240 {
		aC = Fn2477(m, b, f)
		a = m.M
		k = aC
		goto c
	}
	if L == 20193232 {
		aD = Fn2477(m, b, f)
		a = m.M
		k = aD
		goto c
	}
	aE = Fn2478(m, b, f)
	a = m.M
	k = aE
	goto c
k:
	if X == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
y:
	e = x + Z
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aM&64 == 0 {
		goto z
	}
	Fn4218(m, e)
	a = m.M
z:
	ad = w + -8
	if ad == 0 {
		goto A
	}
	base.MemoryFill(m, e+8, int32(0), ad)
A:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aN != 0 {
		goto B
	}
	if 1073741823 < n {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
C:
	Fn2197(m, e)
	a = m.M
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aO&4 == 0 {
		goto E
	}
	Fn1893(m, e, l0)
	a = m.M
E:
	c = e
	goto l
B:
	if 1073741823 < n {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
F:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	goto D
}
func Fn2497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, I, k, d, l, n, o, f, p, J, g, e, b, q, r, s int32
	var t, h, u, i, K, v, w, x, y, z, A, L, B, C, D, E int32
	var F, G, H, c int32
	j = 0
	I = m.G0
	k = 16
	d = I - k
	m.G0 = d
	l = l1 + k
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < j {
		c = j
		goto a
	}
	o = l0 + 12
	f = 0
	p = n
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	g = f
	e = J + f<<3
g:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto h
	}
	if b != 20214372 {
		goto i
	}
h:
	q = g + 1
	if q <= p {
		g = q
		e = e + 8
		goto g
	}
	c = 0
a:
	m.G0 = d + 16
	return c
j:
	c = 0
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
k:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	t = Fn2442(m, l0, b, s, d+12)
	a = m.M
	if t < 0 {
		goto l
	}
	if t == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	*(*int32)(unsafe.Add(a, uint32(h+4))) = u
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 20214372
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + u
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	G = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if G <= H {
		f = G
		p = H
		goto f
	}
	goto j
c:
	c = -1
	goto a
e:
	Fn2144(m, b)
	a = m.M
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
n:
	L = Fn2436(m, l0, b, s)
	a = m.M
	if L == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto c
	}
	C = -1
	D = B + C
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = C
		goto a
	}
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = -1
	z = x + y
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto e
	}
	c = y
	goto a
}
func Fn2499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, aS, b, T, U, V, W, q, aT, aU, c, r, s, aV, X, aW int32
	var Y, aX, Z, aa, ab, aY, g, l, t, aZ, ac, a0, n, u, ad, ae int32
	var af, h, v, ag, ah, a1, w, x, y, z, a2, ai, e, aj, ak, A int32
	var al, a3, am, a4, an, B, ao, C, a5, ap, aq, D, ar, as, at, a6 int32
	var E, au, a7, F, av, aw, ax, ay, G, az, aA, aB, aC, aD, aE, H int32
	var a8, a9, d, I, J, ba, aF, bb, aG, bc, aH, aI, aJ, bd, i, o int32
	var K, be, aK, bf, p, L, aL, aM, aN, j, N, aO, aP, bg, O, P int32
	var Q, R, bh, aQ, f, aR, k int32
	S = 0
	aS = m.G0
	b = aS - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = b + 24
	U = b + 20
	V = b + 16
	W = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 20193232 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if aT&536870912 != 0 {
		goto d
	}
	aU = Fn2627(m, q, 20193232)
	a = m.M
	if aU != 0 {
		goto d
	}
	aj = 0
l:
	if aj == 0 {
		k = S
		goto c
	}
	ak = l0 + 12
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < al {
		am = A
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = al + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = a3
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = Fn2442(m, l0, am, a4, b+28)
	a = m.M
	if an < 0 {
		goto o
	}
	if an == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ao
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 20214372
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + ao
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, C)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto h
	}
	Fn2144(m, G)
	a = m.M
h:
	aB = b + 24
	aC = b + 20
	aD = b + 16
	aE = b + 12
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 20193232 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if a8&536870912 != 0 {
		goto f
	}
	a9 = Fn2627(m, H, 20193232)
	a = m.M
	if a9 != 0 {
		goto f
	}
	aR = 0
q:
	if aR != 0 {
		goto m
	}
	k = 0
c:
	m.G0 = b + 32
	return k
d:
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	r = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if r == 0 {
		goto r
	}
	s = 0
	if c < s {
		e = s
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV <= c {
		e = s
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+5))))
	Y = r + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Z = 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aX<<(uint(Z)%32)+c))))
	ab = *(*int32)(unsafe.Add(a, uint32(int32(int64(X)+int64(int32(1)<<(uint(aW)%32)))+aa<<3+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y+aa<<(uint(Z)%32))))
	w = ab + 12
	x = c
	y = aY
	z = ab
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
	if U == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = z
s:
	if V == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = y
t:
	ai = 1
	if W == 0 {
		e = ai
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a2
	e = ai
a:
	aj = e
	goto l
r:
	g = 0
	if c < g {
		e = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	t = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if t <= c {
		e = g
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	ac = int32(int64(l)+int64(int32(1)<<(uint(aZ)%32))) + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if a0 == 0 {
		goto u
	}
	n = ac + c<<3
	u = c
v:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad != 0 {
		goto w
	}
	ae = u + 1
	if t != ae {
		n = n + 8
		u = ae
		goto v
	}
	e = g
	goto a
u:
	h = ac + c*12
	v = c
x:
	ag = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ag != 0 {
		goto y
	}
	ah = v + 1
	if t != ah {
		h = h + 12
		v = ah
		goto x
	}
	e = g
	goto a
w:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	w = af + 12
	x = u
	y = ad
	z = af
	goto i
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	w = h
	x = v
	y = ag
	z = a1
	goto i
g:
	k = -1
	goto c
j:
	Fn2144(m, ay)
	a = m.M
	goto g
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
z:
	a7 = Fn2436(m, l0, E, a6)
	a = m.M
	if a7 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto g
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	if ax != 0 {
		k = aw
		goto c
	}
	ay = F
	goto j
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ar {
		goto g
	}
	as = -1
	at = ar + as
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	if at == 0 {
		ay = D
		goto j
	}
	k = as
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if I == 0 {
		goto A
	}
	J = 0
	if d < J {
		f = J
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ba <= d {
		f = J
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aF+5))))
	aG = I + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bc<<(uint(aH)%32)+d))))
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(int64(aF)+int64(int32(1)<<(uint(bb)%32)))+aI<<3+20)))
	bd = *(*int32)(unsafe.Add(a, uint32(aG+aI<<(uint(aH)%32))))
	O = aJ + 12
	P = d
	Q = bd
	R = aJ
k:
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = P + 1
	if aC == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = R
B:
	if aD == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = Q
C:
	aQ = 1
	if aE == 0 {
		f = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh
	f = aQ
b:
	aR = f
	goto q
A:
	i = 0
	if d < i {
		f = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	K = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if K <= d {
		f = i
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	aK = int32(int64(o)+int64(int32(1)<<(uint(be)%32))) + 20
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	if bf == 0 {
		goto D
	}
	p = aK + d<<3
	L = d
E:
	aL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if aL != 0 {
		goto F
	}
	aM = L + 1
	if K != aM {
		p = p + 8
		L = aM
		goto E
	}
	f = i
	goto b
D:
	j = aK + d*12
	N = d
G:
	aO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aO != 0 {
		goto H
	}
	aP = N + 1
	if K != aP {
		j = j + 12
		N = aP
		goto G
	}
	f = i
	goto b
F:
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aN + 12
	P = L
	Q = aL
	R = aN
	goto k
H:
	bg = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = j
	P = N
	Q = aO
	R = bg
	goto k
}
func Fn2576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, q, c, J, K, L, N, O, g, h, P, Q, R, k, S int32
	var T, r, s, d, t, u, l, U, v, n, b, w, e, i, x, o int32
	var j, y, f, V, W, z, A, B, C, D, p, E, X, F, Y, G int32
	_, _ = H, L
	if l1 == 0 {
		return 20309452
	}
	if !(-1 < l1) {
		H = 0
		I = m.G0
		q = 16
		c = I - q
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16960884
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		L = Fn4108(m, J, K, 16879944, c)
		a = m.M
		m.G0 = c + q
		return 0
	}
	if 20 < uint32(l1) {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	g = O + l1<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if h == N {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = Q + -1
	Fn2197(m, h)
	a = m.M
	n = h
f:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	b = n
g:
	w = 0
	e = w
	i = l1 + -1
	x = w
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if o&1 == 0 {
		f = o
		goto c
	}
	j = o & -2
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		f = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	f = j
c:
	if x&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+e+16))) = f
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+84)))
	z = W & 16384
	if i == 0 {
		goto j
	}
	G = int32(uint32(z) >> 14)
k:
	e = e + 4
	i = i + -1
	x = G
	goto h
l:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, U)
	a = m.M
	if v != 0 {
		b = v
		goto g
	}
	return 0
b:
	R = 20216096
	if -1 < l1 {
		goto m
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	l = 0
n:
	if l != 0 {
		n = l
		goto f
	}
	return 0
e:
	if 536870907 < uint32(l1) {
		goto l
	}
	goto b
m:
	k = 0
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	r = 3
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	d = Fn4221(m, (S+T*l1+r)&-4, (int32(uint32(s)>>14)&1+base.B2i32(s&24 != k))<<(uint(r)%32))
	a = m.M
	if d == k {
		u = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = R
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = t + 1
p:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	u = d
o:
	l = u
	goto n
d:
	return b
a:
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	E = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+e+16))) = f
	if i == 0 {
		goto a
	}
	G = 1
	goto k
j:
	if z == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, h, e, P, Q, R, j, v, S, T, w, U, o, V, W, p int32
	var x, k, y, z, i, A, B, f, g, X, d, l, Y, q, C, Z int32
	var aa, ab, D, E, r, F, ac, ad, b, n, s, t, G, H, u, I int32
	var ae, J, K, af, L, N, c int32
	_, _, _, _ = Z, aa, ac, ad
	O = m.G0
	h = O - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 != 20217284 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch P + -1 {
	case 0:
		goto h
	default:
	case 2:
		goto f
	}
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, T, 16807104)
	a = m.M
	c = S
a:
	m.G0 = h + 16
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if w != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	o = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = m.G0
	p = W - 16
	m.G0 = p
	x = e + 88
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	if k == o {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	i = Fn3064(m, 16845673, h)
	a = m.M
	if i == 0 {
		goto e
	}
	Fn4107(m, e, V, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	m.G0 = p + 16
	c = o
	goto a
h:
	if l2 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Q != 0 {
		goto i
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = *(*int32)(unsafe.Add(a, uint32(R+4)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto a
j:
	f = 0
	g = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	X = m.G0
	d = X - 64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if g != 0 {
		goto l
	}
	if l == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if Y != 0 {
		b = 0
		goto b
	}
m:
	q = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	Z = Fn4108(m, e, C, 16878702, d+16)
	a = m.M
	b = q
b:
	m.G0 = d + 64
	if b == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == l0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if s != 0 {
		goto o
	}
	t = n
p:
	if t == l0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(t+128)))
	if G != 0 {
		t = G
		goto p
	}
	if l0 == 20217688 {
		goto c
	}
	c = b
	goto a
l:
	if l == 0 {
		b = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ab == 0 {
		b = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0
	ac = Fn4133(m, e, F, 16797469, d+48)
	a = m.M
	b = r
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aa = Fn4108(m, e, C, 16878656, d)
	a = m.M
	b = q
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	ad = Fn4133(m, e, F, 16797426, d+32)
	a = m.M
	b = r
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(n+148)))
	if K != 0 {
		goto r
	}
	c = b
	goto a
o:
	H = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if !(1 <= H) {
		c = b
		goto a
	}
	u = s + 16
	I = H
s:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if ae == l0 {
		goto c
	}
	J = I + -1
	if J != 0 {
		u = u + 4
		I = J
		goto s
	}
	c = b
	goto a
r:
	af = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, l2)
	a = m.M
	if !(af <= -1) {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		c = f
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		c = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, g, r, T, s, k, U, V int32
	var t, W, u, X, Y, Z, aa, c, ab, h, ac, i, ad, v, j, ae int32
	var l, e, w, x, y, z, n, A, B, C, o, D, E, af, f, F int32
	var ag, ah, p, G, q, H, I, J, d int32
	_, _, _ = O, S, aa
	K = m.G0
	b = K - 64
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16966629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = Fn4103(m, N, 17046949, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 64
	return d
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if P&1 != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16966629
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
		R = *(*int32)(unsafe.Add(a, _consts[5]))
		S = Fn4103(m, R, 17047038, b+48)
		a = m.M
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 16966629
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = -1
	r = b + 32
	T = m.G0
	s = 16
	k = T - s
	m.G0 = k
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	V = Fn5018(m, U, 16965161, 16984598, r)
	a = m.M
	m.G0 = k + s
	if V < 0 {
		d = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if W&16 == 0 {
		u = 12
		X = *(*int32)(unsafe.Add(a, uint32(t+u)))
		Y = *(*int32)(unsafe.Add(a, uint32(l0+u)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
		Z = *(*int32)(unsafe.Add(a, _consts[5]))
		aa = Fn4103(m, Z, 17046296, b+16)
		a = m.M
		d = g
		goto a
	}
	c = Fn3114(m, l1, b+60)
	a = m.M
	if c == 0 {
		d = g
		goto a
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 0 {
		goto e
	}
	F = c - c
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != ag {
		ah = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, ah, 16810799)
		a = m.M
		d = g
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c
	G = l0 + 432
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
g:
	*(*int32)(unsafe.Add(a, uint32(G))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		d = p
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	if J != 0 {
		d = p
		goto a
	}
	Fn2144(m, q)
	a = m.M
	d = p
	goto a
c:
	F = f - c
	goto f
b:
	w = e + -5
	x = e + -4
h:
	y = 4
	z = w + y
	n = x + y
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = n
		goto h
	}
	C = z
	o = n
i:
	D = 1
	E = C + D
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if af != 0 {
		C = E
		o = o + D
		goto i
	}
	f = E
	goto c
e:
	h = c + 1
	if h&3 == 0 {
		e = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ac == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		f = i
		goto c
	}
	v = 3
	j = c + v
	if j&v == 0 {
		e = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ae == 0 {
		f = j
		goto c
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
	goto b
}
func Fn2774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, g, A, h, B, o, C, c, d, aa, ab, k, D, s, ac int32
	var ad, ae, af, ag, i, ah, ai, aj, ak, t, E, F, G, H, p, I int32
	var e, f, al, am, l, J, u, an, ao, ap, aq, ar, j, as, at, au int32
	var av, v, K, L, N, aw, n, ax, O, q, ay, P, Q, w, r, az int32
	var x, R, y, S, aA, T, z, U, V, W, X, aB, aC, aD, Y, aE int32
	_, _ = af, aq
	Z = m.G0
	b = Z - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20217284 {
		goto p
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	h = 20294716
	B = 12
	o = b + B
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(g+192)))
	d = C + (c^2536839)&4095*B
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if aa != c {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if ab != h {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if k != 0 {
		goto q
	}
	s = 1
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = s
j:
	H = 20217284
	p = b + 8
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	f = I + (e^2536839)&4095*12
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if al != e {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	if am != h {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	if l != 0 {
		goto r
	}
	u = 1
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&1 != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	O = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto n
	}
	Fn2144(m, n)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q&1 != 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	P = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	if 1 < uint32(n^aw) {
		goto a
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < 1 {
		goto d
	}
	w = 0
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1+16+w<<2)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(r+206))))
	if 29999 < uint32(az) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if x == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if R < 1 {
		goto a
	}
	y = x + 16
	S = R
u:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA == r {
		goto e
	}
	T = S + -1
	if T == 0 {
		goto a
	}
	y = y + 4
	S = T
	goto u
d:
	m.G0 = b + 16
	return
a:
	W = l0 + 192
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 0 {
		goto v
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aC+X&4095<<2)+uint32(_consts[67]))) = aB
v:
	aD = 30000
	*(*uint16)(unsafe.Add(a, uint32(l0+206))) = uint16(aD)
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = Y
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == Y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = 0
	goto d
h:
	if c != 0 {
		i = c
		goto f
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+206))))
	if 999 < uint32(ac) {
		i = c
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	if ad != 20225472 {
		i = c
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[69]))
	if 100 < ae {
		i = c
		goto f
	}
	af = Fn2617(m, C, g)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(g+192)))
	i = ag
f:
	ah = Fn2632(m, g, h, o)
	a = m.M
	if -1 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto j
q:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(D < 1073741824) {
		s = k | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	s = k
	goto i
w:
	if i == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[68]))
	if ai != 20225472 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[69]))
	if 100 < aj {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = ak & -2
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64]))) = h
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	if G != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
b:
	goto j
k:
	if e != 0 {
		j = e
		goto g
	}
	an = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	if 999 < uint32(an) {
		j = e
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[68]))
	if ao != 20225472 {
		j = e
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	if 100 < ap {
		j = e
		goto g
	}
	aq = Fn2617(m, I, H)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[66]))
	j = ar
g:
	as = Fn2632(m, H, h, p)
	a = m.M
	if -1 < as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto m
r:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(J < 1073741824) {
		u = l | 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	u = l
	goto l
y:
	if j == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	if at != 20225472 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if 100 < au {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = av & -2
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = h
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
c:
	goto m
e:
	V = w + 1
	if V != Q {
		w = V
		goto s
	}
	goto d
t:
	z = l0
A:
	if z == r {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if U != 0 {
		z = U
		goto A
	}
	if r != 20217688 {
		goto a
	}
	goto e
	goto e
}
func Fn2791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, U, c, V, q, W, r, s, t, e, u, X, Y, Z, b, j int32
	var v, w, x, y, k, z, aa, A, B, ab, ac, ad, C, D, f, ae int32
	var af, E, ag, F, l, G, ah, d, g, ai, aj, n, H, ak, o, I int32
	var J, h, al, am, an, K, p, L, N, O, P, ao, ap, Q, i, R int32
	var S int32
	var aq, ar, as, at, au int64
	T = 0
	U = m.G0
	c = U - 48
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	q = V + 88
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	t = *(*int32)(unsafe.Add(a, uint32(s+r)))
	if t != 20217908 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	d = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	g = Fn2720(m, 20280764, c+36, 2)
	a = m.M
	if g != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	n = 16
	H = c + n
	ak = m.G0
	o = ak - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = H
	Fn4120(m, 16858902, H, 0)
	a = m.M
	m.G0 = o + n
c:
	if t == 20217908 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	h = Fn873(m, 20297796, c+44, -2147483647, 0)
	a = m.M
	if h != 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = m.G0
	K = 16
	p = an - K
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	Fn4120(m, 16858780, c, 0)
	a = m.M
	m.G0 = p + K
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = ap + 88
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = W
	if i == ao {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	m.G0 = c + 48
	return
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Z, 16986526)
	a = m.M
	f = Y
f:
	if f == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
		E = c + 32
		ag = m.G0
		F = 16
		l = ag - F
		m.G0 = l
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
		Fn4120(m, 16858780, E, 0)
		a = m.M
		m.G0 = l + F
		goto a
	}
	G = f + 20
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah | 32
	d = f
	goto e
k:
	b = Fn4220(m, 20195516)
	a = m.M
	if b == 0 {
		f = 0
		goto f
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	z = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | aa&3
	A = b + 20
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	B = v + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = au
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ac
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	ad = Fn1996(m, b, j)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	f = ad
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
}
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, g, h, z, i, d, j, k, l, n, A, o, e, p, q int32
	var r, s, B, t, f, u, v, w, x, C, D, E, b int32
	_ = E
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	if g != z {
		A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
		if g != A {
			B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
			if g != B {
				*(*int32)(unsafe.Add(a, uint32(c))) = l1
				C = 0
				D = *(*int32)(unsafe.Add(a, _consts[5]))
				E = Fn4103(m, D, 16981076, c)
				a = m.M
				b = C
			} else {
				t = l1 + 20
				f = *(*int32)(unsafe.Add(a, uint32(t)))
				u = *(*int32)(unsafe.Add(a, uint32(l2)))
				if 1073741823 < u {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l2))) = u + 1
				}
				*(*int32)(unsafe.Add(a, uint32(t))) = l2
				if f == 0 {
				} else {
					v = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < v {
					} else {
						w = v + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = w
						if w != 0 {
						} else {
							Fn2144(m, f)
							a = m.M
						}
					}
				}
				x = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < x {
					b = l1
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
					b = l1
				}
			}
		} else {
			o = l1 + 20
			e = *(*int32)(unsafe.Add(a, uint32(o)))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
			}
			*(*int32)(unsafe.Add(a, uint32(o))) = l2
			if e == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = r
					if r != 0 {
					} else {
						Fn2144(m, e)
						a = m.M
					}
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < s {
				b = l1
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
				b = l1
			}
		}
	} else {
		i = l1 + 32
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
		}
		*(*int32)(unsafe.Add(a, uint32(i))) = l2
		if d == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = l
				if l != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < n {
			b = l1
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
			b = l1
		}
	}
	m.G0 = c + 16
	return b
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, q, r, g, ak, al, D, am, E, s, F, h, an, ao, G, ap int32
	var H, t, I, i, aq, ar, J, as, K, b, at, au, L, av, e, j int32
	var k, aw, ax, N, ay, O, u, v, l, az, aA, P, aB, Q, w, x int32
	var n, aC, aD, R, aE, S, c, o, T, aF, aG, U, aH, d, aI, aJ int32
	var V, W, y, aK, f, X, Y, Z, p, aa, ab, ac, ad, z, ae, af int32
	var A, B, ag, aL, ah, ai, aj int32
	var aM, aN int64
	if l4 != 931 {
		goto f
	}
	C = -1
	q = l3 + C
	switch l0 + C {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if q < 0 {
		goto a
	}
	t = l3<<2 + l1 + -4
	I = l3
i:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1114111 < uint32(i) {
		J = 0
		goto j
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[75]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<8|i&127<<1)+uint32(_consts[76]))))
	J = ar
j:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(J<<4)+uint32(_consts[77]))))
	if int32(uint32(as)>>12)&1 == 0 {
		b = i
		goto d
	}
	K = I + -1
	if K < 1 {
		goto a
	}
	t = t + -4
	I = K
	goto i
f:
	if 1114111 < uint32(l4) {
		V = 0
		goto k
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l4)>>6)&67108862)+uint32(_consts[75]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<8|l4&127<<1)+uint32(_consts[76]))))
	V = aJ
k:
	W = V << 4
	y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[78])))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[79]))))
	if aK&64 == 0 {
		goto l
	}
	f = y >> 24
	if f < 1 {
		goto e
	}
	X = f & 3
	Y = y & 65535 << 2
	if uint32(f) < 4 {
		ae = 0
		goto m
	}
	Z = 0
	p = Z
	aa = Z
n:
	ab = l5 + p
	ac = Y + 17144256 + p
	aM = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = aM
	ad = 8
	aN = *(*int64)(unsafe.Add(a, uint32(ac+ad)))
	*(*int64)(unsafe.Add(a, uint32(ab+ad))) = aN
	z = aa + 4
	if f&2147483644 != z {
		p = p + 16
		aa = z
		goto n
	}
	if X == 0 {
		goto e
	}
	ae = z
m:
	af = ae << 2
	A = af + Y + 17144256
	B = l5 + af
	ag = X
o:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	ah = 4
	ai = ag + -1
	if ai != 0 {
		A = A + ah
		B = B + ah
		ag = ai
		goto o
	}
e:
	aj = f
p:
	return aj
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	return 1
a:
	d = 963
	goto b
d:
	if 1114111 < uint32(b) {
		L = 0
		goto q
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>6)&67108862)+uint32(_consts[75]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<8|b&127<<1)+uint32(_consts[76]))))
	L = au
q:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(L<<4)+uint32(_consts[77]))))
	if int32(uint32(av)>>13)&1 == 0 {
		goto a
	}
	e = l3 + 1
	if l2 <= e {
		c = b
		o = e
		goto c
	}
	switch l0 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	w = l3<<2 + l1 + 4
	x = e
t:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1114111 < uint32(n) {
		R = 0
		goto u
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&67108862)+uint32(_consts[75]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<8|n&127<<1)+uint32(_consts[76]))))
	R = aD
u:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(R<<4)+uint32(_consts[77]))))
	if int32(uint32(aE)>>12)&1 == 0 {
		c = n
		o = x
		goto c
	}
	S = x + 1
	if l2 == S {
		d = 962
		goto b
	}
	w = w + 4
	x = S
	goto t
v:
	s = l3<<1 + l1 + -2
	F = l3
w:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if 1114111 < uint32(h) {
		G = 0
		goto x
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&67108862)+uint32(_consts[75]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<8|h&127<<1)+uint32(_consts[76]))))
	G = ao
x:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[77]))))
	if int32(uint32(ap)>>12)&1 == 0 {
		b = h
		goto d
	}
	H = F + -1
	if H < 1 {
		goto a
	}
	s = s + -2
	F = H
	goto w
y:
	r = l3
z:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+r))))
	if 1114111 < uint32(g) {
		D = 0
		goto A
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[75]))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<8|g&127<<1)+uint32(_consts[76]))))
	D = al
A:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[77]))))
	if int32(uint32(am)>>12)&1 == 0 {
		b = g
		goto d
	}
	E = r + -1
	if E < 1 {
		goto a
	}
	r = E
	goto z
g:
	if q < 0 {
		goto a
	}
	goto y
h:
	if q < 0 {
		goto a
	}
	goto v
c:
	T = 962
	if o == l2 {
		d = T
		goto b
	}
	if 1114111 < uint32(c) {
		U = 0
		goto B
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[75]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<8|c&127<<1)+uint32(_consts[76]))))
	U = aG
B:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[77]))))
	if int32(uint32(aH)>>13)&1 == 0 {
		d = T
		goto b
	}
	goto a
s:
	u = l3<<1 + l1 + 2
	v = e
C:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 1114111 < uint32(l) {
		P = 0
		goto D
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>6)&67108862)+uint32(_consts[75]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(az<<8|l&127<<1)+uint32(_consts[76]))))
	P = aA
D:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(P<<4)+uint32(_consts[77]))))
	if int32(uint32(aB)>>12)&1 == 0 {
		c = l
		o = v
		goto c
	}
	Q = v + 1
	if l2 != Q {
		u = u + 2
		v = Q
		goto C
	}
	d = 962
	goto b
r:
	j = e
E:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if 1114111 < uint32(k) {
		N = 0
		goto F
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>6)&67108862)+uint32(_consts[75]))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<8|k&127<<1)+uint32(_consts[76]))))
	N = ax
F:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(N<<4)+uint32(_consts[77]))))
	if int32(uint32(ay)>>12)&1 == 0 {
		c = k
		o = j
		goto c
	}
	O = j + 1
	if l2 != O {
		j = O
		goto E
	}
	d = 962
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = y + l4
	aj = 1
	goto p
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aa, j, A, ab, B, u, v, n, w, C, ac, D, o, ad, ae int32
	var af, e, ag, ah, ai, E, aj, c, ak, p, al, q, am, F, r, an int32
	var x, g, G, H, I, J, y, K, L, N, z, O, P, ao, k, Q int32
	var ap, aq, ar, s, as, h, R, S, at, au, T, av, i, b, l, aw int32
	var U, ax, V, W, f, X, Y, d int32
	var Z int64
	_, _ = aj, aw
	t = 0
	aa = m.G0
	j = aa - 16
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == t {
		B = t
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	B = ab
f:
	u = 0
	v = 1
	n = Fn4244(m, l1+16, A, l2, u, 20230240, v, v, v, u, j+4)
	a = m.M
	if n == u {
		d = t
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	C = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n+4)))
	D = Fn2163(m, ac)
	a = m.M
	if D < C {
		d = C
		goto a
	}
	if B+A == 2 {
		s = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 != 0 {
		goto g
	}
	af = m.G0
	e = af - 16
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	if o != 20198636 {
		goto h
	}
	E = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(e))) = 16865480
	aj = Fn4103(m, ag, 16847981, e)
	a = m.M
	m.G0 = e + 16
	d = 0
a:
	m.G0 = j + 16
	return d
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
g:
	c = Fn3114(m, o, j)
	a = m.M
	if c != 0 {
		goto k
	}
	d = 0
	goto a
h:
	ah = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	E = ai
	goto i
k:
	if c&3 == 0 {
		g = c
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 0 {
		goto l
	}
	Q = c - c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == ap {
		s = c
		goto e
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ar, 16867040)
	a = m.M
	d = aq
	goto a
c:
	Q = k - c
	goto m
b:
	G = g + -5
	H = g + -4
n:
	I = 4
	J = G + I
	y = H + I
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = y
		goto n
	}
	N = J
	z = y
o:
	O = 1
	P = N + O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ao != 0 {
		N = P
		z = z + O
		goto o
	}
	k = P
	goto c
l:
	p = c + 1
	if p&3 == 0 {
		g = p
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		k = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		k = q
		goto c
	}
	F = 3
	r = c + F
	if r&F == 0 {
		g = r
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		k = r
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		k = x
		goto c
	}
	g = x
	goto b
j:
	R = 16998288
	S = Fn12685(m, R)
	a = m.M
	if -1 < S {
		goto p
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, au, 16900328)
	a = m.M
	i = at
q:
	if i == 0 {
		d = 0
		goto a
	}
	b = Fn460(m)
	a = m.M
	if b != 0 {
		goto r
	}
	f = 0
d:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = f
	if f != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X <= 1073741823 {
		goto t
	}
	d = 0
	goto a
p:
	T = 0
	av = Fn3050(m, R, S, 1, T, T)
	a = m.M
	i = av
	goto q
r:
	l = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		Fn461(m, b)
		a = m.M
		aw = Fn4137(m)
		a = m.M
		f = 0
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = U
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	if s == U {
		goto u
	}
	ax = Fn12685(m, s)
	a = m.M
	V = Fn492(m, s, ax, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = V
	if V == 0 {
		Fn461(m, b)
		a = m.M
		f = 0
		goto d
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 42
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < W {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = W + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b+2724))) = w
	f = b
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f+2284))) = i
	if D == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = 1
w:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(h+20))) = Z
	*(*int64)(unsafe.Add(a, uint32(h+12))) = Z
	d = h
	goto a
t:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		d = 0
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = 0
	goto a
}
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, e, n, o, C, D, p, d, f, q, E, F, G, H, I int32
	var r, J, K, L, N, O, s, P, t, Q, R, u, g, h, v, w int32
	var x, i, y, S, z, j, k, A, T, U, V, W, X, Y, Z, aa int32
	var l, ab, ac, ad, b int32
	_, _ = aa, ad
	B = m.G0
	c = B - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if n&134217728 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 1 {
		l = o
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	D = Fn1648(m, C)
	a = m.M
	b = D
a:
	m.G0 = c + 32
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn4103(m, ac, 16944345, c)
	a = m.M
	b = ab
	goto a
e:
	if n&268435456 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if p != 1 {
		l = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if f == 0 {
		goto i
	}
	if d&64 != 0 {
		goto j
	}
	s = 28
k:
	t = l1 + s
l:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = Fn1648(m, Q)
	a = m.M
	b = R
	goto a
f:
	if e == 20152128 {
		goto m
	}
	u = 20152128
	g = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if g != 0 {
		goto n
	}
	h = e
o:
	if h != u {
		goto p
	}
	k = 1
d:
	if k == 0 {
		goto q
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A != 1 {
		l = A
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = Fn1648(m, U)
	a = m.M
	b = V
	goto a
h:
	if f == 0 {
		goto r
	}
	if d&64 != 0 {
		goto s
	}
	r = 28
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1+r))))
	K = Fn1648(m, J)
	a = m.M
	b = K
	goto a
g:
	if f == 0 {
		goto u
	}
	if d&64 != 0 {
		goto v
	}
	q = 28
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	F = Fn1648(m, E)
	a = m.M
	b = F
	goto a
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = Fn1648(m, H)
	a = m.M
	b = I
	goto a
v:
	q = 20
	goto w
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	O = Fn1648(m, N)
	a = m.M
	b = O
	goto a
s:
	r = 20
	goto t
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = P
	goto l
j:
	s = 20
	goto k
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = Fn4103(m, Z, 16944233, c+16)
	a = m.M
	b = Y
	goto a
c:
	k = j
	goto d
n:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if x < 1 {
		j = w
		goto c
	}
	i = g + 16
	y = x
x:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S == u {
		goto y
	}
	z = y + -1
	if z == 0 {
		j = w
		goto c
	}
	i = i + 4
	y = z
	goto x
z:
	j = 0
	goto c
p:
	v = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if v != 0 {
		h = v
		goto o
	}
	goto z
y:
	k = 1
	goto d
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n int32
	switch l0 {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		n = 0
		goto a
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto b
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto c
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto d
	case 41:
		goto e
	case 57:
		goto f
	case 64:
		goto g
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto h
	case 79:
		goto i
	case 91:
		goto j
	case 95:
		goto k
	case 117:
		goto l
	default:
	case 183:
		goto m
	case 184:
		goto n
	case 186:
		goto o
	case 190:
		goto p
	case 194:
		goto q
	case 195:
		goto r
	case 196:
		goto s
	case 197:
		goto t
	case 248:
		goto u
	}
	n = -1
a:
	return n
e:
	return 6
l:
	return l1&255 + l1>>8 + 1
k:
	l = 1
	return l1&l + l
t:
	k = 1
	return l1&k + k
s:
	j = 1
	return l1&j + j
j:
	i = 1
	return l1&i + i
r:
	h = 1
	return l1&h + h
q:
	g = 1
	return l1&g + g
p:
	f = 1
	return l1&f + f
o:
	e = 1
	return l1&e + e
n:
	d = 1
	return l1&d + d
m:
	c = 1
	return l1&c + c
i:
	b = 1
	return l1&b + b
u:
	a = 1
	return l1&a + a
h:
	return l1
g:
	return l1 + 3
f:
	return l1 + 1
d:
	return 3
c:
	return 2
b:
	return 1
}
func Fn4209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, H, I, p, c, j, k, q, d, r, s, t, J, K, L, u int32
	var v, w, l, N, n, x, e, y, O, P, Q, z, o, A, b, f int32
	var B, g, C, R, S, T, U, V, W, D, h, E, X, F, G int32
	_, _ = Q, T
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != i {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[9]))
		p = I + 3824
		c = i
		j = H
		for {
			k = c + 4
			q = *(*int32)(unsafe.Add(a, uint32(k)))
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			r = *(*int32)(unsafe.Add(a, uint32(c+8)))
			if r < 1073741824 {
				u = 1
				v = 2
				w = q&u | r<<(uint(v)%32) | v
				l = j + u
			} else {
				s = q & -4
				*(*int32)(unsafe.Add(a, uint32(s))) = d
				t = d + 4
				J = *(*int32)(unsafe.Add(a, uint32(t)))
				*(*int32)(unsafe.Add(a, uint32(t))) = J&3 | s
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				K = *(*int32)(unsafe.Add(a, uint32(p)))
				*(*int32)(unsafe.Add(a, uint32(p))) = K + -1
				L = *(*int32)(unsafe.Add(a, uint32(k)))
				w = L & 1
				l = j
			}
			*(*int32)(unsafe.Add(a, uint32(k))) = w
			if l0 != d {
				c = d
				j = l
				continue
			}
			break
			break
		}
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		n = N
		x = l
	} else {
		n = i
		x = 0
	}
	if l0 == n {
	} else {
		e = n
		for {
			y = e + 8
			O = *(*int32)(unsafe.Add(a, uint32(e+12)))
			P = *(*int32)(unsafe.Add(a, uint32(O+92)))
			Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, y, 1778, y)
			a = m.M
			z = *(*int32)(unsafe.Add(a, uint32(e)))
			if l0 != z {
				e = z
				continue
			}
			break
			break
		}
	}
	o = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != A {
		b = A
		f = l0
		for {
			B = 4
			g = b + B
			C = *(*int32)(unsafe.Add(a, uint32(g)))
			if uint32(C) < uint32(B) {
				V = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(f))) = V
				W = *(*int32)(unsafe.Add(a, uint32(o)))
				D = W & -4
				*(*int32)(unsafe.Add(a, uint32(D))) = b | 1
				*(*int32)(unsafe.Add(a, uint32(g))) = D | C
				*(*int32)(unsafe.Add(a, uint32(b))) = l1 | 1
				*(*int32)(unsafe.Add(a, uint32(o))) = b
				h = f
			} else {
				R = *(*int32)(unsafe.Add(a, uint32(b+12)))
				S = *(*int32)(unsafe.Add(a, uint32(R+92)))
				T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, b+8, 1781, l0)
				a = m.M
				U = *(*int32)(unsafe.Add(a, uint32(g)))
				*(*int32)(unsafe.Add(a, uint32(g))) = U&1 | f&-3
				h = b
			}
			E = *(*int32)(unsafe.Add(a, uint32(h)))
			if l0 != E {
				b = E
				f = h
				continue
			}
			break
			break
		}
		X = *(*int32)(unsafe.Add(a, uint32(l1)))
		F = X
		G = h
	} else {
		F = l1
		G = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F & -2
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = G
	return x
}
func Fn4336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, h, o, E, i, e, p, q, f, c, j, F, g, r int32
	var s, t, u, k, v, d, w, G, x, H, y, I, J, l, n, K int32
	var z, L, N, A, O int32
	var B float64
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	if b == 0 {
		return -1
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	o = 4
	*(*int32)(unsafe.Add(a, uint32(b+o))) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(i), base.F32_convert_i32_u(e)), float32(0.5)) == 0 {
		l = h
		n = e
		goto a
	}
	p = 16
	B = base.F64_convert_i32_u(i)
	q = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_add(B, B), float64(0.6)))
	if uint32(q) < uint32(p) {
		c = p
		goto b
	}
	f = 1
c:
	if uint32(f) < uint32(q) {
		f = f << 1
		goto c
	}
	c = f
b:
	if c == e {
		l = h
		n = e
		goto a
	}
	j = c << 2
	F = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	g = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if g == 0 {
		goto d
	}
	if j == 0 {
		goto e
	}
	base.MemoryFill(m, g, int32(0), j)
e:
	r = l0 + 8
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	k = 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(s+k<<2)))
	if v == 0 {
		goto h
	}
	d = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = g + G&(c+-1)<<2
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	if w != 0 {
		d = w
		goto i
	}
h:
	y = k + 1
	if y != u {
		k = y
		goto g
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = J
	n = c
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = K + (n+-1)&l<<2
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	return 0
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + A
	O = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	return A
}
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, r, s, R, g, t, S, l, n, u, v, d, o, w, x int32
	var c, T, h, y, z, U, A, V, W, X, Y, Z, aa, B, ab, f int32
	var C, ac, D, i, E, F, ad, ae, G, j, H, I, af, J, K, ag int32
	var L, p, ah, k, N, ai, q, aj, O, P, e int32
	_, _, _ = Y, ah, aj
	Q = m.G0
	b = Q - 48
	m.G0 = b
	r = Fn2158(m, l1, 20281556, b+36)
	a = m.M
	if r < 1 {
		c = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = m.G0
	g = R - 16
	m.G0 = g
	if s != 0 {
		goto g
	}
	d = 0
b:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		c = d
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		c = d
		goto e
	}
	Fn2144(m, o)
	a = m.M
	c = d
e:
	if c == 0 {
		goto c
	}
	if c < 0 {
		e = c
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	h = Fn873(m, 20283216, b+40, -2147483646, 0)
	a = m.M
	if h != 0 {
		goto h
	}
	e = -1
a:
	m.G0 = b + 48
	return e
g:
	t = Fn2158(m, s, 20282980, g+12)
	a = m.M
	if t < 1 {
		d = t
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = Fn2163(m, S)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		d = l
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	if v != 0 {
		d = l
		goto b
	}
	Fn2144(m, n)
	a = m.M
	d = l
	goto b
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if U != 2 {
		e = c
		goto a
	}
	A = l0 + 3944
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto i
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	Y = Fn12646(m, 17055432, 55, 1, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = W
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aa + 88
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z
	f = Fn3093(m, l2, 16999566, 16936819)
	a = m.M
	if f != 0 {
		goto d
	}
	C = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	D = ac + 88
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if i == C {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ae + 88
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	if j == ad {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto f
	}
	Fn2144(m, j)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0+3928)))
	J = af << 1
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ag = m.G0
	L = 16
	p = ag - L
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ah = Fn12717(m, K, 17054219, b)
	a = m.M
	m.G0 = p + L
	e = c
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f + k
	N = b + k
	ai = m.G0
	q = ai - k
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = N
	aj = Fn12717(m, K, 17054219, N)
	a = m.M
	m.G0 = q + k
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		e = c
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		e = c
		goto a
	}
	Fn2144(m, f)
	a = m.M
	e = c
	goto a
}
func Fn4533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, h, q, D, E, r, F, s, G, H, i, j, t int32
	var I, u, v, k, w, f, J, K, L, x, N, O, y, z, l, P int32
	var c, g, Q, A, B, e, d, R, C int32
	_, _, _, _ = E, I, Q, R
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = n + 8
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	h = p + 512
	if !(256 < uint32(h)) {
		q = 0
		D = *(*int32)(unsafe.Add(a, _consts[17]))
		E = Fn4103(m, D, 16844176, q)
		a = m.M
		return q
	}
	*(*int32)(unsafe.Add(a, uint32(b+3680))) = p + 256
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F&255 | h
	s = n + 12
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G&255 | h
	H = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	i = H + 920
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto f
	}
	t = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(t)
	if j == 0 {
		goto h
	}
	I = Fn4595(m, i, -1, 0)
	a = m.M
h:
	u = 20198636
	v = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if v == 0 {
		l = u
		goto b
	}
	k = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if w == 0 {
		goto c
	}
	f = w
j:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	x = L & -2
	N = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if K == N {
		goto a
	}
	O = Fn4510(m, x, b)
	a = m.M
	if O == 0 {
		goto a
	}
	l = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	c = P + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	A = g
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	if g == 1 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B&1 == 0 {
		goto e
	}
	e = B
m:
	if e&2 == 0 {
		goto n
	}
	Fn4674(m, c, 1904, c)
	a = m.M
d:
	return l
f:
	t = j
	goto g
o:
	l = u
	goto b
c:
	z = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if z != 0 {
		k = z
		goto i
	}
	goto o
a:
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y != 0 {
		f = y
		goto j
	}
	goto c
k:
	A = 0
	goto l
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto e
n:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(d == e&255)
	if d == e&255 {
		goto q
	}
	C = d
r:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if d == e&255 {
		goto d
	}
	if d&1 != 0 {
		e = d
		goto m
	}
	goto p
q:
	C = 0
	goto r
}
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, d, F, G, H, ao, ap, g, aq, ar, as, c, I, h, J int32
	var at, K, w, L, N, O, au, P, av, i, Q, x, R, aw, j, ax int32
	var S, k, T, l, n, ay, o, y, U, z, V, W, az, aA, A, aB int32
	var X, aC, Y, Z, p, aa, aD, ab, e, B, ac, ad, ae, aE, af, aF int32
	var q, ag, C, ah, aG, r, aH, ai, s, aj, t, u, aI, v, D, ak int32
	var E, al, am, aJ, aK, f int32
	_, _, _, _, _, _ = av, ax, ay, aF, aH, aI
	an = m.G0
	b = an - 32
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	if l2 != 1 {
		goto f
	}
	if l3 == 0 {
		H = l1
		goto h
	}
f:
	d = 0
	F = 1
	G = Fn4244(m, l1, l2, d, l3, 20238092, F, F, d, d, b+12)
	a = m.M
	if G == d {
		f = d
		goto a
	}
	H = G
h:
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = m.G0
	g = ap - 16
	m.G0 = g
	aq = Fn1653(m, ao, g+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ar == 0 {
		c = aq
		goto i
	}
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, as, 16791302)
	a = m.M
	c = -1
i:
	m.G0 = g + 16
	if c == -1 {
		goto j
	}
	I = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	J = l0 + 24
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	K = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(K)))
	if w != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c < L {
		goto l
	}
	N = c
m:
	O = N + L
	au = *(*int32)(unsafe.Add(a, uint32(b+24)))
	P = Fn2363(m, O, au)
	a = m.M
	if P != 0 {
		l = P
		n = O
		goto b
	}
	av = Fn4137(m)
	a = m.M
	o = -1
d:
	if o != -1 {
		goto n
	}
	f = 0
a:
	m.G0 = b + 32
	return f
g:
	f = 20198636
	goto a
j:
	A = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if X == A {
		Y = A
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aC
o:
	if Y != 0 {
		f = A
		goto a
	}
	Z = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	aa = l0 + 24
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	ab = b + 16
	e = -1
	B = *(*int32)(unsafe.Add(a, uint32(ab)))
	if B != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e < ac {
		goto q
	}
	ad = e
r:
	ae = ad + ac
	aE = *(*int32)(unsafe.Add(a, uint32(b+24)))
	af = Fn2363(m, ae, aE)
	a = m.M
	if af != 0 {
		t = af
		u = ae
		goto c
	}
	aF = Fn4137(m)
	a = m.M
	v = -1
e:
	if v != -1 {
		goto s
	}
	f = 0
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	if U <= h {
		goto t
	}
	z = y + h<<2
	V = h
u:
	*(*int32)(unsafe.Add(a, uint32(z))) = -111
	W = V + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if W < az {
		z = z + 4
		V = W
		goto u
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(y+c<<2))) = aA
	goto g
v:
	ay = Fn4137(m)
	a = m.M
	o = -1
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = n
	o = 0
	goto d
k:
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if c < i {
		l = w
		n = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = Q * i
	R = i << 1
	if c < R {
		j = R
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	j = aw + c
w:
	if -1 < x {
		goto x
	}
	ax = Fn4137(m)
	a = m.M
	o = -1
	goto d
l:
	N = 0
	goto m
x:
	S = j * Q
	k = Fn2364(m, w, S)
	a = m.M
	if k == 0 {
		goto v
	}
	T = S - x
	if T == 0 {
		l = k
		n = j
		goto b
	}
	base.MemoryFill(m, k+x, int32(0), T)
	l = k
	n = j
	goto b
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ak
	if ak <= p {
		goto y
	}
	E = D + p<<2
	al = p
z:
	*(*int32)(unsafe.Add(a, uint32(E))) = -111
	am = al + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if am < aJ {
		E = E + 4
		al = am
		goto z
	}
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(D+-4))) = aK
	goto g
A:
	aI = Fn4137(m)
	a = m.M
	v = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u
	v = 0
	goto e
p:
	q = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e < q {
		t = B
		u = q
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = ag * q
	ah = q << 1
	if e < ah {
		r = ah
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = aG + e
B:
	if -1 < C {
		goto C
	}
	aH = Fn4137(m)
	a = m.M
	v = -1
	goto e
q:
	ad = 0
	goto r
C:
	ai = r * ag
	s = Fn2364(m, B, ai)
	a = m.M
	if s == 0 {
		goto A
	}
	aj = ai - C
	if aj == 0 {
		t = s
		u = r
		goto c
	}
	base.MemoryFill(m, s+C, int32(0), aj)
	t = s
	u = r
	goto c
}
func Fn4677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, aa, b, i, j, ab, k, ac, c, ad, B, C, ae, af, ag, l int32
	var n, ah, o, ai, d, aj, D, E, ak, al, am, p, q, an, r, ao int32
	var e, ap, F, G, aq, ar, as, s, t, at, u, au, f, av, H, I int32
	var aw, ax, ay, v, w, az, x, aA, g, aB, J, K, aC, aD, aE, y int32
	var z, aF, A, aG, h, aH, L, N, aI, aJ, O, aK, P, Q, R, aL int32
	var S, aM, aN, T, aO, aP, U, aQ, aR, aS, aT, V, aU, aV, aW, aX int64
	var W, aY, aZ, a0, a1, X, a2, a3, a4, a5, Y, a6, a7 int64
	Z = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	if i == Z {
		goto b
	}
	j = l1 + 256
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab != 0 {
		goto b
	}
	k = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	Fn4718(m, c, l1, k)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad == k {
		goto u
	}
	aM = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
c:
	m.G0 = c + 16
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto a
	}
b:
	ag = 0
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	if l == ag {
		goto d
	}
	n = l1 + 264
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah != 0 {
		goto d
	}
	o = 0
	ai = m.G0
	d = ai - 16
	m.G0 = d
	Fn4718(m, d, l1, o)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == o {
		goto v
	}
	aO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
e:
	m.G0 = d + 16
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
		goto a
	}
d:
	am = 0
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if p == am {
		goto f
	}
	q = l1 + 244
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if an != 0 {
		goto f
	}
	r = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	Fn4718(m, e, l1, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == r {
		goto w
	}
	aS = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
g:
	m.G0 = e + 16
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		goto a
	}
f:
	as = 0
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s == as {
		goto h
	}
	t = l1 + 216
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at != 0 {
		goto h
	}
	u = 0
	au = m.G0
	f = au - 16
	m.G0 = f
	Fn4718(m, f, l1, u)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == u {
		goto x
	}
	aW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
i:
	m.G0 = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 0 {
		goto a
	}
h:
	ay = 0
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	if v == ay {
		goto j
	}
	w = l1 + 224
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az != 0 {
		goto j
	}
	x = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	Fn4718(m, g, l1, x)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB == x {
		goto y
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a1
k:
	m.G0 = g + 16
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD != 0 {
		goto a
	}
j:
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[88]))
	if y == aE {
		goto l
	}
	z = l1 + 248
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if aF != 0 {
		goto l
	}
	A = 0
	aG = m.G0
	h = aG - 16
	m.G0 = h
	Fn4718(m, h, l1, A)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if aH == A {
		goto z
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
m:
	m.G0 = h + 16
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	if -1 < O {
		Q = O
		goto n
	}
a:
	m.G0 = b + 16
	return
u:
	if i == 0 {
		C = k
		goto o
	}
	B = Fn2366(m, i)
	a = m.M
	if B != 0 {
		C = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2361(m, ae)
	a = m.M
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto c
v:
	if l == 0 {
		E = o
		goto p
	}
	D = Fn2366(m, l)
	a = m.M
	if D != 0 {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto e
p:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2361(m, ak)
	a = m.M
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	goto e
w:
	if p == 0 {
		G = r
		goto q
	}
	F = Fn2366(m, p)
	a = m.M
	if F != 0 {
		G = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
q:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn2361(m, aq)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	goto g
x:
	if s == 0 {
		I = u
		goto r
	}
	H = Fn2366(m, s)
	a = m.M
	if H != 0 {
		I = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto i
r:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn2361(m, aw)
	a = m.M
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	goto i
y:
	if v == 0 {
		K = x
		goto s
	}
	J = Fn2366(m, v)
	a = m.M
	if J != 0 {
		K = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto k
s:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2361(m, aC)
	a = m.M
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	goto k
n:
	R = l1 + 300
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 < aL {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	goto a
l:
	aK = 0
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	if P < aK {
		goto a
	}
	Q = P
	goto n
z:
	if y == 0 {
		N = A
		goto t
	}
	L = Fn2366(m, y)
	a = m.M
	if L != 0 {
		N = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto m
t:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn2361(m, aI)
	a = m.M
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(z))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	goto m
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, e, Q, R, d, S, T, U, V, W, X, Y int32
	var Z, k, aa, ab, l, n, o, p, q, r, s, t, u, ac, ad, ae int32
	var af, ag, v, ah, ai, w, aj, c, f, g, x, h, ak, y, i, j int32
	var al, am, an, ao, ap, z, aq, A, B, ar, C, as, D, at, E int32
	var au, av, F, aw, ax, G, ay, az, aA, H, aB, aC, aD, aE, I, J int64
	var aF, aG, K int64
	_ = ar
	L = m.G0
	b = L - 80
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16986358
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	return
c:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if N != 0 {
		goto d
	}
	O = 0
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(P)
	e = b + 24
	Q = 20243040
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, _consts[106]))
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	U = *(*int32)(unsafe.Add(a, _consts[108]))
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	W = *(*int32)(unsafe.Add(a, _consts[110]))
	if W == O {
		goto e
	}
	base.MemoryCopy(m, Q, int32(17302736), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[111])) = 8750607829840520312
e:
	Fn4887(m, d, 20252344)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X == 0 {
		goto f
	}
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = av
g:
	m.G0 = d + 16
	aw = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ax
		aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
		goto a
	}
d:
	ab = *(*int32)(unsafe.Add(a, _consts[91]))
	if ab == 0 {
		goto h
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[107])) = T
	*(*int32)(unsafe.Add(a, _consts[108])) = U
	*(*int32)(unsafe.Add(a, _consts[109])) = V
	Fn4688(m, 20248856)
	a = m.M
	Y = Fn5115(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[106])) = S
	*(*int32)(unsafe.Add(a, _consts[112])) = Y
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = F
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	goto g
h:
	l = 1
	*(*int32)(unsafe.Add(a, _consts[92])) = l
	n = b + 8
	o = 24
	p = b + o
	q = b + 40
	*(*int64)(unsafe.Add(a, uint32(q))) = -4294967295
	r = b + 48
	*(*int64)(unsafe.Add(a, uint32(r))) = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	s = b + 56
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967295
	t = b + 28
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	E = 36
	u = b + E
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	ay = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(q))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1+o)))
	*(*int64)(unsafe.Add(a, uint32(r))) = az
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	aA = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aA
	ae = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = af
	H = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(n))) = H
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		aC = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aC
		ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
		goto a
	}
	Fn4694(m, b+8, b+24, l2)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aE
		aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
		goto a
	}
	c = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(b+60)))
	g = *(*int32)(unsafe.Add(a, uint32(b+52)))
	x = *(*int32)(unsafe.Add(a, uint32(b+48)))
	h = *(*int32)(unsafe.Add(a, uint32(b+44)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+56)))
	y = *(*int32)(unsafe.Add(a, uint32(b+40)))
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	j = *(*int32)(unsafe.Add(a, uint32(b+32)))
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	am = *(*int32)(unsafe.Add(a, uint32(b+24)))
	an = Fn4711(m)
	a = m.M
	if an == 0 {
		goto i
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = I
b:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	aG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aG
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	goto a
i:
	if f == 0 {
		goto k
	}
	ao = Fn2345(m, f)
	a = m.M
	if !(-1 < ao) {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16862215
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16913657
		*(*int32)(unsafe.Add(a, uint32(c))) = 1
		goto b
	}
k:
	if j < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = j
l:
	if i < 0 {
		goto m
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = base.B2i32(i == ap)
m:
	if g < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = g
n:
	if y != 0 {
		goto o
	}
	C = h
p:
	*(*int32)(unsafe.Add(a, _consts[96])) = ak
	*(*int32)(unsafe.Add(a, _consts[97])) = y
	*(*int32)(unsafe.Add(a, _consts[98])) = i
	*(*int32)(unsafe.Add(a, _consts[99])) = j
	*(*int32)(unsafe.Add(a, _consts[100])) = al
	*(*int32)(unsafe.Add(a, _consts[101])) = am
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	*(*int32)(unsafe.Add(a, _consts[103])) = g
	*(*int32)(unsafe.Add(a, _consts[104])) = x
	*(*int32)(unsafe.Add(a, _consts[105])) = C
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	goto b
o:
	z = 0
	if h == z {
		B = z
		goto q
	}
	aq = Fn4715(m, x)
	a = m.M
	if aq != 0 {
		goto r
	}
	A = 0
s:
	B = A
q:
	ar = Fn4716(m, 0)
	a = m.M
	C = B
	goto p
r:
	A = h
	goto s
j:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	*(*int64)(unsafe.Add(a, _consts[92])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
}
func Fn4799(m *base.Module, l0 int32) {
	a := m.M
	var F, j, o, G, H, p, I, q, f, J, g, K, r, s, t, d int32
	var b, L, u, v, w, N, h, O, x, P, k, Q, R, l, y, S int32
	var z, T, A, n, U, V, W, i, X, B, C, D, e, c, Y, E int32
	_, _, _, _, _, _, _, _, _, _ = F, G, J, K, L, R, S, W, X, Y
	F = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if j != 0 {
		goto f
	}
	o = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(o)
	if j == 0 {
		goto h
	}
	G = Fn4595(m, 20243960, -1, 0)
	a = m.M
h:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if H == 0 {
		goto i
	}
	f = 20248840
j:
	J = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	K = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	r = g
l:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(r)
	if g == 1 {
		goto a
	}
	s = 20243960
	t = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if t&1 == 0 {
		goto b
	}
	d = t
m:
	if d&2 == 0 {
		goto n
	}
	Fn4674(m, s, 1904, s)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if f != 0 {
		goto o
	}
	if v != 0 {
	}
	w = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = N & -17
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = h
	*(*int32)(unsafe.Add(a, _consts[9])) = h
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4267(m, O, l0, h)
	a = m.M
	return
f:
	o = j
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))))
	if I != 0 {
		goto p
	}
	q = 0
q:
	f = q
	goto j
p:
	q = p + 5616
	goto q
k:
	r = 0
	goto l
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto b
n:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	L = base.B2i32(b == d&255)
	if b == d&255 {
		goto s
	}
	u = b
t:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(u)
	if b == d&255 {
		goto a
	}
	if b&1 != 0 {
		d = b
		goto m
	}
	goto r
s:
	u = 0
	goto t
o:
	if v != 0 {
	}
	x = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P & -17
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 2
	k = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4267(m, Q, l0, k)
	a = m.M
	R = 920
	l = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if l != 0 {
		goto u
	}
	y = 1
v:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(y)
	if l == 0 {
		goto w
	}
	S = Fn4595(m, 20243960, -1, 0)
	a = m.M
w:
	z = f + 8
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	A = T + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto c
	}
	n = f + 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(V)
	if uint32(U) < 2 {
		goto c
	}
	Fn4675(m, n)
	a = m.M
c:
	W = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	X = base.B2i32(i == 1)
	if i == 1 {
		goto x
	}
	B = i
y:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(B)
	if i == 1 {
		goto d
	}
	C = 20243960
	D = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if D&1 == 0 {
		goto e
	}
	e = D
z:
	if e&2 == 0 {
		goto A
	}
	Fn4674(m, C, 1904, C)
	a = m.M
d:
	return
u:
	y = l
	goto v
x:
	B = 0
	goto y
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto e
A:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	Y = base.B2i32(c == e&255)
	if c == e&255 {
		goto C
	}
	E = c
D:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(E)
	if c == e&255 {
		goto d
	}
	if c&1 != 0 {
		e = c
		goto z
	}
	goto B
C:
	E = 0
	goto D
}
func Fn4812(m *base.Module) int32 {
	a := m.M
	var h, G, ar, H, y, as, at, p, q, au, av, I, d, J, K, L int32
	var N, O, z, P, aw, Q, ax, e, ay, az, A, R, aA, S, r, T int32
	var c, U, aB, aC, V, aD, W, i, aE, s, t, aF, aG, j, aH, X int32
	var u, Y, f, aI, Z, B, C, aa, b, ab, k, aJ, l, ac, ad, ae int32
	var af, v, D, aK, aL, aM, ag, ah, aN, E, ai, aj, ak, F, al, am int32
	var n, aO, w, aP, an, ao, ap, o, g, aQ, aq, x int32
	_, _, _, _, _, _, _ = az, aA, aH, aI, aO, aP, aQ
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = m.G0
	H = 16
	y = ar - H
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	as = Fn5018(m, G, 16844267, h, h)
	a = m.M
	m.G0 = y + H
	if as < 0 {
		x = h
		goto d
	}
	at = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	if q == at {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117]))) = av + -1
	Fn2197(m, q)
	a = m.M
	d = q
m:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	P = d + -4
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | aw&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = J
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	Q = K + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	e = d
n:
	if e == 0 {
		x = h
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+8)))
	az = 920
	A = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if A != 0 {
		goto o
	}
	R = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(R)
	if A == 0 {
		goto q
	}
	aA = Fn4595(m, 20243960, -1, 0)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(ay+3696)))
	if S == 0 {
		goto r
	}
	r = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if T == 0 {
		goto f
	}
	c = T
t:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < U {
		goto u
	}
	if U == 1 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aC & -2
	aD = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(V+aD<<1+128) <= uint32(aB) {
		goto g
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if W != 0 {
		c = W
		goto t
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ak != 0 {
		r = ak
		goto s
	}
r:
	n = e
e:
	aO = 920
	w = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	aP = base.B2i32(w == 1)
	if w == 1 {
		goto v
	}
	an = w
w:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(an)
	if w == 1 {
		x = n
		goto d
	}
	ao = 20243960
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if ap&1 == 0 {
		goto h
	}
	o = ap
x:
	if o&2 == 0 {
		goto y
	}
	Fn4674(m, ao, 1904, ao)
	a = m.M
z:
	x = n
d:
	return x
l:
	I = Fn4220(m, 20190240)
	a = m.M
	if I != 0 {
		d = I
		goto m
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto n
o:
	R = A
	goto p
a:
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		n = F
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		n = F
		goto e
	}
	Fn2144(m, e)
	a = m.M
	n = F
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(r+108)))
	if 1024 < uint32(i) {
		goto A
	}
	b = i<<4 + 20252432
b:
	if b == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ab != 0 {
		v = ab
		goto i
	}
	k = Fn4125(m)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Fn1401(m, aJ&-2)
	a = m.M
	if l != 0 {
		goto B
	}
	if k == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
C:
	if l != 0 {
		v = l
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
A:
	if 1073741823 < uint32(i) {
		goto D
	}
	aE = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27])))
	if t == aE {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[27]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28]))) = aG + -1
	Fn2197(m, t)
	a = m.M
	u = t
F:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = i
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(u+Y))) = Y
	b = u
	goto b
D:
	f = Fn2372(m, 20)
	a = m.M
	if f != 0 {
		goto G
	}
	aI = Fn4137(m)
	a = m.M
	b = 0
	goto b
E:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		aH = Fn4137(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	X = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = X + 1
H:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	u = j
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = Z + 1
I:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	B = i
	C = f + 12
J:
	*(*int32)(unsafe.Add(a, uint32(C))) = B & 1073741823
	aa = int32(uint32(B) >> 30)
	if aa != 0 {
		B = aa
		C = C + 4
		goto J
	}
	b = f
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if aK&32 != 0 {
		goto K
	}
	if D == 20193232 {
		goto L
	}
	aL = Fn2627(m, D, 20193232)
	a = m.M
	if aL == 0 {
		goto M
	}
L:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aM, 16792923)
	a = m.M
	E = -1
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	if E < 0 {
		goto a
	}
	goto f
c:
	goto C
B:
	Fn4105(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c
	goto c
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
N:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
O:
	aN = Fn1792(m, e, b, v)
	a = m.M
	E = aN
	goto j
M:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto j
v:
	an = 0
	goto w
h:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto h
y:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	aQ = base.B2i32(g == o&255)
	if g == o&255 {
		goto Q
	}
	aq = g
R:
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(aq)
	if g == o&255 {
		goto z
	}
	if g&1 != 0 {
		o = g
		goto x
	}
	goto P
Q:
	aq = 0
	goto R
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aA, j, aB, aC, aD, f, D, aE, E, F, x, g, k, G, H, y int32
	var l, z, I, J, i, K, L, N, O, P, b, aF, aG, Q, R, S int32
	var o, T, U, V, W, X, aH, Y, p, Z, aa, A, e, ab, ac, ad int32
	var ae, B, af, aI, ag, aJ, h, ah, aK, ai, q, aj, ak, aL, al, aM int32
	var am, r, an, ao, aN, c, n, ap, aO, aP, d, aQ, aR, aS, aT, C int32
	var aU, aV, aq, aW, aX, aY, aZ, a0, a1, a2, a3, ar, a4, a5, a6, as int32
	var at, s, a7, t, u, au, av, v, aw, a8, ax, w, ay, az int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aO, aQ, aS, aT, aU, aW, aX, aY, a1, a2, a3, a4, a6
	aA = m.G0
	j = aA - 16
	m.G0 = j
	if l3 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+84)))
	if aC&1073741824 == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aD != 20429180 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if f == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
l:
	if f != 0 {
		goto p
	}
	aE = Fn1100(m, l2, l3)
	a = m.M
c:
	x = 0
	g = Fn3052(m, 16897477)
	a = m.M
	if g == x {
		b = x
		goto d
	}
	k = Fn3052(m, 16888449)
	a = m.M
	if k != 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		b = x
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	y = 0
	if H == y {
		P = y
		goto m
	}
	b = y
d:
	if b == 0 {
		goto e
	}
	if b != 0 {
		goto r
	}
	Q = 0
s:
	if Q != 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	X = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = aH + 88
	p = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if p == X {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	A = 0
	e = Fn2624(m, 20213584, A)
	a = m.M
	if e == A {
		h = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = e + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	af = e + -4
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aI&3
	ag = ab + 3824
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = B
	h = e
u:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	if h != 0 {
		goto f
	}
	ah = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = aK + 88
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	if q == ah {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	aL = Fn4850(m, j+8, l2)
	a = m.M
	if -1 < aL {
		goto v
	}
	al = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	am = aM + 88
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if r == al {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	aN = m.G0
	c = aN - 80
	m.G0 = c
	if uint32(l2) < 256 {
		goto a
	}
	if l2 == -842150451 {
		goto a
	}
	if l2 == -572662307 {
		goto a
	}
	if l2 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l2) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if uint32(n) < 256 {
		goto a
	}
	if n == -842150451 {
		goto a
	}
	if n == -572662307 {
		goto a
	}
	if n == -33686019 {
		goto a
	}
	if uint32(n) < 4294967040 {
		goto w
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	aO = Fn12634(m, ap, 17056440, c)
	a = m.M
	ar = ap
x:
	a4 = Fn12620(m, ar)
	a = m.M
	m.G0 = c + 80
	a5 = *(*int32)(unsafe.Add(a, _consts[82]))
	a6 = Fn12646(m, 17054656, 16, 1, a5)
	a = m.M
v:
	if h == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	s = 0
	a7 = m.G0
	t = a7 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l0
	u = Fn873(m, 20290124, t+12, -2147483647, s)
	a = m.M
	if u != 0 {
		goto y
	}
	v = -1
j:
	m.G0 = t + 16
	if -1 < v {
		goto b
	}
	aw = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = a8 + 88
	w = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if w == aw {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	m.G0 = j + 16
	return
p:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
m:
	Fn2144(m, g)
	a = m.M
	b = P
	goto d
q:
	l = Fn4396(m, g)
	a = m.M
	if l != 0 {
		goto z
	}
	i = 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		b = i
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		b = i
		goto d
	}
	P = i
	goto m
z:
	z = Fn2167(m, l, k)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		i = z
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		i = z
		goto k
	}
	Fn2144(m, l)
	a = m.M
	i = z
	goto k
t:
	o = Fn862(m, b, l2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	if o == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+64)))
	Q = base.B2i32(aG != 0)
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	aP = 0
	d = *(*int32)(unsafe.Add(a, _consts[82]))
	aQ = Fn12634(m, d, 17054771, c+64)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aR
	aS = Fn12634(m, d, 17055587, c+48)
	a = m.M
	aT = Fn12620(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	aU = Fn12634(m, d, 17054793, c+32)
	a = m.M
	if C == aP {
		aq = 16986575
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	aq = aV
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	aW = Fn12634(m, d, 17054577, c+16)
	a = m.M
	aX = Fn12646(m, 17053026, 18, 1, d)
	a = m.M
	aY = Fn12620(m, d)
	a = m.M
	aZ = Fn4819(m)
	a = m.M
	a0 = Fn4125(m)
	a = m.M
	a1 = Fn2151(m, l2, d, 0)
	a = m.M
	a2 = Fn12620(m, d)
	a = m.M
	Fn4105(m, a0)
	a = m.M
	Fn4821(m, aZ)
	a = m.M
	a3 = Fn12637(m, 10, d)
	a = m.M
	ar = d
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		v = s
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		v = s
		goto j
	}
	Fn2144(m, u)
	a = m.M
	v = s
	goto j
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var af, d, ag, ah, ai, aj, h, ak, v, w, e, al, x, y, am, z int32
	var an, A, B, ao, C, r, D, E, ap, b, F, aq, f, G, H, j int32
	var s, I, ar, k, as, at, au, av, aw, ax, ay, J, az, aA, aB, aC int32
	var aD, aE, i, aF, K, L, g, aG, N, O, aH, P, aI, Q, R, aJ int32
	var S, t, T, U, aK, c, V, aL, W, X, l, n, Y, aM, o, aN int32
	var aO, aP, aQ, aR, aS, aT, Z, aa, ab, p, u, ac, aU, q, aV, aW int32
	var aX, aY, aZ, a0, a1, ad, a2, a3, a4, a5, ae, a6, a7 int32
	var a8, a9, ba int64
	_, _, _, _, _ = ao, ay, aJ, aT, a1
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ag != 20190240 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+6))))
	if ai != 1 {
		goto a
	}
	aj = m.G0
	h = aj - 16
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if ak != 20225472 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if v != -1 {
		E = v
		goto d
	}
j:
	w = Fn2165(m, l3)
	a = m.M
	if w != -1 {
		E = w
		goto d
	}
	e = Fn4125(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if al == x {
		goto k
	}
	Fn4105(m, e)
	a = m.M
	b = -1
b:
	m.G0 = h + 16
	if b == -3 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aq == 20187136 {
		goto a
	}
l:
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == -1 {
		goto m
	}
	if 65535 < uint32(b) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if H != 0 {
		s = H
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = j + 1
o:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = j
	s = j
n:
	if 65534 < uint32(s+-1) {
		goto a
	}
	I = 2
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&32 != 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, au, 16782744)
	a = m.M
e:
	m.G0 = k + 16
	*(*uint16)(unsafe.Add(a, uint32(l2+4))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(l2+8))) = uint16(b)
	az = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(az)
	aA = 197
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aA)
f:
	m.G0 = d + 16
	return
a:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a5)
	ae = l2 + 2
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6&7<<1)+uint32(_consts[120]))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(a7)
	goto f
d:
	ap = Fn1781(m, l0, l3, E, d+12)
	a = m.M
	b = ap
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y != 20193232 {
		goto q
	}
	A = 17036955
	B = x
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	ao = Fn4103(m, B, A, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		b = -1
		goto b
	}
	r = -1
	D = C + r
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		b = r
		goto b
	}
	Fn2144(m, e)
	a = m.M
	b = r
	goto b
q:
	am = Fn2627(m, y, 20193232)
	a = m.M
	if am != 0 {
		goto s
	}
	z = 17036996
t:
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	A = z
	B = an
	goto r
s:
	z = 17036955
	goto t
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aB != 20190240 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+6))))
	if aD != 1 {
		goto a
	}
	aE = m.G0
	i = aE - 16
	m.G0 = i
	aF = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aF != 20225472 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	if K != -1 {
		U = K
		goto g
	}
u:
	L = Fn2165(m, l3)
	a = m.M
	if L != -1 {
		U = L
		goto g
	}
	g = Fn4125(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if aG == N {
		goto v
	}
	Fn4105(m, g)
	a = m.M
	c = -1
c:
	m.G0 = i + 16
	if c == -3 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aL == 20187136 {
		goto a
	}
w:
	if 65535 < uint32(c) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X != 0 {
		n = X
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	if l == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = l + 1
y:
	*(*int32)(unsafe.Add(a, uint32(W+8))) = l
	n = l
x:
	if n == 0 {
		goto a
	}
	if 65535 < uint32(n) {
		goto a
	}
	Y = 2
	aM = m.G0
	o = aM - 16
	m.G0 = o
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&32 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aP, 16782744)
	a = m.M
h:
	m.G0 = o + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if ab != 0 {
		u = ab
		goto A
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = p + 1
B:
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = p
	u = p
A:
	if uint32(u+-65536) < 4294901761 {
		goto a
	}
	ac = 2
	aU = m.G0
	q = aU - 16
	m.G0 = q
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&32 != 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aX, 16782744)
	a = m.M
i:
	m.G0 = q + 16
	*(*uint16)(unsafe.Add(a, uint32(l2+6))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(l2+4))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(l2+8))) = uint16(c)
	a2 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a2)
	a3 = 196
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a3)
	goto f
p:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = I
		ax = *(*int32)(unsafe.Add(a, _consts[4]))
		ay = Fn4103(m, ax, 16958445, k)
		a = m.M
		goto e
	}
	J = l0 + 16
	a8 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(J))) = a8 | int64(1)<<(uint(base.I64_extend_i32_u(I))%64)
	goto e
g:
	aK = Fn1781(m, l1, l3, U, d+12)
	a = m.M
	c = aK
	goto c
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 20193232 {
		goto D
	}
	Q = 17036955
	R = N
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	aJ = Fn4103(m, R, Q, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = -1
		goto c
	}
	t = -1
	T = S + t
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		c = t
		goto c
	}
	Fn2144(m, g)
	a = m.M
	c = t
	goto c
D:
	aH = Fn2627(m, O, 20193232)
	a = m.M
	if aH != 0 {
		goto F
	}
	P = 17036996
G:
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = P
	R = aI
	goto E
F:
	P = 17036955
	goto G
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	if aR == 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = Y
		aS = *(*int32)(unsafe.Add(a, _consts[4]))
		aT = Fn4103(m, aS, 16958445, o)
		a = m.M
		goto h
	}
	Z = l0 + 16
	a9 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = a9 | int64(1)<<(uint(base.I64_extend_i32_u(Y))%64)
	goto h
C:
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[122])))
	if aZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(q))) = ac
		a0 = *(*int32)(unsafe.Add(a, _consts[4]))
		a1 = Fn4103(m, a0, 16958445, q)
		a = m.M
		goto i
	}
	ad = l1 + 16
	ba = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = ba | int64(1)<<(uint(base.I64_extend_i32_u(ac))%64)
	goto i
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, ad, b, q, x, ae, af, h, y, ag, ah, c, ai, aj, ak, al int32
	var am, an, ao, ap, j, aq, r, ar, d, s, as, at, au, z, A, e int32
	var av, B, C, aw, D, ax, E, F, ay, G, H, I, az, i, J, K int32
	var L, k, l, t, aA, aB, f, u, n, N, O, v, P, Q, R, S int32
	var o, T, U, w, aC, aD, g, V, W, X, Y, Z, p, aa, ab int32
	_, _, _, _ = am, ay, aB, aD
	ac = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	x = q + 88
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ac
	af = m.G0
	h = af - 48
	m.G0 = h
	y = h + 12
	Fn2994(m, y)
	a = m.M
	ag = Fn3065(m, y, l2, l3)
	a = m.M
	if -1 < ag {
		goto l
	}
	Fn2998(m, h+12)
	a = m.M
	c = 0
m:
	m.G0 = h + 48
	if c == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = Fn4103(m, al, 17050044, b)
	a = m.M
	v = ak
i:
	P = 1
	Q = v
o:
	R = 0
	S = q + 88
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if o == R {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	w = Fn3114(m, c, 0)
	a = m.M
	if w != 0 {
		aC = Fn12685(m, w)
		a = m.M
		aD = Fn12646(m, w, 1, aC, l1)
		a = m.M
	}
	if P != 0 {
		goto c
	}
	g = Q
d:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	Z = q + 88
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ae
	if p == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	m.G0 = b + 32
	return
l:
	ah = Fn3011(m, h+12)
	a = m.M
	c = ah
	goto m
n:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	j = *(*int32)(unsafe.Add(a, uint32(ap+3840)))
	if j == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[123]))
		Fn4116(m, aq, 16922840)
		a = m.M
		v = an
		goto i
	}
	r = b + 24
	ar = m.G0
	d = ar - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if s == 20193232 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if as&536870912 != 0 {
		goto f
	}
	at = Fn2627(m, s, 20193232)
	a = m.M
	if at != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
j:
	m.G0 = d + 16
	if t != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aA = *(*int32)(unsafe.Add(a, _consts[123]))
	aB = Fn4103(m, aA, 16970224, b+16)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto q
	}
	v = 0
	goto i
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if au != 20225472 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != -1 {
		I = z
		goto k
	}
r:
	A = Fn2165(m, l0)
	a = m.M
	if A != -1 {
		I = A
		goto k
	}
	e = Fn4125(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if av == B {
		goto s
	}
	Fn4105(m, e)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	t = -1
	goto j
k:
	az = Fn1781(m, j, l0, I, d+12)
	a = m.M
	if az != -3 {
		goto t
	}
	k = 0
	l = -1
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	t = l
	goto j
s:
	C = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if C != 20193232 {
		goto u
	}
	E = 17036955
	F = B
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ay = Fn4103(m, F, E, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
	goto g
u:
	aw = Fn2627(m, C, 20193232)
	a = m.M
	if aw != 0 {
		goto w
	}
	D = 17036996
x:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	E = D
	F = ax
	goto v
w:
	D = 17036955
	goto x
t:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		J = 0
		k = J
		l = J
		goto h
	}
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		k = i
		l = K
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	k = i
	l = K
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = 0
	n = Fn873(m, 20302124, b+24, -2147483646, u)
	a = m.M
	if n == u {
		P = u
		Q = f
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		g = f
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		g = f
		goto d
	}
	Fn2144(m, n)
	a = m.M
	g = f
	goto d
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, f, B, C, D, n, E, o, F, G, H, p, b, I, J, K int32
	var q, i, r, s, g, t, L, h, u, v, j, w, x, k, l, d int32
	var e, y, z, c int32
	_, _, _ = D, H, K
	A = m.G0
	f = A - 16
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn4103(m, C, 16912701, B)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	return c
e:
	if l1 != 20198636 {
		goto f
	}
	n = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	k = 0
	l = n
	d = E
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	e = 0
	if d == e {
		c = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		c = e
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		c = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = e
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o != 20429180 {
		F = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(f))) = F
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = Fn4103(m, G, 17046344, f)
		a = m.M
		c = -1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
g:
	b = l1
h:
	if b != l0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = Fn4103(m, J, 16949812, I)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = -1
		goto a
	}
	i = -1
	r = q + i
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = i
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = i
	goto a
j:
	j = l0 + 8
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		k = l1
		l = j
		d = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	k = l1
	l = j
	d = w
	goto b
i:
	s = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g != 0 {
		goto k
	}
	h = 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	if h != 0 {
		b = h
		goto h
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	h = L
	goto c
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, k, ad, n, r, h, w, x, y, z, c, s, ae, af, A, B int32
	var ag, ah, d, C, b, i, e, l, D, E, ai, F, G, H, I, f int32
	var J, K, L, N, O, o, P, aj, Q, ak, R, al, am, S, p, T int32
	var U, t, V, g, an, u, W, q, X, Y, Z, aa, ao, ap, aq, j int32
	var ab, v int64
	_ = aq
	ac = m.G0
	k = ac - 16
	m.G0 = k
	if l3 == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = ad
e:
	h = 0
	w = Fn4244(m, l1, l2, h, l3, 20433728, h, 1, h, h, k+12)
	a = m.M
	if w == h {
		j = h
		goto c
	}
	x = w
	y = r
l:
	z = 20198636
	if l2 == 0-y {
		s = z
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	if c == 0 {
		s = c
		goto f
	}
	if c != 20198636 {
		goto m
	}
	s = c
f:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	A = af + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if B != 0 {
		d = B
		C = s
		goto g
	}
	j = z
c:
	m.G0 = k + 16
	return j
k:
	n = 0
	if l1 == n {
		r = n
		goto e
	}
	if uint32(l2) < 2 {
		x = l1
		y = n
		goto l
	}
	r = n
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = Fn4103(m, ap, 16980983, k)
	a = m.M
	j = ao
	goto c
g:
	b = Fn4049(m, d)
	a = m.M
	if b != 0 {
		goto o
	}
	o = 0
p:
	if d == C {
		j = o
		goto c
	}
	P = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if Q == P {
		R = P
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = ak
q:
	if R == 0 {
		goto r
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	S = am + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	if p == al {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	j = o
	goto c
m:
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&64 == 0 {
		goto n
	}
	d = c
	C = c
	goto g
o:
	i = 0
	e = Fn4054(m, b)
	a = m.M
	if e == 0 {
		f = i
		goto b
	}
	l = Fn4048(m, b)
	a = m.M
	if l != 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = i
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		goto h
	}
	f = i
b:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if J == 0 {
		goto t
	}
	Fn2361(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if K == 0 {
		goto u
	}
	Fn2361(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if L == 0 {
		goto v
	}
	Fn2361(m, L)
	a = m.M
v:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	N = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if N == 0 {
		goto w
	}
	Fn2361(m, N)
	a = m.M
w:
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if O == 0 {
		goto x
	}
	Fn2361(m, O)
	a = m.M
x:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn2361(m, b)
	a = m.M
	o = f
	goto p
h:
	Fn2144(m, e)
	a = m.M
	f = i
	goto b
s:
	ai = Fn2170(m, e, 16947913, l)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	if !(ai <= -1) {
		f = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = i
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = i
		goto b
	}
	goto h
r:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	V = t + 88
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	if g != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d
j:
	j = o
	goto c
a:
	goto j
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an == 0 {
		goto z
	}
	u = t + 88
	W = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	Fn1104(m, g, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	if q == W {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(t+88))) = d
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, y, g, h, z, al, i, am, k, an, A, B, l, C, D, ao int32
	var n, ap, E, aq, ar, as, at, o, p, F, j, q, r, G, H, I int32
	var s, J, au, K, t, u, av, aw, ax, ay, az, L, v, aA, aB, aC int32
	var aD, e, N, O, P, Q, R, aE, aF, aG, d, S, aH, w, b, T int32
	var U, V, W, aI, X, c, Y, aJ, aK, Z, aa, aL, aM, ab, aN, aO int32
	var ac, ad, aP, aQ, aR, aS, aT, ae, af, ag, ah, x, ai, aU, aj, aV int32
	var f int32
	_, _ = at, az
	ak = m.G0
	y = 16
	g = ak - y
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = 20434968
	al = m.G0
	i = al - y
	m.G0 = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if am&2 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if k == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if an == z {
		o = k
		goto f
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(h+172)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 2 {
		goto e
	}
	l = A + 20
	C = B + -1
p:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D+85))))
	if ao&2 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(D+448)))
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ap == z {
		o = n
		goto f
	}
g:
	E = C + -1
	if E != 0 {
		l = l + 4
		C = E
		goto p
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = Fn4103(m, as, 16923199, i)
	a = m.M
	o = ar
f:
	m.G0 = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(o+12)))
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	if p == j {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != j {
		goto s
	}
	u = 1
i:
	if u != 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = Fn4103(m, ay, 16784542, g)
	a = m.M
	f = ax
a:
	m.G0 = g + 16
	return f
h:
	L = 20
	v = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if v == aA {
		goto t
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn3052(m, 16885718)
	a = m.M
	if e == aB {
		goto c
	}
	Fn4107(m, aD, aC, e)
	a = m.M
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
c:
	f = 0
	goto a
d:
	u = t
	goto i
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if I < 1 {
		t = H
		goto d
	}
	s = q + 16
	J = I
u:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if au == j {
		goto v
	}
	K = J + -1
	if K == 0 {
		t = H
		goto d
	}
	s = s + 4
	J = K
	goto u
w:
	t = base.B2i32(j == 20217688)
	goto d
s:
	G = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if G != 0 {
		r = G
		goto r
	}
	goto w
v:
	u = 1
	goto i
t:
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if !(Q <= R^2147483647) {
		aE = *(*int32)(unsafe.Add(a, _consts[0]))
		aF = Fn1132(m, aE)
		a = m.M
		f = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	d = R + Q
	if -1 < d {
		goto x
	}
	Fn4147(m, 16961284, 807)
	a = m.M
	c = 0
j:
	if c == 0 {
		f = 0
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y < 1 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	Z = aK * Y
	if Z == 0 {
		goto k
	}
	aa = 12
	aL = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	base.MemoryCopy(m, aL, aM, Z)
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ab < 1 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	ac = aO * ab
	if ac == 0 {
		goto l
	}
	ad = 12
	aP = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	base.MemoryCopy(m, aP+aR*aS, aT, ac)
l:
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = c + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = c + -4
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aU&3
	aj = ae + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	f = c
	goto a
x:
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aH = base.I32_div_s(int32(2147483647), S)
	if aH < d {
		goto b
	}
	w = 0
	b = Fn2624(m, aG, w)
	a = m.M
	if b == w {
		X = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	c = b
	goto j
m:
	c = X
	goto j
b:
	aI = Fn4137(m)
	a = m.M
	X = aI
	goto m
y:
	T = S * d
	if -1 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
A:
	U = Fn2362(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	if U != 0 {
		goto z
	}
	goto n
	goto n
}
func Fn5603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, s, t, u, i, j, X, Y, v, e, w, x, y int32
	var z, l, A, Z, B, aa, n, C, ab, ac, k, D, o, E, F, G int32
	var H, f, ad, ae, af, I, J, ag, p, ah, c, q, K, L, g, ai int32
	var aj, N, ak, O, r, al, am, h, P, Q, R, S, d int32
	var an, ao, ap int64
	var T float64
	U = m.G0
	b = U - 48
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if V != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = b + 48
	return d
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if W == 0 {
		goto h
	}
	s = l1 + 4
	t = 0
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if j == u {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))) = Y + -1
	Fn2197(m, j)
	a = m.M
	e = j
j:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	l = e + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	A = e + -4
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | Z&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = t
	*(*int32)(unsafe.Add(a, uint32(e+8))) = t
	B = w + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	n = e
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	C = -1
	if n == 0 {
		d = C
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ac = Fn5618(m, ab, 2370, l1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == 0 {
		H = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		d = C
		goto a
	}
	o = -1
	E = D + o
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E == 0 {
		R = o
		S = k
		goto c
	}
	d = o
	goto a
c:
	Fn2144(m, S)
	a = m.M
	d = R
	goto a
b:
	f = 16
	ad = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = 32
	an = *(*int64)(unsafe.Add(a, uint32(l0+I)))
	ao = *(*int64)(unsafe.Add(a, uint32(l0+f)))
	T = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	J = 24
	ap = *(*int64)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(b+I))) = H
	*(*float64)(unsafe.Add(a, uint32(b+J))) = base.F64_mul(T, base.F64_convert_i64_s(ap))
	*(*float64)(unsafe.Add(a, uint32(b+f))) = base.F64_mul(T, base.F64_convert_i64_s(ao))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = m.G0
	p = ag - f
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn868(m, ah, ae, 17038988, b)
	a = m.M
	m.G0 = p + f
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	if c != 0 {
		goto l
	}
	d = -1
	goto a
h:
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
m:
	G = 20198636
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = G
	H = G
	goto b
n:
	n = u
	goto k
i:
	v = Fn4220(m, 20187664)
	a = m.M
	if v == 0 {
		goto n
	}
	e = v
	goto j
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if aj&33554432 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
o:
	ak = *(*int32)(unsafe.Add(a, uint32(g+16)))
	O = g + 8
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak <= r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = r + 1
	al = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(al+r<<2))) = c
	h = 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		d = h
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		d = h
		goto a
	}
	R = h
	S = c
	goto c
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	h = -1
	goto f
p:
	am = Fn1566(m, g, c)
	a = m.M
	h = am
	goto f
}
func Fn5649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, g, D, h, i, c, j, k, E, F, G, H, l, d, n, e int32
	var o, p, I, b, f, q, r, J, K, s, L, N, O, t, P, u int32
	var Q, v, R, S, w, T, x, U, y, V, W, z, X, Y, A, Z int32
	var aa, B, ab int32
	_ = G
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if C != 0 {
		goto d
	}
	i = 0
	c = l2
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	k = j + c
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if k <= E {
		goto c
	}
	if j < 1073741823-c {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn1132(m, F)
	a = m.M
	return -1
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	D = base.B2i32(g == -1)
	if g == -1 {
		goto g
	}
	h = l2
h:
	i = D
	c = h
	goto e
g:
	h = l2 + 9
	goto h
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = I + 16
	if i == 0 {
		goto i
	}
	f = l0 + 36
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = q
	r = b + q
	J = -2
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(r))) = -72340172838076674
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 9
i:
	if 7 < l2 {
		goto j
	}
	if l2 < 1 {
		goto a
	}
	s = l0 + 36
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b+L))) = uint8(N)
	if l2 == 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	*(*uint8)(unsafe.Add(a, uint32(b+O+t))) = uint8(P)
	if l2 == 2 {
		goto a
	}
	u = l0 + 36
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	*(*uint8)(unsafe.Add(a, uint32(b+Q+v))) = uint8(R)
	if l2 == 3 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	*(*uint8)(unsafe.Add(a, uint32(b+S+w))) = uint8(T)
	if l2 == 4 {
		goto a
	}
	x = l0 + 36
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = 4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+U+y))) = uint8(V)
	if l2 == 5 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	z = 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+W+z))) = uint8(X)
	if l2 == 6 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	A = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	*(*uint8)(unsafe.Add(a, uint32(b+Y+A))) = uint8(Z)
a:
	B = l0 + 36
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + l2
	return l2
f:
	H = base.I32_div_s(k, int32(2))
	l = H * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l
	d = l0 + 32
	n = Fn779(m, d, l)
	a = m.M
	if -1 < n {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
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
	if 0 <= n {
		goto c
	}
	return -1
j:
	if l2 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, b+aa, l1, l2)
	goto a
}
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, aq, p, A, h, ar, as, at, B, au, C, q, D, r, E int32
	var av, aw, ax, ay, F, s, G, t, H, I, az, j, aA, J, K, aB int32
	var L, aC, N, O, aD, P, aE, aF, aG, Q, R, aH, k, aI, aJ, aK int32
	var e, aL, l, aM, n, aN, o, aO, u, f, S, T, U, V, v, W int32
	var X, Y, w, Z, aa, aP, i, ab, aQ, aR, c, ac, aS, ad, aT, ae int32
	var af, x, ag, ah, aU, aV, aW, ai, aX, aY, d, y, aj, ak, aZ, a0 int32
	var al, a1, a2, a3, a4, am, a5, a6, a7, a8, an, a9, ba, bb, bc, bd int32
	var be, bf, ao, bg, z, g int32
	_, _, _ = ax, aJ, aV
	ap = m.G0
	b = ap - 48
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if aq != 0 {
		g = 0
		goto b
	}
	p = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ar = Fn5677(m, A, l1, h)
	a = m.M
	if ar < 0 {
		g = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if as < 4 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if at != 0 {
		goto k
	}
	q = 1
	D = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	E = r + q
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if E <= av {
		j = r
		goto f
	}
	if r < q^1073741823 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = Fn1132(m, aw)
	a = m.M
	g = p
b:
	m.G0 = b + 48
	return g
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aG = 112
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aG)
	Q = 16
	R = b + Q | 1
	aH = m.G0
	k = aH - Q
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = Fn12661(m, R, 29, 17055605, aI)
	a = m.M
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(R+28))) = uint8(aK)
	m.G0 = k + 16
	e = b + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 0 {
		goto o
	}
	ab = e - e
p:
	c = ab
g:
	ac = b + 16
	aS = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aS != 0 {
		goto q
	}
	af = 0
	x = c
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ah = ag + x
	aU = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ah <= aU {
		goto h
	}
	if ag < 1073741823-x {
		goto s
	}
	aV = Fn4137(m)
	a = m.M
	z = -1
i:
	g = z >> 31
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	au = base.B2i32(B == -1)
	if B == -1 {
		goto t
	}
	C = 1
u:
	q = C
	D = au
	goto l
t:
	C = 10
	goto u
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	J = aA + 16
	if D == 0 {
		O = j
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = j
	K = J + j
	aB = -2
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(K))) = -72340172838076674
	L = l0 + 36
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aC + 9
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = N
v:
	aD = 148
	*(*uint8)(unsafe.Add(a, uint32(J+O))) = uint8(aD)
	P = l0 + 36
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
	g = 0
	goto b
m:
	ay = base.I32_div_s(E, int32(2))
	F = ay * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = F
	s = l0 + 32
	G = Fn779(m, s, F)
	a = m.M
	if -1 < G {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, t)
	a = m.M
e:
	if G < 0 {
		g = p
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	j = az
	goto f
n:
	if 255 < h {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(h)
	aQ = 113
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aQ)
	c = 2
	goto g
d:
	ab = i - e
	goto p
c:
	S = f + -5
	T = f + -4
x:
	U = 4
	V = S + U
	v = T + U
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = v
		goto x
	}
	Y = V
	w = v
y:
	Z = 1
	aa = Y + Z
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP != 0 {
		Y = aa
		w = w + Z
		goto y
	}
	i = aa
	goto d
o:
	l = b + 17
	if l&3 == 0 {
		f = l
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aM == 0 {
		i = l
		goto d
	}
	n = b + 18
	if n&3 == 0 {
		f = n
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aN == 0 {
		i = n
		goto d
	}
	o = b + 19
	if o&3 == 0 {
		f = o
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aO == 0 {
		i = o
		goto d
	}
	u = b + 20
	if u&3 != 0 {
		i = u
		goto d
	}
	f = u
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = h
	aR = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aR)
	c = 5
	goto g
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aT = base.B2i32(ad == -1)
	if ad == -1 {
		goto z
	}
	ae = c
A:
	af = aT
	x = ae
	goto r
z:
	ae = c + 9
	goto A
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	d = aY + 16
	if af == 0 {
		goto B
	}
	y = l0 + 36
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = aj
	ak = d + aj
	aZ = -2
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(ak))) = -72340172838076674
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 9
B:
	if 7 < c {
		goto C
	}
	if c < 1 {
		goto a
	}
	al = l0 + 36
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(d+a1))) = uint8(a2)
	if c == 1 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	*(*uint8)(unsafe.Add(a, uint32(d+a3+1))) = uint8(a4)
	if c == 2 {
		goto a
	}
	am = l0 + 36
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	*(*uint8)(unsafe.Add(a, uint32(d+a5+2))) = uint8(a6)
	if c == 3 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	*(*uint8)(unsafe.Add(a, uint32(d+a7+3))) = uint8(a8)
	if c == 4 {
		goto a
	}
	an = l0 + 36
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	*(*uint8)(unsafe.Add(a, uint32(d+a9+4))) = uint8(ba)
	if c == 5 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	*(*uint8)(unsafe.Add(a, uint32(d+bb+5))) = uint8(bc)
	if c == 6 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	*(*uint8)(unsafe.Add(a, uint32(d+bd+6))) = uint8(be)
a:
	ao = l0 + 36
	bg = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bg + c
	z = c
	goto i
s:
	aW = base.I32_div_s(ah, int32(2))
	ai = aW * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ai
	aX = Fn780(m, l0+32, ai)
	a = m.M
	if 0 <= aX {
		goto h
	}
	z = -1
	goto i
C:
	if c == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, d+bf, ac, c)
	goto a
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, f, C, b, k, c, D, o, E, p, q, r, F, s, l, d int32
	var G, t, H, u, v, I, g, h, i, w, J, K, L, x, N, y int32
	var n, O, j, z, A, P, Q, e int32
	B = m.G0
	f = B - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	k = C - b
	if k < 1 {
		goto e
	}
	if k < l3 {
		goto f
	}
	c = l3
g:
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	base.MemoryCopy(m, l2, D+b, c)
h:
	o = l1 + 92
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	p = E + c
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = l3 - c
	if q != 0 {
		goto i
	}
	e = 0
a:
	m.G0 = f + 16
	return e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	x = i - L
	if x < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	N = m.G0
	y = 16
	n = N - y
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn868(m, O, w, 16890720, f)
	a = m.M
	m.G0 = n + y
	if j != 0 {
		goto k
	}
	e = -1
	goto a
l:
	e = 0
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, K, 16921336)
	a = m.M
	e = -1
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if w != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4116(m, J, 16950429)
	a = m.M
	e = -1
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if 0 <= I {
		goto m
	}
	g = l2 + c
	h = q
	i = p
	goto b
e:
	r = l1 + 100
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F <= -1 {
		g = l2
		h = l3
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = s
	l = s - b
	if l < 1 {
		g = l2
		h = l3
		i = b
		goto b
	}
	if l < l3 {
		goto n
	}
	d = l3
o:
	if d == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	base.MemoryCopy(m, l2, G+b, d)
p:
	t = l1 + 92
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = H + d
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = l3 - d
	if v == 0 {
		goto l
	}
	g = l2 + d
	h = v
	i = u
	goto b
f:
	c = k
	goto g
n:
	d = l
	goto o
c:
	Q = Fn5695(m, l0, l1, g, h)
	a = m.M
	e = Q
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = P
	goto c
}
func Fn5728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, c, d, B, C, D, E, F, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto b
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if i == 0 {
		goto d
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if k == 0 {
		goto e
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if n == 0 {
		goto f
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		goto g
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if r == 0 {
		goto h
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if t == 0 {
		goto i
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	if v == 0 {
		goto j
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if x == 0 {
		goto k
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != 0 {
		goto l
	}
	return 0
a:
	return b
l:
	A = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c+-1 < A {
		b = A
		goto a
	}
	d = c<<2 + z + -4
	B = c
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = 0
	F = B + -1
	if E < F {
		d = d + -4
		B = F
		goto m
	}
	b = E
	goto a
}
func Fn5750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, k, E, F, c, l, n, o, d, f, g, G, p, q, e int32
	var r, H, I, s, t, u, J, v, K, w, h, i, x, L, N, y int32
	var z, A, O, B, C, P, Q, R, j int32
	_ = R
	D = m.G0
	b = D - 16
	m.G0 = b
	k = l0 + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn4674(m, k, 2441, b+4)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F != 0 {
		j = 20198636
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != l {
		h = c
		i = l
		goto b
	}
	n = c << 1
	o = 8
	if o < n {
		goto e
	}
	d = o
f:
	if d == c {
		h = c
		i = c
		goto b
	}
	f = Fn2363(m, d, 4)
	a = m.M
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = G - p
	if g < q {
		goto h
	}
	e = q
i:
	if e < 1 {
		s = g
		goto j
	}
	r = e << 2
	if r == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, f, H+p<<2, r)
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = I
j:
	t = s - e
	if t < 1 {
		goto c
	}
	u = t << 2
	if u == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, f+e<<2, J, u)
c:
	v = l0 + 20
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2365(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = w
	h = w
	i = d
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		y = h
		z = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	y = L
	z = N
l:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = y + A
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	B = l0 + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(O+C<<2))) = l1
	P = base.I32_rem_s(C+A, z)
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	j = 20198636
a:
	m.G0 = b + 16
	return j
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1132(m, Q)
	a = m.M
	j = 0
	goto a
e:
	d = n
	goto f
h:
	e = g
	goto i
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, i, S, T, U, V, W, s, j, k, t, u, v, b, c, X int32
	var w, x, Y, y, f, Z, z, A, aa, ab, ac, l, n, o, p, B int32
	var C, D, E, F, q, G, H, ad, I, d, r, ae, J, K, g, L int32
	var N, h, O, P, Q, af, ag, e int32
	R = m.G0
	i = R - 16
	m.G0 = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+148)))
	if U != 2468 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V == 0 {
		goto b
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(W)
l:
	e = 0
a:
	m.G0 = i + 16
	return e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = l1 + 16
	if j == 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	if s == 1 {
		v = j
		goto f
	}
e:
	k = 0
	t = 1
	u = Fn4244(m, j, s, l2, k, 20443272, t, t, k, k, i+12)
	a = m.M
	if u != 0 {
		v = u
		goto f
	}
	e = -1
	goto a
f:
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto m
	}
	X = Fn5793(m, l0, b)
	a = m.M
	if !(0 <= X) {
		e = -1
		goto a
	}
g:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(ag)
	goto l
m:
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&32 == 0 {
		goto n
	}
	if w&64 != 0 {
		goto o
	}
	x = 28
p:
	y = c + x
q:
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if z&268435456 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if A&64 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aa != f {
		goto c
	}
	if A&32 == 0 {
		goto r
	}
	l = b + 20
i:
	n = 0
	if f == n {
		q = n
		goto j
	}
	o = l
	p = y
	B = f
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != D {
		goto t
	}
	E = 1
	F = B + -1
	if F != 0 {
		o = o + E
		p = p + E
		B = F
		goto s
	}
	q = n
j:
	if q == 0 {
		goto g
	}
c:
	G = -1
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if ad != 0 {
		goto u
	}
	I = 16797991
v:
	d = Fn3052(m, I)
	a = m.M
	if d != 0 {
		goto w
	}
	Q = -1
x:
	if Q != 0 {
		e = G
		goto a
	}
	af = Fn5793(m, l0, b)
	a = m.M
	if af < 0 {
		e = G
		goto a
	}
	goto g
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	y = Y
	goto q
o:
	x = 20
	goto p
h:
	if z&134217728 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ac != f {
		goto c
	}
	l = b + 16
	goto i
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = ab
	goto i
t:
	q = C - D
	goto j
u:
	I = 16835385
	goto v
w:
	r = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	if H != 0 {
		goto y
	}
	J = ae
z:
	K = 0
	g = Fn3416(m, d, J, 1, K, K)
	a = m.M
	if g != 0 {
		goto A
	}
	h = -1
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	Q = h
	goto x
A:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		h = r
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		h = r
		goto d
	}
	Fn2144(m, g)
	a = m.M
	h = r
	goto d
y:
	J = H
	goto z
}
func Fn6573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, r, e, O, P, Q, b, R, S, T, s, U, t, V, W, X int32
	var d, h, u, Y, Z, aa, v, ab, ac, ad, w, ae, x, i, c, af int32
	var ag, y, z, f, j, A, k, l, B, C, D, n, E, ah, F, o int32
	var p, ai, aj, G, H, g, I, J, ak, al, K, am, L, q int32
	_, _ = U, X
	N = m.G0
	r = 16
	e = N - r
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&r != 0 {
		goto f
	}
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20198636 {
		goto g
	}
	s = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16782670
	U = Fn4103(m, R, 16847981, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = e + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4103(m, W, 16940642, e)
	a = m.M
	q = V
	goto d
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	s = T
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[125]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af<<8|c&127<<1)+uint32(_consts[126]))))
	y = c
	z = ag
p:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[127]))))
	if l0 == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20198044 {
		g = f
		goto b
	}
	A = 20198044
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		g = f
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	if G == 255 {
		goto t
	}
	H = G
u:
	g = H
b:
	I = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[128])))
	J = Fn12685(m, I)
	a = m.M
	if -1 < J {
		goto v
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, al, 16900328)
	a = m.M
	L = ak
w:
	q = L
	goto d
k:
	if h == 0 {
		goto x
	}
	if d&64 != 0 {
		goto y
	}
	v = 28
z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = ab
	goto a
j:
	if h == 0 {
		goto A
	}
	if d&64 != 0 {
		goto B
	}
	u = 28
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = Y
	goto a
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	c = aa
	goto a
B:
	u = 20
	goto C
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	c = ad
	goto a
y:
	v = 20
	goto z
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = ae
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
D:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah == A {
		goto E
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto D
F:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto F
E:
	p = 1
	goto e
t:
	H = f
	goto u
v:
	K = 0
	am = Fn3050(m, I, J, 1, K, K)
	a = m.M
	L = am
	goto w
}
func Fn6576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, r, f, K, L, N, b, O, P, Q, s, R, t, S, T, U int32
	var d, h, u, V, W, X, v, Y, Z, aa, w, ab, x, i, c, ac int32
	var ad, y, z, g, j, A, k, l, B, C, D, n, E, ae, F, o int32
	var p, af, G, ag, H, I, e, ah, q int32
	_, _ = R, U
	J = m.G0
	r = 16
	f = J - r
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto f
	}
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20198636 {
		goto g
	}
	s = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16951132
	R = Fn4103(m, O, 16847981, b)
	a = m.M
	m.G0 = b + 16
	q = 0
d:
	m.G0 = f + 16
	return q
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if t == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = Fn4103(m, T, 16941461, f)
	a = m.M
	q = S
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	s = Q
	goto h
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = d & 32
	switch int32(uint32(d)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if h == 0 {
		goto l
	}
	if d&64 != 0 {
		goto m
	}
	w = 28
n:
	x = l1 + w
o:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1114111 < uint32(i) {
		y = i
		z = 0
		goto p
	}
	c = i
a:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[125]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<8|c&127<<1)+uint32(_consts[126]))))
	y = c
	z = ad
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(z*9)+uint32(_consts[129]))))
	if l0 == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 20198044 {
		e = g
		goto b
	}
	A = 20198044
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto q
	}
	l = j
r:
	if l != A {
		goto s
	}
	p = 1
e:
	if p != 0 {
		e = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = m.T0[af].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if ag != 0 {
		goto t
	}
	e = 0
b:
	ah = Fn1648(m, e)
	a = m.M
	q = ah
	goto d
k:
	if h == 0 {
		goto u
	}
	if d&64 != 0 {
		goto v
	}
	v = 28
w:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l1+v))))
	c = Y
	goto a
j:
	if h == 0 {
		goto x
	}
	if d&64 != 0 {
		goto y
	}
	u = 28
z:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	c = V
	goto a
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	c = X
	goto a
y:
	u = 20
	goto z
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	c = aa
	goto a
v:
	v = 20
	goto w
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = ab
	goto o
m:
	w = 20
	goto n
c:
	p = o
	goto e
q:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
A:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if ae == A {
		goto B
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto A
C:
	o = 0
	goto c
s:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto r
	}
	goto C
B:
	p = 1
	goto e
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	if H == 255 {
		goto D
	}
	I = H
E:
	e = I
	goto b
D:
	I = g
	goto E
}
func Fn6579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, b, y, z, A, d, B, C, D, j, E, k, F, G int32
	var H, g, i, l, I, J, K, n, L, N, O, o, P, p, Q, f int32
	var h, R, q, r, S, s, t, T, U, u, V, v, W, X, e int32
	_, _ = E, H
	w = m.G0
	c = w - 288
	m.G0 = c
	if uint32(l2+-1) < 2 {
		goto c
	}
	x = Fn4245(m, 16922543, l2, 1, 2)
	a = m.M
	if x != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = c + 288
	return e
c:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 != 0 {
		goto f
	}
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if b != 20198636 {
		goto g
	}
	j = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16867139
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(d))) = 16922543
	E = Fn4103(m, B, 16847981, d)
	a = m.M
	m.G0 = d + 16
	e = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Fn4103(m, G, 16941849, c)
	a = m.M
	e = F
	goto a
g:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	j = D
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	i = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if i == 0 {
		goto l
	}
	if g&64 != 0 {
		goto m
	}
	o = 28
n:
	p = b + o
o:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	f = Q
b:
	if l2 < 2 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R = Fn6580(m, l0, f, c+16, 256, 0)
	a = m.M
	if R != 0 {
		goto d
	}
	if h == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	e = h
	goto a
k:
	if i == 0 {
		goto q
	}
	if g&64 != 0 {
		goto r
	}
	n = 28
s:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b+n))))
	f = L
	goto b
j:
	if i == 0 {
		goto t
	}
	if g&64 != 0 {
		goto u
	}
	l = 28
v:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	f = I
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(b+28)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	f = K
	goto b
u:
	l = 20
	goto v
q:
	N = *(*int32)(unsafe.Add(a, uint32(b+28)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	f = O
	goto b
r:
	n = 20
	goto s
l:
	P = *(*int32)(unsafe.Add(a, uint32(b+28)))
	p = P
	goto o
m:
	o = 20
	goto n
e:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, X, 16922140)
	a = m.M
	e = W
	goto a
d:
	s = c + 16
	t = Fn12685(m, s)
	a = m.M
	if -1 < t {
		goto w
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, U, 16900328)
	a = m.M
	v = T
x:
	e = v
	goto a
p:
	r = 0
	S = Fn6580(m, l0, f, c+16, 256, r)
	a = m.M
	if S == r {
		goto e
	}
	goto d
w:
	u = 0
	V = Fn3050(m, s, t, 1, u, u)
	a = m.M
	v = V
	goto x
}
func Fn6718(m *base.Module, l0 int32) {
	a := m.M
	var aj, e, y, z, ak, al, am, A, an, ao, h, i, ap, aq, B, d int32
	var C, D, E, F, G, n, H, ar, I, as, b, at, J, K, L, N int32
	var au, f, O, av, aw, c, ax, o, ay, az, aA, P, Q, aB, p, aC int32
	var q, r, aD, aE, aF, R, S, aG, s, aH, t, aI, aJ, aK, T, U int32
	var aL, u, j, aM, v, aN, aO, aP, V, W, aQ, w, aR, g, k, aS int32
	var X, x, Y, Z, aa, ab, ac, ad, ae, af, aT, aU, ag, l, ah, ai int32
	aj = m.G0
	e = aj - 32
	m.G0 = e
	y = l0 + 58
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z&1 == 0 {
		goto b
	}
	ak = z & 254
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	A = am + 88
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = al
	ao = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	if i == ao {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117]))) = aq + -1
	Fn2197(m, i)
	a = m.M
	d = i
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	H = d + -4
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ar&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = C
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	I = D + 3824
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	b = d
l:
	if b == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(at+12)))
	K = Fn12692(m, J, 46)
	a = m.M
	if K != 0 {
		goto m
	}
	L = J
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	N = e + 16
	au = m.G0
	f = au - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	O = f + 12
	Fn2994(m, O)
	a = m.M
	av = Fn3065(m, O, 16947870, N)
	a = m.M
	if -1 < av {
		goto o
	}
	Fn2998(m, f+12)
	a = m.M
	c = 0
p:
	m.G0 = f + 48
	if c == 0 {
		goto a
	}
	ax = 20294200
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ay&32 != 0 {
		goto q
	}
	if o == 20193232 {
		goto r
	}
	az = Fn2627(m, o, 20193232)
	a = m.M
	if az == 0 {
		goto s
	}
r:
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aA, 16792923)
	a = m.M
	p = -1
e:
	if p < 0 {
		goto a
	}
	aC = 20289232
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aD&32 != 0 {
		goto t
	}
	if r == 20193232 {
		goto u
	}
	aE = Fn2627(m, r, 20193232)
	a = m.M
	if aE == 0 {
		goto v
	}
u:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aF, 16792923)
	a = m.M
	s = -1
f:
	if s < 0 {
		goto a
	}
	aH = 20290596
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if aI&32 != 0 {
		goto w
	}
	if t == 20193232 {
		goto x
	}
	aJ = Fn2627(m, t, 20193232)
	a = m.M
	if aJ == 0 {
		goto y
	}
x:
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aK, 16792923)
	a = m.M
	u = -1
g:
	if u < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if j == 0 {
		goto z
	}
	aM = 20299452
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if aN&32 != 0 {
		goto A
	}
	if v == 20193232 {
		goto B
	}
	aO = Fn2627(m, v, 20193232)
	a = m.M
	if aO == 0 {
		goto C
	}
B:
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aP, 16792923)
	a = m.M
	w = -1
h:
	if w < 0 {
		goto a
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Fn2167(m, aR, 20285692)
	a = m.M
	if g == 0 {
		goto a
	}
	k = Fn862(m, g, b)
	a = m.M
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aS = m.G0
	X = 16
	x = aS - X
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	Fn4120(m, 16982052, e, 0)
	a = m.M
	m.G0 = x + X
d:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	if c == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = aU + 88
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = an
	if l == aT {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
b:
	m.G0 = e + 32
	return
j:
	B = Fn4220(m, 20190240)
	a = m.M
	if B != 0 {
		d = B
		goto k
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto l
m:
	L = K + 1
	goto n
o:
	aw = Fn3011(m, f+12)
	a = m.M
	c = aw
	goto p
q:
	P = *(*int32)(unsafe.Add(a, _consts[130]))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = P + 1
E:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
F:
	aB = Fn1792(m, b, ax, c)
	a = m.M
	p = aB
	goto e
s:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto e
t:
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
H:
	aG = Fn1792(m, b, aC, q)
	a = m.M
	s = aG
	goto f
v:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto f
w:
	T = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = T + 1
I:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
J:
	aL = Fn1792(m, b, aH, l0)
	a = m.M
	u = aL
	goto g
y:
	Fn4147(m, 16960634, 2799)
	a = m.M
	u = -1
	goto g
A:
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = V + 1
K:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
L:
	aQ = Fn1792(m, b, aM, j)
	a = m.M
	w = aQ
	goto h
C:
	Fn4147(m, 16960634, 2799)
	a = m.M
	w = -1
	goto h
D:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
}
func Fn6806(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, e, N, O, q, b, P, Q, r, s, t, R, S, h, u, T int32
	var U, v, l, V, j, i, W, c, k, X, n, w, Y, Z, aa, x int32
	var y, o, z, ab, ac, f, g, A, B, C, ad, ae, p, af, ag, D int32
	var E, F, ah, G, H, I, ai, J, K, d int32
	_, _, _, _, _ = Y, Z, ab, ac, ai
	L = m.G0
	e = L - 32
	m.G0 = e
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&24 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = l0
a:
	m.G0 = e + 32
	return d
e:
	b = Fn2628(m, l0, 20278352)
	a = m.M
	if b == 0 {
		goto f
	}
	if b != 20198636 {
		goto g
	}
f:
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	s = Fn12692(m, r, 46)
	a = m.M
	if s != 0 {
		goto h
	}
	t = r
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	R = Fn4103(m, P, 16849176, e)
	a = m.M
	d = R
	goto a
g:
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if T&8 == S {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if v != 0 {
		goto k
	}
j:
	l = 0
	V = Fn850(m, h, b, l, l, l)
	a = m.M
	g = V
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	if g != 0 {
		goto m
	}
	d = 0
	goto a
h:
	t = s + 1
	goto i
k:
	j = 0
	i = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, j, j, j)
	a = m.M
	W = m.G0
	c = W - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if i != 0 {
		goto n
	}
	if k == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if X != 0 {
		f = 0
		goto b
	}
o:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Y = Fn4108(m, h, w, 16878702, c+16)
	a = m.M
	f = n
b:
	m.G0 = c + 64
	g = f
	goto l
n:
	if k == 0 {
		f = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aa == 0 {
		f = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	ab = Fn4133(m, h, z, 16797469, c+48)
	a = m.M
	f = o
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Z = Fn4108(m, h, w, 16878656, c)
	a = m.M
	f = n
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	ac = Fn4133(m, h, z, 16797426, c+32)
	a = m.M
	f = o
	goto b
m:
	C = g + 4
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&24 != 0 {
		d = g
		goto a
	}
	p = 0
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	E = Fn12692(m, D, 46)
	a = m.M
	if E != 0 {
		goto r
	}
	F = D
s:
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	G = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	H = Fn12692(m, G, 46)
	a = m.M
	if H != 0 {
		goto t
	}
	I = G
u:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	ai = Fn4103(m, af, 16849372, e+16)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		d = p
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		d = p
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = p
	goto a
r:
	F = E + 1
	goto s
t:
	I = H + 1
	goto u
}
func Fn6831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, A, d, am, an, ao, N, O, P, Q, ap, aq, o, ar, R int32
	var l, as, f, at, S, au, av, aw, ax, ay, B, p, az, T, aA, aB int32
	var aC, aD, aE, C, U, n, V, b, q, aF, D, g, aG, aH, aI, aJ int32
	var W, aK, aL, aM, aN, aO, aP, r, X, Y, E, s, aQ, F, h, aR int32
	var aS, aT, aU, Z, aV, aW, aX, aY, aZ, a0, t, aa, ab, u, a1, G int32
	var i, a2, a3, a4, a5, ac, a6, a7, a8, a9, ba, bb, v, H, ad, ae int32
	var w, bc, I, j, bd, be, bf, bg, af, bh, bi, bj, bk, bl, bm, x int32
	var J, ag, ah, y, bn, K, k, bo, bp, bq, br, ai, bs, bt, bu, bv int32
	var bw, bx, z, L, aj, ak, c int32
	_, _, _ = am, ay, aE
	al = m.G0
	e = al - 400
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, A)
	a = m.M
	d = e + 10
	am = 0
	an = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	N = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(d)+65)) = N
	O = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = O
	P = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(d)+130)) = P
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[139])))
	*(*uint16)(unsafe.Add(a, uint32(d)+134)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+195)) = P
	*(*uint16)(unsafe.Add(a, uint32(d)+199)) = uint16(Q)
	ap = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(d)+263)) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+325)) = N
	if A != 0 {
		Fn4781(m, A)
		a = m.M
		o = 0
		ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		R = 32
		l = *(*int32)(unsafe.Add(a, uint32(ar+R)))
		as = m.G0
		f = as - R
		m.G0 = f
		at = Fn2608(m, l)
		a = m.M
		S = Fn1801(m, at, 20294820)
		a = m.M
		if S != 0 {
			B = 0
			p = Fn1656(m, S)
			a = m.M
			if p < B {
				b = B
			} else {
				az = Fn2608(m, l)
				a = m.M
				T = Fn1801(m, az, 20294852)
				a = m.M
				if T != 0 {
					C = 0
					U = Fn1656(m, T)
					a = m.M
					if U < C {
						b = C
					} else {
						n = Fn4222(m, l, p)
						a = m.M
						if n == 0 {
							b = C
						} else {
							*(*int32)(unsafe.Add(a, uint32(n+8))) = U
							*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
							if p == 0 {
							} else {
								V = p << 2
								if V == 0 {
								} else {
									base.MemoryFill(m, n+16, int32(0), V)
								}
							}
							b = n
						}
					}
				} else {
					aA = Fn4117(m)
					a = m.M
					if aA != 0 {
						b = B
					} else {
						aB = *(*int32)(unsafe.Add(a, uint32(l+12)))
						*(*int32)(unsafe.Add(a, uint32(f)+16)) = 20294852
						*(*int32)(unsafe.Add(a, uint32(f)+20)) = aB
						aC = 0
						aD = *(*int32)(unsafe.Add(a, _consts[5]))
						aE = Fn4103(m, aD, 16858998, f+16)
						a = m.M
						b = aC
					}
				}
			}
		} else {
			au = Fn4117(m)
			a = m.M
			if au != 0 {
				b = 0
			} else {
				av = *(*int32)(unsafe.Add(a, uint32(l+12)))
				*(*int32)(unsafe.Add(a, uint32(f))) = 20294820
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
				aw = 0
				ax = *(*int32)(unsafe.Add(a, _consts[5]))
				ay = Fn4103(m, ax, 16858998, f)
				a = m.M
				b = aw
			}
		}
		m.G0 = f + 32
		if b == 0 {
			c = o
		} else {
			q = e + 10
			aF = 0
			D = Fn12685(m, q)
			a = m.M
			g = *(*int32)(unsafe.Add(a, _consts[9]))
			aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
			if aG == aF {
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
				if W == 0 {
					aM = Fn4789(m, g)
					a = m.M
					aN = *(*int32)(unsafe.Add(a, uint32(aM+76)))
					aO = Fn3094(m, aN)
					a = m.M
					aP = Fn3105(m, q, D, aO, 0)
					a = m.M
					r = aP
				} else {
					aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
					aL = Fn3079(m, q, D, W, aK)
					a = m.M
					r = aL
				}
			} else {
				aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
				aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
				aJ = Fn3050(m, q, D, aH, aI, 0)
				a = m.M
				r = aJ
			}
			if r != 0 {
				E = 0
				*(*int32)(unsafe.Add(a, uint32(b+16))) = r
				s = e + 75
				aQ = 0
				F = Fn12685(m, s)
				a = m.M
				h = *(*int32)(unsafe.Add(a, _consts[9]))
				aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
				if aR == aQ {
					Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
					if Z == 0 {
						aX = Fn4789(m, h)
						a = m.M
						aY = *(*int32)(unsafe.Add(a, uint32(aX+76)))
						aZ = Fn3094(m, aY)
						a = m.M
						a0 = Fn3105(m, s, F, aZ, 0)
						a = m.M
						t = a0
					} else {
						aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
						aW = Fn3079(m, s, F, Z, aV)
						a = m.M
						t = aW
					}
				} else {
					aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
					aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
					aU = Fn3050(m, s, F, aS, aT, 0)
					a = m.M
					t = aU
				}
				if t != 0 {
					*(*int32)(unsafe.Add(a, uint32(b+20))) = t
					u = e + 140
					a1 = 0
					G = Fn12685(m, u)
					a = m.M
					i = *(*int32)(unsafe.Add(a, _consts[9]))
					a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
					if a2 == a1 {
						ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
						if ac == 0 {
							a8 = Fn4789(m, i)
							a = m.M
							a9 = *(*int32)(unsafe.Add(a, uint32(a8+76)))
							ba = Fn3094(m, a9)
							a = m.M
							bb = Fn3105(m, u, G, ba, 0)
							a = m.M
							v = bb
						} else {
							a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
							a7 = Fn3079(m, u, G, ac, a6)
							a = m.M
							v = a7
						}
					} else {
						a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
						a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
						a5 = Fn3050(m, u, G, a3, a4, 0)
						a = m.M
						v = a5
					}
					if v != 0 {
						*(*int32)(unsafe.Add(a, uint32(b+24))) = v
						w = e + 205
						bc = 0
						I = Fn12685(m, w)
						a = m.M
						j = *(*int32)(unsafe.Add(a, _consts[9]))
						bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
						if bd == bc {
							af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
							if af == 0 {
								bj = Fn4789(m, j)
								a = m.M
								bk = *(*int32)(unsafe.Add(a, uint32(bj+76)))
								bl = Fn3094(m, bk)
								a = m.M
								bm = Fn3105(m, w, I, bl, 0)
								a = m.M
								x = bm
							} else {
								bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
								bi = Fn3079(m, w, I, af, bh)
								a = m.M
								x = bi
							}
						} else {
							be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
							bf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
							bg = Fn3050(m, w, I, be, bf, 0)
							a = m.M
							x = bg
						}
						if x != 0 {
							*(*int32)(unsafe.Add(a, uint32(b+28))) = x
							y = e + 270
							bn = 0
							K = Fn12685(m, y)
							a = m.M
							k = *(*int32)(unsafe.Add(a, _consts[9]))
							bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
							if bo == bn {
								ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
								if ai == 0 {
									bu = Fn4789(m, k)
									a = m.M
									bv = *(*int32)(unsafe.Add(a, uint32(bu+76)))
									bw = Fn3094(m, bv)
									a = m.M
									bx = Fn3105(m, y, K, bw, 0)
									a = m.M
									z = bx
								} else {
									bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
									bt = Fn3079(m, y, K, ai, bs)
									a = m.M
									z = bt
								}
							} else {
								bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
								bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
								br = Fn3050(m, y, K, bp, bq, 0)
								a = m.M
								z = br
							}
							if z != 0 {
								*(*int32)(unsafe.Add(a, uint32(b+32))) = z
								c = b
							} else {
								L = 0
								aj = *(*int32)(unsafe.Add(a, uint32(b)))
								if 1073741823 < aj {
									c = L
								} else {
									ak = aj + -1
									*(*int32)(unsafe.Add(a, uint32(b))) = ak
									if ak != 0 {
										c = L
									} else {
										Fn2144(m, b)
										a = m.M
										c = L
									}
								}
							}
						} else {
							J = 0
							ag = *(*int32)(unsafe.Add(a, uint32(b)))
							if 1073741823 < ag {
								c = J
							} else {
								ah = ag + -1
								*(*int32)(unsafe.Add(a, uint32(b))) = ah
								if ah != 0 {
									c = J
								} else {
									Fn2144(m, b)
									a = m.M
									c = J
								}
							}
						}
					} else {
						H = 0
						ad = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < ad {
							c = H
						} else {
							ae = ad + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = ae
							if ae != 0 {
								c = H
							} else {
								Fn2144(m, b)
								a = m.M
								c = H
							}
						}
					}
				} else {
					aa = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < aa {
						c = E
					} else {
						ab = aa + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = ab
						if ab != 0 {
							c = E
						} else {
							Fn2144(m, b)
							a = m.M
							c = E
						}
					}
				}
			} else {
				X = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < X {
					c = o
				} else {
					Y = X + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = Y
					if Y != 0 {
						c = o
					} else {
						Fn2144(m, b)
						a = m.M
						c = o
					}
				}
			}
		}
		m.G0 = e + 400
		return c
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, bJ, c, bK, aI, bL, bM, bN, bO, bP, ac, O, bQ, aJ, bR, bS int32
	var bT, bU, bV, ad, aK, w, aL, b, bW, aM, bX, P, Q, bY, bZ, x int32
	var b0, aN, R, aO, aP, ae, af, h, b1, S, T, b2, b3, y, b4, aQ int32
	var U, aR, aS, ag, ah, i, b5, aT, aU, b6, b7, ai, aV, b8, b9, aj int32
	var ca, V, W, cb, cc, z, cd, aW, X, ak, aX, aY, al, Y, am, j int32
	var an, ao, ap, aZ, a0, a1, ce, k, l, cf, aq, a2, cg, A, ar, as int32
	var a3, a4, B, C, a5, a6, a7, a8, d, a9, at, ba, bb, bc, ch, n int32
	var o, ci, au, bd, cj, D, av, aw, be, bf, E, F, bg, bh, bi, bj int32
	var e, bk, ax, bl, bm, bn, ck, p, q, cl, ay, bo, cm, G, az, aA int32
	var bp, bq, H, I, br, bs, bt, bu, f, bv, aB, cn, bw, co, bx, cp int32
	var Z, aa, cq, cr, J, cs, by, ab, bz, bA, aC, aD, r, bB, bC int32
	var s, aE, bD, t, aF, bE, g, bF, bG, aG, bH, K, L, N, u, aH int64
	var bI int64
	_, _, _, _, _, _ = bP, bV, b0, b4, cd, cs
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bJ = m.G0
	c = bJ - 32
	m.G0 = c
	bK = Fn2608(m, v)
	a = m.M
	aI = Fn1801(m, bK, 20294820)
	a = m.M
	if aI != 0 {
		goto A
	}
	bL = Fn4117(m)
	a = m.M
	if bL != 0 {
		b = 0
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	bP = Fn4103(m, bO, 16858998, c)
	a = m.M
	b = bN
b:
	m.G0 = c + 32
	if b == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aM = Fn1648(m, bW)
	a = m.M
	if aM == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aM
	s = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	if 1024 < uint64(s) {
		goto B
	}
	h = base.I32_wrap_i64(s)<<4 + 20252432
d:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint64(t) {
		goto C
	}
	i = base.I32_wrap_i64(t)<<4 + 20252432
e:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = i
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aT = Fn1648(m, b5)
	a = m.M
	if aT == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aU != -1 {
		goto D
	}
	b6 = Fn1648(m, -1)
	a = m.M
	ai = b6
E:
	if ai == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ai
	aV = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if aV != -1 {
		goto F
	}
	b8 = Fn1648(m, -1)
	a = m.M
	aj = b8
G:
	if aj == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aj
	g = *(*int64)(unsafe.Add(a, uint32(l1+48)))
	if 1029 < uint64(g+5) {
		goto H
	}
	j = base.I32_wrap_i64(g)<<4 + 20252432
f:
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = j
	an = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	K = *(*int64)(unsafe.Add(a, uint32(l1+72)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	aZ = -1
	a0 = Fn4864(m, K)
	a = m.M
	if a0 == 0 {
		at = aZ
		goto n
	}
	Fn2540(m, b, 7, a0)
	a = m.M
	a1 = Fn1336(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(ap), float64(1e-09)), base.F64_convert_i64_s(K)))
	a = m.M
	if a1 == 0 {
		at = aZ
		goto n
	}
	Fn2540(m, b, 10, a1)
	a = m.M
	if 18446744071 < uint64(K+9223372036) {
		goto I
	}
	ce = Fn1669(m, K*1000000000+base.I64_extend_i32_u(ap))
	a = m.M
	d = ce
g:
	if d == 0 {
		goto J
	}
	Fn2540(m, b, 13, d)
	a = m.M
J:
	if d != 0 {
		goto K
	}
	a9 = -1
L:
	at = a9
n:
	if at < 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1+88)))
	ba = -1
	bb = Fn4864(m, L)
	a = m.M
	if bb == 0 {
		ax = ba
		goto o
	}
	Fn2540(m, b, 8, bb)
	a = m.M
	bc = Fn1336(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(ao), float64(1e-09)), base.F64_convert_i64_s(L)))
	a = m.M
	if bc == 0 {
		ax = ba
		goto o
	}
	Fn2540(m, b, 11, bc)
	a = m.M
	if 18446744071 < uint64(L+9223372036) {
		goto M
	}
	ch = Fn1669(m, L*1000000000+base.I64_extend_i32_u(ao))
	a = m.M
	e = ch
h:
	if e == 0 {
		goto N
	}
	Fn2540(m, b, 14, e)
	a = m.M
N:
	if e != 0 {
		goto O
	}
	bk = -1
P:
	ax = bk
o:
	if ax < 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1+104)))
	bl = -1
	bm = Fn4864(m, N)
	a = m.M
	if bm == 0 {
		aB = bl
		goto p
	}
	Fn2540(m, b, 9, bm)
	a = m.M
	bn = Fn1336(m, base.F64_add(base.F64_mul(base.F64_convert_i32_u(an), float64(1e-09)), base.F64_convert_i64_s(N)))
	a = m.M
	if bn == 0 {
		aB = bl
		goto p
	}
	Fn2540(m, b, 12, bn)
	a = m.M
	if 18446744071 < uint64(N+9223372036) {
		goto Q
	}
	ck = Fn1669(m, N*1000000000+base.I64_extend_i32_u(an))
	a = m.M
	f = ck
i:
	if f == 0 {
		goto R
	}
	Fn2540(m, b, 15, f)
	a = m.M
R:
	if f != 0 {
		goto S
	}
	bv = -1
T:
	aB = bv
p:
	if aB < 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bw = Fn1648(m, cn)
	a = m.M
	if bw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bw
	co = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	bx = Fn1648(m, co)
	a = m.M
	if bx == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+84))) = bx
	u = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if 1024 < uint64(u) {
		goto U
	}
	r = base.I32_wrap_i64(u)<<4 + 20252432
j:
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+88))) = r
	return b
c:
	return 0
A:
	ac = 0
	O = Fn1656(m, aI)
	a = m.M
	if O < ac {
		b = ac
		goto b
	}
	bQ = Fn2608(m, v)
	a = m.M
	aJ = Fn1801(m, bQ, 20294852)
	a = m.M
	if aJ != 0 {
		goto V
	}
	bR = Fn4117(m)
	a = m.M
	if bR != 0 {
		b = ac
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	bV = Fn4103(m, bU, 16858998, c+16)
	a = m.M
	b = bT
	goto b
V:
	ad = 0
	aK = Fn1656(m, aJ)
	a = m.M
	if aK < ad {
		b = ad
		goto b
	}
	w = Fn4222(m, v, O)
	a = m.M
	if w == 0 {
		b = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	if O == 0 {
		goto q
	}
	aL = O << 2
	if aL == 0 {
		goto q
	}
	base.MemoryFill(m, w+16, int32(0), aL)
q:
	b = w
	goto b
a:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if bC != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
B:
	if 1073741823 < uint64(s) {
		goto W
	}
	bX = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	if Q == bX {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28]))) = bZ + -1
	Fn2197(m, Q)
	a = m.M
	R = Q
Y:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = base.I32_wrap_i64(s)
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(R+aO))) = aO
	h = R
	goto d
W:
	if uint64(s) < 1152921504606846976 {
		goto Z
	}
	aP = 3
aa:
	ae = Fn1646(m, aP)
	a = m.M
	if ae != 0 {
		goto ab
	}
	h = 0
	goto d
X:
	x = Fn2372(m, 16)
	a = m.M
	if x == 0 {
		b0 = Fn4137(m)
		a = m.M
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 20189268
	aN = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < aN {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = aN + 1
ac:
	Fn2197(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	R = x
	goto Y
ab:
	aE = s
	af = ae + 12
ad:
	*(*int32)(unsafe.Add(a, uint32(af))) = base.I32_wrap_i64(aE) & 1073741823
	bD = int64(uint64(aE) >> 30)
	if bD != 0 {
		aE = bD
		af = af + 4
		goto ad
	}
	h = ae
	goto d
Z:
	aP = 2
	goto aa
C:
	if 1073741823 < uint64(t) {
		goto ae
	}
	b1 = 0
	S = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	if T == b1 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[27]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[28]))) = b3 + -1
	Fn2197(m, T)
	a = m.M
	U = T
ag:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = base.I32_wrap_i64(t)
	aR = 8
	*(*int32)(unsafe.Add(a, uint32(U+aR))) = aR
	i = U
	goto e
ae:
	if uint64(t) < 1152921504606846976 {
		goto ah
	}
	aS = 3
ai:
	ag = Fn1646(m, aS)
	a = m.M
	if ag != 0 {
		goto aj
	}
	i = 0
	goto e
af:
	y = Fn2372(m, 16)
	a = m.M
	if y == 0 {
		b4 = Fn4137(m)
		a = m.M
		i = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 20189268
	aQ = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = aQ + 1
ak:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 1
	U = y
	goto ag
aj:
	aF = t
	ah = ag + 12
al:
	*(*int32)(unsafe.Add(a, uint32(ah))) = base.I32_wrap_i64(aF) & 1073741823
	bE = int64(uint64(aF) >> 30)
	if bE != 0 {
		aF = bE
		ah = ah + 4
		goto al
	}
	i = ag
	goto e
ah:
	aS = 2
	goto ai
D:
	b7 = Fn1649(m, aU)
	a = m.M
	ai = b7
	goto E
F:
	b9 = Fn1649(m, aV)
	a = m.M
	aj = b9
	goto G
H:
	if 2147483646 < uint64(g+1073741823) {
		goto am
	}
	ca = 0
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	if W == ca {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28]))) = cc + -1
	Fn2197(m, W)
	a = m.M
	X = W
ao:
	ak = base.I32_wrap_i64(g)
	aX = ak >> 31
	*(*int32)(unsafe.Add(a, uint32(X+12))) = ak ^ aX - aX
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(X+aY))) = int32(uint32(ak)>>30)&2 | aY
	j = X
	goto f
am:
	bF = g >> 63
	bG = g ^ bF - bF
	if uint64(bG) < 1152921504606846976 {
		goto ap
	}
	al = 3
aq:
	Y = Fn1646(m, al)
	a = m.M
	if Y != 0 {
		goto ar
	}
	j = 0
	goto f
an:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		cd = Fn4137(m)
		a = m.M
		j = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	aW = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = aW + 1
as:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	X = z
	goto ao
ar:
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = al<<3 | base.I32_wrap_i64(int64(uint64(g)>>62))&2
	am = Y + 12
	aG = bG
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = base.I32_wrap_i64(aG) & 1073741823
	bH = int64(uint64(aG) >> 30)
	if bH != 0 {
		am = am + 4
		aG = bH
		goto at
	}
	j = Y
	goto f
ap:
	al = 2
	goto aq
I:
	k = Fn4864(m, K)
	a = m.M
	l = Fn1649(m, ap)
	a = m.M
	if k == 0 {
		goto r
	}
	if l == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = Fn532(m, k, cf)
	a = m.M
	if aq != 0 {
		goto au
	}
	a2 = 0
	ar = a2
	as = a2
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2144(m, k)
	a = m.M
t:
	B = as
	C = ar
av:
	if l == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	if C == 0 {
		d = B
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		d = B
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		d = B
		goto g
	}
	Fn2144(m, C)
	a = m.M
	d = B
	goto g
r:
	A = 0
	if k == A {
		B = A
		C = A
		goto av
	}
	ar = A
	as = A
	goto s
au:
	cg = Fn531(m, aq, l)
	a = m.M
	ar = aq
	as = cg
	goto s
K:
	a9 = 0
	goto L
M:
	n = Fn4864(m, L)
	a = m.M
	o = Fn1649(m, ao)
	a = m.M
	if n == 0 {
		goto u
	}
	if o == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = Fn532(m, n, ci)
	a = m.M
	if au != 0 {
		goto aw
	}
	bd = 0
	av = bd
	aw = bd
v:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto w
	}
	Fn2144(m, n)
	a = m.M
w:
	E = aw
	F = av
ax:
	if o == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto l
	}
	Fn2144(m, o)
	a = m.M
l:
	if F == 0 {
		e = E
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		e = E
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		e = E
		goto h
	}
	Fn2144(m, F)
	a = m.M
	e = E
	goto h
u:
	D = 0
	if n == D {
		E = D
		F = D
		goto ax
	}
	av = D
	aw = D
	goto v
aw:
	cj = Fn531(m, au, o)
	a = m.M
	av = au
	aw = cj
	goto v
O:
	bk = 0
	goto P
Q:
	p = Fn4864(m, N)
	a = m.M
	q = Fn1649(m, an)
	a = m.M
	if p == 0 {
		goto x
	}
	if q == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = Fn532(m, p, cl)
	a = m.M
	if ay != 0 {
		goto ay
	}
	bo = 0
	az = bo
	aA = bo
y:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto z
	}
	Fn2144(m, p)
	a = m.M
z:
	H = aA
	I = az
az:
	if q == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto m
	}
	Fn2144(m, q)
	a = m.M
m:
	if I == 0 {
		f = H
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		f = H
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		f = H
		goto i
	}
	Fn2144(m, I)
	a = m.M
	f = H
	goto i
x:
	G = 0
	if p == G {
		H = G
		I = G
		goto az
	}
	az = G
	aA = G
	goto y
ay:
	cm = Fn531(m, ay, q)
	a = m.M
	az = ay
	aA = cm
	goto y
S:
	bv = 0
	goto T
U:
	if 1073741823 < uint64(u) {
		goto aA
	}
	cp = 0
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27])))
	if aa == cp {
		goto aB
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[27]))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))) = cr + -1
	Fn2197(m, aa)
	a = m.M
	ab = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(ab+12))) = base.I32_wrap_i64(u)
	bz = 8
	*(*int32)(unsafe.Add(a, uint32(ab+bz))) = bz
	r = ab
	goto j
aA:
	if uint64(u) < 1152921504606846976 {
		goto aD
	}
	bA = 3
aE:
	aC = Fn1646(m, bA)
	a = m.M
	if aC != 0 {
		goto aF
	}
	r = 0
	goto j
aB:
	J = Fn2372(m, 16)
	a = m.M
	if J == 0 {
		cs = Fn4137(m)
		a = m.M
		r = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20189268
	by = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < by {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = by + 1
aG:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 1
	ab = J
	goto aC
aF:
	aH = u
	aD = aC + 12
aH:
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(aH) & 1073741823
	bI = int64(uint64(aH) >> 30)
	if bI != 0 {
		aH = bI
		aD = aD + 4
		goto aH
	}
	r = aC
	goto j
aD:
	bA = 2
	goto aE
}
func Fn6887(m *base.Module) int32 {
	a := m.M
	var az, s, t, aA, aB, F, h, G, H, I, J, K, x, L, aC, N int32
	var aD, d, aE, y, O, j, z, P, Q, aF, i, g, aG, aH, aI, aJ int32
	var aK, k, R, aL, S, p, A, b, T, U, V, e, aM, u, aN, v int32
	var aO, w, aP, B, o, W, X, Y, Z, C, aa, ab, ac, D, ad, ae int32
	var aQ, q, f, aR, aS, aT, aU, aV, l, af, aW, ag, r, E, c, ah int32
	var ai, aj, ak, al, aX, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, n, ay int32
	az = 0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	if t == az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))) = aB + -1
	Fn2197(m, t)
	a = m.M
	h = t
q:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	x = h + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	L = h + -4
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aC&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = G
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = G
	N = H + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	d = h
r:
	if d == 0 {
		goto k
	}
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[142]))
	if y == aE {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto g
	}
	j = O
	z = y + 4
s:
	P = 61
	Q = Fn12678(m, j, P)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aF == P {
		goto t
	}
	i = 0
u:
	if i == 0 {
		goto f
	}
	g = i - j
	if -1 < g {
		goto v
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aH, 16907759)
	a = m.M
	b = aG
b:
	if b != 0 {
		goto w
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		n = T
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		goto h
	}
	n = T
a:
	return n
k:
	return 0
p:
	F = Fn4220(m, 20190240)
	a = m.M
	if F != 0 {
		h = F
		goto q
	}
	Fn1777(m, 20193444)
	a = m.M
	d = 0
	goto r
g:
	n = d
	goto a
f:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax != 0 {
		j = ax
		z = z + 4
		goto s
	}
	goto g
t:
	i = Q
	goto u
x:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
	goto f
h:
	Fn2144(m, d)
	a = m.M
	goto k
w:
	e = i + 1
	if e&3 == 0 {
		o = e
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 0 {
		goto y
	}
	f = e - e
z:
	if -1 < f {
		goto A
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aS, 16907759)
	a = m.M
	c = aR
d:
	if c != 0 {
		goto B
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = aj
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		goto h
	}
	n = aj
	goto a
v:
	if j == 0 {
		goto C
	}
	if g == 1 {
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
		b = aI*24 + 20268852
		goto b
	}
C:
	if g == 0 {
		b = 20268832
		goto b
	}
	if !(uint32(g) < 2147483631) {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, aK, 16928966)
		a = m.M
		b = aJ
		goto b
	}
	k = Fn2372(m, g+17)
	a = m.M
	if k == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = R + 1
E:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = g
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k+g+16))) = uint8(aL)
	p = k
F:
	if j == 0 {
		A = p
		goto i
	}
	if g == 0 {
		A = p
		goto i
	}
	base.MemoryCopy(m, p+16, j, g)
	b = p
	goto b
i:
	b = A
	goto b
D:
	S = Fn4137(m)
	a = m.M
	if S != 0 {
		p = S
		goto F
	}
	A = 0
	goto i
B:
	aX = Fn1839(m, d, b, c, 0, 1)
	a = m.M
	if -1 < aX {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		n = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		n = aq
		goto a
	}
	goto h
e:
	f = q - e
	goto z
c:
	W = o + -5
	X = o + -4
G:
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto G
	}
	ac = Z
	D = C
H:
	ad = 1
	ae = ac + ad
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aQ != 0 {
		ac = ae
		D = D + ad
		goto H
	}
	q = ae
	goto e
y:
	u = i + 2
	if u&3 == 0 {
		o = u
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN == 0 {
		q = u
		goto e
	}
	ay = 3
	v = i + ay
	if v&ay == 0 {
		o = v
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aO == 0 {
		q = v
		goto e
	}
	w = i + 4
	if w&3 == 0 {
		o = w
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aP == 0 {
		q = w
		goto e
	}
	B = i + 5
	if B&3 != 0 {
		q = B
		goto e
	}
	o = B
	goto c
A:
	if e == 0 {
		goto I
	}
	if f == 1 {
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		c = aT*24 + 20268852
		goto d
	}
I:
	if f == 0 {
		c = 20268832
		goto d
	}
	if !(uint32(f) < 2147483631) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[17]))
		Fn4116(m, aV, 16928966)
		a = m.M
		c = aU
		goto d
	}
	l = Fn2372(m, f+17)
	a = m.M
	if l == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20154224
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = af + 1
K:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = f
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l+f+16))) = uint8(aW)
	r = l
L:
	if e == 0 {
		E = r
		goto j
	}
	if f == 0 {
		E = r
		goto j
	}
	base.MemoryCopy(m, r+16, e, f)
	c = r
	goto d
j:
	c = E
	goto d
J:
	ag = Fn4137(m)
	a = m.M
	if ag != 0 {
		r = ag
		goto L
	}
	E = 0
	goto j
}
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, i, j, k, v, b, w, l, n, f, o, x, p, q, g int32
	var r, y, s, t, h, u, e int32
	d = 0
	c = Fn4353(m, 20296836)
	a = m.M
	if c == d {
		e = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c+12)))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
		if i == 0 {
			e = d
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(i+12)))
			b = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
			a = m.M
			if b == 0 {
				e = d
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(b+56)))
				if w != 20198636 {
				} else {
					l = *(*int32)(unsafe.Add(a, _consts[26]))
					if 1073741823 < l {
					} else {
						n = l + -1
						*(*int32)(unsafe.Add(a, _consts[26])) = n
						if n != 0 {
						} else {
							Fn2144(m, 20198636)
							a = m.M
						}
					}
					f = *(*int32)(unsafe.Add(a, uint32(b+44)))
					o = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < o {
					} else {
						*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+56))) = f
				}
				x = *(*int32)(unsafe.Add(a, uint32(b+60)))
				if x != 20198636 {
				} else {
					p = *(*int32)(unsafe.Add(a, _consts[26]))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, _consts[26])) = q
						if q != 0 {
						} else {
							Fn2144(m, 20198636)
							a = m.M
						}
					}
					g = *(*int32)(unsafe.Add(a, uint32(b+48)))
					r = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < r {
					} else {
						*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+60))) = g
				}
				y = *(*int32)(unsafe.Add(a, uint32(b+64)))
				if y != 20198636 {
				} else {
					s = *(*int32)(unsafe.Add(a, _consts[26]))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, _consts[26])) = t
						if t != 0 {
						} else {
							Fn2144(m, 20198636)
							a = m.M
						}
					}
					h = *(*int32)(unsafe.Add(a, uint32(b+52)))
					u = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < u {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
					}
					*(*int32)(unsafe.Add(a, uint32(b+64))) = h
				}
				e = b
			}
		}
	}
	return e
}
func Fn7008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, J, b, K, t, u, v, d, w, x, k, y, z, A, l, B int32
	var C, D, e, E, f, n, L, o, p, N, F, O, P, q, G, H int32
	var g, h, i, Q, c, R, S, I, r, T, U, j int32
	s = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	if s < l1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, K, 17002497)
	a = m.M
	j = s
a:
	m.G0 = b + 16
	return j
d:
	t = l1 + -1
	u = 146097
	v = base.I32_div_u_s(t, u)
	d = t - v*u
	w = 36524
	x = base.I32_div_u_s(d, w)
	k = d - x*w
	y = 65535
	z = 1461
	A = base.I32_div_u_s(k&y, z)
	l = k - A*z
	B = l & y
	C = base.I32_div_u_s(B, int32(365))
	D = C + (A<<2 + (x*100 + v*400))
	e = D + 1
	if d == 146096 {
		goto e
	}
	if B != 1460 {
		goto f
	}
e:
	g = 31
	h = D + 0
	i = 12
g:
	if l0 != 20475824 {
		goto h
	}
	Q = Fn6953(m, h, i, g, 20475824)
	a = m.M
	j = Q
	goto a
f:
	E = 65535
	f = (l - C*365) & E
	n = int32(uint32(f+50) >> 5)
	L = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[143])))
	o = L + base.B2i32(45 < uint32(f))&base.B2i32(1094 < uint32(l&E))&(base.B2i32(uint32(k) < 35064)|base.B2i32(109571 < uint32(d)))
	if o <= f {
		G = o
		H = n
		goto i
	}
	p = n + -1
	if p != 2 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	N = base.I32_rem_u_s(e, int32(400))
	F = 29
	O = base.I32_rem_u_s(e, int32(100))
	if O != 0 {
		q = F
		goto c
	}
	if N == 0 {
		q = F
		goto c
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[144])))
	q = P
c:
	G = o - q
	H = p
i:
	g = f - G + 1
	h = e
	i = H
	goto g
h:
	if l0 == 20477916 {
		c = 0
		R = Fn6954(m, h, i, g, c, c, c, c, 20198636, c, 20477916)
		a = m.M
		j = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	S = m.G0
	I = 16
	r = S - I
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = Fn868(m, T, l0, 16897951, b)
	a = m.M
	m.G0 = r + I
	j = U
	goto a
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, X, b, Y, w, Z, aa, h, ab, ac, c, ad, k, ae, l, af int32
	var x, n, ag, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ah, i, H, ai, aj, ak, e, al, am, an, I, ao, t, J, ap, K int32
	var aq, L, N, O, P, ar, Q, R, S, T, U, V, as, W, u, at int32
	var d, o, au, av, aw, p, f, ax int32
	var j int64
	_ = ao
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	Y = Fn4245(m, 16934429, l2, 1, 3)
	a = m.M
	if Y == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn516(m, Z, b+8, w)
	a = m.M
	if aa != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		P = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		P = t
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	O = b + 56
j:
	R = O
	S = aq
	T = L
	U = t
k:
	V = Fn3080(m, S, T, U, b+60, R)
	a = m.M
	if V != 0 {
		goto l
	}
	f = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = b + 56
	S = ar
	T = Q
	U = P
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 0 {
		goto p
	}
	H = c - c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ai {
		t = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aj, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934429
	ao = Fn4103(m, al, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	I = an
	goto s
i:
	O = N
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	W = 16890631
	u = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	o = Fn4648(m, W, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if o == 1 {
		av = Fn4649(m, d+8, d+4)
		a = m.M
		p = av
		goto d
	}
	aw = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = aw
	goto d
}
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4245(m, 16934335, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3080(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934335
	an = Fn4103(m, ak, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16890631
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4245(m, 16934369, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3080(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934369
	an = Fn4103(m, ak, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16890631
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, X, b, Y, w, Z, aa, h, ab, ac, c, ad, k, ae, l, af int32
	var x, n, ag, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ah, i, H, ai, aj, ak, e, al, am, an, I, ao, t, J, ap, K int32
	var aq, L, N, O, P, ar, Q, R, S, T, U, V, as, W, u, at int32
	var d, o, au, av, aw, p, f, ax int32
	var j int64
	_ = ao
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	Y = Fn4245(m, 16934443, l2, 1, 3)
	a = m.M
	if Y == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn516(m, Z, b+8, w)
	a = m.M
	if aa != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		P = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		P = t
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ap)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	O = b + 56
j:
	R = O
	S = aq
	T = L
	U = t
k:
	V = Fn3081(m, S, T, U, b+60, R)
	a = m.M
	if V != 0 {
		goto l
	}
	f = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = b + 56
	S = ar
	T = Q
	U = P
	goto k
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 0 {
		goto p
	}
	H = c - c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ai {
		t = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aj, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	ak = m.G0
	e = ak - 16
	m.G0 = e
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934443
	ao = Fn4103(m, al, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(h+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am+12)))
	I = an
	goto s
i:
	O = N
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	W = 16890631
	u = 0
	at = m.G0
	d = at - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	o = Fn4648(m, W, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	if o == 1 {
		av = Fn4649(m, d+8, d+4)
		a = m.M
		p = av
		goto d
	}
	aw = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = aw
	goto d
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4245(m, 16934352, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3081(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934352
	an = Fn4103(m, ak, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16890631
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, W, b, X, w, Y, Z, h, aa, ab, c, ac, k, ad, l, ae int32
	var x, n, af, q, g, y, z, A, B, r, C, D, E, s, F, G int32
	var ag, i, H, ah, ai, aj, e, ak, al, am, I, an, t, J, ao, K int32
	var ap, L, N, O, aq, P, Q, R, S, T, U, ar, V, u, as, d int32
	var o, at, au, av, p, f, aw int32
	var j int64
	_ = an
	v = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	if uint32(l2+-1) < 3 {
		goto f
	}
	X = Fn4245(m, 16934386, l2, 1, 3)
	a = m.M
	if X == 0 {
		f = v
		goto a
	}
f:
	w = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn516(m, Y, b+8, w)
	a = m.M
	if Z != 0 {
		f = w
		goto a
	}
	if l2 < 2 {
		O = 0
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20198636 {
		goto g
	}
	t = 0
h:
	if l2 == 2 {
		O = t
		goto e
	}
	J = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn2163(m, ao)
	a = m.M
	if K < J {
		f = J
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if K != 0 {
		goto i
	}
	N = b + 56
j:
	Q = N
	R = ap
	S = L
	T = t
k:
	U = Fn3081(m, R, S, T, b+60, Q)
	a = m.M
	if U != 0 {
		goto l
	}
	f = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto m
	}
	Fn515(m, b+8)
	a = m.M
m:
	m.G0 = b + 64
	return f
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = b + 56
	R = aq
	S = P
	T = O
	goto k
g:
	aa = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&16 == 0 {
		goto n
	}
	c = Fn3114(m, h, b+60)
	a = m.M
	if c == 0 {
		goto o
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	H = c - c
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == ah {
		t = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ai, 16867040)
	a = m.M
o:
	f = 0
	goto a
n:
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16934386
	an = Fn4103(m, ak, 16847981, e)
	a = m.M
	m.G0 = e + 16
	f = 0
	goto a
c:
	H = i - c
	goto q
b:
	y = g + -5
	z = g + -4
t:
	A = 4
	B = y + A
	r = z + A
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = r
		goto t
	}
	E = B
	s = r
u:
	F = 1
	G = E + F
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		E = G
		s = s + F
		goto u
	}
	i = G
	goto c
p:
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto c
	}
	x = 3
	n = c + x
	if n&x == 0 {
		g = n
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		i = q
		goto c
	}
	g = q
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	I = am
	goto s
i:
	N = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	V = 16890631
	u = 0
	as = m.G0
	d = as - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	o = Fn4648(m, V, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto v
	}
	p = 20198636
d:
	m.G0 = d + 16
	f = p
	goto a
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	if o == 1 {
		au = Fn4649(m, d+8, d+4)
		a = m.M
		p = au
		goto d
	}
	av = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = av
	goto d
}
func Fn7239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, b, s, D, aw, h, ax, l, n, ay, az, E, f, F, t, G int32
	var H, I, o, aA, aB, u, J, K, L, N, O, P, v, Q, aC, R int32
	var aD, w, c, S, d, T, U, x, i, V, W, X, Y, y, aE, Z int32
	var aa, ab, aF, j, aG, p, q, aH, aI, ac, g, ad, z, ae, af, ag int32
	var r, aJ, aK, A, ah, ai, aj, ak, al, am, B, an, aL, ao, aM, k int32
	var ap, aq, ar, as, at, au, C, e int32
	av = m.G0
	b = av - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if s == 0 {
		goto i
	}
	if s != 20198636 {
		goto j
	}
i:
	c = 20309452
k:
	if c != 0 {
		goto l
	}
	e = 0
a:
	m.G0 = b + 48
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	D = 1
	aw = m.G0
	h = aw - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 32
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	if n == ax {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))) = az + -1
	Fn2197(m, n)
	a = m.M
	f = n
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	F = D
	t = f + 16
	G = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + 4
	I = 1
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		u = I
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	u = int32(uint32(aB&64) >> 6)
p:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	K = F + -1
	if K != 0 {
		F = K
		t = t + 4
		G = u
		goto o
	}
	if u == 0 {
		w = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = f + -4
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aC&3
	R = L + 3824
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	w = f
c:
	m.G0 = h + 16
	c = w
	goto k
r:
	w = 0
	goto c
m:
	E = Fn4222(m, 20216096, D)
	a = m.M
	if E != 0 {
		f = E
		goto n
	}
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	S = 0
	d = Fn873(m, 20292616, b+44, -2147483647, S)
	a = m.M
	if d != 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		e = S
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		C = x
		goto b
	}
	e = x
	goto a
b:
	Fn2144(m, c)
	a = m.M
	e = C
	goto a
s:
	i = Fn571(m, d)
	a = m.M
	if i != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= 1073741823 {
		goto u
	}
	e = 0
	goto a
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(b+Z))) = i
	aa = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	ab = 5
	aF = m.G0
	j = aF - Z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	aG = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	if q == aG {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148]))) = aI + -1
	Fn2197(m, q)
	a = m.M
	g = q
w:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	ad = ab
	z = g + 16
	ae = 0
x:
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 4
	ag = 1
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	if ae&ag != 0 {
		A = ag
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	A = int32(uint32(aK&64) >> 6)
y:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(z))) = r
	ai = ad + -1
	if ai != 0 {
		ad = ai
		z = z + 4
		ae = A
		goto x
	}
	if A == 0 {
		k = g
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	B = g + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = B
	an = g + -4
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | aL&3
	ao = aj + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = B
	k = g
e:
	m.G0 = j + 16
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		e = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		e = k
		goto a
	}
	C = k
	goto b
u:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	y = 0
	if Y == y {
		C = y
		goto b
	}
	e = y
	goto a
h:
	k = 0
	goto e
v:
	ac = Fn4222(m, 20216096, ab)
	a = m.M
	if ac != 0 {
		g = ac
		goto w
	}
	goto h
	goto h
}
func Fn7301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, X, f, b, Y, Z, g, k, z, aa, ab, ac, e, ad, ae, af int32
	var ag, ah, ai, aj, l, A, B, c, t, ak, u, al, am, h, C, an int32
	var D, E, v, ao, n, F, G, o, ap, aq, H, ar, I, as, at, J int32
	var K, au, av, w, L, N, aw, ax, O, P, Q, ay, p, az, aA, x int32
	var aB, aC, y, R, S, q, T, i, r, U, V, s, aD, aE, W, aF int32
	var aG, j int32
	_, _ = ai, ay
	d = 0
	X = m.G0
	f = X - 16
	m.G0 = f
	b = Fn743(m, d, d)
	a = m.M
	if b == 0 {
		j = d
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 131072
	Y = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == Y {
		goto q
	}
	e = Fn2167(m, l0, 20297392)
	a = m.M
	if e != 0 {
		goto r
	}
	c = 0
a:
	m.G0 = g + 16
	if c != 0 {
		goto s
	}
	t = 0
	ak = m.G0
	u = ak - 16
	m.G0 = u
	al = *(*int32)(unsafe.Add(a, _consts[149]))
	am = Fn4122(m, al)
	a = m.M
	if am == t {
		v = t
		goto h
	}
	h = Fn4125(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if C == 0 {
		goto i
	}
	an = Fn1653(m, C, u+12)
	a = m.M
	Fn4127(m)
	a = m.M
	if an != 27 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	v = 1
h:
	m.G0 = u + 16
	if v != 0 {
		goto c
	}
	i = d
d:
	if b == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	Fn2144(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	if aD != 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = b
u:
	j = i
b:
	m.G0 = f + 16
	return j
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aG = Fn744(m, b, aF)
	a = m.M
	j = aG
	goto b
v:
	if 1073741823 < q {
		goto c
	}
	W = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
s:
	if c != 20198636 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+260)))
	if ao != 0 {
		goto x
	}
	if b == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	if ap != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51]))) = 1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))) = b
z:
	j = 20198636
	goto b
q:
	z = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if z == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aa != 0 {
		c = 0
		goto a
	}
A:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, k, ac, 16920368)
	a = m.M
	c = ab
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	ad = Fn2184(m, e)
	a = m.M
	if ad != 0 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = Fn4108(m, k, ah, 16927714, g)
	a = m.M
	l = ag
C:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		c = l
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = l
	goto a
B:
	aj = Fn868(m, k, e, 16898522, f)
	a = m.M
	l = aj
	goto C
i:
	Fn4105(m, h)
	a = m.M
	v = t
	goto h
D:
	O = c + 16
	P = -1
	if P < w {
		p = w
		goto m
	}
	Q = Fn12685(m, O)
	a = m.M
	if -1 < Q {
		p = Q
		goto m
	}
	ay = Fn4137(m)
	a = m.M
	S = -1
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < S {
		goto v
	}
	if 1073741823 < q {
		i = d
		goto d
	}
	T = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		i = d
		goto d
	}
	Fn2144(m, c)
	a = m.M
	i = d
	goto d
n:
	Fn2144(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b+260)))
	ax = Fn744(m, b, aw)
	a = m.M
	j = ax
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&8 != 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, av, 16841168)
	a = m.M
	i = au
	goto d
x:
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < H {
		goto e
	}
	ar = 0
	I = H + -1
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	if I == ar {
		goto n
	}
	goto e
l:
	goto z
y:
	Fn2365(m, b)
	a = m.M
	goto l
F:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w != 0 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto e
	}
	goto n
m:
	az = *(*int32)(unsafe.Add(a, uint32(b+260)))
	aA = Fn746(m, b, p)
	a = m.M
	if aA < 0 {
		R = P
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if x == 0 {
		y = b
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if aB == 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x+20)))
	y = aC
p:
	if p == 0 {
		goto I
	}
	base.MemoryCopy(m, y+az, O, p)
I:
	R = 0
G:
	S = R
	goto E
H:
	y = x + 16
	goto p
k:
	goto u
t:
	Fn2365(m, b)
	a = m.M
	goto k
}
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, G, n, f, c, o, H, I, j, J, p, q, r int32
	var K, g, s, L, N, O, P, Q, R, t, u, v, w, x, y, z int32
	var S, T, U, A, k, V, d, h, W, X, Y, i, e int32
	var Z, l, B, C int64
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != 0 {
		goto d
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, G, 16952359)
	a = m.M
	e = F
a:
	m.G0 = b + 48
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 20198636 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	f = 0
	c = Fn873(m, 20290864, b+32, -2147483647, f)
	a = m.M
	if c == f {
		e = f
		goto a
	}
	o = 4
	H = *(*int32)(unsafe.Add(a, uint32(c+o)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&o != 0 {
		goto f
	}
	j = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, J, 16914277)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		e = j
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = j
		goto a
	}
	Fn2144(m, c)
	a = m.M
	e = j
	goto a
b:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	l = Z << 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if T&1 == 0 {
		C = l
		goto g
	}
	B = l | 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = B
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	A = 16987270
	k = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	h = Fn4648(m, A, k)
	a = m.M
	if h < k {
		i = k
		goto c
	}
	if h != 0 {
		goto h
	}
	i = 20198636
c:
	m.G0 = d + 16
	e = i
	goto a
e:
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	r = 16
	K = m.G0
	g = K - r
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + r
	s = 4
	L = *(*int32)(unsafe.Add(a, uint32(c+s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&s != 0 {
		goto i
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, P, 16924329)
	a = m.M
	t = O
j:
	m.G0 = g + 16
	if t != 0 {
		goto k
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
	Fn2144(m, c)
	a = m.M
	e = f
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = Fn4230(m, c, c+16, Q, 16914274, g+12, 0)
	a = m.M
	t = R
	goto j
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if h == 1 {
		X = Fn4649(m, d+8, d+4)
		a = m.M
		i = X
		goto c
	}
	Y = Fn4650(m, d+8, d+4, 0, h)
	a = m.M
	i = Y
	goto c
}
func Fn7465(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, c, u, v, w, d, x, i, y, j, e, k, l, n, o int32
	var p, q, h, z, f, r, s, b int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+53))))
	if u == g {
		b = g
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		if v == 0 {
			b = g
		} else {
			w = 1
			*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(w)
			d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			if d != 0 {
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
				}
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
				e = Fn873(m, 20300532, c+4, -2147483647, 0)
				a = m.M
				k = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < k {
				} else {
					l = k + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = l
					if l != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
				if e != 0 {
					n = Fn2162(m, e, 20252432, 2)
					a = m.M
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
					q = 0
					if q <= n {
						if n != 0 {
							b = q
						} else {
							h = 0
							*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(h)
							z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = 20252432
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
							f = Fn873(m, 20298988, c+8, -2147483646, h)
							a = m.M
							if f == h {
								b = -1
							} else {
								r = *(*int32)(unsafe.Add(a, uint32(f)))
								if 1073741823 < r {
								} else {
									s = r + -1
									*(*int32)(unsafe.Add(a, uint32(f))) = s
									if s != 0 {
									} else {
										Fn2144(m, f)
										a = m.M
									}
								}
								b = 0
							}
						}
					} else {
						b = -1
					}
				} else {
					b = -1
				}
			} else {
				x = 0
				i = *(*int32)(unsafe.Add(a, _consts[4]))
				y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				if x < y {
					Fn4116(m, i, 16954031)
					a = m.M
					b = -1
				} else {
					Fn4116(m, i, 16801249)
					a = m.M
					b = -1
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, f, W, X, c, Y, Z, aa, k, ab, x, y, z, A, ac, s int32
	var t, B, ad, l, C, D, ae, E, n, F, G, H, af, I, ag, J int32
	var h, ah, ai, o, aj, ak, al, u, K, am, L, an, N, e, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, O, aC, b, aD int32
	var p, q, aE, aF, i, aG, P, r, Q, R, g, aH, S, T, v, w int32
	var U, j, d int32
	_, _, _, _ = aw, az, aG, aH
	V = m.G0
	f = V - 32
	m.G0 = f
	if uint32(l2+-1) < 2 {
		goto e
	}
	W = Fn4245(m, 16895867, l2, 1, 2)
	a = m.M
	if W != 0 {
		goto e
	}
	d = 0
a:
	m.G0 = f + 32
	return d
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn507(m, X)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	E = -1
m:
	n = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	if n != -1 {
		h = n
		goto i
	}
k:
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if I == H {
		J = H
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ag
n:
	if J == 0 {
		goto o
	}
	d = 0
	goto a
i:
	if l2 < 2 {
		e = 0
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ai = m.G0
	o = ai - 16
	m.G0 = o
	aj = Fn1653(m, ah, o+12)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ak == 0 {
		u = aj
		goto p
	}
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, al, 16791302)
	a = m.M
	u = -1
p:
	m.G0 = o + 16
	if u != -1 {
		e = u
		goto c
	}
	K = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if L == K {
		N = K
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = an
q:
	if N == 0 {
		e = -1
		goto c
	}
	d = 0
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&1 == 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aa, 16951298)
		a = m.M
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(k)) {
		ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = ab * (1 - k&3)
		goto g
	}
	x = 3
	y = int32(uint32(k) >> (uint(x) % 32))
	z = k & x
	A = y<<2 + c
	ac = *(*int32)(unsafe.Add(a, uint32(A+8)))
	s = ac
	t = A + 4
	B = y + -1
r:
	if 3 < uint32(s) {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	l = ad | s<<30
	C = B + -1
	if 0 < C {
		s = l
		t = t + -4
		B = C
		goto r
	}
	if l < 0 {
		goto s
	}
	n = l * (1 - z)
	goto g
d:
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, ae, 16803312)
	a = m.M
	goto f
s:
	if uint32(z) < 2 {
		goto d
	}
	D = -2147483648
	if l == D {
		E = D
		goto m
	}
	goto d
o:
	h = -1
	goto i
c:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if !(0 < ao) {
		ap = 0
		aq = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aq, 16801249)
		a = m.M
		d = ap
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if ar != 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, at, 16925711)
		a = m.M
		d = as
		goto a
	}
	if !(uint32(e) < 3) {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		au = 0
		av = *(*int32)(unsafe.Add(a, _consts[4]))
		aw = Fn4103(m, av, 17038432, f)
		a = m.M
		d = au
		goto a
	}
	if -1 < h {
		goto t
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[4]))
		az = Fn4103(m, ay, 16938982, f+16)
		a = m.M
		d = ax
		goto a
	}
t:
	if h == 0 {
		goto u
	}
	if e != 0 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[149]))
		Fn4116(m, aB, 16837859)
		a = m.M
		d = aA
		goto a
	}
u:
	switch e + -1 {
	case 0:
		O = 12
		goto j
	case 1:
		goto v
	default:
		b = h
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	if 1029 < uint32(b+5) {
		goto x
	}
	j = b<<4 + 20252432
b:
	d = j
	goto a
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	b = aC
	goto w
v:
	O = 16
	goto j
x:
	if 2147483646 < uint32(b+1073741823) {
		goto y
	}
	aD = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27])))
	if q == aD {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[27]))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28]))) = aF + -1
	Fn2197(m, q)
	a = m.M
	r = q
A:
	Q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(r+12))) = b ^ Q - Q
	R = 8
	*(*int32)(unsafe.Add(a, uint32(r+R))) = int32(uint32(b)>>30)&2 | R
	j = r
	goto b
y:
	g = Fn2372(m, 20)
	a = m.M
	if g != 0 {
		goto B
	}
	aH = Fn4137(m)
	a = m.M
	j = 0
	goto b
z:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		aG = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	P = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = P + 1
C:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	r = i
	goto A
B:
	S = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	T = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = T + 1
D:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	v = g + 12
	w = b ^ S - S
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & 1073741823
	U = int32(uint32(w) >> 30)
	if U != 0 {
		v = v + 4
		w = U
		goto E
	}
	j = g
	goto b
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, l, c, L, i, n, o, g, w, j, p, N, x, y, q, r int32
	var O, d, e, h, P, b, z, A, B, C, D, E, Q, k, R, s int32
	var S, F, G, t, H, I, T, u, U, J, V, W, X, Y, v, Z int32
	var f int32
	_ = Y
	K = m.G0
	l = K - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	n = l1 + 16
	o = L + c
b:
	g = 0
	w = Fn4244(m, n, c, l2, g, 20490524, 1, 2, g, g, l+4)
	a = m.M
	if w == g {
		f = g
		goto a
	}
	j = w
	p = o
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	x = 20198636
	if p == 1 {
		d = x
		e = x
		goto c
	}
	y = 20198636
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q != 0 {
		goto j
	}
	r = y
k:
	if p != 2 {
		goto l
	}
	if q != 0 {
		d = y
		e = r
		goto c
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	d = O
	e = r
c:
	h = Fn571(m, N)
	a = m.M
	if h != 0 {
		goto m
	}
	f = 0
a:
	m.G0 = l + 16
	return f
h:
	i = l1 + 16
	if i == 0 {
		n = i
		o = c
		goto b
	}
	if 2 <= uint32(c+-1) {
		n = i
		o = c
		goto b
	}
	j = i
	p = c
	goto i
j:
	r = q
	goto k
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z <= 1073741823 {
		goto o
	}
	f = 0
	goto a
n:
	if e == 20198636 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
p:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	if d == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	E = 20489836
	Q = m.G0
	k = Q - 16
	m.G0 = k
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if R&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if s == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if S == E {
		v = s
		goto f
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	G = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if G < 2 {
		goto e
	}
	t = F + 20
	H = G + -1
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(I+85))))
	if T&2 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(I+448)))
	if u == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if U == E {
		v = u
		goto f
	}
g:
	J = H + -1
	if J != 0 {
		t = t + 4
		H = J
		goto s
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = Fn4103(m, X, 16923199, k)
	a = m.M
	v = W
f:
	m.G0 = k + 16
	Z = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	f = b
	goto a
o:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		f = 0
		goto a
	}
	Fn2144(m, h)
	a = m.M
	f = 0
	goto a
}
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, t, k, u, l, f, v, w, n, O, P, b, Q, R, S, h int32
	var T, x, y, z, A, U, o, p, B, V, i, C, D, W, E, c int32
	var F, G, q, X, H, Y, I, Z, aa, e, ab, r, j, J, ac, d int32
	var s, ad, ae, K, L, g int32
	_ = ae
	N = m.G0
	t = 16
	k = N - t
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	l = l1 + t
	if l == 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	if u == 2 {
		n = l
		goto l
	}
d:
	f = 0
	v = 2
	w = Fn4244(m, l, u, l2, f, 20491520, v, v, f, f, k+8)
	a = m.M
	if w == f {
		g = f
		goto a
	}
	n = w
l:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b = Fn507(m, P)
	a = m.M
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto n
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	E = -1
o:
	c = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if c != -1 {
		goto p
	}
m:
	q = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if H == q {
		I = q
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = Y
q:
	if I == 0 {
		goto h
	}
	g = q
a:
	m.G0 = k + 16
	return g
r:
	e = Fn570(m, O)
	a = m.M
	if e == 0 {
		goto b
	}
	if 536870911 < uint32(c) {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+8)))
	r = c << 2
	j = Fn2362(m, r)
	a = m.M
	if j == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
	if r == 0 {
		goto j
	}
	base.MemoryFill(m, j, int32(0), r)
j:
	J = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, J)
	a = m.M
	if d == J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = s
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	*(*int32)(unsafe.Add(a, uint32(d+8))) = e
	*(*int32)(unsafe.Add(a, uint32(d+24))) = base.B2i32(c != s) & base.B2i32(ab == s)
	g = d
	goto a
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aa, 16908635)
	a = m.M
	g = Z
	goto a
p:
	if -1 < c {
		goto r
	}
	goto h
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, S, 16951298)
		a = m.M
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(h)) {
		T = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = T * (1 - h&3)
		goto f
	}
	x = 3
	y = int32(uint32(h) >> (uint(x) % 32))
	z = h & x
	A = y<<2 + b
	U = *(*int32)(unsafe.Add(a, uint32(A+8)))
	o = U
	p = A + 4
	B = y + -1
t:
	if 3 < uint32(o) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	i = V | o<<30
	C = B + -1
	if 0 < C {
		o = i
		p = p + -4
		B = C
		goto t
	}
	if i < 0 {
		goto u
	}
	c = i * (1 - z)
	goto f
c:
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, W, 16803312)
	a = m.M
	goto e
u:
	if uint32(z) < 2 {
		goto c
	}
	D = -2147483648
	if i == D {
		E = D
		goto o
	}
	goto c
b:
	g = 0
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
i:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = Fn1132(m, ad)
	a = m.M
	goto k
s:
	Fn2365(m, j)
	a = m.M
	goto k
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, b, n, o, K, L, d, p, q, r, s, t, N, u, e, O int32
	var P, Q, v, R, w, x, y, S, h, T, U, V, W, X, z, Y int32
	var A, B, Z, c, C, D, aa, ab, i, ac, f, E, j, F, k, G int32
	var H, ad, g, I, ae, l int32
	_, _ = L, X
	J = m.G0
	b = J - 16
	m.G0 = b
	base.MemoryFill(m, l0, int32(0), int32(132))
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if n&1879048192 != 0 {
		goto e
	}
	o = Fn2362(m, n<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = o
	if o != 0 {
		goto f
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn1132(m, K)
	a = m.M
b:
	H = l0 + 100
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn2365(m, ad)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	I = l0 + 20
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae == g {
		l = g
		goto c
	}
	Fn515(m, I)
	a = m.M
	l = g
c:
	m.G0 = b + 16
	return l
f:
	d = l0 + 20
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	q = b + 12
	r = b + 8
	s = 4
	t = b + s
	N = m.G0
	u = 16
	e = N - u
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&u == p {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	v = l2 + 16
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(uint32(R)>>2) & 7
	w = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = w
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	if x&32 == w {
		goto h
	}
	if x&64 != 0 {
		goto i
	}
	y = 28
j:
	c = l2 + y
a:
	m.G0 = e + 16
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto k
	}
	if C != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aa, 16800646)
	a = m.M
	goto b
g:
	h = 0
	T = Fn516(m, l2, d, h)
	a = m.M
	if T == h {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4103(m, W, 17044730, e)
	a = m.M
	c = h
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = S
	goto a
i:
	y = 20
	goto j
l:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 0 {
		c = A
		goto a
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, Z, 16986343)
	a = m.M
	Fn515(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	c = B
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = D
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = int32(uint32(ac)>>7) & 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l4 < f {
		goto m
	}
	E = f
n:
	if l4 < 0 {
		goto o
	}
	j = E
p:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c + i*j
	if l3 < f {
		goto q
	}
	F = f
r:
	if l3 < 0 {
		goto s
	}
	k = F
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + i*k
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+64))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l2
	l = l2
	goto c
k:
	if C < 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ab, 16800697)
	a = m.M
	goto b
m:
	E = l4
	goto n
o:
	j = 0
	goto p
q:
	F = l3
	goto r
s:
	k = 0
	goto t
}
func Fn7669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, b, aY, k, y, h, Q, l, z, i, R, S, c, aZ, a0, a1 int32
	var n, a2, T, U, V, W, a3, A, B, X, a4, o, Y, Z, a5, aa int32
	var p, ab, ac, ad, a6, ae, a7, af, C, D, a8, d, a9, ba, bb, q int32
	var bc, ag, ah, ai, aj, bd, E, F, ak, be, r, al, am, bf, an, s int32
	var ao, ap, aq, bg, ar, bh, as, f, g, bi, t, bj, at, au, bk, bl int32
	var bm, bn, av, G, bo, bp, e, aw, ax, bq, ay, az, u, aA, aB, br int32
	var bs, H, bt, v, aC, I, aD, J, aE, aF, bu, w, aG, bv, K, L int32
	var bw, bx, aH, by, aI, bz, aJ, aK, bA, x, aL, aM, aN, aO, aP, bB int32
	var N, aQ, aR, O, aS, aT, aU, aV, P, aW, j int32
	_, _ = bn, bq
	aX = m.G0
	b = aX - 144
	m.G0 = b
	if l4 == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + aY + -1
g:
	h = 0
	Q = Fn4244(m, l2, l3, h, l4, 20494188, 1, 3, h, h, b)
	a = m.M
	if Q == h {
		j = h
		goto a
	}
	l = Q
	z = y
q:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 2147483647
	if z != 0 {
		goto r
	}
	f = 0
	g = R
b:
	bi = m.G0
	t = bi - 16
	m.G0 = t
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bj&2 != 0 {
		goto s
	}
	au = 16917258
t:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	bn = Fn4103(m, bm, au, t)
	a = m.M
	av = bl
u:
	m.G0 = t + 16
	G = 12
	bo = *(*int32)(unsafe.Add(a, uint32(av+G)))
	bp = m.G0
	e = bp - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if aw&1879048192 != 0 {
		goto v
	}
	ax = Fn2362(m, aw<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ax
	if ax != 0 {
		goto w
	}
v:
	bq = Fn4137(m)
	a = m.M
c:
	aF = b + 112
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	Fn2365(m, bu)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aF))) = w
	aG = b + 32
	bv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bv == w {
		K = w
		goto h
	}
	Fn515(m, aG)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	L = 0
	bw = Fn7670(m, b+12, l0+44)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(bx+88)))
	if aH == L {
		aI = L
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = by
x:
	if aI != 0 {
		aJ = L
		goto y
	}
	bz = Fn7666(m, bo, l0, b+12, bw)
	a = m.M
	aJ = bz
y:
	aK = b + 32
	bA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bA == 0 {
		goto z
	}
	Fn515(m, aK)
	a = m.M
z:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
d:
	aN = b + 116
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto A
	}
	Fn2365(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
A:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aP = b + 112
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn2365(m, bB)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(aP))) = N
	aQ = b + 132
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N
	if aR == N {
		goto B
	}
	O = aR
C:
	aS = *(*int32)(unsafe.Add(a, uint32(O+20)))
	Fn2365(m, O)
	a = m.M
	if aS != 0 {
		O = aS
		goto C
	}
B:
	aT = b + 136
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV
	if aU == aV {
		goto D
	}
	P = aU
E:
	aW = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Fn2365(m, P)
	a = m.M
	if aW != 0 {
		P = aW
		goto E
	}
D:
	j = aJ
a:
	m.G0 = b + 144
	return j
p:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto q
	}
	y = k
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if S != 0 {
		goto F
	}
	D = 0
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn507(m, a8)
	a = m.M
	if d == 0 {
		goto H
	}
	if d != 0 {
		goto I
	}
	Fn4147(m, 16960771, 714)
	a = m.M
i:
	an = -1
J:
	s = an
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	Fn2144(m, d)
	a = m.M
k:
	if s != -1 {
		f = D
		g = s
		goto b
	}
H:
	aq = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if ar == aq {
		as = aq
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = bh
K:
	if as == 0 {
		goto L
	}
	j = 0
	goto a
F:
	c = Fn507(m, S)
	a = m.M
	if c == 0 {
		goto M
	}
	if c != 0 {
		goto N
	}
	Fn4147(m, 16960771, 714)
	a = m.M
l:
	aa = -1
O:
	p = aa
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	if p != -1 {
		C = p
		goto o
	}
M:
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ae == ad {
		af = ad
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a7
P:
	if af == 0 {
		goto Q
	}
	j = 0
	goto a
o:
	if z == 1 {
		f = C
		g = R
		goto b
	}
	D = C
	goto G
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		a1 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, a1, 16951298)
		a = m.M
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a2 * (1 - n&3)
		goto m
	}
	T = 3
	U = int32(uint32(n) >> (uint(T) % 32))
	V = n & T
	W = U<<2 + c
	a3 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	A = a3
	B = W + 4
	X = U + -1
R:
	if 3 < uint32(A) {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a4 | A<<30
	Y = X + -1
	if 0 < Y {
		A = o
		B = B + -4
		X = Y
		goto R
	}
	if o < 0 {
		goto S
	}
	p = o * (1 - V)
	goto m
e:
	a5 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, a5, 16803312)
	a = m.M
	goto l
S:
	if uint32(V) < 2 {
		goto e
	}
	Z = -2147483648
	if o == Z {
		aa = Z
		goto O
	}
	goto e
Q:
	C = -1
	goto o
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+87))))
	if ba&1 == 0 {
		bb = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bb, 16951298)
		a = m.M
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		bc = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = bc * (1 - q&3)
		goto j
	}
	ag = 3
	ah = int32(uint32(q) >> (uint(ag) % 32))
	ai = q & ag
	aj = ah<<2 + d
	bd = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	E = bd
	F = aj + 4
	ak = ah + -1
T:
	if 3 < uint32(E) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	r = be | E<<30
	al = ak + -1
	if 0 < al {
		E = r
		F = F + -4
		ak = al
		goto T
	}
	if r < 0 {
		goto U
	}
	s = r * (1 - ai)
	goto j
f:
	bf = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, bf, 16803312)
	a = m.M
	goto i
U:
	if uint32(ai) < 2 {
		goto f
	}
	am = -2147483648
	if r == am {
		an = am
		goto J
	}
	goto f
L:
	f = D
	g = -1
	goto b
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if at != 0 {
		av = at
		goto u
	}
	au = 16923433
	goto t
w:
	ay = b + 32
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn7645(m, i, e+12, e+8, e+4, ay)
	a = m.M
	if u == az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		goto V
	}
	if aA == 0 {
		br = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, br, 16800646)
		a = m.M
		goto c
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bt)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto X
	}
	aC = v
Y:
	if g < 0 {
		goto Z
	}
	I = aC
aa:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ab
	}
	aD = v
ac:
	if f < 0 {
		goto ad
	}
	J = aD
ae:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
V:
	if aA < 1 {
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bs, 16800697)
	a = m.M
	goto c
X:
	aC = g
	goto Y
Z:
	I = 0
	goto aa
ab:
	aD = f
	goto ac
ad:
	J = 0
	goto ae
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, x, d, y, r, e, j, z, A, s, k, t, B, C, f, D int32
	var E, F, G, H, b, I, o, J, K, g, l, L, N, aw, ax, O int32
	var ay, P, az, Q, aA, R, aB, S, p, T, U, aC, aD, V, W, X int32
	var Y, Z, aa, ab, n, ac, ad, aE, ae, u, af, aF, ag, ah, v, aG int32
	var ai, aH, aj, aI, ak, aJ, al, q, am, an, aK, h, ao, ap, aq, ar int32
	var i, as, aL, aM, w, aN, aO, at, au, c int32
	_ = aO
	av = m.G0
	x = 16
	d = av - x
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	if y != 0 {
		g = y
		goto b
	}
	r = 0
	e = Fn3052(m, 16917040)
	a = m.M
	if e == r {
		b = r
		goto c
	}
	j = Fn3052(m, 16914661)
	a = m.M
	if j != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		b = r
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	s = 0
	if A == s {
		H = s
		goto g
	}
	b = s
c:
	if b != 0 {
		goto m
	}
	c = 0
a:
	m.G0 = d + 16
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	l = 0
	L = Fn859(m, g, d+8, 2, l)
	a = m.M
	if L != 0 {
		i = L
		goto n
	}
	N = 0
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if O == N {
		P = N
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = ay
o:
	az = Fn4118(m, P, aw)
	a = m.M
	if az == 0 {
		c = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q == 20225472 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if aA&268435456 == 0 {
		goto h
	}
	R = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aB + 88
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if p == R {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&16 != 0 {
		goto p
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	v = 0
i:
	h = v
q:
	if h == 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	ao = 0
	ap = Fn859(m, g, d+8, 2, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	if ap == 0 {
		c = ao
		goto a
	}
	i = ap
n:
	as = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != aL {
		goto r
	}
	c = i
	goto a
m:
	I = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	if o == 0 {
		g = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		g = b
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		g = b
		goto b
	}
	Fn2144(m, o)
	a = m.M
	g = b
	goto b
g:
	Fn2144(m, e)
	a = m.M
	b = H
	goto c
l:
	k = Fn4396(m, e)
	a = m.M
	if k != 0 {
		goto s
	}
	f = 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		b = f
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		b = f
		goto c
	}
	H = f
	goto g
s:
	t = Fn2167(m, k, j)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		f = t
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		f = t
		goto e
	}
	Fn2144(m, k)
	a = m.M
	f = t
	goto e
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(aG+80)))
	if ai != 0 {
		goto t
	}
	aj = 0
u:
	if aj == 0 {
		c = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aI == 20154224 {
		c = l
		goto a
	}
	ak = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	al = aJ + 88
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	if q == ak {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	aK = Fn767(m, l2)
	a = m.M
	h = aK
	goto q
p:
	V = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if W&64 != 0 {
		ab = 127
		goto v
	}
	X = 2
	Y = int32(uint32(W)>>(uint(X)%32)) & 7
	if Y == X {
		goto w
	}
	Z = 1114111
x:
	if Y == 1 {
		goto y
	}
	aa = Z
z:
	ab = aa
v:
	n = Fn3042(m, V, ab)
	a = m.M
	if n != 0 {
		goto A
	}
	v = 0
	goto i
w:
	Z = 65535
	goto x
y:
	aa = 255
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ac&32 == 0 {
		goto B
	}
	if ac&64 != 0 {
		goto C
	}
	ad = 28
D:
	ae = n + ad
E:
	u = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if u&32 == 0 {
		goto F
	}
	if u&64 != 0 {
		goto G
	}
	af = 28
H:
	ag = l2 + af
I:
	ah = int32(uint32(u)>>2) & 7 * V
	if ah == 0 {
		goto J
	}
	base.MemoryCopy(m, ae, ag, ah)
J:
	v = n
	goto i
B:
	aE = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ae = aE
	goto E
C:
	ad = 20
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	ag = aF
	goto I
G:
	af = 20
	goto H
t:
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = base.B2i32(aH != 0)
	goto u
r:
	aM = *(*int32)(unsafe.Add(a, uint32(as+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	w = 0
	aN = *(*int32)(unsafe.Add(a, _consts[123]))
	aO = Fn4103(m, aN, 16851275, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		c = w
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		c = w
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = w
	goto a
}
func Fn7744(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, A, V, aP, p, aQ, W, aR, X, i, d, aS, Y, aT, c, aU int32
	var B, Z, aV, aa, q, aW, ab, ac, j, e, aX, ad, aY, r, aZ, a0 int32
	var a1, C, a2, a3, a4, a5, a6, a7, a8, k, a9, D, ba, s, ae, af int32
	var E, ag, bb, ah, bc, bd, ai, aj, be, l, bf, F, bg, n, bh, G int32
	var H, f, bi, bj, bk, bl, ak, bm, bn, al, bo, bp, bq, br, bs, am int32
	var bt, bu, I, an, bv, t, ao, ap, J, aq, bw, ar, bx, by, as, bz int32
	var u, at, au, K, av, bA, aw, bB, bC, ax, L, g, bD, bE, bF, bG int32
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, aA, bO, bP, N, aB, aC, bQ int32
	var aD, bR, aE, O int32
	var bS, bT, aF, P, v, Q, aG, h, aH, aI, o, aJ, aK, R, w, S int64
	var aL, x, aM, T, y, U, aN, z, aO int64
	_, _, _, _, _, _, _, _, _, _ = aP, aQ, aS, aV, aW, aX, a2, bc, bx, bB
	b = l0 + 36
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if A != 0 {
		goto y
	}
	V = 1
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	if A != 0 {
		aP = Fn4595(m, b, -1, 1)
		a = m.M
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aQ = base.B2i32(p == 1)
	if p == 1 {
		goto A
	}
	W = p
B:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	aR = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if p == 1 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if X&1 == 0 {
		goto p
	}
	i = X
C:
	if i&2 == 0 {
		goto D
	}
	Fn4674(m, b, 1904, b)
	a = m.M
o:
	if 2 < uint32(aR) {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4116(m, aT, 16948596)
	a = m.M
	return -1
y:
	V = A
	goto z
A:
	W = 0
	goto B
p:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	goto p
D:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aS = base.B2i32(d == i&255)
	if d == i&255 {
		goto G
	}
	Y = d
H:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	if d == i&255 {
		goto o
	}
	if d&1 != 0 {
		i = d
		goto C
	}
	goto F
G:
	Y = 0
	goto H
E:
	c = l0 + 37
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU == 1 {
		goto q
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B != 0 {
		goto I
	}
	Z = 1
J:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	if B != 0 {
		aV = Fn4595(m, b, -1, 1)
		a = m.M
	}
	aa = l0 + 36
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aW = base.B2i32(q == 1)
	if q == 1 {
		goto K
	}
	ab = q
L:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	bS = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if q == 1 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac&1 == 0 {
		goto s
	}
	j = ac
M:
	if j&2 == 0 {
		goto N
	}
	Fn4674(m, b, 1904, b)
	a = m.M
r:
	aY = m.G0
	r = aY - 16
	m.G0 = r
	aZ = *(*int32)(unsafe.Add(a, _consts[151]))
	if aZ != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if a0 != 0 {
		goto O
	}
	a1 = 1
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(a1)
O:
	C = 20244208
	a2 = Fn12477(m, C)
	a = m.M
	a3 = Fn12478(m, C, 20130272)
	a = m.M
	if a3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = C
t:
	a4 = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a4
	bT = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	m.G0 = r + 16
	if bS != bT {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4116(m, a5, 16955777)
	a = m.M
	return -1
q:
	if l1 == -1 {
		goto c
	}
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	a9 = Fn12324(m, 20130272, k)
	a = m.M
	if a9 != 0 {
		h = 0
		goto d
	}
	aF = 9223372036854775807
	P = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(P+9223372036) < 18446744073 {
		goto Q
	}
	v = P>>63 ^ aF
R:
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = base.I64_extend_i32_s(D)
	if D < 1 {
		goto S
	}
	if v <= Q^9223372036854775807 {
		goto e
	}
	h = aF
d:
	if l1 < 1 {
		goto T
	}
	aH = 9223372036854775807
	if h <= l1^aH {
		goto f
	}
	o = aH
u:
	m.G0 = k + 16
	if o == 0 {
		goto U
	}
	aJ = l1
V:
	ba = m.G0
	s = ba - 16
	m.G0 = s
W:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae == 0 {
		goto X
	}
	af = 1
	if ae != af {
		goto v
	}
	ai = af
Y:
	m.G0 = s + 16
	if ai != 0 {
		goto g
	}
	aj = 0
	be = m.G0
	l = be - 16
	m.G0 = l
	bf = Fn12324(m, 20130272, l)
	a = m.M
	if bf != 0 {
		x = 0
		goto h
	}
	aK = 9223372036854775807
	R = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(R+9223372036) < 18446744073 {
		goto Z
	}
	w = R>>63 ^ aK
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = base.I64_extend_i32_s(F)
	if F < 1 {
		goto ab
	}
	if w <= S^9223372036854775807 {
		goto i
	}
	x = aK
h:
	m.G0 = l + 16
	if o-x < 1 {
		O = aj
		goto j
	}
	bg = m.G0
	n = bg - 16
	m.G0 = n
	bh = Fn12324(m, 20130272, n)
	a = m.M
	if bh != 0 {
		z = 0
		goto k
	}
	aM = 9223372036854775807
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	if uint64(T+9223372036) < 18446744073 {
		goto ac
	}
	y = T>>63 ^ aM
ad:
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = base.I64_extend_i32_s(G)
	if G < 1 {
		goto ae
	}
	if y <= U^9223372036854775807 {
		goto l
	}
	z = aM
k:
	m.G0 = n + 16
	aO = o - z
	if aO == 0 {
		O = aj
		goto j
	}
	H = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = Fn4829(m)
	a = m.M
	if bi == H {
		I = H
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bk = Fn4809(m)
	a = m.M
	if bj != bk {
		I = H
		goto m
	}
	bl = Fn4829(m)
	a = m.M
	if bl == 0 {
		goto a
	}
	ak = f + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	bn = Fn4809(m)
	a = m.M
	if bm != bn {
		goto a
	}
	al = f + 12
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo & -3
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = Fn4829(m)
	a = m.M
	if bq == 0 {
		goto a
	}
	br = Fn4809(m)
	a = m.M
	if bp != br {
		goto a
	}
	bs = Fn6924(m, f)
	a = m.M
	if -1 < bs {
		goto a
	}
	am = f + 12
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bt | 2
	an = -1
af:
	if 0 <= an {
		aJ = aO
		goto V
	}
	return -1
I:
	Z = B
	goto J
K:
	ab = 0
	goto L
s:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	goto s
N:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aX = base.B2i32(e == j&255)
	if e == j&255 {
		goto ah
	}
	ad = e
ai:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	if e == j&255 {
		goto r
	}
	if e&1 != 0 {
		j = e
		goto M
	}
	goto ag
ah:
	ad = 0
	goto ai
P:
	a6 = *(*int32)(unsafe.Add(a, _consts[154]))
	if base.B2i32(a6 != 0) == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[155]))
	Fn4116(m, a7, 16876697)
	a = m.M
	return -1
j:
	return O
g:
	aC = l0 + 38
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bQ != 4 {
		goto aj
	}
	return 0
c:
	bz = m.G0
	u = bz - 16
	m.G0 = u
ak:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 0 {
		goto al
	}
	au = 1
	if at != au {
		goto w
	}
	ax = au
am:
	m.G0 = u + 16
	if ax != 0 {
		goto g
	}
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = Fn4829(m)
	a = m.M
	if bD == L {
		N = L
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bF = Fn4809(m)
	a = m.M
	if bE != bF {
		N = L
		goto n
	}
	bG = Fn4829(m)
	a = m.M
	if bG == 0 {
		goto b
	}
	ay = g + 8
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	bI = Fn4809(m)
	a = m.M
	if bH != bI {
		goto b
	}
	az = g + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bJ & -3
	bK = *(*int32)(unsafe.Add(a, uint32(ay)))
	bL = Fn4829(m)
	a = m.M
	if bL == 0 {
		goto b
	}
	bM = Fn4809(m)
	a = m.M
	if bK != bM {
		goto b
	}
	bN = Fn6924(m, g)
	a = m.M
	if -1 < bN {
		goto b
	}
	aA = g + 12
	bO = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bO | 2
	aB = -1
an:
	if 0 <= aB {
		goto c
	}
	return -1
U:
	if base.B2i32(l1 == 0) == 0 {
		goto c
	}
	bv = m.G0
	t = bv - 16
	m.G0 = t
ao:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 0 {
		goto ap
	}
	ap = 1
	if ao != ap {
		goto x
	}
	as = ap
aq:
	m.G0 = t + 16
	if as != 0 {
		goto g
	}
	return 0
Q:
	v = P * 1000000000
	goto R
e:
	h = v + Q
	goto d
S:
	if D == 0 {
		goto e
	}
	aG = int64(-9223372036854775807 - 1)
	if v < aG-Q {
		h = aG
		goto d
	}
	goto e
f:
	o = h + l1
	goto u
T:
	if l1 == 0 {
		goto f
	}
	aI = int64(-9223372036854775807 - 1)
	if h < aI-l1 {
		o = aI
		goto u
	}
	goto f
v:
	bb = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(bb)
	ah = 1
	bc = Fn4673(m, c, s+15, ah, aJ, 0, 1)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = base.B2i32(bd == ah)
	goto Y
X:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 0 {
		goto ar
	}
	ag = 2
as:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	if E != 0 {
		goto W
	}
	goto v
ar:
	ag = E
	goto as
Z:
	w = R * 1000000000
	goto aa
i:
	x = w + S
	goto h
ab:
	if F == 0 {
		goto i
	}
	aL = int64(-9223372036854775807 - 1)
	if w < aL-S {
		x = aL
		goto h
	}
	goto i
ac:
	y = T * 1000000000
	goto ad
l:
	z = y + U
	goto k
ae:
	if G == 0 {
		goto l
	}
	aN = int64(-9223372036854775807 - 1)
	if y < aN-U {
		z = aN
		goto k
	}
	goto l
m:
	an = I
	goto af
a:
	bu = Fn4277(m, f)
	a = m.M
	I = bu
	goto m
x:
	bw = 2
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(bw)
	ar = 1
	bx = Fn4673(m, c, t+15, ar, 0, 0, 1)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = base.B2i32(by == ar)
	goto aq
ap:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		goto at
	}
	aq = 2
au:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aq)
	if J != 0 {
		goto ao
	}
	goto x
at:
	aq = J
	goto au
w:
	bA = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(bA)
	aw = 1
	bB = Fn4673(m, c, u+15, aw, l1, 0, 1)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = base.B2i32(bC == aw)
	goto am
al:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K != 0 {
		goto av
	}
	av = 2
aw:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(av)
	if K != 0 {
		goto ak
	}
	goto w
av:
	av = K
	goto aw
n:
	aB = N
	goto an
b:
	bP = Fn4277(m, g)
	a = m.M
	N = bP
	goto n
aj:
	aD = -1
	bR = Fn4604(m, aC, 4154, l0)
	a = m.M
	if bR == aD {
		goto ax
	}
	aE = 0
ay:
	O = aE
	goto j
ax:
	aE = aD
	goto ay
}
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aV, b, l, aW, e, Z, aX, aY, aa, aZ, ab, a0, ac, a1, ad int32
	var p, ae, af, a2, j, y, a3, a4, a5, a6, ag, ah, k, a7, ai, a8 int32
	var aj, z, ak, al, a9, i, am, an, ao, c, ap, A, aq, B, ba, bb int32
	var bc, q, ar, bd, r, C, D, E, as, at, be, F, G, s, au, bf int32
	var av, bg, bh, t, H, u, I, aw, bi, ax, J, ay, az, aA, aB, K int32
	var L, N, aC, d, aD, n, aE, O, aF, o, aG, aH, aI, P, aJ, Q int32
	var aK, aL, aM, aN, R, S, f, aO, T, aP, U, bj, bk, bl, v, aQ int32
	var bm, w, V, W, X, aR, aS, bn, Y, g, aT, aU, h int32
	_ = a8
	x = 0
	aV = m.G0
	b = aV - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == x {
		h = x
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aW == 0 {
		goto c
	}
	e = Fn3353(m, 20228184, l1, 0)
	a = m.M
	if e != 0 {
		goto w
	}
	Z = 0
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if aa == Z {
		ab = Z
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aZ
x:
	a0 = Fn4118(m, ab, aX)
	a = m.M
	if a0 == 0 {
		goto k
	}
	ac = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = a1 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if p == ac {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		h = x
		goto a
	}
	c = Fn2461(m, ao)
	a = m.M
	if c != 0 {
		goto y
	}
	h = -1
a:
	m.G0 = b + 16
	return h
z:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20150616
	h = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	h = -1
	goto a
w:
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if y == 20213584 {
		goto f
	}
	if y == 20214160 {
		goto f
	}
	a3 = Fn2627(m, y, 20213584)
	a = m.M
	if a3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a5 = Fn2627(m, a4, 20214160)
	a = m.M
	if a5 != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	i = -1
d:
	m.G0 = j + 16
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	if -1 < i {
		goto z
	}
	goto k
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if a6 != 20225472 {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ag != -1 {
		al = ag
		goto m
	}
A:
	ah = Fn2165(m, e)
	a = m.M
	if ah != -1 {
		al = ah
		goto m
	}
	k = Fn4125(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	if a7 == ai {
		goto B
	}
	Fn4105(m, k)
	a = m.M
	i = -1
	goto d
m:
	a9 = Fn2442(m, l, e, al, j+12)
	a = m.M
	i = a9
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	a8 = Fn4103(m, ai, 17037031, j)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		i = -1
		goto d
	}
	z = -1
	ak = aj + z
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		i = z
		goto d
	}
	Fn2144(m, k)
	a = m.M
	i = z
	goto d
y:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	A = b + 8
	aq = 4
	B = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	if B == 20213584 {
		goto g
	}
	if B == 20214160 {
		goto g
	}
	ba = Fn2627(m, B, 20213584)
	a = m.M
	if ba != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bc = Fn2627(m, bb, 20214160)
	a = m.M
	if bc != 0 {
		goto g
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	F = -1
n:
	if F == 0 {
		g = ap
		goto e
	}
	G = -1
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn4147(m, 16960798, 983)
	a = m.M
	I = -1
o:
	if I < 0 {
		g = G
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = Fn589(m, bi, l1, aw)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto q
	}
	Fn2144(m, J)
	a = m.M
q:
	if ax < 0 {
		g = G
		goto e
	}
	if ax == 0 {
		goto p
	}
	aA = l0 + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != 0 {
		L = aB
		goto r
	}
	K = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = K
	if K != 0 {
		L = K
		goto r
	}
	aO = -1
E:
	if aO < 0 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20150616
	g = 1
e:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		h = g
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		h = g
		goto a
	}
	Fn2144(m, c)
	a = m.M
	h = g
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ar < q {
		as = q
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	r = bd + q<<3
	C = q
G:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D == 0 {
		goto H
	}
	if D != 20214372 {
		goto I
	}
H:
	E = C + 1
	if E <= ar {
		r = r + 8
		C = E
		goto G
	}
	as = E
F:
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	F = 0
	goto n
I:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = C + at
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(b+aq))) = be
	F = at
	goto n
J:
	g = 0
	goto e
D:
	au = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if au == 20228184 {
		goto i
	}
	bf = Fn2627(m, au, 20228184)
	a = m.M
	if bf != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if av == 20228640 {
		goto i
	}
	if av != 20228852 {
		bg = 0
		*(*int32)(unsafe.Add(a, uint32(b))) = bg
		bh = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bh, 16906034)
		a = m.M
		I = -1
		goto o
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if t == 20198636 {
		u = 0
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1 {
		u = 0
		goto s
	}
	if 1073741823 < uint32(H) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
K:
	u = t
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	I = base.B2i32(u != 0)
	goto o
p:
	T = b + 8
	aP = 4
	U = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	if U == 20213584 {
		goto h
	}
	if U == 20214160 {
		goto h
	}
	bj = Fn2627(m, U, 20213584)
	a = m.M
	if bj != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = Fn2627(m, bk, 20214160)
	a = m.M
	if bl != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3131)
	a = m.M
	Y = -1
t:
	if Y != 0 {
		goto C
	}
	goto J
r:
	N = -1
	aC = 0
	d = Fn3363(m, L, aC)
	a = m.M
	if d == aC {
		f = N
		goto b
	}
	aD = 0
	n = Fn2068(m, 20498648, d, aD, aD)
	a = m.M
	if n != 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		f = N
		goto b
	}
	O = -1
	aF = aE + O
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF == 0 {
		R = d
		S = O
		goto j
	}
	f = O
b:
	aO = f
	goto E
j:
	Fn2144(m, R)
	a = m.M
	f = S
	goto b
L:
	o = Fn3363(m, l1, n)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto u
	}
	Fn2144(m, n)
	a = m.M
u:
	if o != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		f = N
		goto b
	}
	P = -1
	aJ = aI + P
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ == 0 {
		R = d
		S = P
		goto j
	}
	f = P
	goto b
M:
	Q = Fn2469(m, L, o)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		f = Q
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		f = Q
		goto b
	}
	R = o
	S = Q
	goto j
h:
	v = *(*int32)(unsafe.Add(a, uint32(T)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aQ < v {
		aR = v
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c+20)))
	w = bm + v<<3
	V = v
O:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if W == 0 {
		goto P
	}
	if W != 20214372 {
		goto Q
	}
P:
	X = V + 1
	if X <= aQ {
		w = w + 8
		V = X
		goto O
	}
	aR = X
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
	Y = 0
	goto t
Q:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = V + aS
	*(*int32)(unsafe.Add(a, uint32(b+12))) = W
	bn = *(*int32)(unsafe.Add(a, uint32(w+4)))
	*(*int32)(unsafe.Add(a, uint32(b+aP))) = bn
	Y = aS
	goto t
}
func Fn8231(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var dc, b, bU, dd, aH, bV, de, bW, df, bX, dg, bY, dh, di, bm, bn int32
	var bo, bp, bq, br, bZ, b0, bs, o, bt, bu, b1, dj, dk, dl, dm, b2 int32
	var b3, b4, p, bv, b5, bw, aS, bx, q, by, bz, bA, aT, bB, X, bC int32
	var dn, bD, b6, b7, b8, bE, bF, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, bG, ck, cl, cm, bH, cn, co, cp, bI, cq, cr, cs, bJ, ct int32
	var do, dp, h, cu, dq, dr, ds, r, Y, bK, dt, du, cv, cw, cx, cy int32
	var dv, cz, dw, i, dx, dy, dz, s, Z, bL, dA, dB, cA, cB, cC, cD int32
	var dC, dD, j, cE, dE, dF, dG, t, aa, bM, dH, dI, cF, cG, cH, cI int32
	var dJ, dK, k, cJ, dL, dM, dN, u, ab, bN, dO, dP, cK, cL, cM, cN int32
	var cO, bO, cP, cQ, cR, cS, cT, bP, cU, dQ, dR, cV, bQ, dS, cW, e int32
	var dT, f, dU, g, dV, dW, c, cX, aI, ac, l, bR, dX, aU, v, aJ int32
	var aV, dY, aK, w, aW, dZ, aX, x, aY, d0, aZ, y, aL, a0, d1, z int32
	var aM, a1, d2, A, a2, d3, B, a3, d4, C, a4, d5, D, a5, d6, E int32
	var a6, d7, F, a7, d8, ad, a8, d9, ae, a9, ea, G, ba, eb, d, cY int32
	var H, bb, ec, cZ, af, ed, bc, I, ee, bd, J, ef, be, K, eg, L int32
	var eh, N, ei, O, ej, P, ek, Q, el, R, em, S, en, T, eo, U int32
	var ep, V, eq, W, er, aN, es, aO, et, c0, aP, eu, bf, aQ, ev, c1 int32
	var ag, ew, bg, ah, ex, ai, ey, aj, ez, ak, eA, al, eB, am, eC, an int32
	var eD, ao, eE, ap, eF, aq, eG, ar, eH, as, eI, at, eJ, bh, au, eK int32
	var bi, av, eL, bj, aw, eM, bk, ax, eN, ay, eO, az, eP, aA, eQ, aB int32
	var eR, aC, eS, aD, eT, aE, eU, aF, eV, aG, eW, aR, eX, bl, eY, c2 int32
	var c3, c4, c5, c6 int32
	var n, c7, bS, c8, eZ, c9, da, bT, db int64
	_, _, _, _, _ = du, dB, dI, dP, dS
	dc = m.G0
	b = dc - 176
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto w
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
	case 8:
		goto E
	case 9:
		goto F
	case 10:
		goto G
	case 11, 13:
		goto a
	case 12:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 810
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	dQ = *(*int32)(unsafe.Add(a, _consts[82]))
	dR = m.G0
	cV = 16
	bQ = dR - cV
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = b
	dS = Fn12717(m, dQ, 17054609, b)
	a = m.M
	m.G0 = bQ + cV
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 176
	return
w:
	cW = int32(uint32(l4) >> 6)
	if cW == 0 {
		goto I
	}
	e = l1 + 12
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l1 + 8
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l1 + 4
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l3
	cX = cW
	aI = dT
	ac = dU
	l = dV
	bR = dW
J:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = 7
	v = base.I32_rotl(bR+dX+((ac^aI)&l^aI)+-680876936, aU) + l
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	aJ = 4
	aV = c + aJ
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aK = 12
	w = base.I32_rotl(aI+dY+((l^ac)&v^ac)+-389564586, aK) + v
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	aW = c + 8
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 17
	x = base.I32_rotl(ac+dZ+((v^l)&w^l)+606105819, aX) + w
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	aY = c + aK
	d0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 22
	y = base.I32_rotl(l+d0+((w^v)&x^v)+-1044525330, aZ) + x
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	aL = 16
	a0 = c + aL
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	z = base.I32_rotl(v+d1+((x^w)&y^w)+-176418897, aU) + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	aM = 20
	a1 = c + aM
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	A = base.I32_rotl(w+d2+((y^x)&z^x)+1200080426, aK) + z
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	a2 = c + 24
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	B = base.I32_rotl(d3+x+((z^y)&A^y)+-1473231341, aX) + A
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	a3 = c + 28
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	C = base.I32_rotl(d4+y+((A^z)&B^z)+-45705983, aZ) + B
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	a4 = c + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	D = base.I32_rotl(d5+z+((B^A)&C^A)+1770035416, aU) + C
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	a5 = c + 36
	d6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	E = base.I32_rotl(d6+A+((C^B)&D^B)+-1958414417, aK) + D
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	a6 = c + 40
	d7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	F = base.I32_rotl(d7+B+((D^C)&E^C)+-42063, aX) + E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	a7 = c + 44
	d8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ad = base.I32_rotl(d8+C+((E^D)&F^D)+-1990404162, aZ) + F
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	a8 = c + 48
	d9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = base.I32_rotl(d9+D+((F^E)&ad^E)+1804603682, aU) + ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	a9 = c + 52
	ea = *(*int32)(unsafe.Add(a, uint32(a9)))
	G = base.I32_rotl(ea+E+((ad^F)&ae^F)+-40341101, aK) + ae
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	ba = c + 56
	eb = *(*int32)(unsafe.Add(a, uint32(ba)))
	d = -1
	cY = G ^ d
	H = base.I32_rotl(eb+F+(G&ae|ad&cY)+-1502002290, aX) + G
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	bb = c + 60
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	cZ = H ^ d
	af = base.I32_rotl(ec+ad+(H&G|ae&cZ)+1236535329, aZ) + H
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	bc = 5
	I = base.I32_rotl(ed+ae+(af&G|H&cY)+-165796510, bc) + af
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	bd = 9
	J = base.I32_rotl(ee+G+(I&H|af&cZ)+-1069501632, bd) + I
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	ef = *(*int32)(unsafe.Add(a, uint32(a7)))
	be = 14
	K = base.I32_rotl(ef+H+((J^I)&af^I)+643717713, be) + J
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	L = base.I32_rotl(eg+af+((K^J)&I^J)+-373897302, aM) + K
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	eh = *(*int32)(unsafe.Add(a, uint32(a1)))
	N = base.I32_rotl(eh+I+((L^K)&J^K)+-701558691, bc) + L
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	O = base.I32_rotl(ei+J+((N^L)&K^L)+38016083, bd) + N
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	ej = *(*int32)(unsafe.Add(a, uint32(bb)))
	P = base.I32_rotl(ej+K+((O^N)&L^N)+-660478335, be) + O
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	ek = *(*int32)(unsafe.Add(a, uint32(a0)))
	Q = base.I32_rotl(ek+L+((P^O)&N^O)+-405537848, aM) + P
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	el = *(*int32)(unsafe.Add(a, uint32(a5)))
	R = base.I32_rotl(el+N+((Q^P)&O^P)+568446438, bc) + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	em = *(*int32)(unsafe.Add(a, uint32(ba)))
	S = base.I32_rotl(em+O+((R^Q)&P^Q)+-1019803690, bd) + R
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	T = base.I32_rotl(en+P+((S^R)&Q^R)+-187363961, be) + S
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	eo = *(*int32)(unsafe.Add(a, uint32(a4)))
	U = base.I32_rotl(eo+Q+((T^S)&R^S)+1163531501, aM) + T
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	ep = *(*int32)(unsafe.Add(a, uint32(a9)))
	V = base.I32_rotl(ep+R+((U^T)&S^T)+-1444681467, bc) + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	W = base.I32_rotl(eq+S+((V^U)&T^U)+-51403784, bd) + V
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	er = *(*int32)(unsafe.Add(a, uint32(a3)))
	aN = base.I32_rotl(er+T+((W^V)&U^V)+1735328473, be) + W
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	es = *(*int32)(unsafe.Add(a, uint32(a8)))
	aO = base.I32_rotl(es+U+((aN^W)&V^W)+-1926607734, aM) + aN
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	et = *(*int32)(unsafe.Add(a, uint32(a1)))
	c0 = aO ^ aN
	aP = base.I32_rotl(et+V+(c0^W)+-378558, aJ) + aO
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	eu = *(*int32)(unsafe.Add(a, uint32(a4)))
	bf = 11
	aQ = base.I32_rotl(eu+W+(aP^c0)+-2022574463, bf) + aP
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(a7)))
	c1 = aQ ^ aP
	ag = base.I32_rotl(ev+aN+(c1^aO)+1839030562, aL) + aQ
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	bg = 23
	ah = base.I32_rotl(ew+aO+(c1^ag)+-35309556, bg) + ag
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	ex = *(*int32)(unsafe.Add(a, uint32(aV)))
	ai = base.I32_rotl(ex+aP+(ag^aQ^ah)+-1530992060, aJ) + ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	ey = *(*int32)(unsafe.Add(a, uint32(a0)))
	aj = base.I32_rotl(ey+aQ+(ah^ag^ai)+1272893353, bf) + ai
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	ak = base.I32_rotl(ez+ag+(ai^ah^aj)+-155497632, aL) + aj
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	eA = *(*int32)(unsafe.Add(a, uint32(a6)))
	al = base.I32_rotl(eA+ah+(aj^ai^ak)+-1094730640, bg) + ak
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	eB = *(*int32)(unsafe.Add(a, uint32(a9)))
	am = base.I32_rotl(eB+ai+(ak^aj^al)+681279174, aJ) + al
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.I32_rotl(eC+aj+(al^ak^am)+-358537222, bf) + am
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	ao = base.I32_rotl(eD+ak+(am^al^an)+-722521979, aL) + an
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	eE = *(*int32)(unsafe.Add(a, uint32(a2)))
	ap = base.I32_rotl(eE+al+(an^am^ao)+76029189, bg) + ao
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	eF = *(*int32)(unsafe.Add(a, uint32(a5)))
	aq = base.I32_rotl(eF+am+(ao^an^ap)+-640364487, aJ) + ap
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	eG = *(*int32)(unsafe.Add(a, uint32(a8)))
	ar = base.I32_rotl(eG+an+(ap^ao^aq)+-421815835, bf) + aq
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	eH = *(*int32)(unsafe.Add(a, uint32(bb)))
	as = base.I32_rotl(eH+ao+(aq^ap^ar)+530742520, aL) + ar
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	at = base.I32_rotl(eI+ap+(ar^aq^as)+-995338651, bg) + as
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 6
	au = base.I32_rotl(eJ+aq+(at|(ar^d)^as)+-198630844, bh) + at
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	eK = *(*int32)(unsafe.Add(a, uint32(a3)))
	bi = 10
	av = base.I32_rotl(eK+ar+(au|(as^d)^at)+1126891415, bi) + au
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	bj = 15
	aw = base.I32_rotl(eL+as+(av|(at^d)^au)+-1416354905, bj) + av
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	eM = *(*int32)(unsafe.Add(a, uint32(a1)))
	bk = 21
	ax = base.I32_rotl(eM+at+(aw|(au^d)^av)+-57434055, bk) + aw
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	eN = *(*int32)(unsafe.Add(a, uint32(a8)))
	ay = base.I32_rotl(eN+au+(ax|(av^d)^aw)+1700485571, bh) + ax
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	az = base.I32_rotl(eO+av+(ay|(aw^d)^ax)+-1894986606, bi) + ay
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	aA = base.I32_rotl(eP+aw+(az|(ax^d)^ay)+-1051523, bj) + az
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	aB = base.I32_rotl(eQ+ax+(aA|(ay^d)^az)+-2054922799, bk) + aA
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	eR = *(*int32)(unsafe.Add(a, uint32(a4)))
	aC = base.I32_rotl(eR+ay+(aB|(az^d)^aA)+1873313359, bh) + aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	aD = base.I32_rotl(eS+az+(aC|(aA^d)^aB)+-30611744, bi) + aC
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	eT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aE = base.I32_rotl(eT+aA+(aD|(aB^d)^aC)+-1560198380, bj) + aD
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	eU = *(*int32)(unsafe.Add(a, uint32(a9)))
	aF = base.I32_rotl(eU+aB+(aE|(aC^d)^aD)+1309151649, bk) + aE
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	eV = *(*int32)(unsafe.Add(a, uint32(a0)))
	aG = base.I32_rotl(eV+aC+(aF|(aD^d)^aE)+-145523070, bh) + aF
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	eW = *(*int32)(unsafe.Add(a, uint32(a7)))
	aR = base.I32_rotl(eW+aD+(aG|(aE^d)^aF)+-1120210379, bi) + aG
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	eX = *(*int32)(unsafe.Add(a, uint32(aW)))
	bl = base.I32_rotl(eX+aE+(aR|(aF^d)^aG)+718787259, bj) + aR
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	eY = *(*int32)(unsafe.Add(a, uint32(a5)))
	c2 = aR + aI
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	c3 = bl + ac
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	c4 = aG + bR
	*(*int32)(unsafe.Add(a, uint32(l1))) = c4
	c5 = bl + l + base.I32_rotl(eY+aF+(bl|(aG^d)^aR)+-343485551, bk)
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	c6 = cX + d
	if c6 != 0 {
		c = c + 64
		cX = c6
		aI = c2
		ac = c3
		l = c5
		bR = c4
		goto J
	}
I:
	goto a
H:
	cQ = b + 48
	cR = 0
	base.MemoryFill(m, cQ, cR, int32(128))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	cS = b + 16
	cT = int32(uint32(l4) >> 7)
	if cT == cR {
		goto K
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(cS)))
	bP = l3
	da = 0
L:
	cU = 0
	bT = da + 128
	db = c9 + bT&4294967168
	Fn8203(m, cQ, l1, cU, cU, db, int64(uint64(c9&(db^-1))>>63)+eZ, bP)
	a = m.M
	if base.I64_extend_i32_u(cT)<<7 != bT {
		bP = bP + 128
		da = bT
		goto L
	}
K:
	goto a
G:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	cO = int32(uint32(l4) >> 6)
	if cO == 0 {
		goto M
	}
	bO = l3
	c7 = 0
N:
	cP = 0
	bS = c7 + 64
	Fn8190(m, b+48, l1, cP, cP, l2+bS&4294967232, bO)
	a = m.M
	if base.I64_extend_i32_u(cO)<<6 != bS {
		bO = bO + 64
		c7 = bS
		goto N
	}
M:
	goto a
F:
	dJ = base.I32_div_u_s(l4, int32(72))
	dK = m.G0
	k = dK - 288
	m.G0 = k
	cJ = 3
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	dN = base.I32_div_u_s(dJ*dL, dM)
	u = 0
	ab = l3
	bN = l3
O:
	if uint32(dN) <= uint32(u) {
		goto P
	}
	base.MemoryFill(m, k+32, int32(0), int32(256))
	switch cJ {
	case 0, 5:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(k))) = 16961452
	dO = *(*int32)(unsafe.Add(a, _consts[82]))
	dP = Fn12634(m, dO, 17055801, k)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dC = base.I32_div_u_s(l4, int32(104))
	dD = m.G0
	j = dD - 288
	m.G0 = j
	cE = 2
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	dG = base.I32_div_u_s(dC*dE, dF)
	t = 0
	aa = l3
	bM = l3
V:
	if uint32(dG) <= uint32(t) {
		goto W
	}
	base.MemoryFill(m, j+32, int32(0), int32(256))
	switch cE {
	case 0, 5:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(j))) = 16961452
	dH = *(*int32)(unsafe.Add(a, _consts[82]))
	dI = Fn12634(m, dH, 17055801, j)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dv = base.I32_div_u_s(l4, int32(136))
	cz = 0
	dw = m.G0
	i = dw - 288
	m.G0 = i
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	dz = base.I32_div_u_s(dv*dx, dy)
	s = 0
	Z = l3
	bL = l3
ac:
	if uint32(dz) <= uint32(s) {
		goto ad
	}
	base.MemoryFill(m, i+32, int32(0), int32(256))
	switch cz {
	case 0, 5:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(i))) = 16961452
	dA = *(*int32)(unsafe.Add(a, _consts[82]))
	dB = Fn12634(m, dA, 17055801, i)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	do = base.I32_div_u_s(l4, int32(144))
	dp = m.G0
	h = dp - 288
	m.G0 = h
	cu = 1
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	ds = base.I32_div_u_s(do*dq, dr)
	r = 0
	Y = l3
	bK = l3
aj:
	if uint32(ds) <= uint32(r) {
		goto ak
	}
	base.MemoryFill(m, h+32, int32(0), int32(256))
	switch cu {
	case 0, 5:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(h))) = 16961452
	dt = *(*int32)(unsafe.Add(a, _consts[82]))
	du = Fn12634(m, dt, 17055801, h)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cr = int32(uint32(l4&-128) >> 7)
	if cr == 0 {
		goto aq
	}
	cs = cr
	bJ = l3
ar:
	Fn8143(m, bJ, l1)
	a = m.M
	ct = cs + -1
	if ct != 0 {
		cs = ct
		bJ = bJ + 128
		goto ar
	}
aq:
	goto a
A:
	co = int32(uint32(l4&-128) >> 7)
	if co == 0 {
		goto as
	}
	cp = co
	bI = l3
at:
	Fn8143(m, bI, l1)
	a = m.M
	cq = cp + -1
	if cq != 0 {
		cp = cq
		bI = bI + 128
		goto at
	}
as:
	goto a
z:
	cl = int32(uint32(l4&-64) >> 6)
	if cl == 0 {
		goto au
	}
	cm = cl
	bH = l3
av:
	Fn8134(m, bH, l1)
	a = m.M
	cn = cm + -1
	if cn != 0 {
		cm = cn
		bH = bH + 64
		goto av
	}
au:
	goto a
y:
	ci = int32(uint32(l4&-64) >> 6)
	if ci == 0 {
		goto aw
	}
	cj = ci
	bG = l3
ax:
	Fn8134(m, bG, l1)
	a = m.M
	ck = cj + -1
	if ck != 0 {
		cj = ck
		bG = bG + 64
		goto ax
	}
aw:
	goto a
x:
	bU = int32(uint32(l4) >> 6)
	dd = m.G0
	aH = dd - 320
	m.G0 = aH
	if bU == 0 {
		goto ay
	}
	bV = l1 + 16
	de = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = l1 + 12
	df = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = l1 + 8
	dg = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = l1 + 4
	dh = *(*int32)(unsafe.Add(a, uint32(bY)))
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = l3
	bn = de
	bo = df
	bp = dg
	bq = dh
	br = di
	bZ = 0
az:
	b0 = 0
	base.MemoryFill(m, aH, b0, int32(320))
	bs = bm
	o = aH + -64
	bt = b0
aA:
	if 15 < uint32(bt) {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bs)))
	b1 = 8
	b2 = int32(uint32((bu^base.I32_rotr(bu, int32(16)))&-16711936)>>(uint(b1)%32)) ^ base.I32_rotr(bu, b1)
aC:
	*(*int32)(unsafe.Add(a, uint32(o+64))) = b2
	b3 = 4
	b4 = bt + 1
	if b4 != 80 {
		bs = bs + b3
		o = o + b3
		bt = b4
		goto aA
	}
	bv = bo
	bw = bn
	bx = -40
	by = bp
	bA = aH
	bB = br
	bC = bq
	p = bv
	b5 = bw
	aS = bx
	q = by
	bz = bA
	aT = bB
	X = bC
aD:
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	bD = aS + 40
	if uint32(bD) < 20 {
		goto aE
	}
	if 19 < uint32(aS) {
		goto aF
	}
	b7 = (q^X)&p ^ q&X
aG:
	if uint32(bD) < 60 {
		goto aH
	}
	b8 = -899497514
aI:
	bE = b8
	bF = b7
f:
	b9 = base.I32_rotl(X, int32(30))
	ca = b5 + base.I32_rotl(aT, int32(5)) + dn + bF + bE
	cb = aS + 1
	if cb != 40 {
		bv = q
		bw = p
		bx = cb
		by = b9
		bA = bz + 4
		bB = ca
		bC = aT
		p = bv
		b5 = bw
		aS = bx
		q = by
		bz = bA
		aT = bB
		X = bC
		goto aD
	}
	cc = p + bn
	*(*int32)(unsafe.Add(a, uint32(bV))) = cc
	cd = q + bo
	*(*int32)(unsafe.Add(a, uint32(bW))) = cd
	ce = b9 + bp
	*(*int32)(unsafe.Add(a, uint32(bX))) = ce
	cf = aT + bq
	*(*int32)(unsafe.Add(a, uint32(bY))) = cf
	cg = ca + br
	*(*int32)(unsafe.Add(a, uint32(l1))) = cg
	ch = bZ + 1
	if ch != bU {
		bm = bm + 64
		bn = cc
		bo = cd
		bp = ce
		bq = cf
		br = cg
		bZ = ch
		goto az
	}
ay:
	m.G0 = aH + 320
	goto a
aB:
	dj = *(*int32)(unsafe.Add(a, uint32(o+32)))
	dk = *(*int32)(unsafe.Add(a, uint32(o+52)))
	dl = *(*int32)(unsafe.Add(a, uint32(o+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	b2 = base.I32_rotl(dj^dk^dl^dm, int32(1))
	goto aC
aF:
	b6 = q ^ X ^ p
	if uint32(bD) < 40 {
		bE = 1859775393
		bF = b6
		goto f
	}
	b7 = b6
	goto aG
aE:
	bE = 1518500249
	bF = (q^p)&X ^ p
	goto f
aH:
	b8 = -1894007588
	goto aI
ak:
	m.G0 = h + 288
	goto a
b:
	Fn8170(m, h+32, l1)
	a = m.M
	r = r + 1
	Y = Y + 136
	bK = bK + 144
	goto aj
aJ:
	base.MemoryCopy(m, h+32, Y, int32(136))
	goto b
g:
	base.MemoryCopy(m, h+32, cy, int32(168))
	goto b
ap:
	cy = l3 + r*168
	goto g
h:
	base.MemoryCopy(m, h+32, cx, int32(72))
	goto b
ao:
	cx = l3 + r*72
	goto h
i:
	base.MemoryCopy(m, h+32, cw, int32(104))
	goto b
an:
	cw = l3 + r*104
	goto i
j:
	base.MemoryCopy(m, h+32, cv, int32(144))
	goto b
am:
	cv = bK
	goto j
al:
	switch cu {
	default:
		goto aJ
	case 1:
		cv = l3 + r*136
		goto j
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
	}
	cy = Y
	goto g
aL:
	cx = Y
	goto h
aK:
	cw = Y
	goto i
ad:
	m.G0 = i + 288
	goto a
c:
	Fn8170(m, i+32, l1)
	a = m.M
	s = s + 1
	Z = Z + 136
	bL = bL + 144
	goto ac
aM:
	base.MemoryCopy(m, i+32, Z, int32(136))
	goto c
k:
	base.MemoryCopy(m, i+32, cD, int32(168))
	goto c
ai:
	cD = l3 + s*168
	goto k
l:
	base.MemoryCopy(m, i+32, cC, int32(72))
	goto c
ah:
	cC = l3 + s*72
	goto l
m:
	base.MemoryCopy(m, i+32, cB, int32(104))
	goto c
ag:
	cB = l3 + s*104
	goto m
n:
	base.MemoryCopy(m, i+32, cA, int32(144))
	goto c
af:
	cA = bL
	goto n
ae:
	switch cz {
	default:
		goto aM
	case 1:
		cA = l3 + s*136
		goto n
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
	}
	cD = Z
	goto k
aO:
	cC = Z
	goto l
aN:
	cB = Z
	goto m
W:
	m.G0 = j + 288
	goto a
d:
	Fn8170(m, j+32, l1)
	a = m.M
	t = t + 1
	aa = aa + 136
	bM = bM + 144
	goto V
aP:
	base.MemoryCopy(m, j+32, aa, int32(136))
	goto d
o:
	base.MemoryCopy(m, j+32, cI, int32(168))
	goto d
ab:
	cI = l3 + t*168
	goto o
p:
	base.MemoryCopy(m, j+32, cH, int32(72))
	goto d
aa:
	cH = l3 + t*72
	goto p
q:
	base.MemoryCopy(m, j+32, cG, int32(104))
	goto d
Z:
	cG = l3 + t*104
	goto q
r:
	base.MemoryCopy(m, j+32, cF, int32(144))
	goto d
Y:
	cF = bM
	goto r
X:
	switch cE {
	default:
		goto aP
	case 1:
		cF = l3 + t*136
		goto r
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
	}
	cI = aa
	goto o
aR:
	cH = aa
	goto p
aQ:
	cG = aa
	goto q
P:
	m.G0 = k + 288
	goto a
e:
	Fn8170(m, k+32, l1)
	a = m.M
	u = u + 1
	ab = ab + 136
	bN = bN + 144
	goto O
aS:
	base.MemoryCopy(m, k+32, ab, int32(136))
	goto e
s:
	base.MemoryCopy(m, k+32, cN, int32(168))
	goto e
U:
	cN = l3 + u*168
	goto s
t:
	base.MemoryCopy(m, k+32, cM, int32(72))
	goto e
T:
	cM = l3 + u*72
	goto t
u:
	base.MemoryCopy(m, k+32, cL, int32(104))
	goto e
S:
	cL = l3 + u*104
	goto u
v:
	base.MemoryCopy(m, k+32, cK, int32(144))
	goto e
R:
	cK = bN
	goto v
Q:
	switch cJ {
	default:
		goto aS
	case 1:
		cK = l3 + u*136
		goto v
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
	}
	cN = ab
	goto s
aU:
	cM = ab
	goto t
aT:
	cL = ab
	goto u
}
func Fn8338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, o, p, f, i, q, r, k, j, N, O, s, c, P, Q int32
	var g, t, u, R, v, S, w, l, T, U, V, x, d, W, X, Y int32
	var Z, n, y, aa, z, ab, A, h, ac, B, C, D, E, F, ad, G int32
	var e, ae, af, H int32
	var ag, ah, I, J, K int64
	var ai float32
	_, _, _, _ = Q, X, ab, af
	if l1 == 0 {
		L = Fn8243(m, l0, l2, l3)
		a = m.M
		return L
	}
	if l2 == 0 {
		goto d
	}
	b = l0
e:
	o = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if o != 0 {
		b = o
		goto e
	}
	p = l1 + -8
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	i = l2 - f
	if uint32(l2) <= uint32(f) {
		goto f
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b+592)))
	if uint32(r^-1) < uint32(i) {
		j = q
		goto g
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b+608)))
	k = r + i
	if uint64(base.I64_extend_i32_u(k)) < uint64(ag) {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b+560)))
	ai = *(*float32)(unsafe.Add(a, uint32(b+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(k), base.F32_convert_i64_u(ah)), ai) == 0 {
		goto a
	}
	j = k
g:
	N = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if N == 0 {
		H = q
		goto b
	}
	O = m.G0
	s = 48
	c = O - s
	m.G0 = c
	I = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j
	*(*int32)(unsafe.Add(a, uint32(c+24))) = j
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(j), base.F32_convert_i64_u(I)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	Q = Fn12634(m, P, 17058643, c)
	a = m.M
	m.G0 = c + s
	return 0
b:
	return H
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, p, l2+8)
	a = m.M
	if n != 0 {
		goto h
	}
	return 0
f:
	if uint32(l2) <= 4294967287 {
		goto c
	}
	return 0
a:
	if uint32(l2) <= 4294967287 {
		goto c
	}
	return 0
d:
	g = l0
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if t != 0 {
		g = t
		goto i
	}
	u = g + 592
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = l1 + -8
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + 8
	l = R - w
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	T = *(*int32)(unsafe.Add(a, uint32(g+600)))
	if !(uint32(T) < 2) {
		U = *(*int32)(unsafe.Add(a, uint32(g+596)))
		V = m.G0
		x = 48
		d = V - x
		m.G0 = d
		J = *(*int64)(unsafe.Add(a, uint32(g+560)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = l3
		*(*int32)(unsafe.Add(a, uint32(d+28))) = U
		*(*int32)(unsafe.Add(a, uint32(d+24))) = l
		*(*int32)(unsafe.Add(a, uint32(d+20))) = w
		*(*int32)(unsafe.Add(a, uint32(d+16))) = 45
		*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(l), base.F32_convert_i64_u(J)))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		W = *(*int32)(unsafe.Add(a, _consts[82]))
		X = Fn12634(m, W, 17058643, d)
		a = m.M
		m.G0 = d + x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[Y].(func(*base.Module, int32))(m, v)
	a = m.M
	return 0
h:
	y = b + 592
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	z = f - l2
	ab = base.B2i32(uint32(f) < uint32(l2))
	if uint32(f) < uint32(l2) {
		goto j
	}
	A = 0 - z
k:
	h = aa + A
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	ac = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if uint32(ac) < 2 {
		goto l
	}
	if uint32(f) < uint32(l2) {
		goto m
	}
	B = z
n:
	C = b + 596
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(h) <= uint32(D) {
		E = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	E = h
o:
	if uint32(f) < uint32(l2) {
		goto p
	}
	F = 45
q:
	ad = m.G0
	G = 48
	e = ad - G
	m.G0 = e
	K = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = l3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = E
	*(*int32)(unsafe.Add(a, uint32(e+24))) = h
	*(*int32)(unsafe.Add(a, uint32(e+20))) = B
	*(*int32)(unsafe.Add(a, uint32(e+16))) = F
	*(*float64)(unsafe.Add(a, uint32(e+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(h), base.F32_convert_i64_u(K)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	af = Fn12634(m, ae, 17058643, e)
	a = m.M
	m.G0 = e + G
l:
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	H = n + 8
	goto b
j:
	A = i
	goto k
m:
	B = i
	goto n
p:
	F = 43
	goto q
}
func Fn8424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, w, c, n, e, x, o, h, i, y, z, b, A, B, p, q int32
	var C, D, E, j, k, F, G, H, I, d, J, r, K, L, N, s int32
	var f, t, u, O, P, v, g int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == l2 {
		g = l
		goto b
	}
	e = n
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = l0 + 884 + x<<2
	h = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if h != 0 {
		goto e
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	b = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, e)
	a = m.M
	if b < i {
		d = i
		goto a
	}
	if 127 < uint32(b) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b)
	d = 1
a:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= l4-J {
		goto g
	}
	g = 2
b:
	m.G0 = c + 16
	return g
h:
	g = l
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, O, u, f)
i:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + f
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != l2 {
		e = v
		goto d
	}
	goto h
e:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= l4-N {
		goto j
	}
	g = 2
	goto b
f:
	if !(2047 < uint32(b)) {
		A = b&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(A)
		B = int32(uint32(b)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
		d = 2
		goto a
	}
	if !(65535 < uint32(b)) {
		p = 63
		q = 128
		C = b&p | q
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(C)
		D = int32(uint32(b)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
		E = int32(uint32(b)>>6)&p | q
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(E)
		d = 3
		goto a
	}
	if 1114111 < uint32(b) {
		d = i
		goto a
	}
	j = 63
	k = 128
	F = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(F)
	G = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(G)
	H = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(H)
	I = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(I)
	d = 4
	goto a
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+K))))
	f = d
	t = r + L + -3
	u = c + 12
	goto c
j:
	s = 1
	f = h
	t = e + s
	u = o + s
	goto c
}
func Fn8485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, h, q, r, s, t, j, u, k, l, n, b, f, i, v int32
	var w, x, y, o, z, p, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	e = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		c = l1
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto h
	default:
	}
	if h != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r+72))))
	switch s + -6 {
	case 0:
		goto i
	case 1:
		goto d
	default:
		c = l1
		d = e
	case 16, 18:
		goto e
	case 23:
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
j:
	b = l
	f = n
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto f
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto c
	case 39:
		goto l
	default:
	}
	if i != 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+w))))
	switch x + -6 {
	case 0:
		goto m
	case 1:
		goto f
	default:
		c = b
		d = e
		goto a
	case 3, 4, 5, 15, 24, 26, 30:
		goto n
	case 16, 18, 19, 20, 21:
		goto g
	case 23:
		goto c
	}
d:
	if 4 <= uint32(g) {
		c = l1
		d = e
		goto a
	}
	return -2
i:
	if g != 2 {
		c = l1
		d = e
		goto a
	}
	return -2
e:
	k = 2
	l = l1 + k
	n = l2 - l
	if k <= n {
		goto j
	}
	return -20
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[160]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<5|int32(uint32(j)>>3)&28)+uint32(_consts[161])))
	if int32(uint32(u)>>(uint(j)%32))&1 == 0 {
		c = l1
		d = e
		goto a
	}
	goto e
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(q) <= 253 {
		goto b
	}
	c = l1
	d = e
	goto a
n:
	c = b
	d = 20
	goto a
f:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
m:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
o:
	return -20
g:
	p = f + -2
	if 1 < p {
		b = b + 2
		f = p
		goto k
	}
	goto o
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<5|int32(uint32(o)>>3)&28)+uint32(_consts[161])))
	if int32(uint32(z)>>(uint(o)%32))&1 == 0 {
		c = b
		d = e
		goto a
	}
	goto g
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(v) <= 253 {
		goto c
	}
	c = b
	d = e
	goto a
}
func Fn8767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, c, G, H, r, I, J, d, s, t, K, L, N, O, u int32
	var P, Q, h, R, S, v, j, T, U, V, W, f, w, x, X, Y int32
	var Z, aa, k, y, ab, z, b, ac, g, l, A, n, e, B, ad, q int32
	var o, ae, af, ag, p, i, C, D int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	_ = E
	E = 0
	F = m.G0
	c = F - 112
	m.G0 = c
	ah = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	G = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 111
	if G == 2 {
		u = 20507252
		goto e
	}
	H = 20507248
	r = c + 12
	I = 0
	J = m.G0
	d = J - 32
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = I
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ai = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	L = *(*int32)(unsafe.Add(a, _consts[164]))
	if L != 2 {
		goto f
	}
	Fn4273(m, t)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = s
	O = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if O == N {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 32
	u = 20507252
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	h = Fn2167(m, P, Q)
	a = m.M
	if h != 0 {
		goto g
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	v = S + 88
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if j == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, _consts[167]))
	if U == 2 {
		goto i
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = V
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 111
	X = *(*int32)(unsafe.Add(a, _consts[167]))
	if X != 2 {
		goto j
	}
	Fn4273(m, x)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = w
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if Z == Y {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
i:
	aa = *(*int32)(unsafe.Add(a, _consts[168]))
	if T == aa {
		goto k
	}
	k = c + 32
	y = 0
	ab = m.G0
	z = 48
	b = ab - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ac)
	Fn11411(m, b+36, b+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = am
	m.G0 = b + z
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = c + 32
	an = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
b:
	m.G0 = c + 112
	return
f:
	Fn8670(m, H, d+8)
	a = m.M
	goto c
k:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = Fn2152(m, h)
	a = m.M
	if e != 0 {
		goto m
	}
	B = c + 72
	ad = m.G0
	q = ad - 16
	m.G0 = q
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, _consts[167]))
	if af == 2 {
		goto o
	}
	Fn8564(m, q+15)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, _consts[168]))
	if ae == ag {
		goto p
	}
	Fn8565(m, B, o)
	a = m.M
q:
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = c + 72
	ar = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
a:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
h:
	g = c + 32
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, f+4)
	a = m.M
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	goto l
m:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i < 1073741824 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
p:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8566(m, B)
	a = m.M
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	if i == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn8991(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, c, ad, u, ae, af, h, v, w, ag, ah, ai, aj, f, i, x int32
	var ak, y, z, A, B, C, D, al, j, k, E, F, G, am, l, an int32
	var n, H, b, I, o, J, ao, ap, K, L, aq, p, ar, as, at, au int32
	var av, g, q, N, aw, O, P, Q, R, S, T, ax, r, s, U, V int32
	var W, ay, az, aA, X, aB, d, Y, Z, aC, e, aa int32
	var t, ab int64
	_, _ = ak, aw
	ac = m.G0
	c = ac - 16
	m.G0 = c
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	if ad != u {
		goto a
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ae
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, h)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	if v == w {
		goto i
	}
	if h != 0 {
		goto j
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19779544, 81, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = 8
	aC = m.G0
	e = aC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c + Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	aa = 19763284
	Fn9160(m, 1, e+Z, aa, e+12, aa, 19764372, 95, 19764420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = 8
	aB = m.G0
	d = aB - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + X
	Y = 20102832
	Fn9160(m, 0, d+X, Y, d+12, Y, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	l = *(*int32)(unsafe.Add(a, _consts[169]))
	if 2 < uint32(l) {
		goto n
	}
	an = Fn11390(m, l)
	a = m.M
	b = an
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + -1
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == 0 {
		goto f
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(J)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == J {
		goto f
	}
	Fn12725(m, o)
	a = m.M
f:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if ap == 2 {
		goto p
	}
	if b == -1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + -1
	if K != 1 {
		goto b
	}
	Fn12725(m, b)
	a = m.M
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	if t == ab {
		goto k
	}
m:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	aq = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = L
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, p)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ar == 3 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Fn11404(m, l0+28, c+8)
	a = m.M
q:
	if p != 0 {
		goto r
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = af
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if ah == ag {
		goto a
	}
	ai = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	i = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if i == 1 {
		goto t
	}
	x = i
u:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(x)
	if i != 1 {
		goto c
	}
	ak = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(y)
	if y == z {
		goto v
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[171]))
	if B == A {
		goto w
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[172]))
	al = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = C
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(C)
	j = A
x:
	k = *(*int32)(unsafe.Add(a, uint32(D+j)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	G = j + 4
	if B<<2 != G {
		j = G
		goto x
	}
	if al == 0 {
		goto c
	}
	Fn12725(m, D)
	a = m.M
c:
	m.G0 = f + 16
	goto a
j:
	Fn4781(m, h)
	a = m.M
	goto s
t:
	x = ai
	goto u
w:
	am = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(am)
	goto c
v:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	n = l + -8
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	if H <= -1 {
		goto l
	}
	b = n
	goto o
p:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	as = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = aq
	at = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if at == as {
		goto z
	}
	au = 0
	av = m.G0
	g = av - 16
	m.G0 = g
	q = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if q == 1 {
		goto A
	}
	N = q
B:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(N)
	if q != 1 {
		goto d
	}
	aw = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	P = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(O)
	if O == P {
		goto C
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[171]))
	if R == Q {
		goto D
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[172]))
	ax = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = S
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(S)
	r = Q
E:
	s = *(*int32)(unsafe.Add(a, uint32(T+r)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	W = r + 4
	if R<<2 != W {
		r = W
		goto E
	}
	if ax == 0 {
		goto d
	}
	Fn12725(m, T)
	a = m.M
d:
	m.G0 = g + 16
z:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if az != 1 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aA != 0 {
		goto e
	}
	m.G0 = c + 16
	return l0 + 24
r:
	Fn4781(m, p)
	a = m.M
	goto y
A:
	N = au
	goto B
D:
	ay = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(ay)
	goto d
C:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, c, af, ag, k, ah, p, J, ai, q, r, aj, ak, l, al, K int32
	var s, L, N, B, C, f, am, t, u, an, ao, n, ap, O, v, D int32
	var P, Q, E, w, F, g, d, o, aq, ar, R, x, as, at, au, av int32
	var h, S, T, aw, ax, ay, az, y, U, aA, V, b, aB, i, z, W int32
	var A, X, Y, Z, G int32
	var j, H, aa, aC, e, ab, ac, I, ad, aD, aE, aF, aG, aH, aI, aJ int64
	var aK int64
	_, _ = al, ap
	ae = m.G0
	c = ae - 96
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&16 != 0 {
		G = 0
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	if 1073741823 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = k + 1
	if k == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[174])) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, 20225472)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ah {
	default:
	case 1:
		goto h
	case 2:
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < J {
		d = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	d = p
d:
	o = Fn504(m, l1, d)
	a = m.M
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	X = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if o != 0 {
		G = o
		goto e
	}
	Fn8816(m, c+8)
	a = m.M
	G = o
e:
	m.G0 = c + 96
	return G
l:
	Fn8570(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	e = 0 - aC
	if 1029 < uint64(e+5) {
		goto n
	}
	g = base.I32_wrap_i64(e)<<4 + 20252432
a:
	if g == 0 {
		goto m
	}
	d = g
	goto d
h:
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	if 1024 < uint64(j) {
		goto o
	}
	f = base.I32_wrap_i64(j)<<4 + 20252432
b:
	if f != 0 {
		d = f
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if 1073741823 < uint64(j) {
		goto p
	}
	ai = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	if r == ai {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28]))) = ak + -1
	Fn2197(m, r)
	a = m.M
	s = r
r:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = base.I32_wrap_i64(j)
	L = 8
	*(*int32)(unsafe.Add(a, uint32(s+L))) = L
	f = s
	goto b
p:
	if uint64(j) < 1152921504606846976 {
		goto s
	}
	N = 3
t:
	B = Fn1646(m, N)
	a = m.M
	if B != 0 {
		goto u
	}
	f = 0
	goto b
q:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		al = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	K = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = K + 1
v:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	s = l
	goto r
u:
	H = j
	C = B + 12
w:
	*(*int32)(unsafe.Add(a, uint32(C))) = base.I32_wrap_i64(H) & 1073741823
	aa = int64(uint64(H) >> 30)
	if aa != 0 {
		H = aa
		C = C + 4
		goto w
	}
	f = B
	goto b
s:
	N = 2
	goto t
n:
	if 2147483646 < uint64(e+1073741823) {
		goto x
	}
	am = 0
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27])))
	if u == am {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = ao + -1
	Fn2197(m, u)
	a = m.M
	v = u
z:
	D = base.I32_wrap_i64(e)
	P = D >> 31
	*(*int32)(unsafe.Add(a, uint32(v+12))) = D ^ P - P
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(v+Q))) = int32(uint32(D)>>30)&2 | Q
	g = v
	goto a
x:
	ab = e >> 63
	ac = e ^ ab - ab
	if uint64(ac) < 1152921504606846976 {
		goto A
	}
	E = 3
B:
	w = Fn1646(m, E)
	a = m.M
	if w != 0 {
		goto C
	}
	g = 0
	goto a
y:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		ap = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	O = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = O + 1
D:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	v = n
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = E<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	F = w + 12
	I = ac
E:
	*(*int32)(unsafe.Add(a, uint32(F))) = base.I32_wrap_i64(I) & 1073741823
	ad = int64(uint64(I) >> 30)
	if ad != 0 {
		F = F + 4
		I = ad
		goto E
	}
	g = w
	goto a
A:
	E = 2
	goto B
j:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ar + 88
	x = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq
	if x == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = *(*int32)(unsafe.Add(a, _consts[167]))
	if at == 2 {
		goto G
	}
	au = 0
	av = m.G0
	h = av - 16
	m.G0 = h
	S = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = au
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 95
	aw = *(*int32)(unsafe.Add(a, _consts[167]))
	if aw != 2 {
		goto H
	}
	Fn4273(m, T)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = S
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if ay == ax {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = h + 16
G:
	az = *(*int32)(unsafe.Add(a, _consts[168]))
	if as == az {
		goto l
	}
	y = c + 56
	U = 0
	aA = m.G0
	V = 48
	b = aA - V
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(U)
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aB)
	Fn11411(m, b+36, b+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = aG
	m.G0 = b + V
I:
	A = c + 56
	aH = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	X = 1
	goto k
F:
	i = c + 56
	z = Fn12722(m, 8)
	a = m.M
	if z != 0 {
		goto J
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, h+4)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(z))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	goto I
}
func Fn9569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, d, f, v, j, w, g, k, l, x, y, h, z, n int32
	var o, p, i, A, B, q, C, D, E, e, r, F, G, c int32
	var H, I, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = u
b:
	if d == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	v = base.B2i32(f == d)
	if f == d {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j
	if v == 0 {
		d = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w != -1 {
		goto f
	}
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(g))) = 19597256
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19597288
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	r = l
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = F + -1
i:
	m.G0 = b + 48
	return
j:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if -1 < i {
		goto m
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, B, 16907809)
	a = m.M
	e = A
a:
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	r = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	x = Fn8815(m, b+28, 19766285, 24)
	a = m.M
	if x != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	I = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765380
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto i
d:
	j = d + 1
	goto e
m:
	if p != 0 {
		q = 0
		C = Fn3050(m, p, i, 1, q, q)
		a = m.M
		e = C
		goto a
	}
	if i == 0 {
		e = 20275416
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16907861)
	a = m.M
	e = D
	goto a
}
func Fn9797(m *base.Module, l0 int32) {
	a := m.M
	var t, u, r, b, d, ae, af, v, w, e, ag, f, ah, x, y, z int32
	var A, g, B, ai, h, aj, ak, C, D, E, al, F, i, am, j, an int32
	var G, H, I, J, k, K, ao, l, ap, aq, L, N, O, ar, P, Q int32
	var s, n, o, as, at, R, S, T, U, p, V, au, q, av, aw, W int32
	var X, Y, ax, Z, aa, ab, c, ac, ad, ay int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
	} else {
		r = 0
		for {
			b = t + r*72
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			ae = 0
			af = *(*int32)(unsafe.Add(a, _consts[165]))
			if ae < af {
				v = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < v {
				} else {
					w = v + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = w
					if w != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			} else {
				Fn8601(m, d)
				a = m.M
			}
			e = b + 32
			ag = 0
			f = *(*int32)(unsafe.Add(a, uint32(e)+12))
			ah = *(*int32)(unsafe.Add(a, _consts[165]))
			if ag < ah {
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
			} else {
				Fn8601(m, f)
				a = m.M
			}
			z = *(*int32)(unsafe.Add(a, uint32(e)+4))
			A = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if A == 0 {
			} else {
				g = z
				B = A
				for {
					ai = *(*int32)(unsafe.Add(a, uint32(g)))
					if ai != 0 {
					} else {
						h = *(*int32)(unsafe.Add(a, uint32(g+4)))
						aj = 0
						ak = *(*int32)(unsafe.Add(a, _consts[165]))
						if aj < ak {
							C = *(*int32)(unsafe.Add(a, uint32(h)))
							if 1073741823 < C {
							} else {
								D = C + -1
								*(*int32)(unsafe.Add(a, uint32(h))) = D
								if D != 0 {
								} else {
									Fn2144(m, h)
									a = m.M
								}
							}
						} else {
							Fn8601(m, h)
							a = m.M
						}
					}
					E = B + -1
					if E != 0 {
						g = g + 16
						B = E
						continue
					}
					break
					break
				}
			}
			al = *(*int32)(unsafe.Add(a, uint32(e)))
			if al == 0 {
			} else {
				Fn12725(m, z)
				a = m.M
			}
			F = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(F) {
				P = *(*int32)(unsafe.Add(a, uint32(b)+8))
				Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if Q == 0 {
				} else {
					s = 0
					for {
						n = P + s*24
						o = *(*int32)(unsafe.Add(a, uint32(n)+12))
						as = 0
						at = *(*int32)(unsafe.Add(a, _consts[165]))
						if as < at {
							R = *(*int32)(unsafe.Add(a, uint32(o)))
							if 1073741823 < R {
							} else {
								S = R + -1
								*(*int32)(unsafe.Add(a, uint32(o))) = S
								if S != 0 {
								} else {
									Fn2144(m, o)
									a = m.M
								}
							}
						} else {
							Fn8601(m, o)
							a = m.M
						}
						T = *(*int32)(unsafe.Add(a, uint32(n)+4))
						U = *(*int32)(unsafe.Add(a, uint32(n)+8))
						if U == 0 {
						} else {
							p = T
							V = U
							for {
								au = *(*int32)(unsafe.Add(a, uint32(p)))
								if au != 0 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(p+4)))
									av = 0
									aw = *(*int32)(unsafe.Add(a, _consts[165]))
									if av < aw {
										W = *(*int32)(unsafe.Add(a, uint32(q)))
										if 1073741823 < W {
										} else {
											X = W + -1
											*(*int32)(unsafe.Add(a, uint32(q))) = X
											if X != 0 {
											} else {
												Fn2144(m, q)
												a = m.M
											}
										}
									} else {
										Fn8601(m, q)
										a = m.M
									}
								}
								Y = V + -1
								if Y != 0 {
									p = p + 16
									V = Y
									continue
								}
								break
								break
							}
						}
						ax = *(*int32)(unsafe.Add(a, uint32(n)))
						if ax == 0 {
						} else {
							Fn12726(m, T)
							a = m.M
						}
						Z = s + 1
						if Z != Q {
							s = Z
							continue
						}
						break
						break
					}
				}
				Fn12726(m, P)
				a = m.M
			} else {
				if F == 0 {
				} else {
					i = b + 4
					am = 0
					j = *(*int32)(unsafe.Add(a, uint32(i)+12))
					an = *(*int32)(unsafe.Add(a, _consts[165]))
					if am < an {
						G = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < G {
						} else {
							H = G + -1
							*(*int32)(unsafe.Add(a, uint32(j))) = H
							if H != 0 {
							} else {
								Fn2144(m, j)
								a = m.M
							}
						}
					} else {
						Fn8601(m, j)
						a = m.M
					}
					I = *(*int32)(unsafe.Add(a, uint32(i)+4))
					J = *(*int32)(unsafe.Add(a, uint32(i)+8))
					if J == 0 {
					} else {
						k = I
						K = J
						for {
							ao = *(*int32)(unsafe.Add(a, uint32(k)))
							if ao != 0 {
							} else {
								l = *(*int32)(unsafe.Add(a, uint32(k+4)))
								ap = 0
								aq = *(*int32)(unsafe.Add(a, _consts[165]))
								if ap < aq {
									L = *(*int32)(unsafe.Add(a, uint32(l)))
									if 1073741823 < L {
									} else {
										N = L + -1
										*(*int32)(unsafe.Add(a, uint32(l))) = N
										if N != 0 {
										} else {
											Fn2144(m, l)
											a = m.M
										}
									}
								} else {
									Fn8601(m, l)
									a = m.M
								}
							}
							O = K + -1
							if O != 0 {
								k = k + 16
								K = O
								continue
							}
							break
							break
						}
					}
					ar = *(*int32)(unsafe.Add(a, uint32(i)))
					if ar == 0 {
					} else {
						Fn12725(m, I)
						a = m.M
					}
				}
			}
			aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
			ab = *(*int32)(unsafe.Add(a, uint32(aa)))
			*(*int32)(unsafe.Add(a, uint32(aa))) = ab + -1
			if ab != 1 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(b+68)))
				Fn9752(m, c+8)
				a = m.M
				if c == -1 {
				} else {
					ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac + -1
					if ac != 1 {
					} else {
						Fn12725(m, c)
						a = m.M
					}
				}
			}
			ad = r + 1
			if ad != u {
				r = ad
				continue
			}
			break
			break
		}
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
	} else {
		Fn12726(m, t)
		a = m.M
	}
	return
}
func Fn9802(m *base.Module, l0 int32) {
	a := m.M
	var t, u, r, b, d, ae, af, v, w, e, ag, f, ah, x, y, z int32
	var A, g, B, ai, h, aj, ak, C, D, E, al, F, i, am, j, an int32
	var G, H, I, J, k, K, ao, l, ap, aq, L, N, O, ar, P, Q int32
	var s, n, o, as, at, R, S, T, U, p, V, au, q, av, aw, W int32
	var X, Y, ax, Z, aa, ab, c, ac, ad, ay int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
	} else {
		r = 0
		for {
			b = t + r*76
			d = *(*int32)(unsafe.Add(a, uint32(b)+56))
			ae = 0
			af = *(*int32)(unsafe.Add(a, _consts[165]))
			if ae < af {
				v = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < v {
				} else {
					w = v + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = w
					if w != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			} else {
				Fn8601(m, d)
				a = m.M
			}
			e = b + 32
			ag = 0
			f = *(*int32)(unsafe.Add(a, uint32(e)+12))
			ah = *(*int32)(unsafe.Add(a, _consts[165]))
			if ag < ah {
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
			} else {
				Fn8601(m, f)
				a = m.M
			}
			z = *(*int32)(unsafe.Add(a, uint32(e)+4))
			A = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if A == 0 {
			} else {
				g = z
				B = A
				for {
					ai = *(*int32)(unsafe.Add(a, uint32(g)))
					if ai != 0 {
					} else {
						h = *(*int32)(unsafe.Add(a, uint32(g+4)))
						aj = 0
						ak = *(*int32)(unsafe.Add(a, _consts[165]))
						if aj < ak {
							C = *(*int32)(unsafe.Add(a, uint32(h)))
							if 1073741823 < C {
							} else {
								D = C + -1
								*(*int32)(unsafe.Add(a, uint32(h))) = D
								if D != 0 {
								} else {
									Fn2144(m, h)
									a = m.M
								}
							}
						} else {
							Fn8601(m, h)
							a = m.M
						}
					}
					E = B + -1
					if E != 0 {
						g = g + 16
						B = E
						continue
					}
					break
					break
				}
			}
			al = *(*int32)(unsafe.Add(a, uint32(e)))
			if al == 0 {
			} else {
				Fn12725(m, z)
				a = m.M
			}
			F = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(F) {
				P = *(*int32)(unsafe.Add(a, uint32(b)+8))
				Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if Q == 0 {
				} else {
					s = 0
					for {
						n = P + s*24
						o = *(*int32)(unsafe.Add(a, uint32(n)+12))
						as = 0
						at = *(*int32)(unsafe.Add(a, _consts[165]))
						if as < at {
							R = *(*int32)(unsafe.Add(a, uint32(o)))
							if 1073741823 < R {
							} else {
								S = R + -1
								*(*int32)(unsafe.Add(a, uint32(o))) = S
								if S != 0 {
								} else {
									Fn2144(m, o)
									a = m.M
								}
							}
						} else {
							Fn8601(m, o)
							a = m.M
						}
						T = *(*int32)(unsafe.Add(a, uint32(n)+4))
						U = *(*int32)(unsafe.Add(a, uint32(n)+8))
						if U == 0 {
						} else {
							p = T
							V = U
							for {
								au = *(*int32)(unsafe.Add(a, uint32(p)))
								if au != 0 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(p+4)))
									av = 0
									aw = *(*int32)(unsafe.Add(a, _consts[165]))
									if av < aw {
										W = *(*int32)(unsafe.Add(a, uint32(q)))
										if 1073741823 < W {
										} else {
											X = W + -1
											*(*int32)(unsafe.Add(a, uint32(q))) = X
											if X != 0 {
											} else {
												Fn2144(m, q)
												a = m.M
											}
										}
									} else {
										Fn8601(m, q)
										a = m.M
									}
								}
								Y = V + -1
								if Y != 0 {
									p = p + 16
									V = Y
									continue
								}
								break
								break
							}
						}
						ax = *(*int32)(unsafe.Add(a, uint32(n)))
						if ax == 0 {
						} else {
							Fn12726(m, T)
							a = m.M
						}
						Z = s + 1
						if Z != Q {
							s = Z
							continue
						}
						break
						break
					}
				}
				Fn12726(m, P)
				a = m.M
			} else {
				if F == 0 {
				} else {
					i = b + 4
					am = 0
					j = *(*int32)(unsafe.Add(a, uint32(i)+12))
					an = *(*int32)(unsafe.Add(a, _consts[165]))
					if am < an {
						G = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < G {
						} else {
							H = G + -1
							*(*int32)(unsafe.Add(a, uint32(j))) = H
							if H != 0 {
							} else {
								Fn2144(m, j)
								a = m.M
							}
						}
					} else {
						Fn8601(m, j)
						a = m.M
					}
					I = *(*int32)(unsafe.Add(a, uint32(i)+4))
					J = *(*int32)(unsafe.Add(a, uint32(i)+8))
					if J == 0 {
					} else {
						k = I
						K = J
						for {
							ao = *(*int32)(unsafe.Add(a, uint32(k)))
							if ao != 0 {
							} else {
								l = *(*int32)(unsafe.Add(a, uint32(k+4)))
								ap = 0
								aq = *(*int32)(unsafe.Add(a, _consts[165]))
								if ap < aq {
									L = *(*int32)(unsafe.Add(a, uint32(l)))
									if 1073741823 < L {
									} else {
										N = L + -1
										*(*int32)(unsafe.Add(a, uint32(l))) = N
										if N != 0 {
										} else {
											Fn2144(m, l)
											a = m.M
										}
									}
								} else {
									Fn8601(m, l)
									a = m.M
								}
							}
							O = K + -1
							if O != 0 {
								k = k + 16
								K = O
								continue
							}
							break
							break
						}
					}
					ar = *(*int32)(unsafe.Add(a, uint32(i)))
					if ar == 0 {
					} else {
						Fn12725(m, I)
						a = m.M
					}
				}
			}
			aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
			ab = *(*int32)(unsafe.Add(a, uint32(aa)))
			*(*int32)(unsafe.Add(a, uint32(aa))) = ab + -1
			if ab != 1 {
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(b+68)))
				Fn9752(m, c+8)
				a = m.M
				if c == -1 {
				} else {
					ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac + -1
					if ac != 1 {
					} else {
						Fn12725(m, c)
						a = m.M
					}
				}
			}
			ad = r + 1
			if ad != u {
				r = ad
				continue
			}
			break
			break
		}
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
	} else {
		Fn12726(m, t)
		a = m.M
	}
	return
}
func Fn10107(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, d, n, r, s, t, u, J, e, v, c, o, K, L, w, i int32
	var N, O, P, Q, f, x, y, R, S, T, U, j, z, V, A, b int32
	var W, B, g, k, C, D, E, l, X, h, p, F, Y, Z, aa, G int32
	var H, q int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj int64
	I = m.G0
	d = I - 48
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(r) < uint32(t) {
		goto f
	}
	u = t
g:
	if uint32(u) <= uint32(n) {
		q = 0
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e = *(*int32)(unsafe.Add(a, uint32(J+n<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	o = Fn2153(m, e)
	a = m.M
	if o != 0 {
		goto c
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	w = L + 88
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	if i == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, _consts[167]))
	if O == 2 {
		goto j
	}
	P = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = P
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 47
	R = *(*int32)(unsafe.Add(a, _consts[167]))
	if R != 2 {
		goto k
	}
	Fn4273(m, y)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = x
	T = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if T == S {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = f + 16
j:
	U = *(*int32)(unsafe.Add(a, _consts[168]))
	if N == U {
		goto l
	}
	j = d + 8
	z = 0
	V = m.G0
	A = 48
	b = V - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(W)
	Fn11411(m, b+36, b+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	m.G0 = b + A
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	if o != 0 {
		q = o
		goto b
	}
	l = d + 8
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	if af == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 0 {
		goto n
	}
	m.T0[F].(func(*base.Module, int32))(m, p)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y != 0 {
		Fn12726(m, p)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	ag = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aj
	q = 0
b:
	m.G0 = d + 48
	return q
l:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = r
	goto g
i:
	B = 8
	g = d + B
	k = Fn12722(m, B)
	a = m.M
	if k != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, f+4)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	goto c
m:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[165]))
	if !(Z < aa) {
		Fn8601(m, h)
		a = m.M
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
}
func Fn10157(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var am, e, u, v, w, an, x, y, i, j, ao, z, A, f, ap, B int32
	var k, C, aq, ar, D, E, F, G, l, H, as, at, o, I, p, au int32
	var av, aw, ax, J, K, a, L, N, O, P, Q, R, S, T, U, V int32
	var W, c, d, ay, az, aA, n, X, aB, Y, aC, Z, aa, aD, aE int32
	var ab, ac, ad, q, r, aF, g, ae, af, h, ag, ah, aG, ai, s, aH int64
	var aI, aj, ak, t, al int64
	am = m.G0
	e = am - 16
	m.G0 = e
	u = l3 & 255
	switch u {
	default:
		g = l1
		i = u
	case 1:
		goto f
	case 2:
		goto g
	}
c:
	j = i + l2
	if uint32(j) < uint32(i) {
		goto h
	}
	if 999999 < uint32(j) {
		goto i
	}
	A = j
	h = g
j:
	f = e + 4
	if h < -62167219200 {
		goto k
	}
	if 253402300799 < h {
		goto l
	}
	ag = h + 62167219200
	ah = base.I64_div_u_s(ag, int64(31536000))
	aG = base.I64_div_u_s(ag, int64(86400))
	if h < -62135683200 {
		aj = 0
		goto m
	}
	ai = -1
	s = ah + ai
	aH = base.I64_div_u_s(s, int64(100))
	aI = base.I64_div_u_s(s, int64(400))
	aj = int64(uint64(s)>>2) - aH + aI ^ ai
m:
	ap = base.I32_rem_u_s(base.I32_wrap_i64(aG), int32(365))
	B = base.I32_wrap_i64(aj + base.I64_extend_i32_u(ap))
	k = base.I32_wrap_i64(ah)
	C = k & 65535
	aq = base.I32_rem_u_s(C, int32(100))
	if aq == 0 {
		goto n
	}
	D = k & 3
o:
	E = B + 1
	if 32767 <= uint32(B&65535) {
		goto p
	}
	J = base.B2i32(D == 0)
	K = k
	a = E
q:
	if J != 0 {
		goto r
	}
	L = a & 65535
	if uint32(L) < 32 {
		goto s
	}
	if uint32(L) < 60 {
		goto t
	}
	N = a & 65535
	if uint32(N) < 91 {
		goto u
	}
	if uint32(N) < 121 {
		goto v
	}
	O = a & 65535
	if uint32(O) < 152 {
		goto w
	}
	if uint32(O) < 182 {
		goto x
	}
	P = a & 65535
	if uint32(P) < 213 {
		goto y
	}
	if uint32(P) < 244 {
		goto z
	}
	Q = a & 65535
	if uint32(Q) < 274 {
		goto A
	}
	if uint32(Q) < 305 {
		goto B
	}
	if uint32(a&65535) < 335 {
		goto C
	}
	c = 786432
	d = a + -78
a:
	ak = 86400
	t = base.I64_rem_s(h, ak)
	if t < 0 {
		goto D
	}
	al = t
E:
	*(*uint32)(unsafe.Add(b, uint32(f)+8)) = uint32(al)
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d<<24 | c | K&65535
	ay = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ay)
d:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if az == 0 {
		goto F
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+5)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(aA)
b:
	m.G0 = e + 16
	return
f:
	r = base.I64_rem_s(l1, int64(1000))
	x = base.I32_wrap_i64(r) * 1000
	if r < 0 {
		goto G
	}
	y = x
H:
	aF = base.I64_div_s(l1, int64(1000))
	g = r>>63 + aF
	i = y
	goto c
g:
	if -1 < l1 {
		ab = l1
		goto I
	}
	if l1 == int64(-9223372036854775807-1) {
		goto J
	}
	ab = 0 - l1
I:
	if uint64(ab) < 20000000001 {
		g = l1
		i = 0
		goto c
	}
	ac = 1000
	ad = base.I64_div_s(l1, ac)
	q = l1 - ad*ac
	v = base.I32_wrap_i64(q) * 1000
	if q < 0 {
		goto K
	}
	w = v
L:
	g = q>>63 + ad
	i = w
	goto c
J:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	an = 37
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(an)
	goto b
K:
	w = v + 1000000
	goto L
G:
	y = x + 1000000
	goto H
M:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	aE = 39
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(aE)
	goto b
i:
	z = base.I32_div_u_s(j, int32(1000000))
	ae = base.I64_extend_i32_u(z)
	af = g + ae
	if base.B2i32(ae < 0)^base.B2i32(af < g) != 0 {
		goto M
	}
	A = j - z*1000000
	h = af
	goto j
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	ao = 39
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(ao)
	goto b
l:
	aw = 38
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(aw)
	ax = 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ax)
	goto d
k:
	au = 37
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(au)
	av = 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(av)
	goto d
n:
	ar = base.I32_rem_u_s(C, int32(400))
	D = ar
	goto o
p:
	F = k
	G = E
N:
	l = F + -1
	H = l & 65535
	as = base.I32_rem_u_s(H, int32(100))
	if as == 0 {
		goto O
	}
	o = l & 3
P:
	if o != 0 {
		goto Q
	}
	I = 366
R:
	p = base.I32_extend16_s(I + G)
	if p < 1 {
		F = l
		G = p
		goto N
	}
	J = base.B2i32(o == 0)
	K = l
	a = p
	goto q
O:
	at = base.I32_rem_u_s(H, int32(400))
	o = at
	goto P
Q:
	I = 365
	goto R
S:
	c = 655360
	d = a + -18
	goto a
T:
	c = 589824
	d = a + 12
	goto a
U:
	c = 524288
	d = a + 43
	goto a
V:
	c = 458752
	d = a + 74
	goto a
W:
	c = 393216
	d = a + 104
	goto a
X:
	c = 327680
	d = a + -121
	goto a
Y:
	c = 262144
	d = a + -91
	goto a
Z:
	c = 196608
	d = a + -60
	goto a
aa:
	c = 131072
	d = a + -31
	goto a
ab:
	c = 65536
	d = a
	goto a
B:
	c = 655360
	d = a + -17
	goto a
A:
	c = 589824
	d = a + 13
	goto a
z:
	c = 524288
	d = a + 44
	goto a
y:
	c = 458752
	d = a + 75
	goto a
x:
	c = 393216
	d = a + 105
	goto a
w:
	c = 327680
	d = a + -120
	goto a
v:
	c = 262144
	d = a + -90
	goto a
u:
	c = 196608
	d = a + -59
	goto a
t:
	c = 131072
	d = a + -31
	goto a
s:
	c = 65536
	d = a
	goto a
e:
	c = 720896
	d = W
	goto a
r:
	R = a & 65535
	if uint32(R) < 32 {
		goto ab
	}
	if uint32(R) < 61 {
		goto aa
	}
	S = a & 65535
	if uint32(S) < 92 {
		goto Z
	}
	if uint32(S) < 122 {
		goto Y
	}
	T = a & 65535
	if uint32(T) < 153 {
		goto X
	}
	if uint32(T) < 183 {
		goto W
	}
	U = a & 65535
	if uint32(U) < 214 {
		goto V
	}
	if uint32(U) < 245 {
		goto U
	}
	V = a & 65535
	if uint32(V) < 275 {
		goto T
	}
	if uint32(V) < 306 {
		goto S
	}
	if uint32(a&65535) < 336 {
		goto ac
	}
	c = 786432
	d = a + -79
	goto a
C:
	W = a + -48
	goto e
ac:
	W = a + -49
	goto e
D:
	al = t + ak
	goto E
F:
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 86399 < uint32(n) {
		X = 39
		goto ad
	}
	if l4 != 2 {
		goto ae
	}
	X = l5
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(X)
	goto b
ae:
	aB = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l5
	*(*int32)(unsafe.Add(b, uint32(l0))) = l4
	Y = 60
	aC = base.I32_rem_u_s(n, Y)
	*(*uint8)(unsafe.Add(b, uint32(l0)+14)) = uint8(aC)
	Z = 3600
	aa = base.I32_div_u_s(n, Z)
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(aa)
	aD = base.I32_div_u_s((n-aa*Z)&65535, Y)
	*(*uint8)(unsafe.Add(b, uint32(l0)+13)) = uint8(aD)
	goto b
}
func Fn10279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, z, A, U, B, h, V, C, r, D, W, i, j, X, Y int32
	var f, Z, E, k, s, F, G, t, l, u, d, aa, n, o, ab, ac int32
	var g, ad, H, p, I, J, v, w, e, ae, af, q, ag int32
	var ah, ai, aj, ak, al, c, K, L, x, N, y, O, P, Q, R, S int64
	var am, an, ao, ap int64
	_, _ = Z, ad
	T = m.G0
	b = T - 112
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if z == 2 {
		goto g
	}
	A = z
h:
	Fn10190(m, b, l2, A&1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == -1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
d:
	m.G0 = b + 112
	return
g:
	A = l1
	goto h
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch V {
	default:
	case 1:
		goto j
	case 2:
		C = B
		goto e
	}
f:
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h < 0 {
		goto k
	}
	D = 2
l:
	switch D {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		q = r
		goto a
	}
	if 1029 < uint64(c+5) {
		goto o
	}
	d = base.I32_wrap_i64(c)<<4 + 20252432
b:
	if d != 0 {
		q = d
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(C)
	goto f
j:
	if B&255 != 0 {
		goto f
	}
	C = 0
	goto e
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = S
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = R
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	ao = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	ap = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ap
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8835(m, b+72, b+40)
	a = m.M
	if h != 0 {
		Fn12726(m, r)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = af
	goto a
m:
	if 1024 < uint64(c) {
		goto q
	}
	e = base.I32_wrap_i64(c)<<4 + 20252432
c:
	if e != 0 {
		q = e
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = h ^ -2147483648
	goto l
o:
	if 2147483646 < uint64(c+1073741823) {
		goto r
	}
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == W {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = Y + -1
	Fn2197(m, j)
	a = m.M
	k = j
t:
	s = base.I32_wrap_i64(c)
	F = s >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = s ^ F - F
	G = 8
	*(*int32)(unsafe.Add(a, uint32(k+G))) = int32(uint32(s)>>30)&2 | G
	d = k
	goto b
r:
	K = c >> 63
	L = c ^ K - K
	if uint64(L) < 1152921504606846976 {
		goto u
	}
	t = 3
v:
	l = Fn1646(m, t)
	a = m.M
	if l != 0 {
		goto w
	}
	d = 0
	goto b
s:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		Z = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = E + 1
x:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = l + 12
	x = L
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(x) & 1073741823
	N = int64(uint64(x) >> 30)
	if N != 0 {
		u = u + 4
		x = N
		goto y
	}
	d = l
	goto b
u:
	t = 2
	goto v
q:
	if 1073741823 < uint64(c) {
		goto z
	}
	aa = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == aa {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = ac + -1
	Fn2197(m, o)
	a = m.M
	p = o
B:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = base.I32_wrap_i64(c)
	I = 8
	*(*int32)(unsafe.Add(a, uint32(p+I))) = I
	e = p
	goto c
z:
	if uint64(c) < 1152921504606846976 {
		goto C
	}
	J = 3
D:
	v = Fn1646(m, J)
	a = m.M
	if v != 0 {
		goto E
	}
	e = 0
	goto c
A:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ad = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = H + 1
F:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto B
E:
	y = c
	w = v + 12
G:
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(y) & 1073741823
	O = int64(uint64(y) >> 30)
	if O != 0 {
		y = O
		w = w + 4
		goto G
	}
	e = v
	goto c
C:
	J = 2
	goto D
}
func Fn10506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, b, z, A, U, B, h, V, C, r, D, W, i, j, X, Y int32
	var f, Z, E, k, s, F, G, t, l, u, d, aa, n, o, ab, ac int32
	var g, ad, H, p, I, J, v, w, e, ae, af, q, ag int32
	var ah, ai, aj, ak, al, c, K, L, x, N, y, O, P, Q, R, S int64
	var am, an, ao, ap int64
	_, _ = Z, ad
	T = m.G0
	b = T - 112
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if z == 2 {
		goto g
	}
	A = z
h:
	Fn10581(m, b, l2, A&1)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == -1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
d:
	m.G0 = b + 112
	return
g:
	A = l1
	goto h
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch V {
	default:
	case 1:
		goto j
	case 2:
		C = B
		goto e
	}
f:
	c = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h < 0 {
		goto k
	}
	D = 2
l:
	switch D {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		q = r
		goto a
	}
	if 1029 < uint64(c+5) {
		goto o
	}
	d = base.I32_wrap_i64(c)<<4 + 20252432
b:
	if d != 0 {
		q = d
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(C)
	goto f
j:
	if B&255 != 0 {
		goto f
	}
	C = 0
	goto e
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = S
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = R
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	ao = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	ap = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ap
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	Fn8835(m, b+72, b+40)
	a = m.M
	if h != 0 {
		Fn12726(m, r)
		a = m.M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = af
	goto a
m:
	if 1024 < uint64(c) {
		goto q
	}
	e = base.I32_wrap_i64(c)<<4 + 20252432
c:
	if e != 0 {
		q = e
		goto a
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = h ^ -2147483648
	goto l
o:
	if 2147483646 < uint64(c+1073741823) {
		goto r
	}
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == W {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = Y + -1
	Fn2197(m, j)
	a = m.M
	k = j
t:
	s = base.I32_wrap_i64(c)
	F = s >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = s ^ F - F
	G = 8
	*(*int32)(unsafe.Add(a, uint32(k+G))) = int32(uint32(s)>>30)&2 | G
	d = k
	goto b
r:
	K = c >> 63
	L = c ^ K - K
	if uint64(L) < 1152921504606846976 {
		goto u
	}
	t = 3
v:
	l = Fn1646(m, t)
	a = m.M
	if l != 0 {
		goto w
	}
	d = 0
	goto b
s:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		Z = Fn4137(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = E + 1
x:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = t<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	u = l + 12
	x = L
y:
	*(*int32)(unsafe.Add(a, uint32(u))) = base.I32_wrap_i64(x) & 1073741823
	N = int64(uint64(x) >> 30)
	if N != 0 {
		u = u + 4
		x = N
		goto y
	}
	d = l
	goto b
u:
	t = 2
	goto v
q:
	if 1073741823 < uint64(c) {
		goto z
	}
	aa = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == aa {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = ac + -1
	Fn2197(m, o)
	a = m.M
	p = o
B:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = base.I32_wrap_i64(c)
	I = 8
	*(*int32)(unsafe.Add(a, uint32(p+I))) = I
	e = p
	goto c
z:
	if uint64(c) < 1152921504606846976 {
		goto C
	}
	J = 3
D:
	v = Fn1646(m, J)
	a = m.M
	if v != 0 {
		goto E
	}
	e = 0
	goto c
A:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ad = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = H + 1
F:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto B
E:
	y = c
	w = v + 12
G:
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(y) & 1073741823
	O = int64(uint64(y) >> 30)
	if O != 0 {
		y = O
		w = w + 4
		goto G
	}
	e = v
	goto c
C:
	J = 2
	goto D
}
func Fn10606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, p, l, av, c, g, aw, q, ax, L, x, ay, N, az, e int32
	var y, O, aA, P, Q, R, aB, aC, aD, h, z, aE, S, T, U, V int32
	var A, W, X, Y, v, Z, aa, r, ab, ac, s, B, C, t, n, aF int32
	var d, i, aG, u, aH, ad, D, aI, ae, aJ, f, E, af, aK, ag, ah int32
	var ai, aL, aM, aN, j, F, aO, aP, w, aQ, aR, aj, ak, al, aS, k int32
	var G, am, H, an, aT, ao, I, J, aU, aV, aW, aX, aY, K, ap, aq int32
	var aZ, ar, as, at, o int32
	var a0, a1, a2, a3 int64
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + l1
	p = b + 24
	l = b + 4
	av = m.G0
	c = av - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g == aw {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if -1 < base.I32_extend8_s(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g + 2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	L = ax & 63
	x = q & 31
	if 223 < uint32(q) {
		goto k
	}
	e = x<<6 | L
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if uint32(e) < 128 {
		P = e
		goto d
	}
	y = e&63 | -128
	O = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(y)
	aA = O | 192
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aA)
	h = 2
a:
	z = Fn12722(m, h)
	a = m.M
	if z == 0 {
		goto m
	}
	if h == 0 {
		goto n
	}
	base.MemoryCopy(m, z, c+12, h)
n:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p))) = -2147483643
o:
	m.G0 = c + 16
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE != -1 {
		goto p
	}
	S = 0
	ar = S
	as = 8
	at = S
q:
	o = Fn12723(m, 20)
	a = m.M
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967297
	m.G0 = b + 64
	return o
m:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	goto o
l:
	Q = int32(uint32(e) >> 12)
	R = O&63 | -128
	if 65535 < uint32(e) {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(R)
	aB = Q | 224
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aB)
	h = 3
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(P)
	h = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	P = q
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = g + 3
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	N = L<<6 | ay&63
	if !(240 <= uint32(q)) {
		e = N | x<<12
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g + 4
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	e = N<<6 | az&63 | x<<18&1835008
	goto c
s:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(R)
	aC = Q&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aC)
	aD = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aD)
	h = 4
	goto a
r:
	Fn11121(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8571(m, 8, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = T - U
	A = int32(uint32(V)>>2) + base.B2i32(V&3 != 0)
	if 268435454 < uint32(A) {
		goto e
	}
	W = 3
	if uint32(W) < uint32(A) {
		goto u
	}
	X = W
v:
	Y = X + 1
	v = Y << 4
	if 2147483641 <= uint32(v) {
		goto e
	}
	Z = 0
	if v == Z {
		r = 8
		ab = Z
		goto w
	}
	aa = Fn12723(m, v)
	a = m.M
	if aa == 0 {
		goto t
	}
	r = aa
	ab = Y
w:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r))) = a1
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	s = ac
	B = 16
	C = r
x:
	t = b + 48
	n = b + 40
	aF = m.G0
	d = aF - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if i == aG {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if -1 < base.I32_extend8_s(u) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ad = aH & 63
	D = u & 31
	if 223 < uint32(u) {
		goto A
	}
	f = D<<6 | ad
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if uint32(f) < 128 {
		ag = f
		goto g
	}
	E = f&63 | -128
	af = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(E)
	aK = af | 192
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aK)
	j = 2
b:
	F = Fn12722(m, j)
	a = m.M
	if F == 0 {
		goto C
	}
	if j == 0 {
		goto D
	}
	base.MemoryCopy(m, F, d+12, j)
D:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t))) = -2147483643
E:
	m.G0 = d + 16
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aO == -1 {
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != aP {
		K = C
		goto h
	}
	w = b + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = aQ - aR
	ak = int32(uint32(aj)>>2) + base.B2i32(aj&3 != 0) + 1
	al = 16
	aS = m.G0
	k = aS - al
	m.G0 = k
	G = ak + s
	if uint32(ak) <= uint32(G) {
		goto G
	}
	am = 0
	Fn8633(m, am, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = A
	goto v
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = s
	as = C
	at = aZ
	goto q
C:
	Fn8633(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto E
B:
	ah = int32(uint32(f) >> 12)
	ai = af&63 | -128
	if 65535 < uint32(f) {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ai)
	aL = ah | 224
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aL)
	j = 3
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(ag)
	j = 1
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	ag = u
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = i + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = ad<<6 | aI&63
	if !(240 <= uint32(u)) {
		f = ae | D<<12
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i + 4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	f = ae<<6 | aJ&63 | D<<18&1835008
	goto f
H:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ai)
	aM = ah&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aM)
	aN = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aN)
	j = 4
	goto b
h:
	ap = K + B
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(ap))) = a3
	aq = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	s = aq
	B = B + 16
	C = K
	goto x
I:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = aY
	goto h
G:
	H = 4
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ao = an << 1
	if uint32(G) < uint32(ao) {
		goto J
	}
	I = G
K:
	if uint32(I) < uint32(H) {
		goto L
	}
	J = I
M:
	Fn8635(m, k+H, an, aT, J, 8, al)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aU != 1 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, aV, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	I = ao
	goto K
L:
	J = H
	goto M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aX
	m.G0 = k + 16
	goto I
}
func Fn10622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, d, r, f, s, j, g, t, k, u, c, h, l, v, n int32
	var o, p, w, x, y, e, i int32
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if -1 < base.I32_extend8_s(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	j = s & 63
	g = f & 31
	if 223 < uint32(f) {
		goto f
	}
	c = g<<6 | j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		n = c
		goto c
	}
	h = c&63 | -128
	l = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	v = l | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	e = 2
a:
	i = Fn12723(m, e)
	a = m.M
	if i == 0 {
		goto h
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, i, b+12, e)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
j:
	m.G0 = b + 16
	return
h:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
g:
	o = int32(uint32(c) >> 12)
	p = l&63 | -128
	if 65535 < uint32(c) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
	w = o | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	e = 3
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	e = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	n = f
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = j<<6 | t&63
	if !(240 <= uint32(f)) {
		c = k | g<<12
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c = k<<6 | u&63 | g<<18&1835008
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	x = o&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(x)
	y = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	e = 4
	goto a
}
func Fn10655(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, i, F, G, H, I, f, j, q, J, r, s, t, u, v int32
	var w, K, k, l, x, y, z, L, N, d, g, A, n, o, O, P int32
	var B, Q, R, S, e, T, U, V, W, h, X, C, Y, Z, aa, p int32
	var ab, c int32
	var ac, ad, D int64
	_, _ = J, Y
	E = m.G0
	b = E - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[165]))
	if i <= -1 {
		goto d
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if G == F {
		goto e
	}
	H = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(q)
	if j != 1 {
		goto a
	}
	J = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	K = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = v
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(v)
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
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if K == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	d = N
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = A
	if g != d {
		d = g
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4911))<<32 | base.I64_extend_i32_u(l0+8)
	Fn8591(m, b+4, 17041389, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto o
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, P, 16907809)
	a = m.M
	e = O
b:
	if e == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 0 {
		Fn12726(m, n)
		a = m.M
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = U + -1
	C = e
q:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = Z + -1
	m.G0 = b + 64
	return C
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = H
	goto g
i:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(L)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	V = Fn8815(m, b+40, 19766285, 24)
	a = m.M
	if V != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	ac = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	Fn8567(m, h, 12, 4657)
	a = m.M
	C = 0
	goto q
m:
	A = d + 1
	goto n
o:
	if n != 0 {
		B = 0
		Q = Fn3050(m, n, o, 1, B, B)
		a = m.M
		e = Q
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S, 16907861)
	a = m.M
	e = R
	goto b
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, d, i, j, q, r, s, t, e, k, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, c, W, X, l, Y, Z, aa, ab, f, n int32
	var o, g, ac, ad, ae, af, ag, h, ah int32
	p = m.G0
	b = p - 752
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	if d != 0 {
		goto g
	}
	i = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+760)) = i
	if d == 0 {
		goto i
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+772))
	if j != 0 {
		goto j
	}
	Fn8594(m, 19631972, 115, 19591084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 752
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	V = base.I32_rem_u_s(l2, j)
	c = U + V<<6
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(X)
	if W != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto l
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.T0[ab].(func(*base.Module, int32, int32))(m, b, Z)
	a = m.M
	f = Fn12723(m, 752)
	a = m.M
	if f == 0 {
		goto m
	}
	base.MemoryCopy(m, f, b, int32(752))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	r = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.T0[s].(func(*base.Module, int32, int32))(m, b, q)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + -1
	if k != 1 {
		goto n
	}
	Fn9795(m, e)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn12725(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	switch w + 1 {
	case 0:
		goto d
	case 1:
		goto p
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+620))
	Fn12725(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+628))
	if y == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	Fn12725(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	if A == 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	Fn12725(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if C == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	Fn12725(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+676))
	if E == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+680))
	Fn12725(m, F)
	a = m.M
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+688))
	if G == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+692))
	Fn12725(m, H)
	a = m.M
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+704))
	if I == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+708))
	Fn12725(m, J)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	switch K + 1 {
	case 0:
		goto e
	case 1:
		goto v
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+728))
	Fn12725(m, L)
	a = m.M
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+736))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	Fn12725(m, O)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if P < 1 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	Fn12725(m, Q)
	a = m.M
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if R == 2 {
		goto x
	}
	Fn9796(m, l1+216)
	a = m.M
	Fn9796(m, l1+408)
	a = m.M
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if S == 2 {
		goto c
	}
	Fn9796(m, l1+24)
	a = m.M
c:
	base.MemoryCopy(m, l1, b, int32(752))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	i = d
	goto h
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	af = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	m.T0[ag].(func(*base.Module, int32, int32))(m, b, ae)
	a = m.M
	h = Fn12723(m, 752)
	a = m.M
	if h == 0 {
		goto y
	}
	base.MemoryCopy(m, h, b, int32(752))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
m:
	Fn11121(m, 752, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(g)
	goto b
y:
	Fn11121(m, 752, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10834(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, i, F, G, H, I, f, j, q, J, r, s, t, u, v int32
	var w, K, k, l, x, y, z, L, N, d, g, A, n, o, O, P int32
	var B, Q, R, S, e, T, U, V, W, h, X, C, Y, Z, aa, p int32
	var ab, c int32
	var ac, ad, D int64
	_, _ = J, Y
	E = m.G0
	b = E - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[165]))
	if i <= -1 {
		goto d
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = i + 1
	G = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if G == F {
		goto e
	}
	H = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if j == 1 {
		goto f
	}
	q = j
g:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(q)
	if j != 1 {
		goto a
	}
	J = 0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(r)
	if r == s {
		goto h
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[171]))
	if u == t {
		goto i
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[172]))
	K = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = v
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(v)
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
	Fn2144(m, l)
	a = m.M
c:
	z = k + 4
	if u<<2 != z {
		k = z
		goto j
	}
	if K == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
a:
	m.G0 = f + 16
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = N
k:
	if d == -1 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if g == d {
		goto m
	}
	A = g
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = A
	if g != d {
		d = g
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4911))<<32 | base.I64_extend_i32_u(l0+8)
	Fn8591(m, b+4, 17041356, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto o
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, P, 16907809)
	a = m.M
	e = O
b:
	if e == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 0 {
		Fn12726(m, n)
		a = m.M
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = U + -1
	C = e
q:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = Z + -1
	m.G0 = b + 64
	return C
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(D)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(D)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G0
	p = aa - 16
	m.G0 = p
	if i != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, p+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = H
	goto g
i:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(L)
	goto a
h:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	V = Fn8815(m, b+40, 19766285, 24)
	a = m.M
	if V != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	ac = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	h = Fn12723(m, 12)
	a = m.M
	if h == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	Fn8567(m, h, 12, 4657)
	a = m.M
	C = 0
	goto q
m:
	A = d + 1
	goto n
o:
	if n != 0 {
		B = 0
		Q = Fn3050(m, n, o, 1, B, B)
		a = m.M
		e = Q
		goto b
	}
	if o == 0 {
		e = 20275416
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S, 16907861)
	a = m.M
	e = R
	goto b
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, ai, aj, v, d, ak, al, w, am, i, an, x, y, z, A int32
	var n, B, ao, C, ap, aq, ar, as, e, D, E, at, au, av, aw, ax int32
	var F, ay, az, o, aA, G, H, aB, aC, aD, aE, j, p, I, aF, J int32
	var K, L, N, O, P, aG, q, r, Q, R, S, aH, T, U, k, aI int32
	var V, W, X, Y, s, Z, aJ, aa, aK, l, ab, ac, aL, ad, t, aM int32
	var aN, u, ae, aO, f, aP, h, af, aQ, c, aR, g int32
	var ag int64
	_, _, _, _ = aw, aA, aF, aN
	ah = m.G0
	b = ah - 48
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if ai == 3 {
		w = 20512664
		goto h
	}
	aj = m.G0
	v = 16
	d = aj - v
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19602384
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19601556
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b, 20512624, 4599, 19579800, 10, d+4)
	a = m.M
	m.G0 = d + v
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = al
h:
	if l1 != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if l0 == am {
		goto k
	}
j:
	i = Fn2624(m, l0, l1)
	a = m.M
	if i == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if an&64 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	n = i + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	B = i + -4
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | ao&3
	C = x + 3824
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = n
c:
	u = i
d:
	m.G0 = b + 48
	return u
l:
	aR = m.G0
	g = aR - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764544
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19764528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aP = m.G0
	h = aP - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 17063712
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 47
	af = 20102832
	Fn9160(m, 0, h+8, af, h+12, af, 20103702, 65, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = 8
	aO = m.G0
	f = aO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579800
	Fn11408(m, b+ae)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+ae, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 100
	aq = *(*int32)(unsafe.Add(a, _consts[176]))
	if aq == 2 {
		goto o
	}
	ar = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ar
	E = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	at = *(*int32)(unsafe.Add(a, _consts[176]))
	if at != 2 {
		goto p
	}
	Fn4273(m, E)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = D
	av = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if av == au {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
o:
	aw = 0
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(F)
	if ax != F {
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ay
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, o)
	a = m.M
	aA = 0
	G = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(G)
	if G == H {
		goto n
	}
	if o != 0 {
		goto q
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11434(m, e+4)
	a = m.M
	goto e
a:
	T = *(*int32)(unsafe.Add(a, _consts[178]))
	if T != 0 {
		goto r
	}
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(U)
	k = Fn2624(m, l0, l1)
	a = m.M
	if k == U {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aI&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = k + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	Z = k + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aJ&3
	aa = V + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = s
f:
	u = k
	goto d
s:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = az
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if aC == aB {
		goto a
	}
	aD = 0
	aE = m.G0
	j = aE - 16
	m.G0 = j
	p = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if p == 1 {
		goto t
	}
	I = p
u:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(I)
	if p != 1 {
		goto b
	}
	aF = 0
	J = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(J)
	if J == K {
		goto v
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[171]))
	if N == L {
		goto w
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[172]))
	aG = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = O
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(O)
	q = L
x:
	r = *(*int32)(unsafe.Add(a, uint32(P+q)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto g
	}
	Fn2144(m, r)
	a = m.M
g:
	S = q + 4
	if N<<2 != S {
		q = S
		goto x
	}
	if aG == 0 {
		goto b
	}
	Fn12725(m, P)
	a = m.M
b:
	m.G0 = j + 16
	goto a
q:
	Fn4781(m, o)
	a = m.M
	goto s
t:
	I = aD
	goto u
w:
	aH = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(aH)
	goto b
v:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = T + -1
	ab = *(*int32)(unsafe.Add(a, _consts[179]))
	if uint32(ab) <= uint32(l) {
		goto m
	}
	ac = 0
	aL = *(*int32)(unsafe.Add(a, _consts[180]))
	ad = aL + l<<2
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if t == ac {
		goto l
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[178])) = l
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(aM)
	aN = Fn2146(m, t, l0)
	a = m.M
	u = t
	goto d
}
func Fn11063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, h, d, i, e, u, v, f, w, j, k, l, x, y, z int32
	var A, B, g, n, o, p, q, C, D, E, F, G, r, s, H, c int32
	var I int64
	t = m.G0
	b = t - 48
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19623948, 6)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto b
	}
	f = 1
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if w != 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 44
	j = 8
	k = 11
	l = 28
	x = Fn9276(m, l1, 19776179, j, 19775221, j, l0+24, 4925, 19777908, 9, l0, 4926, 19777917, k, l0+l, 4927, 19775348, k, b+l, 4711)
	a = m.M
	if x != 0 {
		c = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r = y
	s = A
c:
	H = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, 19775928, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 48
	return c
b:
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	n = 44
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + n
	o = 28
	p = 8
	q = 11
	C = Fn9276(m, b+o, 19776179, p, 19775221, p, l0+24, 4925, 19777908, 9, l0, 4926, 19777917, q, l0+o, 4927, 19775348, q, b+n, 4711)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630309, 2)
	a = m.M
	if G != 0 {
		c = g
		goto a
	}
	r = d
	s = e
	goto c
}
func Fn11089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, S, T, n, i, w, U, V, W, o, x, X, Y, j, Z, b int32
	var aa, c, h, p, q, ab, y, r, z, A, B, k, ac, s, C, D int32
	var ad, t, E, ae, F, G, u, H, af, d, ag, e, ah, f, I, ai int32
	var aj, v, J, K, ak, al, g int32
	var L, N, O, P, Q, R int64
	l = l2 & 255
	if l3 == 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	n = T + l
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) <= uint32(n) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(U+n<<2))) = l3
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	o = W + l
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(x) <= uint32(o) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(X+o<<2))) = l3
	return
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	v = aj + l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(K) <= uint32(v) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(ak+v<<2))) = I
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(p) <= uint32(j) {
		H = j
		goto i
	}
	q = l1 & 255
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = j
j:
	r = ab + y*20
	z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if z != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k = A
l:
	if uint32(B) <= uint32(k) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = ac + k*9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(q) <= uint32(C) {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+5))
	if D != 0 {
		k = D
		goto l
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(u) < uint32(p) {
		y = u
		goto j
	}
	H = u
i:
	af = m.G0
	d = af - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	O = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	N = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19620844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G0
	b = Z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	L = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19620828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if j != 0 {
		goto h
	}
	I = 0
	goto b
o:
	ah = m.G0
	f = ah - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	P = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = P | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 1 {
		I = G
		goto b
	}
	goto a
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+q+72))))
	t = z + ad
	E = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(E) <= uint32(t) {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = ae + t<<2
	goto c
n:
	if q != C {
		goto a
	}
	F = s + 1
	goto c
g:
	al = m.G0
	g = al - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19620860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11113(m *base.Module, l0 int32) {
	a := m.M
	var h, x, L, N, O, p, P, b, i, c, q, y, Q, n, j, z int32
	var R, A, S, r, s, T, U, V, t, W, d, B, C, u, k, D int32
	var l, v, X, E, Y, Z, w, o, aa, e, F, ab, f, G, ac, g int32
	var H, I, J, K int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(x) <= uint32(h) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if N == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	p = O + h*20
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if P == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		goto i
	}
	if b == 0 {
		goto a
	}
	if uint32(c) <= uint32(b) {
		o = b
		goto b
	}
	y = i + b*9
	Q = *(*int32)(unsafe.Add(a, uint32(y)+1))
	if Q != h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+1)) = 0
j:
	n = b
c:
	if uint32(c) <= uint32(n) {
		F = n
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+n*9)+5))
	if j == 0 {
		goto a
	}
	if uint32(c) <= uint32(j) {
		o = j
		goto b
	}
	z = i + j*9
	R = *(*int32)(unsafe.Add(a, uint32(z)+1))
	if R != h {
		n = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z)+1)) = 0
	n = j
	goto c
e:
	ac = m.G0
	g = ac - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	K = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19622344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ab = m.G0
	f = ab - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	J = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = J | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aa = m.G0
	e = aa - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	I = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = I | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19622328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = B
	k = b
	D = C
g:
	switch u {
	case 0:
		goto k
	default:
	}
	if uint32(c) <= uint32(k) {
		F = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i+k*9)+5))
	if l == 0 {
		goto a
	}
	if uint32(c) <= uint32(l) {
		o = l
		goto b
	}
	v = i + l*9
	X = *(*int32)(unsafe.Add(a, uint32(v)+1))
	if X == h {
		goto l
	}
	E = l
m:
	u = 1
	k = E
	goto g
n:
	B = 1
	C = 0
	goto f
h:
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	H = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19622312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if b == 0 {
		goto a
	}
	if uint32(c) <= uint32(b) {
		o = b
		goto b
	}
	A = l0 + 508
	S = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	s = i + b*9
	T = *(*int32)(unsafe.Add(a, uint32(s)+1))
	if T != h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1)) = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A+U))))
	t = q + V
	if uint32(r) <= uint32(t) {
		G = t
		goto e
	}
	B = 0
	C = t
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(v)+1)) = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+Y))))
	w = q + Z
	if uint32(r) <= uint32(w) {
		G = w
		goto e
	}
	u = 0
	k = l
	D = w
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(S+D<<2))) = 0
	E = k
	goto m
}
func Fn11256(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var o, ai, b, w, p, x, y, z, j, aj, A, B, C, d int32
	var q, r, D, E, e, f, F, G, k, H, I, J, K, L, N, s int64
	var O, t, P, g, Q, R, l, S, T, U, V, W, X, Y, i, u int64
	var Z, aa, c, ab, ac, ad, v, n, ae, af, ag, ah, h int64
	_ = aj
	o = 0
	q = 0
	ai = m.G0
	b = ai - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	if l1 < -342 {
		h = q
		d = o
		goto a
	}
	if l2 == 0 {
		h = q
		d = o
		goto a
	}
	if 308 < l1 {
		goto b
	}
	w = b + 16
	p = base.I32_wrap_i64(l1)
	x = p << 4
	r = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	D = 0
	E = base.I64_clz(l2)
	e = l2 << (uint(E) % 64)
	f = 32
	F = int64(uint64(e) >> (uint(f) % 64))
	G = int64(uint64(r) >> (uint(f) % 64))
	k = 4294967295
	H = e & k
	I = r & k
	J = H * I
	K = int64(uint64(J)>>(uint(f)%64)) + H*G
	L = K&k + F*I
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = D*r + D*e + F*G + int64(uint64(K)>>(uint(f)%64)) + int64(uint64(L)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(w))) = L<<(uint(f)%64) | J&k
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	O = 511
	if s&O != O {
		i = s
		u = N
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	P = 0
	g = 32
	Q = int64(uint64(e) >> (uint(g) % 64))
	R = int64(uint64(t) >> (uint(g) % 64))
	l = 4294967295
	S = e & l
	T = t & l
	U = S * T
	V = int64(uint64(U)>>(uint(g)%64)) + S*R
	W = V&l + Q*T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P*t + P*e + Q*R + int64(uint64(V)>>(uint(g)%64)) + int64(uint64(W)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = W<<(uint(g)%64) | U&l
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Y = X + N
	i = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(X))) + s
	u = Y
c:
	y = base.I32_wrap_i64(E)
	Z = int64(uint64(i) >> 63)
	z = base.I32_wrap_i64(Z)
	if u != -1 {
		goto d
	}
	if 82 < uint64(l1+27) {
		goto e
	}
d:
	aa = Z + 9
	c = int64(uint64(i) >> (uint(aa) % 64))
	j = p*217706>>16 - y + z + 63
	if j < -1022 {
		goto f
	}
	if c<<(uint(aa)%64) == i {
		goto g
	}
	ab = c
h:
	if c&3 == 1 {
		goto i
	}
	ac = c
j:
	if uint64(u) < 2 {
		goto k
	}
	ad = c
l:
	if uint64(l1+4) < 28 {
		goto m
	}
	v = c
n:
	n = v&1 + v
	aj = base.B2i32(18014398509481983 < uint64(n))
	if 18014398509481983 < uint64(n) {
		goto o
	}
	A = 1023
p:
	B = A + j
	if 2046 < uint32(B) {
		goto b
	}
	if 18014398509481983 < uint64(n) {
		goto q
	}
	ae = int64(uint64(n)>>1) & 9218868437227405311
r:
	h = ae
	d = B
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
b:
	m.G0 = b + 32
	return
e:
	C = z ^ 1
	h = i << (uint(base.I64_extend_i32_u(C)) % 64)
	d = p*217706>>16 - (C + y) + -31692
	goto a
f:
	if uint32(j) < 4294966211 {
		h = 0
		d = o
		goto a
	}
	af = int64(uint64(c) >> (uint(base.I64_extend_i32_u(-1022-j)) % 64))
	ag = 1
	ah = af&ag + af
	h = int64(uint64(ah) >> (uint(ag) % 64))
	d = base.B2i32(9007199254740991 < uint64(ah))
	goto a
g:
	ab = c & 72057594037927932
	goto h
i:
	ac = ab
	goto j
k:
	ad = ac
	goto l
m:
	v = ad
	goto n
o:
	A = 1024
	goto p
q:
	ae = 0
	goto r
}
func Fn11268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, e, o, p, q, r, i, c, s, t, u, v, w, x, y int32
	var g, z, A, P, Q, d, j, B, R, C, k, S, T, U, V, W int32
	var D, X, Y, Z, aa, ab, ac int32
	var f, E, ad, F, ae, h, G, af, H, ag, I, l, J, K, ah, L int64
	var N, n, ai, aj int64
	O = m.G0
	b = O - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(l1) == 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	o = (e + -1) & 1073741823
	p = o + 1
	q = 3
	r = p & q
	f = base.I64_extend_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(q) {
		y = i
		J = 0
		goto g
	}
	c = i
	s = p & 2147483644
	E = 0
h:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	F = ad*f + E
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(F)
	t = c + 4
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	h = 32
	G = ae*f + int64(uint64(F)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(G)
	u = c + 8
	af = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	H = af*f + int64(uint64(G)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(H)
	v = c + 12
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	I = ag*f + int64(uint64(H)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
	l = int64(uint64(I) >> (uint(h) % 64))
	w = c + 16
	x = s + -4
	if x != 0 {
		c = w
		s = x
		E = l
		goto h
	}
	if r == 0 {
		n = l
		goto i
	}
	y = w
	J = l
g:
	g = y
	z = r
	K = J
j:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	L = ah*f + K
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(L)
	N = int64(uint64(L) >> 32)
	A = z + -1
	if A != 0 {
		g = g + 4
		z = A
		K = N
		goto j
	}
	n = N
i:
	if n == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != P {
		D = i
		goto b
	}
	Q = m.G0
	d = Q - 16
	m.G0 = d
	j = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = B << 1
	if uint32(j) < uint32(C) {
		goto k
	}
	k = j
l:
	Fn11364(m, d+j, B, R, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == -1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(D+e<<2))) = base.I32_wrap_i64(n)
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = W
	goto b
k:
	k = C
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	m.G0 = d + 16
	goto o
c:
	Fn11368(m, b, l0, 0, base.I32_ctz(l1))
	a = m.M
	goto d
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
}
func Fn11415(m *base.Module, l0 int32) int32 {
	a := m.M
	var aF, c, y, aG, I, aH, aI, aJ, aK, p, z, J, aL, K, L, N int32
	var O, P, Q, aM, A, B, R, S, T, aN, U, C, V, q, aO, W int32
	var i, X, Y, Z, aa, D, j, r, aP, ab, ac, ad, E, ae, s, aQ int32
	var af, k, ag, ah, ai, aj, F, l, t, aR, ak, al, f, am, e, n int32
	var aS, an, ao, ap, aT, G, aq, ar, H, aU, aV, as, u, aW, aX, aY int32
	var aZ, g, at, au, a0, a1, a2, a3, v, av, a4, aw, b, a5, h, w int32
	var ax, ay, x, a6, d, az, aA, aB, a7, o, a8, a9, aC, aD, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, aE int64
	_ = aL
	aF = m.G0
	c = aF - 80
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if I != 0 {
		goto m
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = aG
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if aI == aH {
		goto o
	}
	aJ = 0
	aK = m.G0
	p = aK - 16
	m.G0 = p
	z = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if z == 1 {
		goto p
	}
	J = z
q:
	*(*uint8)(unsafe.Add(a, _consts[166])) = uint8(J)
	if z != 1 {
		goto b
	}
	aL = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(K)
	if K == L {
		goto r
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[171]))
	if O == N {
		goto s
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[172]))
	aM = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = P
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(P)
	A = N
t:
	B = *(*int32)(unsafe.Add(a, uint32(Q+A)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	if S != 0 {
		goto d
	}
	Fn2144(m, B)
	a = m.M
d:
	T = A + 4
	if O<<2 != T {
		A = T
		goto t
	}
	if aM == 0 {
		goto b
	}
	Fn12725(m, Q)
	a = m.M
b:
	m.G0 = p + 16
o:
	U = 16879331
	C = 28
	V = 1
	q = 0
u:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[183]))))
	if aO == 0 {
		ac = q
		goto e
	}
	W = q + 1
	if V != W {
		q = W
		goto u
	}
	i = V
v:
	X = 16843008
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	aa = -2139062144
	if (X-Y|Y)&(X-Z|Z)&aa != aa {
		j = i
		goto w
	}
	D = i + 8
	if uint32(D) <= 20 {
		i = D
		goto v
	}
	j = D
w:
	if C == j {
		goto f
	}
	r = 0
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U+j+r))))
	if aP == 0 {
		goto y
	}
	ab = r + 1
	if C-j != ab {
		r = ab
		goto x
	}
f:
	Fn8594(m, 19766325, 51, 19766352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn4781(m, I)
	a = m.M
	goto n
p:
	J = aJ
	goto q
s:
	aN = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(aN)
	goto b
r:
	Fn10203(m, p+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = 17056943
	E = 236
	ae = 1
	s = 0
A:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[185]))))
	if aQ == 0 {
		al = s
		goto g
	}
	af = s + 1
	if ae != af {
		s = af
		goto A
	}
	k = ae
B:
	ag = 16843008
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	aj = -2139062144
	if (ag-ah|ah)&(ag-ai|ai)&aj != aj {
		l = k
		goto C
	}
	F = k + 8
	if uint32(F) <= 228 {
		k = F
		goto B
	}
	l = F
C:
	if E == l {
		goto h
	}
	t = 0
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad+l+t))))
	if aR == 0 {
		goto E
	}
	ak = t + 1
	if E-l != ak {
		t = ak
		goto D
	}
h:
	Fn8594(m, 19766325, 51, 19766352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if ac+1 != C {
		goto f
	}
	goto z
y:
	ac = r + j
	goto e
F:
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
G:
	e = Fn1776(m)
	a = m.M
	if e != 0 {
		goto H
	}
	H = 0
I:
	if H != 0 {
		goto J
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	as = aV + 88
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aU
	if u == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aX = *(*int32)(unsafe.Add(a, _consts[167]))
	if aX == 2 {
		goto L
	}
	aY = 0
	aZ = m.G0
	g = aZ - 16
	m.G0 = g
	at = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aY
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 79
	a0 = *(*int32)(unsafe.Add(a, _consts[167]))
	if a0 != 2 {
		goto M
	}
	Fn4273(m, au)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[165])) = at
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
	if a2 == a1 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = g + 16
L:
	a3 = *(*int32)(unsafe.Add(a, _consts[168]))
	if aW == a3 {
		goto N
	}
	v = c + 40
	av = 0
	a4 = m.G0
	aw = 48
	b = a4 - aw
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(av)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(a5)
	Fn11411(m, b+36, b+47)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = be
	m.G0 = b + aw
O:
	ay = 40
	x = c + ay
	bf = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	a6 = m.G0
	d = a6 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = 19763884
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aE)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aE)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19763924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if al+1 != E {
		goto h
	}
	goto F
E:
	al = t + l
	goto g
N:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto j
	}
	Fn2144(m, f)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	o = *(*int32)(unsafe.Add(a, uint32(a7)))
	if o == 0 {
		goto a
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[165]))
	if a8 < a9 {
		goto P
	}
	Fn8601(m, o)
	a = m.M
a:
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = H
	m.G0 = c + 80
	return 1
H:
	n = Fn3052(m, ad)
	a = m.M
	if n != 0 {
		goto Q
	}
	G = 0
k:
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	H = G
	goto I
R:
	aT = Fn4149(m, U, f, e)
	a = m.M
	G = aT
	goto k
Q:
	aS = Fn1870(m, e, 16966913, n)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	ap = 0
	if aS < ap {
		G = ap
		goto k
	}
	goto R
K:
	h = c + 40
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto S
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11406(m, g+4)
	a = m.M
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
	goto a
}
func Fn11565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, aL, p, q, r, s, t, u, ag, ah, ai, aj, ak, h, aM, aN int32
	var v, w, x, y, z, A, al, am, an, ao, ap, i, B, aO, aP, C int32
	var aq, b, ar, f, D, aQ, aR, E, as, c, aS, g, aT, F, G, H int32
	var I, J, K, at, au, av, aw, ax, j, L, aU, aV, k, ay, aW, aX int32
	var N, O, P, Q, R, S, az, aA, aB, aC, aD, l, T, aY, aZ, n int32
	var d, a0, aE, e, a1, U, V, W, X, Y, Z, aF, aG, aH, aI, aJ int32
	var o, a2, a3, aa, ab, ac, ad, ae, af int32
	var a4, a5, a6, a7, a8, a9, ba, bb int64
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(p) < uint32(q) {
		goto f
	}
	r = q
g:
	s = 0
	if r == s {
		h = s
		goto a
	}
	t = aK
	u = aL
	ag = r
h:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ah != ai {
		goto i
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		t = t + aj
		u = u + aj
		ag = ak
		goto h
	}
	h = s
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(v) < uint32(w) {
		goto j
	}
	x = w
k:
	y = 0
	if x == y {
		i = y
		goto b
	}
	z = aM
	A = aN
	al = x
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if am != an {
		goto m
	}
	ao = 1
	ap = al + -1
	if ap != 0 {
		z = z + ao
		A = A + ao
		al = ap
		goto l
	}
	i = y
b:
	if i != 0 {
		goto n
	}
	B = v - w
o:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if B != 0 {
		goto p
	}
	C = base.B2i32(uint32(aO) < uint32(aP))
q:
	if C != 0 {
		goto r
	}
	aq = 32
s:
	b = l0 + aq
	if C != 0 {
		goto t
	}
	ar = 48
u:
	f = l0 + ar
	if h != 0 {
		goto v
	}
	D = p - q
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if D != 0 {
		goto x
	}
	E = base.B2i32(uint32(aQ) < uint32(aR))
y:
	as = 4
	c = l0 + (E^1)<<(uint(as)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = l0 + E<<(uint(as)%32)
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(F) < uint32(G) {
		goto z
	}
	H = G
A:
	I = 0
	if H == I {
		j = I
		goto c
	}
	J = aS
	K = aT
	at = H
B:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au != av {
		goto C
	}
	aw = 1
	ax = at + -1
	if ax != 0 {
		J = J + aw
		K = K + aw
		at = ax
		goto B
	}
	j = I
c:
	if j != 0 {
		goto D
	}
	L = F - G
E:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L != 0 {
		goto F
	}
	k = base.B2i32(uint32(aU) < uint32(aV))
G:
	if k != 0 {
		goto H
	}
	ay = b
I:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(N) < uint32(O) {
		goto J
	}
	P = O
K:
	Q = 0
	if P == Q {
		l = Q
		goto d
	}
	R = aW
	S = aX
	az = P
L:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aA != aB {
		goto M
	}
	aC = 1
	aD = az + -1
	if aD != 0 {
		R = R + aC
		S = S + aC
		az = aD
		goto L
	}
	l = Q
d:
	if l != 0 {
		goto N
	}
	T = N - O
O:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if T != 0 {
		goto P
	}
	n = base.B2i32(uint32(aY) < uint32(aZ))
Q:
	if n != 0 {
		goto R
	}
	d = ay
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto T
	}
	aE = c
U:
	if k != 0 {
		goto V
	}
	e = aE
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(U) < uint32(V) {
		goto X
	}
	W = V
Y:
	X = 0
	if W == X {
		o = X
		goto e
	}
	Y = a0
	Z = a1
	aF = W
Z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aG != aH {
		goto aa
	}
	aI = 1
	aJ = aF + -1
	if aJ != 0 {
		Y = Y + aI
		Z = Z + aI
		aF = aJ
		goto Z
	}
	o = X
e:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if k != 0 {
		goto ab
	}
	aa = g
ac:
	a4 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	if o != 0 {
		goto ad
	}
	ab = U - V
ae:
	if ab != 0 {
		goto af
	}
	ac = base.B2i32(uint32(a3) < uint32(a2))
ag:
	if ac != 0 {
		goto ah
	}
	ad = e
ai:
	a6 = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = a7
	if ac != 0 {
		goto aj
	}
	ae = d
ak:
	a8 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = a9
	if n != 0 {
		goto al
	}
	af = f
am:
	ba = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = bb
	return
f:
	r = p
	goto g
i:
	h = ah - ai
	goto a
j:
	x = v
	goto k
m:
	i = am - an
	goto b
n:
	B = i
	goto o
p:
	C = base.B2i32(B < 0)
	goto q
r:
	aq = 48
	goto s
t:
	ar = 32
	goto u
v:
	D = h
	goto w
x:
	E = base.B2i32(D < 0)
	goto y
z:
	H = F
	goto A
C:
	j = au - av
	goto c
D:
	L = j
	goto E
F:
	k = base.B2i32(L < 0)
	goto G
H:
	ay = c
	goto I
J:
	P = N
	goto K
M:
	l = aA - aB
	goto d
N:
	T = l
	goto O
P:
	n = base.B2i32(T < 0)
	goto Q
R:
	d = f
	goto S
T:
	aE = b
	goto U
V:
	e = g
	goto W
X:
	W = U
	goto Y
aa:
	o = aG - aH
	goto e
ab:
	aa = b
	goto ac
ad:
	ab = o
	goto ae
af:
	ac = base.B2i32(ab < 0)
	goto ag
ah:
	ad = d
	goto ai
aj:
	ae = e
	goto ak
al:
	af = c
	goto am
}
func Fn11684(m *base.Module, l0 int32) {
	a := m.M
	var b, q, r, s, t, V, W, u, v, h, w, X, x, Y, Z, y int32
	var aa, i, z, ab, d, A, B, c, C, D, E, j, F, ac, e, G int32
	var H, ad, I, k, J, ae, f, K, L, af, g, N, O, ag, ah, ai int32
	var aj, P, l, Q, ak, n, R, S, o, T, al, p, U int32
	var am, an int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + -1
	if q != 1 {
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
		if r == 255 {
		} else {
			if r == 2 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(b)+56))
				t = *(*int32)(unsafe.Add(a, uint32(s)))
				*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
				if t != 1 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(b)+56))
					W = *(*int32)(unsafe.Add(a, uint32(b+60)))
					Fn11505(m, V, W)
					a = m.M
				}
			}
		}
		u = *(*int32)(unsafe.Add(a, uint32(b)+88))
		v = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if v == 0 {
		} else {
			h = u
			w = v
			for {
				X = *(*int32)(unsafe.Add(a, uint32(h)))
				Fn12725(m, X)
				a = m.M
				x = w + -1
				if x != 0 {
					h = h + 4
					w = x
					continue
				}
				break
				break
			}
		}
		Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
		if Y == 0 {
		} else {
			Fn12725(m, u)
			a = m.M
		}
		Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
		Fn12725(m, Z)
		a = m.M
		if b == -1 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + -1
			if y != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if aa == 2 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		z = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = z + -1
		if z != 1 {
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
			Fn11505(m, i, ab)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + -1
	if A != 1 {
	} else {
		Fn11676(m, d+16)
		a = m.M
		if d == -1 {
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = B + -1
			if B != 1 {
			} else {
				Fn12725(m, d)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if c == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = C + -1
		if C != 1 {
		} else {
			Fn11676(m, c+16)
			a = m.M
			if c == -1 {
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + -1
				if D != 1 {
				} else {
					Fn12725(m, c)
					a = m.M
				}
			}
		}
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1344)))
	if E == 255 {
	} else {
		if E == 2 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+1332))
			F = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = F + -1
			if F != 1 {
			} else {
				ac = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
				Fn11505(m, j, ac)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + -1
	if G != 1 {
	} else {
		Fn11676(m, e+16)
		a = m.M
		if e == -1 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(e)+4))
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = H + -1
			if H != 1 {
			} else {
				Fn12725(m, e)
				a = m.M
			}
		}
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if ad == 2 {
	} else {
		I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1372)))
		if I == 255 {
		} else {
			if I == 2 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+1360))
				J = *(*int32)(unsafe.Add(a, uint32(k)))
				*(*int32)(unsafe.Add(a, uint32(k))) = J + -1
				if J != 1 {
				} else {
					ae = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
					Fn11505(m, k, ae)
					a = m.M
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
		K = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = K + -1
		if K != 1 {
		} else {
			Fn11676(m, f+16)
			a = m.M
			if f == -1 {
			} else {
				L = *(*int32)(unsafe.Add(a, uint32(f)+4))
				*(*int32)(unsafe.Add(a, uint32(f)+4)) = L + -1
				if L != 1 {
				} else {
					Fn12725(m, f)
					a = m.M
				}
			}
		}
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if af == -1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
		N = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = N + -1
		if N != 1 {
		} else {
			Fn11676(m, g+16)
			a = m.M
			if g == -1 {
			} else {
				O = *(*int32)(unsafe.Add(a, uint32(g)+4))
				*(*int32)(unsafe.Add(a, uint32(g)+4)) = O + -1
				if O != 1 {
				} else {
					Fn12725(m, g)
					a = m.M
				}
			}
		}
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
		if ag == 0 {
		} else {
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
			Fn12726(m, ah)
			a = m.M
		}
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
		if ai == 0 {
		} else {
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
			Fn12726(m, aj)
			a = m.M
		}
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	an = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if am^2|an == 0 {
	} else {
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
		if P == 255 {
		} else {
			if P == 2 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				Q = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = Q + -1
				if Q != 1 {
				} else {
					ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					Fn11505(m, l, ak)
					a = m.M
				}
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		R = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = R + -1
		if R != 1 {
		} else {
			Fn11635(m, n)
			a = m.M
		}
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
		if S == 255 {
		} else {
			if S == 2 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+704))
				T = *(*int32)(unsafe.Add(a, uint32(o)))
				*(*int32)(unsafe.Add(a, uint32(o))) = T + -1
				if T != 1 {
				} else {
					al = *(*int32)(unsafe.Add(a, uint32(l0)+708))
					Fn11505(m, o, al)
					a = m.M
				}
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
		U = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = U + -1
		if U != 1 {
		} else {
			Fn11635(m, p)
			a = m.M
		}
	}
	return
}
func Fn11807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, h, i, v, w, j, e, f, g, k, x, d, y int32
	var l, z, c, A, n, B, o, C, D, E, p, q, r int32
	var F, G, H, I int64
	s = m.G0
	b = s - 32
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if t == 1 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F^2|G == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if u == 2 {
		goto e
	}
	h = l2 + 216
	i = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+354)))
	if v != 1 {
		j = 0
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+355)))
	j = w
f:
	Fn11534(m, b+16, l1, h, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 2 {
		d = e
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f&j&1 == 0 {
		p = e
		q = f
		r = g
		goto b
	}
	Fn11533(m, b, l3, e, g, g, l1, h)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 2 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = x
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(y) < 2 {
		goto i
	}
	l = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+l)
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + l
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = E
	q = k
	r = D
	goto b
i:
	Fn12726(m, d)
	a = m.M
	Fn11706(m, b+16, l1, l2, l3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != 1 {
		goto j
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(I, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	Fn11706(m, b+16, l1, l2, l3)
	a = m.M
	n = 1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != n {
		goto k
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(H, int64(32))
	o = n
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto a
k:
	o = 0
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn11824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, f, G, Z, aa, ab, x, H, ac, I, q, g, J, K, ad, ae int32
	var h, L, y, c, r, s, t, N, af, ag, z, ah, A, O, P, ai int32
	var u, B, Q, aj, C, ak, D, al, E, i, v, am, R, j, an, S int32
	var T, ao, ap, e, k, aq, U, F, ar, V, as, l, n, w, o, W int32
	var X, at, au, p int32
	var d, b int64
	Y = m.G0
	f = Y - 16
	m.G0 = f
	G = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != G {
		goto m
	}
	if l2 == 0 {
		p = G
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = l1
n:
	H = x + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = ac & 255
	q = aa << 1
	g = ab
h:
	if q == 0 {
		goto o
	}
	J = q + -2
	K = g + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(I) < uint32(ad) {
		q = J
		g = K
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ae&255) < uint32(I) {
		q = J
		g = K
		goto h
	}
i:
	p = 0
b:
	m.G0 = f + 16
	return p
m:
	h = f + 4
	if l2 == 0 {
		goto j
	}
	L = l2 + -7
	if uint32(l2) < uint32(L) {
		goto p
	}
	y = L
q:
	c = 0
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	s = base.I32_extend8_s(r)
	if s < 0 {
		goto s
	}
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto t
	}
	if uint32(y) <= uint32(c) {
		i = c
		goto k
	}
	t = c
u:
	N = l1 + t
	af = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if (af|ag)&-2139062144 != 0 {
		i = t
		goto k
	}
	z = t + 8
	if uint32(z) < uint32(y) {
		t = z
		goto u
	}
	i = z
k:
	if uint32(l2) <= uint32(i) {
		j = i
		goto c
	}
	v = i
v:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if am < 0 {
		j = v
		goto c
	}
	R = v + 1
	if l2 != R {
		v = R
		goto v
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
w:
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if S != 0 {
		goto x
	}
	p = 1
	goto b
o:
	if H == l1+l2 {
		p = 1
		goto b
	}
	x = H
	goto n
p:
	y = 0
	goto q
c:
	if uint32(j) < uint32(l2) {
		c = j
		goto r
	}
	goto j
t:
	j = c + 1
	goto c
s:
	d = 1103806595072
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[188]))))
	switch ah + -2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		b = d
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = b | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto w
e:
	j = E + 1
	goto c
d:
	D = c + 2
	if uint32(l2) <= uint32(D) {
		b = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	if al <= -65 {
		E = D
		goto e
	}
	b = 2203318222848
	goto a
B:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1+P))))
	switch r + -240 {
	case 0:
		goto C
	default:
	case 4:
		goto D
	}
	if 2 < uint32((s+15)&255) {
		b = d
		goto a
	}
	if B < -64 {
		goto f
	}
	b = d
	goto a
E:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+O))))
	switch r + -224 {
	case 0:
		goto F
	default:
	case 13:
		goto G
	}
	if uint32((s+31)&255) < 12 {
		goto H
	}
	if s&-2 != -18 {
		b = d
		goto a
	}
	if u < -64 {
		goto d
	}
	b = d
	goto a
I:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1+A))))
	if -65 < ai {
		b = d
		goto a
	}
	E = A
	goto e
A:
	P = c + 1
	if uint32(P) < uint32(l2) {
		goto B
	}
	b = 0
	goto a
z:
	O = c + 1
	if uint32(O) < uint32(l2) {
		goto E
	}
	b = 0
	goto a
y:
	A = c + 1
	if uint32(A) < uint32(l2) {
		goto I
	}
	b = 0
	goto a
G:
	if -97 < u {
		b = d
		goto a
	}
	goto d
F:
	if u&-32 == -96 {
		goto d
	}
	b = d
	goto a
H:
	if u < -64 {
		goto d
	}
	b = d
	goto a
f:
	Q = c + 2
	if uint32(Q) < uint32(l2) {
		goto J
	}
	b = 0
	goto a
D:
	if -113 < B {
		b = d
		goto a
	}
	goto f
C:
	if uint32((B+112)&255) < 48 {
		goto f
	}
	b = d
	goto a
J:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1+Q))))
	if !(aj <= -65) {
		b = 2203318222848
		goto a
	}
	C = c + 3
	if uint32(l2) <= uint32(C) {
		b = 0
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1+C))))
	if ak < -64 {
		E = C
		goto e
	}
	b = 3302829850624
	goto a
x:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = T
K:
	k = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if k <= -1 {
		goto L
	}
	l = e + 1
	n = k & 255
g:
	w = ap << 3
	o = ao
l:
	if w == 0 {
		goto M
	}
	W = w + -8
	X = o + 8
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(n) < uint32(at) {
		w = W
		o = X
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(au) < uint32(n) {
		w = W
		o = X
		goto l
	}
	goto i
L:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	U = aq & 63
	F = k & 31
	if !(4294967263 < uint32(k)) {
		l = e + 2
		n = F<<6 | U
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	V = U<<6 | ar&63
	if !(4294967280 <= uint32(k)) {
		l = e + 3
		n = V | F<<12
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	l = e + 4
	n = V<<6 | as&63 | F<<18&1835008
	goto g
M:
	if l == T+S {
		p = 1
		goto b
	}
	e = l
	goto K
}
func Fn12389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, r, f, w, x, y, aa, d, z, ab, j, s, g, A, B int32
	var ac, e, C, ad, o, D, c, E int32
	var F, t, k, h, G, ae, H, af, ag, I, J, u, K, L, N, O int64
	var P, l, n, i, Q, ah, R, ai, aj, S, T, v, U, V, W, X int64
	var Y, p, q int64
	Z = m.G0
	b = Z - 64
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	F = 0
	o = 10
	p = F
	q = F
b:
	D = Fn12363(m, l0, (l3^-1)&1, l1, p, q, o)
	a = m.M
	if D != 0 {
		c = D
		goto a
	}
	E = 0
g:
	m.G0 = b + 64
	return E
a:
	*(*int32)(unsafe.Add(a, _consts[189])) = c
	E = -1
	goto g
f:
	t = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch r + 2 {
	case 0:
		j = 0
		l = t
		goto c
	case 1:
		goto h
	default:
	}
	f = 28
	if 999999999 < uint32(r) {
		c = f
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if k < 0 {
		c = f
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = b + 32
	h = 0
	G = 1000000000
	y = b + 60
	aa = m.G0
	d = aa - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	if k|int64(-9223372036854775807-1) != h {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
d:
	Fn12736(m, d, G, h, k, h)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ag
	m.G0 = d + 48
	I = 0
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	u = I - J&1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(u^J != I)|base.B2i32(ab != 0) != 0 {
		c = f
		goto a
	}
	if u < 0 {
		c = f
		goto a
	}
	K = 0
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	N = L + base.I64_extend_i32_u(r)
	O = base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(L))) + u
	P = K - O&1
	if P^O != K {
		c = f
		goto a
	}
	if P < 0 {
		c = f
		goto a
	}
	j = 1
	l = N
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch s + 2 {
	case 0:
		o = j
		p = l
		q = t
		goto b
	case 1:
		goto k
	default:
	}
	g = 28
	if 999999999 < uint32(s) {
		c = g
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if n < 0 {
		c = g
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	i = 0
	Q = 1000000000
	B = b + 28
	ac = m.G0
	e = ac - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if n|int64(-9223372036854775807-1) != i {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
e:
	Fn12736(m, e, Q, i, n, i)
	a = m.M
	ai = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	m.G0 = e + 48
	S = 0
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = S - T&1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(v^T != S)|base.B2i32(ad != 0) != 0 {
		c = g
		goto a
	}
	if v < 0 {
		c = g
		goto a
	}
	U = 0
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	W = V + base.I64_extend_i32_u(s)
	X = base.I64_extend_i32_u(base.B2i32(uint64(W) < uint64(V))) + v
	Y = U - X&1
	if Y^X != U {
		c = g
		goto a
	}
	if Y < 0 {
		c = g
		goto a
	}
	o = j | 4
	p = l
	q = W
	goto b
h:
	j = 2
	l = 0
	goto c
i:
	if uint64(k) < 2 {
		goto d
	}
	Fn12739(m, d+16, -1, 9223372036854775807, G, h)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if h == H {
		goto n
	}
	z = base.B2i32(uint64(H) < uint64(h))
o:
	if z != 0 {
		goto j
	}
	goto d
n:
	z = base.B2i32(uint64(ae) < uint64(k))
	goto o
k:
	o = j | 8
	p = l
	q = t
	goto b
l:
	if uint64(n) < 2 {
		goto e
	}
	Fn12739(m, e+16, -1, 9223372036854775807, Q, i)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(e)+16))
	R = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if i == R {
		goto p
	}
	C = base.B2i32(uint64(R) < uint64(i))
q:
	if C != 0 {
		goto m
	}
	goto e
p:
	C = base.B2i32(uint64(ah) < uint64(n))
	goto q
}
func Fn12405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a1, k, Y, Z, a2, aa, ab, b, a3, ac, c, a4, v, a5, w, a6 int32
	var ad, x, a7, G, e, ae, af, ag, ah, H, ai, aj, ak, I, al, am int32
	var a8, l, n, a9, y, ba, z, bb, an, A, bc, J, f, ao, ap, aq int32
	var ar, K, as, at, au, L, av, aw, bd, o, ax, ay, az, N, be, O int32
	var bf, bg, p, aA, bh, bi, bj, P, aB, g, bk, aC, aD, bl, q, Q int32
	var r, aE, B, h, aF, bm, C, bn, aG, aH, bo, aI, aJ, bp, s, i int32
	var aK, aL, R, aM, aN, S, bq, d, br, D, bs, E, bt, aO, F, bu int32
	var T, j, aP, aQ, aR, aS, U, aT, aU, aV, V, aW, aX, bv, t, aY int32
	var W, bw, bx, X, by, aZ, a0, bz, u int32
	_, _, _, _ = bf, bh, bj, bz
	a1 = m.G0
	k = a1 - 16
	m.G0 = k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch Y + -46 {
	case 0:
		goto m
	case 1:
		P = l0
		goto h
	default:
	}
	if Y != 0 {
		b = l0
		goto j
	}
k:
	ab = *(*int32)(unsafe.Add(a, _consts[190]))
	if ab != 0 {
		P = ab
		goto h
	}
n:
	*(*int32)(unsafe.Add(a, _consts[189])) = 48
	u = -1
g:
	m.G0 = k + 16
	return u
o:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d&3 == 0 {
		j = d
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if br != 0 {
		goto p
	}
	aY = d - d
q:
	W = aY + 1
	if uint32(bq) < uint32(W) {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = d
	a0 = bw
s:
	bz = Fn12680(m, a0, aZ)
	a = m.M
	u = S
	goto g
h:
	Fn12440(m)
	a = m.M
	aB = P + -1
t:
	g = aB + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bk == 47 {
		aB = g
		goto t
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[191]))
	if aD == aC {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, _consts[192]))
	q = aC
	Q = aD
	r = -1
v:
	aE = bl + Q<<3
	B = *(*int32)(unsafe.Add(a, uint32(aE+-8)))
	h = Fn12685(m, B)
	a = m.M
	if r == -1 {
		goto w
	}
	if uint32(h) <= uint32(q) {
		s = q
		i = r
		goto i
	}
w:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 0 {
		goto x
	}
	if aF&255 != 47 {
		goto l
	}
x:
	bm = Fn12675(m, g, B, h)
	a = m.M
	if bm != 0 {
		s = q
		i = r
		goto i
	}
	if h == 0 {
		aI = aF
		goto y
	}
	C = h
z:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B+-1+C))))
	if bn != 47 {
		aH = C
		goto A
	}
	aG = C + -1
	if aG != 0 {
		C = aG
		goto z
	}
	aH = 0
A:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g+aH))))
	aI = bo
y:
	aJ = aI & 255
	if aJ == 47 {
		goto l
	}
	if aJ != 0 {
		s = q
		i = r
		goto i
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	bp = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	s = h
	i = bp
i:
	aK = Q + -1
	if aK != 0 {
		q = s
		Q = aK
		r = i
		goto v
	}
	if i != -1 {
		goto B
	}
u:
	*(*int32)(unsafe.Add(a, _consts[189])) = 44
	S = -1
C:
	if S != -1 {
		goto o
	}
	u = -1
	goto g
j:
	a3 = 0
	ac = *(*int32)(unsafe.Add(a, _consts[193]))
	c = *(*int32)(unsafe.Add(a, _consts[190]))
	if c&3 == a3 {
		e = c
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a4 != 0 {
		goto D
	}
	n = c - c
E:
	if b&3 == 0 {
		f = b
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a9 != 0 {
		goto F
	}
	ax = b - b
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+n+-1))))
	az = base.B2i32(ay != 47)
	N = n + ax + az + 1
	be = *(*int32)(unsafe.Add(a, _consts[194]))
	if uint32(N) <= uint32(be) {
		p = ac
		aA = c
		goto H
	}
	O = Fn12728(m, ac, N)
	a = m.M
	if O == 0 {
		goto n
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = N
	*(*int32)(unsafe.Add(a, _consts[193])) = O
	bg = *(*int32)(unsafe.Add(a, _consts[190]))
	p = O
	aA = bg
H:
	bh = Fn12680(m, p, aA)
	a = m.M
	if ay == 47 {
		goto I
	}
	bi = 47
	*(*uint16)(unsafe.Add(a, uint32(p+n))) = uint16(bi)
I:
	bj = Fn12680(m, p+n+az, b)
	a = m.M
	P = p
	goto h
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if Z == 0 {
		goto k
	}
	if Z == 47 {
		goto J
	}
	aa = 0
K:
	b = l0 + aa
	goto j
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a2 == 0 {
		goto k
	}
	aa = 2
	goto K
d:
	n = l - c
	goto E
b:
	ae = e + -5
	af = e + -4
L:
	ag = 4
	ah = ae + ag
	H = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = H
		goto L
	}
	ak = ah
	I = H
M:
	al = 1
	am = ak + al
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a8 != 0 {
		ak = am
		I = I + al
		goto M
	}
	l = am
	goto d
D:
	v = c + 1
	if v&3 == 0 {
		e = v
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a5 == 0 {
		l = v
		goto d
	}
	w = c + 2
	if w&3 == 0 {
		e = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		l = w
		goto d
	}
	ad = 3
	x = c + ad
	if x&ad == 0 {
		e = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		l = x
		goto d
	}
	G = c + 4
	if G&3 != 0 {
		l = G
		goto d
	}
	e = G
	goto b
e:
	ax = o - b
	goto G
c:
	ao = f + -5
	ap = f + -4
N:
	aq = 4
	ar = ao + aq
	K = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = K
		goto N
	}
	au = ar
	L = K
O:
	av = 1
	aw = au + av
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd != 0 {
		au = aw
		L = L + av
		goto O
	}
	o = aw
	goto e
F:
	y = b + 1
	if y&3 == 0 {
		f = y
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ba == 0 {
		o = y
		goto e
	}
	z = b + 2
	if z&3 == 0 {
		f = z
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bb == 0 {
		o = z
		goto e
	}
	an = 3
	A = b + an
	if A&an == 0 {
		f = A
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bc == 0 {
		o = A
		goto e
	}
	J = b + 4
	if J&3 != 0 {
		o = J
		goto e
	}
	f = J
	goto c
B:
	aL = g + s + -1
P:
	R = aL + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aM == 47 {
		aL = R
		goto P
	}
	if aM != 0 {
		goto Q
	}
	aN = 17022416
R:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aN
	S = i
	goto C
Q:
	aN = R
	goto R
r:
	if l4 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 68
	u = -1
	goto g
f:
	aY = t - d
	goto q
a:
	aP = j + -5
	aQ = j + -4
T:
	aR = 4
	aS = aP + aR
	U = aQ + aR
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = -2139062144
	if (16843008-aT|aT)&aU == aU {
		aP = aS
		aQ = U
		goto T
	}
	aV = aS
	V = U
U:
	aW = 1
	aX = aV + aW
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bv != 0 {
		aV = aX
		V = V + aW
		goto U
	}
	t = aX
	goto f
p:
	D = d + 1
	if D&3 == 0 {
		j = D
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bs == 0 {
		t = D
		goto f
	}
	E = d + 2
	if E&3 == 0 {
		j = E
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bt == 0 {
		t = E
		goto f
	}
	aO = 3
	F = d + aO
	if F&aO == 0 {
		j = F
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bu == 0 {
		t = F
		goto f
	}
	T = d + 4
	if T&3 != 0 {
		t = T
		goto f
	}
	j = T
	goto a
S:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = Fn12728(m, bx, W)
	a = m.M
	if X == 0 {
		*(*int32)(unsafe.Add(a, _consts[189])) = 48
		u = -1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = by
	a0 = X
	goto s
}
func Fn12557(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(d) < 1141899264 {
		goto c
	}
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
b:
	return g
c:
	if 1071382527 < uint32(d) {
		goto d
	}
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(d) {
		goto e
	}
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
d:
	c = base.F64_abs(l0)
	if 1072889855 < uint32(d) {
		goto f
	}
	if 1072037887 < uint32(d) {
		goto g
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	if 1073971199 < uint32(d) {
		goto h
	}
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
	e = 1
	goto a
h:
	a = base.F64_div(float64(-1), c)
	e = 3
	goto a
e:
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[195])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[196])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto i
	}
	n = l
j:
	g = n
	goto b
i:
	n = base.F64_neg(l)
	goto j
}
func Fn12588(m *base.Module, l0 float64) float64 {
	var c, h int64
	var d, i, j, k, a, l, n, f, o, g, b, p float64
	var e int32
	c = base.I64_reinterpret_f64(l0)
	if 4601133429810003967 < c {
		goto d
	}
	if uint64(c) < 13830554455654793216 {
		goto e
	}
	if base.F64_eq(l0, float64(-1)) != 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto a
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
a:
	return p
b:
	f = base.F64_div(a, base.F64_add(a, float64(2)))
	o = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	g = base.F64_mul(f, f)
	b = base.F64_mul(g, g)
	p = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), n), o)))
	goto a
c:
	d = base.F64_add(l0, float64(1))
	h = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) + 614242
	if 1129316351 < uint32(e) {
		j = float64(0)
		goto f
	}
	if 1074790399 < uint32(e) {
		goto g
	}
	i = base.F64_sub(l0, base.F64_add(d, float64(-1)))
h:
	j = base.F64_div(i, d)
f:
	k = base.F64_convert_i32_s(int32(uint32(e)>>20) + -1023)
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(e&1048575+1072079006)<<32|h&4294967295), float64(-1))
	l = k
	n = base.F64_add(base.F64_mul(k, float64(1.9082149292705877e-10)), j)
	goto b
d:
	if uint64(c) <= 9218868437227405311 {
		goto c
	}
	return l0
e:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(c)>>31)))) {
		return l0
	}
	if 13822319959671308288 <= uint64(c) {
		goto c
	}
	a = l0
	l = float64(0)
	n = float64(0)
	goto b
g:
	i = base.F64_add(base.F64_sub(l0, d), float64(1))
	goto h
}
func Fn12606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, p, F, G, s, d, H, h, I, J, K, at, au, av, L, N int32
	var aw, ax, ay, t, u, az, aA, aB, aC, O, n, P, Q, R, aD, e int32
	var q, S, b, T, U, V, W, X, aE, aF, aG, Y, Z, aH, aI, aJ int32
	var v, w, aK, aL, aM, aN, aa, l, x, r, aO, ab, ac, y, aP, f int32
	var o, z, c, ad, ae, i, af, ag, ah, aQ, aR, aS, ai, aj, aT, aU int32
	var aV, A, B, aW, aX, aY, aZ, ak, j, g, al, am, an, a0, a1, a2 int32
	var ao, ap, a3, a4, a5, C, D, a6, a7, a8, a9, aq, E, ba, ar, k int32
	as = m.G0
	p = as - 16
	m.G0 = p
	if l0 == 0 {
		goto m
	}
	if 4 <= uint32(l2) {
		goto n
	}
	ac = l0
	y = l2
o:
	if y == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = ac
	o = y
	z = aP
p:
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = -128
	if uint32(ad) < uint32(c+ad) {
		goto q
	}
	if c != 0 {
		goto r
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	k = l2 - o
a:
	m.G0 = p + 16
	return k
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l0
	q = l2
	S = aD
s:
	b = *(*int32)(unsafe.Add(a, uint32(S)))
	T = -128
	if uint32(T) < uint32(b+T) {
		goto t
	}
	if b != 0 {
		goto u
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	k = l2 - q
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		k = 0
		goto a
	}
	s = F + 4
	d = G
	H = 0
v:
	if uint32(d) < 128 {
		P = 1
		goto w
	}
	h = p + 12
	if h == 0 {
		O = 1
		goto g
	}
	if 127 < uint32(d) {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(d)
	n = 1
b:
	if n == -1 {
		k = -1
		goto a
	}
	P = n
w:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = P + H
	if Q != 0 {
		s = s + 4
		d = Q
		H = R
		goto v
	}
	k = R
	goto a
g:
	n = O
	goto b
x:
	I = *(*int32)(unsafe.Add(a, _consts[197]))
	if I != 0 {
		K = I
		goto y
	}
	J = 20540192
	*(*int32)(unsafe.Add(a, _consts[197])) = J
	K = J
y:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if at != 0 {
		goto z
	}
	if d&-128 == 57216 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
B:
	O = -1
	goto g
z:
	if 2047 < uint32(d) {
		goto C
	}
	au = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(au)
	av = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(av)
	n = 2
	goto b
A:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(d)
	n = 1
	goto b
C:
	if uint32(d) < 55296 {
		goto D
	}
	if d&-8192 != 57344 {
		goto E
	}
D:
	L = 63
	N = 128
	aw = d&L | N
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aw)
	ax = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ax)
	ay = int32(uint32(d)>>6)&L | N
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ay)
	n = 3
	goto b
E:
	if !(1048575 < uint32(d+-65536)) {
		t = 63
		u = 128
		az = d&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(az)
		aA = int32(uint32(d)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aA)
		aB = int32(uint32(d)>>6)&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aB)
		aC = int32(uint32(d)>>12)&t | u
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aC)
		n = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
	goto B
F:
	ac = x
	y = r
	goto o
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = aO + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	if 3 < uint32(r) {
		e = x
		q = r
		S = ab
		goto s
	}
	goto F
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	x = e + 1
	r = q + -1
	goto h
u:
	if e == 0 {
		aa = 1
		goto i
	}
	if 127 < uint32(b) {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	l = 1
c:
	if l == -1 {
		k = -1
		goto a
	}
	x = e + l
	r = q - l
	goto h
i:
	l = aa
	goto c
G:
	V = *(*int32)(unsafe.Add(a, _consts[197]))
	if V != 0 {
		X = V
		goto H
	}
	W = 20540192
	*(*int32)(unsafe.Add(a, _consts[197])) = W
	X = W
H:
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE != 0 {
		goto I
	}
	if b&-128 == 57216 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
K:
	aa = -1
	goto i
I:
	if 2047 < uint32(b) {
		goto L
	}
	aF = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	l = 2
	goto c
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	l = 1
	goto c
L:
	if uint32(b) < 55296 {
		goto M
	}
	if b&-8192 != 57344 {
		goto N
	}
M:
	Y = 63
	Z = 128
	aH = b&Y | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aH)
	aI = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aI)
	aJ = int32(uint32(b)>>6)&Y | Z
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aJ)
	l = 3
	goto c
N:
	if !(1048575 < uint32(b+-65536)) {
		v = 63
		w = 128
		aK = b&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aK)
		aL = int32(uint32(b)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aL)
		aM = int32(uint32(b)>>6)&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aM)
		aN = int32(uint32(b)>>12)&v | w
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aN)
		l = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
	goto K
f:
	k = l2
	goto a
j:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = ba + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	if E != 0 {
		f = aq
		o = E
		z = ar
		goto p
	}
	goto f
q:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c)
	aq = f + 1
	E = o + -1
	goto j
r:
	i = p + 12
	if i == 0 {
		ak = 1
		goto k
	}
	if 127 < uint32(c) {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	j = 1
d:
	if j == -1 {
		k = -1
		goto a
	}
	if uint32(j) <= uint32(o) {
		goto P
	}
	k = l2 - o
	goto a
k:
	j = ak
	goto d
O:
	af = *(*int32)(unsafe.Add(a, _consts[197]))
	if af != 0 {
		ah = af
		goto Q
	}
	ag = 20540192
	*(*int32)(unsafe.Add(a, _consts[197])) = ag
	ah = ag
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aQ != 0 {
		goto R
	}
	if c&-128 == 57216 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
T:
	ak = -1
	goto k
R:
	if 2047 < uint32(c) {
		goto U
	}
	aR = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aR)
	aS = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aS)
	j = 2
	goto d
S:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	j = 1
	goto d
U:
	if uint32(c) < 55296 {
		goto V
	}
	if c&-8192 != 57344 {
		goto W
	}
V:
	ai = 63
	aj = 128
	aT = c&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aT)
	aU = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aU)
	aV = int32(uint32(c)>>6)&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aV)
	j = 3
	goto d
W:
	if !(1048575 < uint32(c+-65536)) {
		A = 63
		B = 128
		aW = c&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(aW)
		aX = int32(uint32(c)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aX)
		aY = int32(uint32(c)>>6)&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aY)
		aZ = int32(uint32(c)>>12)&A | B
		*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aZ)
		j = 4
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
	goto T
P:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
		goto l
	}
	if 127 < uint32(g) {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
e:
	aq = f + j
	E = o - j
	goto j
l:
	goto e
X:
	al = *(*int32)(unsafe.Add(a, _consts[197]))
	if al != 0 {
		an = al
		goto Y
	}
	am = 20540192
	*(*int32)(unsafe.Add(a, _consts[197])) = am
	an = am
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a0 != 0 {
		goto Z
	}
	if g&-128 == 57216 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
ab:
	goto l
Z:
	if 2047 < uint32(g) {
		goto ac
	}
	a1 = g&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a1)
	a2 = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a2)
	goto e
aa:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	goto e
ac:
	if uint32(g) < 55296 {
		goto ad
	}
	if g&-8192 != 57344 {
		goto ae
	}
ad:
	ao = 63
	ap = 128
	a3 = g&ao | ap
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a3)
	a4 = int32(uint32(g)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a4)
	a5 = int32(uint32(g)>>6)&ao | ap
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a5)
	goto e
ae:
	if !(1048575 < uint32(g+-65536)) {
		C = 63
		D = 128
		a6 = g&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(a6)
		a7 = int32(uint32(g)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a7)
		a8 = int32(uint32(g)>>6)&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a8)
		a9 = int32(uint32(g)>>12)&C | D
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a9)
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[189])) = 25
	goto ab
}
func Fn12621(m *base.Module) {
	a := m.M
	var I, b, az, aA, aB, aC, w, f, x, J, o, K, L, j, N, y int32
	var O, P, p, Q, aD, aE, R, aF, aG, S, T, aH, U, aI, c, aJ int32
	var aK, aL, aM, z, g, A, V, q, W, X, k, Y, B, Z, aa, r int32
	var ab, aN, aO, ac, aP, aQ, ad, ae, aR, aS, d, aT, aU, aV, aW, C int32
	var h, D, af, s, ag, ah, l, ai, E, aj, ak, t, al, aX, aY, am int32
	var aZ, a0, an, ao, a1, a2, e, a3, a4, a5, a6, F, i, G, ap, u int32
	var aq, ar, n, as, H, at, au, v, av, a7, a8, aw, a9, ba, ax, ay int32
	var bb int32
	var bc, bd, be, bf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aC, aG, aM, aQ, aW, a0, a6, ba, bc, bd, be, bf
	I = *(*int32)(unsafe.Add(a, _consts[198]))
	if I == 0 {
		goto h
	}
	b = I
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az < 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[199]))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 20541328 {
		goto j
	}
	aC = Fn12480(m, 20541328)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, _consts[200]))
	if aB&-1073741825 == w {
		goto a
	}
	f = b + 68
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto k
	}
	J = w
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if x == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	K = w | 1073741824
	if o != 0 {
		goto m
	}
	L = K
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if o == 0 {
		goto a
	}
	j = o
o:
	if j&1073741824 != 0 {
		P = j
		goto p
	}
	N = j | 1073741824
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == j {
		goto q
	}
	O = y
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if y != j {
		goto s
	}
	P = N
p:
	Fn12492(m, f, P, 1)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto t
	}
	Q = K
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if p != 0 {
		j = p
		goto o
	}
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aD == aE {
		goto v
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, b, R, R)
	a = m.M
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == T {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = m.T0[aH].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(S-T), 1)
	a = m.M
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != 0 {
		b = U
		goto i
	}
h:
	aI = 0
	c = *(*int32)(unsafe.Add(a, _consts[201]))
	if c == aI {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aJ < 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[199]))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if aK == 20541328 {
		goto x
	}
	aM = Fn12480(m, 20541328)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, _consts[200]))
	if aL&-1073741825 == z {
		goto b
	}
	g = c + 68
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != 0 {
		goto y
	}
	V = z
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if A == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	W = z | 1073741824
	if q != 0 {
		goto A
	}
	X = W
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if q == 0 {
		goto b
	}
	k = q
C:
	if k&1073741824 != 0 {
		aa = k
		goto D
	}
	Y = k | 1073741824
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == k {
		goto E
	}
	Z = B
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if B != k {
		goto G
	}
	aa = Y
D:
	Fn12492(m, g, aa, 1)
	a = m.M
G:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		goto H
	}
	ab = W
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if r != 0 {
		k = r
		goto C
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aN == aO {
		goto J
	}
	ac = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, ac)
	a = m.M
J:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == ae {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = m.T0[aR].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(ad-ae), 1)
	a = m.M
e:
	aS = 0
	d = *(*int32)(unsafe.Add(a, _consts[202]))
	if d == aS {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aT < 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[199]))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if aU == 20541328 {
		goto K
	}
	aW = Fn12480(m, 20541328)
	a = m.M
K:
	C = *(*int32)(unsafe.Add(a, _consts[200]))
	if aV&-1073741825 == C {
		goto c
	}
	h = d + 68
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != 0 {
		goto L
	}
	af = C
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if D == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = C | 1073741824
	if s != 0 {
		goto N
	}
	ah = ag
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if s == 0 {
		goto c
	}
	l = s
P:
	if l&1073741824 != 0 {
		ak = l
		goto Q
	}
	ai = l | 1073741824
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E == l {
		goto R
	}
	aj = E
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if E != l {
		goto T
	}
	ak = ai
Q:
	Fn12492(m, h, ak, 1)
	a = m.M
T:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != 0 {
		goto U
	}
	al = ag
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if t != 0 {
		l = t
		goto P
	}
c:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aX == aY {
		goto W
	}
	am = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, d, am, am)
	a = m.M
W:
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == ao {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = m.T0[a1].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(an-ao), 1)
	a = m.M
f:
	a2 = 0
	e = *(*int32)(unsafe.Add(a, _consts[203]))
	if e == a2 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if a3 < 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[199]))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if a4 == 20541328 {
		goto X
	}
	a6 = Fn12480(m, 20541328)
	a = m.M
X:
	F = *(*int32)(unsafe.Add(a, _consts[200]))
	if a5&-1073741825 == F {
		goto d
	}
	i = e + 68
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G != 0 {
		goto Y
	}
	ap = F
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if G == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = F | 1073741824
	if u != 0 {
		goto aa
	}
	ar = aq
ab:
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if u == 0 {
		goto d
	}
	n = u
ac:
	if n&1073741824 != 0 {
		au = n
		goto ad
	}
	as = n | 1073741824
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == n {
		goto ae
	}
	at = H
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if H != n {
		goto ag
	}
	au = as
ad:
	Fn12492(m, i, au, 1)
	a = m.M
ag:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto ah
	}
	av = aq
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if v != 0 {
		n = v
		goto ac
	}
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a7 == a8 {
		goto aj
	}
	aw = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, e, aw, aw)
	a = m.M
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == ay {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bf = m.T0[bb].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(ax-ay), 1)
	a = m.M
g:
	return
k:
	J = x
	goto l
m:
	L = o
	goto n
q:
	O = N
	goto r
t:
	Q = p
	goto u
y:
	V = A
	goto z
A:
	X = q
	goto B
E:
	Z = Y
	goto F
H:
	ab = r
	goto I
L:
	af = D
	goto M
N:
	ah = s
	goto O
R:
	aj = ai
	goto S
U:
	al = t
	goto V
Y:
	ap = G
	goto Z
aa:
	ar = u
	goto ab
ae:
	at = as
	goto af
ah:
	av = v
	goto ai
}
func Fn12688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, G, q, h, H, r, I, J, s, i, K, t, L, u, v int32
	var j, N, w, O, P, Q, d, b, c, g, ac, k, x, l, y, R int32
	var S, T, U, z, A, n, o, V, W, X, B, C, p, Y, Z, aa int32
	var ab, D, e, f int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	A = l1
	n = l2
	o = l0
d:
	if n == 0 {
		D = o
		goto c
	}
	V = A
	W = n
	X = o
j:
	B = V
	C = W
	p = X
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Y)
	if Y != 0 {
		goto l
	}
	e = p
	f = C
a:
	if f == 0 {
		goto m
	}
	base.MemoryFill(m, e, int32(0), f)
m:
	return e
c:
	e = D
	f = 0
	goto a
i:
	E = base.B2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	d = l1
	b = l2
	c = l0
	g = E
b:
	if g == 0 {
		D = c
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ac != 0 {
		goto o
	}
	e = c
	f = b
	goto a
n:
	if l2 == 0 {
		d = l1
		b = l2
		c = l0
		g = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	if F == 0 {
		e = l0
		f = l2
		goto a
	}
	G = 1
	q = l0 + G
	h = l2 + -1
	H = 0
	r = l1 + G
	if r&3 == H {
		goto e
	}
	if h == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	if I == 0 {
		e = q
		f = h
		goto a
	}
	J = 2
	s = l0 + J
	i = l2 + -2
	K = 0
	t = l1 + J
	if t&3 == K {
		goto f
	}
	if i == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(L)
	if L == 0 {
		e = s
		f = i
		goto a
	}
	u = 3
	v = l0 + u
	j = l2 + -3
	N = 0
	w = l1 + u
	if w&u == N {
		goto g
	}
	if j == 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(O)
	if O == 0 {
		e = v
		f = j
		goto a
	}
	P = 4
	Q = l2 + -4
	d = l1 + P
	b = Q
	c = l0 + P
	g = base.B2i32(Q != 0)
	goto b
e:
	d = r
	b = h
	c = q
	g = base.B2i32(h != H)
	goto b
f:
	d = t
	b = i
	c = s
	g = base.B2i32(i != K)
	goto b
g:
	d = w
	b = j
	c = v
	g = base.B2i32(j != N)
	goto b
o:
	if uint32(b) < 4 {
		A = d
		n = b
		o = c
		goto d
	}
	k = d
	x = b
	l = c
p:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	R = -2139062144
	if (16843008-y|y)&R != R {
		V = k
		W = x
		X = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	S = 4
	T = l + S
	U = k + S
	z = x + -4
	if 3 < uint32(z) {
		k = U
		x = z
		l = T
		goto p
	}
	A = U
	n = z
	o = T
	goto d
h:
	D = aa
	goto c
l:
	Z = 1
	aa = p + Z
	ab = C + -1
	if ab != 0 {
		B = B + Z
		C = ab
		p = aa
		goto k
	}
	goto h
	goto h
}
