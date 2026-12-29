//go:build !arm64 && !amd64

package p109

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108"
	"unsafe"
)

func Fn146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, f, s, t, u, v, b, w, P, Q, x, R, S, y, T int32
	var U, z, V, W, g, k, A, B, C, l, D, X, Y, n, E, F int32
	var G, h, c, H, Z, i, aa, ab, I, o, ac, J, ad, ae, d, K int32
	var p, q, L, af, j, ag, ah, ai, N, O, aj int32
	_, _ = ac, aj
	r = 16792453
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
	G = 16792453
s:
	h = G
b:
	c = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = m.G0
	i = Z - 16
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa == c {
		goto t
	}
	ab = Fn4117(m)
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
	G = 16904246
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
	Fn4147(m, 16960689, 1352)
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
	u = Fn1567(m, O, b)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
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
		E = Fn4103(m, D, 16944285, h)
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
	G = Fn12685(m, p)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if G == H {
		i = 0
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, I, 16912549)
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
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, V, 16794695)
	a = m.M
	j = U
e:
	e = j
	goto a
j:
	c = Fn4698(m, T, 36)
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
	Fn4734(m, 16797950, 17037819)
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
	ac = Fn4805(m)
	a = m.M
	ad = Fn3721(m, ac, 1)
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
	aC = Fn4805(m)
	a = m.M
	aD = Fn3721(m, aC, 1)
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
	aK = Fn4117(m)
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
	Fn4116(m, aa, 16915269)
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
	Fn3722(m, d)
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
	k = Fn3511(m, am, 1, ak, aj, ap, aq, ar)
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
	at = Fn4117(m)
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
func Fn454(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, X, y, Y, z, p, A, B, C, Z, aa, ab, ac, ad, b, D int32
	var E, e, ae, i, F, G, j, af, k, H, I, l, ag, n, J, K int32
	var L, o, ah, N, f, c, d, ai, q, t, aj, O, P, Q, u, v int32
	var r, g, h, s, R, ak, S, T, U, al, V, w, W, am int32
	x = l0 + 8
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = l0 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	z = X
	p = Y
g:
	if p == z {
		goto h
	}
	A = l0 + 476
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < 2147483647 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 29
	return -1
d:
	return -1
j:
	U = 0
	al = m.G0
	V = 16
	w = al - V
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	W = -1
	Fn485(m, l0, 16841349, W, W, U)
	a = m.M
	m.G0 = w + V
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = am
	goto d
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aa != 10 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if ac != 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ad
	return -1
i:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = p + C
	*(*int32)(unsafe.Add(a, uint32(A))) = B + C
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	return Z
k:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	e = E - b
	if b&3 == D {
		goto e
	}
	if e == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae != 0 {
		goto l
	}
	g = b
	h = e
b:
	s = g
	R = h
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ak != 0 {
		goto n
	}
	T = s
o:
	if T == 0 {
		z = E
		p = b
		goto g
	}
	goto j
c:
	T = 0
	goto o
a:
	if f == 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai == 0 {
		v = c
		r = d
		goto f
	}
	if uint32(d) < 4 {
		v = c
		r = d
		goto f
	}
	q = c
	t = d
p:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	O = aj ^ 0
	P = -2139062144
	if (16843008-O|O)&P != P {
		g = q
		h = t
		goto b
	}
	Q = q + 4
	u = t + -4
	if 3 < uint32(u) {
		q = Q
		t = u
		goto p
	}
	v = Q
	r = u
f:
	if r == 0 {
		goto c
	}
	g = v
	h = r
	goto b
e:
	f = base.B2i32(e != D)
	c = b
	d = e
	goto a
l:
	i = e + -1
	F = 0
	G = base.B2i32(i != F)
	j = b + 1
	if j&3 == F {
		f = G
		c = j
		d = i
		goto a
	}
	if i == 0 {
		f = G
		c = j
		d = i
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af == 0 {
		g = j
		h = i
		goto b
	}
	k = e + -2
	H = 0
	I = base.B2i32(k != H)
	l = b + 2
	if l&3 == H {
		f = I
		c = l
		d = k
		goto a
	}
	if k == 0 {
		f = I
		c = l
		d = k
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		g = l
		h = k
		goto b
	}
	n = e + -3
	J = 0
	K = base.B2i32(n != J)
	L = 3
	o = b + L
	if o&L == J {
		f = K
		c = o
		d = n
		goto a
	}
	if n == 0 {
		f = K
		c = o
		d = n
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ah == 0 {
		g = o
		h = n
		goto b
	}
	N = e + -4
	f = base.B2i32(N != 0)
	c = b + 4
	d = N
	goto a
n:
	S = R + -1
	if S != 0 {
		s = s + 1
		R = S
		goto m
	}
	goto c
	goto c
}
func Fn505(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn507(m, l0)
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
	Fn4147(m, 16960771, 714)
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
	d = *(*int32)(unsafe.Add(a, _consts[6]))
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
	au = Fn3721(m, A, 2)
	a = m.M
	if au == z {
		goto r
	}
	q = A + 88
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn3052(m, 16924155)
	a = m.M
	if g == O {
		goto e
	}
	Fn4107(m, A, aw, g)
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
	Fn2144(m, g)
	a = m.M
e:
	h = 0
	Fn4119(m, 16924106, h)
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
	Fn2144(m, r)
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
	Fn2144(m, t)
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
	Fn2144(m, b)
	a = m.M
	v = k
	goto d
o:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&1 == 0 {
		an = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, an, 16951298)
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
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ar, 16803312)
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
	aE = Fn2627(m, i, d)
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
	ay = Fn4118(m, f, ax)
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
	Fn2144(m, u)
	a = m.M
i:
	j = Fn3064(m, 16871016, e)
	a = m.M
	if j == 0 {
		goto j
	}
	Fn4107(m, p, l1, j)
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
	Fn2144(m, j)
	a = m.M
j:
	m.G0 = C + 16
	goto b
t:
	ab = -2147483648
	goto u
}
func Fn674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, k, f, R, B, t, S, c, l, T, U, V, n, h, C int32
	var D, E, u, i, F, j, G, W, v, X, w, g, H, I, Y, J int32
	var x, y, Z, K, L, N, z, aa, d, o, ab, ac, ad, p, ae, O int32
	var P, A, af, e, q, ag, ah, ai, r, s int32
	Q = m.G0
	b = Q - 48
	m.G0 = b
	k = Fn2703(m, l0, 0)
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
	B = 17037752
	t = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	l = Fn4648(m, B, t)
	a = m.M
	if l < t {
		n = t
		goto b
	}
	if l != 0 {
		goto j
	}
	n = 20198636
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
		x = 20275416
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
	g = Fn3042(m, f, w)
	a = m.M
	if g != 0 {
		goto q
	}
	y = 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17002235
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	K = 17037743
	L = 16
	N = b + L
	z = 0
	aa = m.G0
	d = aa - L
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	o = Fn4648(m, K, z)
	a = m.M
	if o < z {
		p = z
		goto d
	}
	if o != 0 {
		goto r
	}
	p = 20198636
d:
	m.G0 = d + 16
	s = p
	goto a
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if l == 1 {
		U = Fn4649(m, c+8, c+4)
		a = m.M
		n = U
		goto b
	}
	V = Fn4650(m, c+8, c+4, 0, l)
	a = m.M
	n = V
	goto b
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	O = 17037759
	P = b + 32
	A = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	q = Fn4648(m, O, A)
	a = m.M
	if q < A {
		r = A
		goto e
	}
	if q != 0 {
		goto s
	}
	r = 20198636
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
	E = D*24 + 20302276
u:
	y = E
	goto g
t:
	E = D<<5 + 20301252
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
		ac = Fn4649(m, d+8, d+4)
		a = m.M
		p = ac
		goto d
	}
	ad = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = ad
	goto d
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	if q == 1 {
		ah = Fn4649(m, e+8, e+4)
		a = m.M
		r = ah
		goto e
	}
	ai = Fn4650(m, e+8, e+4, 0, q)
	a = m.M
	r = ai
	goto e
}
func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4245(m, 16835838, l2, k, k)
	a = m.M
	if A == 0 {
		g = h
		goto a
	}
c:
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn516(m, B, b+48, l)
	a = m.M
	if C != 0 {
		g = l
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = Fn516(m, D, b, n)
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
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn4103(m, H, 16898877, o)
	a = m.M
	j = o
b:
	g = j
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto e
	}
	Fn515(m, b+48)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto f
	}
	Fn515(m, b)
	a = m.M
f:
	m.G0 = b + 96
	return g
d:
	i = Fn745(m, 256)
	a = m.M
	if i == 0 {
		j = 0
		goto b
	}
	p = Fn754(m, i)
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
	X = Fn785(m, i)
	a = m.M
	j = X
	goto b
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn4245(m, 16835838, l2, k, k)
	a = m.M
	if A == 0 {
		g = h
		goto a
	}
c:
	l = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn516(m, B, b+48, l)
	a = m.M
	if C != 0 {
		g = l
		goto a
	}
	n = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = Fn516(m, D, b, n)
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
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn4103(m, H, 16898877, o)
	a = m.M
	j = o
b:
	g = j
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		goto e
	}
	Fn515(m, b+48)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto f
	}
	Fn515(m, b)
	a = m.M
f:
	m.G0 = b + 96
	return g
d:
	i = Fn745(m, 256)
	a = m.M
	if i == 0 {
		j = 0
		goto b
	}
	p = Fn754(m, i)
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
	X = Fn785(m, i)
	a = m.M
	j = X
	goto b
}
func Fn828(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn516(m, l1, b, q)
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
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, L, 16907759)
	a = m.M
	i = K
a:
	n = i
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto k
	}
	Fn515(m, b)
	a = m.M
k:
	m.G0 = b + 48
	return n
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 20154224 {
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
		i = N*24 + 20268852
		goto a
	}
n:
	if d == 0 {
		i = 20268832
		goto a
	}
	if !(uint32(d) < 2147483631) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, P, 16928966)
		a = m.M
		i = O
		goto a
	}
	e = Fn2372(m, d+17)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < C {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = C + 1
p:
	Fn2197(m, e)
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
	D = Fn4137(m)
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
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, T, 16907759)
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
		j = U*24 + 20268852
		goto b
	}
s:
	if c == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, W, 16928966)
		a = m.M
		j = V
		goto b
	}
	f = Fn2372(m, c+17)
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = F + 1
u:
	Fn2197(m, f)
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
	G = Fn4137(m)
	a = m.M
	if G != 0 {
		l = G
		goto v
	}
	w = 0
	goto f
}
func Fn829(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn516(m, l1, b, p)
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
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, K, 16907759)
	a = m.M
	i = J
a:
	n = i
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto k
	}
	Fn515(m, b)
	a = m.M
k:
	m.G0 = b + 48
	return n
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 20154224 {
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
		i = L*24 + 20268852
		goto a
	}
n:
	if e == 0 {
		i = 20268832
		goto a
	}
	if !(uint32(e) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, O, 16928966)
		a = m.M
		i = N
		goto a
	}
	f = Fn2372(m, e+17)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = B + 1
p:
	Fn2197(m, f)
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
	C = Fn4137(m)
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S, 16907759)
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
		j = T*24 + 20268852
		goto b
	}
s:
	if c == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, V, 16928966)
		a = m.M
		j = U
		goto b
	}
	g = Fn2372(m, c+17)
	a = m.M
	if g == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = E + 1
u:
	Fn2197(m, g)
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
	F = Fn4137(m)
	a = m.M
	if F != 0 {
		l = F
		goto v
	}
	v = 0
	goto f
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		c = Fn1004(m, l0, k, v)
		a = m.M
		if c == k {
			d = h
		} else {
			w = *(*int32)(unsafe.Add(a, _consts[5]))
			g = Fn851(m, w, c, l1+20, i+-1, l2)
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
					Fn2144(m, c)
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		u = Fn4103(m, p, 16791774, b)
		a = m.M
		d = e
	}
	m.G0 = b + 16
	return d
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn2157(m, l0)
	a = m.M
	if j == 0 {
		d = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = Fn4103(m, ar, 16791827, c)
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
	Fn2144(m, j)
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
	e = 20309452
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
	ag = 16799795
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
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn4108(m, h, aS, 16857192, b+16)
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
	at = Fn2627(m, H, I)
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aB = Fn4103(m, au, 16801503, c+32)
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
	k = Fn2157(m, l0)
	a = m.M
	if k == 0 {
		d = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn4103(m, aD, 16806899, c+16)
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
	Fn2144(m, k)
	a = m.M
	d = w
	goto a
l:
	if -1 < f {
		goto r
	}
	Fn4147(m, 16960884, 40)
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
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	l = aG + f<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if n == aF {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = aI + -1
	Fn2197(m, n)
	a = m.M
	x = n
	goto i
x:
	R = Fn4137(m)
	a = m.M
	if R != 0 {
		i = R
		goto h
	}
	goto g
j:
	Q = Fn4222(m, 20216096, f)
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
	Fn2144(m, e)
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
	aX = Fn12657(m, aj, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2144(m, x)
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
	if B == 20190240 {
		goto g
	}
	Fn4147(m, 16961155, 2949)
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
	if J == 20190240 {
		goto h
	}
	Fn4147(m, 16961155, 2949)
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
	F = Fn4103(m, E, 16806929, e)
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
	O = Fn4103(m, N, 16806929, g)
	a = m.M
	h = L
	goto c
}
func Fn1201(m *base.Module, l0 int32) {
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
	T = *(*int32)(unsafe.Add(a, _consts[10]))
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
func Fn1227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, W, e, b, X, r, s, t, u, j, v, Y, w, Z, x, aa int32
	var ab, y, ac, d, ad, f, g, ae, af, z, c, A, k, B, C, D int32
	var h, ag, ah, l, E, F, G, H, I, J, n, K, ai, L, aj, i int32
	var N, O, P, o, Q, R, p, S, ak, al, am, T, U, V int32
	q = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	b = Fn2624(m, 20179100, q)
	a = m.M
	if b == q {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if X&64 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if g == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = af + -1
	Fn2197(m, g)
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
	G = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, b)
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
	z = Fn4222(m, 20216096, y)
	a = m.M
	if z != 0 {
		c = z
		goto g
	}
	goto p
n:
	U = 460
	goto o
}
func Fn1306(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if h == w {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = Q + -1
	Fn2197(m, h)
	a = m.M
	d = h
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
i:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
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
	f = Fn862(m, b, l0)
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
	Fn2144(m, b)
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
	Fn2144(m, f)
	a = m.M
	goto a
g:
	x = 20181296
	y = 0
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if j&4 == y {
		C = z
		goto n
	}
	A = *(*int32)(unsafe.Add(a, _consts[20]))
	R = *(*int32)(unsafe.Add(a, uint32(A+16)))
	S = *(*int32)(unsafe.Add(a, uint32(A+12)))
	B = R + S
	C = z + B<<2 + (B+3)&-4 + 4
n:
	c = Fn4221(m, C, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != y))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = x
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = D + 1
o:
	Fn2197(m, c)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if T&4 == 0 {
		goto e
	}
	Fn1893(m, c, x)
	a = m.M
e:
	if c == 0 {
		l = w
		goto c
	}
	d = c
	goto h
}
func Fn1326(m *base.Module, l0 int32) int32 {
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
	I = Fn4103(m, H, 17044695, c)
	a = m.M
	f = G
a:
	m.G0 = c + 32
	return f
f:
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	if q != 0 {
		J = *(*int32)(unsafe.Add(a, _consts[23]))
		K = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, J)
		a = m.M
		f = K
		goto a
	}
	i = 0
	d = Fn3052(m, 16876252)
	a = m.M
	if d == i {
		b = i
		goto b
	}
	g = Fn3052(m, 16889973)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16961597
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	l = 16
	A = c + l
	L = m.G0
	n = L - l
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn868(m, N, b, 16847754, A)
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
	Fn2144(m, b)
	a = m.M
	f = o
	goto a
d:
	Fn2144(m, d)
	a = m.M
	b = z
	goto b
g:
	h = Fn4396(m, d)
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
	Fn2144(m, g)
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
	k = Fn2167(m, h, g)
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
	Fn2144(m, h)
	a = m.M
	e = k
	goto c
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, p, q, r, d, h, i, e, f, b, j, k, l, c, n, o int32
	var s int32
	if l1 == 20198636 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
d:
	g = l0 + 56
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	f = g
	b = p
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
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
	Fn2144(m, b)
	a = m.M
a:
	l = l0 + 60
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto f
	}
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, s, 16799163)
	a = m.M
	return -1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&32 == 0 {
		goto g
	}
	d = l0 + 56
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		e = l1
		f = d
		b = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	e = l1
	f = d
	b = h
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	return 0
}
func Fn1513(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, d, i, j, A, B, k, l, b, n, C, o, p, q, e int32
	var r, D, s, t, E, c, F, u, v, w, x, y, G, z, H, f int32
	g = 0
	h = 20185956
	d = *(*int32)(unsafe.Add(a, _consts[24]))
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if d&4 == g {
		l = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	A = *(*int32)(unsafe.Add(a, uint32(j+16)))
	B = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = A + B
	l = i + k<<2 + (k+3)&-4 + 4
c:
	b = Fn4221(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	n = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < n {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = n + 1
d:
	Fn2197(m, b)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if C&4 == 0 {
		goto b
	}
	Fn1893(m, b, h)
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
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 17047670)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	c = b + -8
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == 0 {
		goto i
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = b
	goto a
i:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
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
func Fn1552(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1553(m *base.Module, l0 int32) int32 {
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
	if N != 20187136 {
		goto g
	}
	O = m.G0
	e = O - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if P != 20187136 {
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
	Q = Fn3723(m, u, 16789235)
	a = m.M
	if Q != 0 {
		b = 0
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = R
d:
	w = 0
	j = Fn1545(m, o)
	a = m.M
	if j == w {
		b = w
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	p = Fn3070(m, 16970236, e)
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
	Fn2144(m, j)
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
	Fn2994(m, I)
	a = m.M
	af = Fn3065(m, I, 16999166, d)
	a = m.M
	if -1 < af {
		goto j
	}
	Fn2998(m, i+12)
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
	Fn2144(m, h)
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
	Fn2994(m, F)
	a = m.M
	ac = Fn3065(m, F, 17019303, E)
	a = m.M
	if -1 < ac {
		goto m
	}
	Fn2998(m, g+12)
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
	r = Fn3159(m, c, 46, B, W, 1)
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
	X = Fn3181(m, k, 0, r)
	a = m.M
	b = X
	goto a
m:
	ad = Fn3011(m, g+12)
	a = m.M
	G = ad
	goto n
j:
	ag = Fn3011(m, i+12)
	a = m.M
	l = ag
	goto k
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, e, o, p, f, b, q, r, s, t, g, h, u, v int32
	var i, c, j, k int32
	_, _ = o, s
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&2 != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if uint32(l1) < uint32(t) {
			v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			i = v + l1<<2
			c = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = l2
			if c == 0 {
			} else {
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
			}
			return 0
		}
		if l2 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(l2))) = h
				if h != 0 {
				} else {
					Fn2144(m, l2)
					a = m.M
				}
			}
		}
		u = *(*int32)(unsafe.Add(a, _consts[29]))
		Fn4116(m, u, 16929323)
		a = m.M
		return -1
	}
	if l2 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = e
			if e != 0 {
			} else {
				Fn2144(m, l2)
				a = m.M
			}
		}
	}
	o = 0
	p = m.G0
	f = 16
	b = p - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 480
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn4108(m, q, r, 16879944, b)
	a = m.M
	m.G0 = b + f
	return -1
}
func Fn1600(m *base.Module, l0 int32) {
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
	G = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, b)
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
	Fn2365(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L != 20187664 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if !(79 < uint32(u)) {
		N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = N
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = u + 1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = l0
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
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	A = S + 3824
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = T + -1
g:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	B = U + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
h:
	Fn2375(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	return
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, j, e, f, k, l, n, g, o, u, p, h, i, v, w int32
	var x, q, b, y, z, A, d, B, r, C, s, D int32
	_, _ = w, A
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if t&32 != 0 {
		goto c
	}
	if c == 20193232 {
		goto d
	}
	j = 20193232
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
	Fn4116(m, v, 16792923)
	a = m.M
	return -1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B != 20193444 {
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
	C = Fn1805(m, l0, l1, l3, l2)
	a = m.M
	return C
h:
	w = 0
	x = m.G0
	q = 16
	b = x - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2852
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = Fn4108(m, y, z, 16879944, b)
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
	D = Fn1806(m, l0, l1, l3, l2)
	a = m.M
	return D
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Q, 16924280)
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
	if E == 20190240 {
		goto g
	}
	if E != 20193232 {
		goto h
	}
g:
	ac = Fn1825(m, l0, e, 1, 0)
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
	Fn4147(m, 16961155, 1642)
	a = m.M
	J = 0
j:
	if J == 0 {
		g = -1
		goto a
	}
	al = Fn1825(m, l0, l2, 1, 0)
	a = m.M
	g = al
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	R = Fn4245(m, l3, h, n, 1)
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
	F = Fn2158(m, e, 20292876, k+12)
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
	Fn2144(m, l)
	a = m.M
d:
	m.G0 = k + 16
	if !(0 <= F) {
		g = -1
		goto a
	}
	if F != 0 {
		ae = Fn1825(m, l0, e, 1, 0)
		a = m.M
		f = ae
		goto c
	}
	af = Fn1838(m, l0, e, 1)
	a = m.M
	f = af
	goto c
i:
	ai = Fn1784(m, l2)
	a = m.M
	if ai != 0 {
		I = 1
		goto n
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ak, 16839262)
	a = m.M
	I = aj
n:
	J = I
	goto j
}
func Fn1942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, x, y, k, l, b, n, z, o, p, e int32
	var A, B, C, q, D, r, s, t, u, f, v, E, w, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		g = 20191148
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[32]))
		i = *(*int32)(unsafe.Add(a, _consts[33]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[34]))
			x = *(*int32)(unsafe.Add(a, uint32(j+16)))
			y = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = x + y
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4221(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[35]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[35])) = n + 1
			}
			Fn2197(m, b)
			a = m.M
			z = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
			if z&4 == 0 {
			} else {
				Fn1893(m, b, g)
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
			r = *(*int32)(unsafe.Add(a, _consts[10]))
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
	return 20198636
}
func Fn1945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, x, y, k, l, b, n, z, o, p, e int32
	var A, B, C, q, D, r, s, t, u, f, v, E, w, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		g = 20191572
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[36]))
		i = *(*int32)(unsafe.Add(a, _consts[37]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[38]))
			x = *(*int32)(unsafe.Add(a, uint32(j+16)))
			y = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = x + y
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4221(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[39]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[39])) = n + 1
			}
			Fn2197(m, b)
			a = m.M
			z = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
			if z&4 == 0 {
			} else {
				Fn1893(m, b, g)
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
			r = *(*int32)(unsafe.Add(a, _consts[10]))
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
	return 20198636
}
func Fn1950(m *base.Module, l0 int32) {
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
		z = *(*int32)(unsafe.Add(a, _consts[10]))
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn2365(m, D)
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
					Fn2144(m, f)
					a = m.M
				}
			}
			Fn2365(m, c)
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
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn4108(m, n, P, 16893095, f)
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	ag = Fn4108(m, c, H, 16878702, b+16)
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
		U = Fn4108(m, n, T, 16893095, f+16)
		a = m.M
		p = S
		goto d
	}
	V = Fn858(m, n, z, l0, l1, l2)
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
	Fn2144(m, i)
	a = m.M
b:
	h = Fn3064(m, 16806929, g)
	a = m.M
	if h == 0 {
		goto c
	}
	Fn4107(m, c, ab, h)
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
	Fn2144(m, h)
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
	Fn2144(m, d)
	a = m.M
g:
	u = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	aj = Fn4133(m, c, K, 16797469, b+48)
	a = m.M
	e = u
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	ah = Fn4108(m, c, H, 16878656, b)
	a = m.M
	e = t
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	ak = Fn4133(m, c, K, 16797426, b+32)
	a = m.M
	e = u
	goto a
}
func Fn2091(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, v, q, w, x, y, z, ae, af, A, B, ag, ah, C, r, s int32
	var ai, c, aj, D, k, ak, al, b, am, l, n, an, ao, E, d, F int32
	var G, H, I, J, t, K, ap, L, aq, e, N, O, u, i, ar, as int32
	var at, au, av, P, aw, Q, ax, R, g, S, T, ay, o, az, aA, aB int32
	var aC, aD, aE, aF, U, p, aG, V, W, X, Y, Z, aH, aa, aI, ab int32
	var ac, ad, h int32
	var j, aJ int64
	_ = aF
	f = 0
	v = 20198044
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	w = 1
	x = int32(uint32(q)>>14)&w + base.B2i32(q&24 != f)
	y = 3
	z = x << (uint(y) % 32)
	ae = *(*int32)(unsafe.Add(a, _consts[42]))
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	A = (ae + af*w + y) & -4
	if q&4 == f {
		r = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	ag = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(B+12)))
	C = ag + ah
	r = A + C<<2 + (C+3)&-4 + 4
e:
	s = Fn2372(m, r+z)
	a = m.M
	if s != 0 {
		goto f
	}
	ai = Fn4137(m)
	a = m.M
	b = ai
g:
	if b == 0 {
		h = f
		goto b
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+17))) = j
	*(*int64)(unsafe.Add(a, uint32(b+12))) = j
	*(*int64)(unsafe.Add(a, uint32(b+28))) = j
	*(*int64)(unsafe.Add(a, uint32(b+36))) = j
	*(*int64)(unsafe.Add(a, uint32(b+44))) = j
	am = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	if n == am {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48]))) = ao + -1
	Fn2197(m, n)
	a = m.M
	d = n
i:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = d + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = d + -4
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | ap&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = F
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = F
	L = G + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	e = d
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	if e != 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		h = f
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		ad = f
		goto c
	}
	h = f
b:
	return h
f:
	if x == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
l:
	c = s + z
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aj&64 == 0 {
		goto m
	}
	Fn4218(m, c)
	a = m.M
m:
	D = r + -8
	if D == 0 {
		goto n
	}
	base.MemoryFill(m, c+8, int32(0), D)
n:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	k = *(*int32)(unsafe.Add(a, _consts[46]))
	ak = *(*int32)(unsafe.Add(a, _consts[43]))
	if ak != 0 {
		goto o
	}
	if 1073741823 < k {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = k + 1
p:
	Fn2197(m, c)
	a = m.M
q:
	al = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if al&4 == 0 {
		goto r
	}
	Fn1893(m, c, v)
	a = m.M
r:
	b = c
	goto g
o:
	if 1073741823 < k {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = k + 1
s:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	goto q
h:
	E = Fn4220(m, 20190240)
	a = m.M
	if E != 0 {
		d = E
		goto i
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto j
c:
	Fn2144(m, b)
	a = m.M
	h = ad
	goto b
k:
	u = 0
	i = -1
	ar = Fn1807(m, e, 20280032, l0)
	a = m.M
	if ar != 0 {
		g = i
		goto a
	}
	as = Fn1807(m, e, 20278032, 20198636)
	a = m.M
	if as != 0 {
		g = i
		goto a
	}
	at = Fn1807(m, e, 20280376, 20198636)
	a = m.M
	if at != 0 {
		g = i
		goto a
	}
	au = Fn1807(m, e, 20279684, 20198636)
	a = m.M
	if au != 0 {
		g = i
		goto a
	}
	av = Fn1807(m, e, 20281556, 20198636)
	a = m.M
	if av != 0 {
		g = i
		goto a
	}
	P = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aw != 20225472 {
		g = P
		goto a
	}
	Q = b + 20
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l0
	Fn2093(m, ax)
	a = m.M
	g = P
a:
	if g != 0 {
		goto u
	}
	S = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ay = m.G0
	o = ay - 16
	m.G0 = o
	az = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&32 != 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aB, 16782744)
	a = m.M
d:
	m.G0 = o + 16
	p = b + -8
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if aG == 0 {
		goto w
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		h = u
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		h = u
		goto b
	}
	ad = u
	goto c
v:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[49])))
	if aD == 0 {
		*(*int32)(unsafe.Add(a, uint32(o))) = S
		aE = *(*int32)(unsafe.Add(a, _consts[1]))
		aF = Fn4103(m, aE, 16958445, o)
		a = m.M
		goto d
	}
	U = T + 16
	aJ = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = aJ | int64(1)<<(uint(base.I64_extend_i32_u(S))%64)
	goto d
x:
	return b
w:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = p
	Z = b + -4
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aH&3
	aa = V + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	goto x
}
func Fn2097(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, h, l, x, n, o, y, z, A, p, B, Y, C, q, r, Z int32
	var aa, ab, d, D, E, e, ac, ad, s, t, ae, b, u, af, ag, ah int32
	var F, G, c, ai, H, I, aj, J, ak, K, L, al, N, O, P, am int32
	var f, Q, R, S, i, j, v, g, an, ao, T, U, w, ap, V, aq int32
	var W, ar, as, k int32
	_ = al
	X = m.G0
	h = X - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20198044 {
		goto h
	}
	x = 20198044
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto l
	}
	o = l
m:
	if o != x {
		goto n
	}
	r = 1
i:
	if r != 0 {
		goto h
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn3052(m, 16885718)
	a = m.M
	if d == Z {
		goto b
	}
	Fn4107(m, ab, aa, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	k = 0
c:
	m.G0 = h + 16
	return k
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&32 == 0 {
		goto a
	}
	s = 20280032
	t = h + 12
	ae = m.G0
	b = ae - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if u == 20193232 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if af&536870912 != 0 {
		goto d
	}
	ag = Fn2627(m, u, 20193232)
	a = m.M
	if ag != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
j:
	m.G0 = b + 16
	if v < 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&16 != 0 {
		k = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	w = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if V == w {
		W = w
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aq
o:
	if W != 0 {
		k = w
		goto c
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, as, 16922882)
	a = m.M
	k = ar
	goto c
e:
	r = q
	goto i
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if A < 1 {
		q = z
		goto e
	}
	p = n + 16
	B = A
p:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y == x {
		goto q
	}
	C = B + -1
	if C == 0 {
		q = z
		goto e
	}
	p = p + 4
	B = C
	goto p
r:
	q = 0
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if y != 0 {
		o = y
		goto m
	}
	goto r
q:
	r = 1
	goto i
d:
	ah = *(*int32)(unsafe.Add(a, _consts[50]))
	if ah != 20225472 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	if F != -1 {
		P = F
		goto k
	}
s:
	G = Fn2165(m, s)
	a = m.M
	if G != -1 {
		P = G
		goto k
	}
	c = Fn4125(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if ai == H {
		goto t
	}
	Fn4105(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	v = -1
	goto j
k:
	am = Fn1781(m, e, s, P, b+12)
	a = m.M
	if am != -3 {
		goto u
	}
	i = 0
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	v = j
	goto j
t:
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if I != 20193232 {
		goto v
	}
	K = 17036955
	L = H
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	al = Fn4103(m, L, K, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
	goto f
v:
	aj = Fn2627(m, I, 20193232)
	a = m.M
	if aj != 0 {
		goto x
	}
	J = 17036996
y:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	K = J
	L = ak
	goto w
x:
	J = 17036955
	goto y
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		Q = 0
		i = Q
		j = Q
		goto g
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		i = f
		j = R
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	i = f
	j = R
	goto g
}
func Fn2115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, h, e, i, j, k, d, q, r, f, l, n, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = Fn2158(m, l0, 20291068, b+12)
	a = m.M
	if g < 1 {
		c = g
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = Fn2163(m, p)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = j
			if j != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
		if h < 1 {
			c = h
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			k = Fn2158(m, l0, 20296076, b+8)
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
							Fn2144(m, d)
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
func Fn2195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, P, Q, R, o, S, T, U, p, j, q, r, V, s, W, X int32
	var h, k, Y, b, l, Z, aa, ab, t, u, i, e, ac, v, w, ad int32
	var x, ae, y, z, af, A, B, C, ag, ah, c, D, ai, E, aj, F int32
	var f, G, H, I, J, K, L, n, N, d int32
	var O int64
	_, _ = af, ag
	g = -480
f:
	if g == -48 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	Q = Fn4809(m)
	a = m.M
	R = Fn2717(m, l1, P, 1, base.B2i32(l1 == Q))
	a = m.M
	if R < 0 {
		goto h
	}
g:
	o = g + 4
	if o != 0 {
		g = o
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if S&2 == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, _consts[54]))
	p = U + -1
	j = T + p*28
	q = j + 91548
	if 10 < uint32(p) {
		goto j
	}
	r = j + 97240
k:
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if V == 20217688 {
		goto l
	}
	s = r
m:
	W = *(*int32)(unsafe.Add(a, uint32(s+16)))
	h = W
n:
	k = 20280696
	Y = m.G0
	b = Y - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l == 20193232 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if Z&536870912 != 0 {
		goto c
	}
	aa = Fn2627(m, l, 20193232)
	a = m.M
	if aa != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto d
	}
	D = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	E = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if E == D {
		F = D
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aj
o:
	if F == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16800231
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843689
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16917470
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843689
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[56]))) = c
	f = -1
	G = Fn2654(m, 20222012)
	a = m.M
	if G == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[57]))) = G
	H = Fn2654(m, 20222032)
	a = m.M
	if H == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[58]))) = H
	I = Fn2654(m, 20222052)
	a = m.M
	if I == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[59]))) = I
	J = Fn2654(m, 20222072)
	a = m.M
	if J == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[60]))) = J
	K = Fn2654(m, 20222092)
	a = m.M
	if K == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[61]))) = K
	L = Fn2654(m, 20222112)
	a = m.M
	if L == 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[62]))) = L
	n = Fn2654(m, 20222132)
	a = m.M
	if n == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[63]))) = n
p:
	if n != 0 {
		goto q
	}
	N = -1
r:
	d = N
a:
	if -1 < d {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843639
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843689
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
i:
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	h = X
	goto n
j:
	r = q
	goto k
l:
	s = q
	goto m
c:
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	if ab != 20225472 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, _consts[66]))
	if t != -1 {
		C = t
		goto e
	}
t:
	u = Fn2165(m, k)
	a = m.M
	if u != -1 {
		C = u
		goto e
	}
	i = 0
	e = Fn4125(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == v {
		goto u
	}
	Fn4105(m, e)
	a = m.M
	c = i
	goto b
e:
	ag = Fn1781(m, h, k, C, b+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = ah
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if w != 20193232 {
		goto v
	}
	y = 17036955
	z = v
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	af = Fn4103(m, z, y, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		c = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		c = i
		goto b
	}
	Fn2144(m, e)
	a = m.M
	c = i
	goto b
v:
	ad = Fn2627(m, w, 20193232)
	a = m.M
	if ad != 0 {
		goto x
	}
	x = 17036996
y:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	y = x
	z = ae
	goto w
x:
	x = 17036955
	goto y
s:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	return
q:
	N = 0
	goto r
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var u, v, d, e int32
	_, _ = o, s
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	g = *(*int32)(unsafe.Add(a, _consts[67]))
	if g != 0 {
		goto d
	}
	Fn2216(m, 20205384)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	if i != 0 {
		goto e
	}
	Fn2216(m, 20205344)
	a = m.M
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	if k == j {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	if n < l {
		goto a
	}
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = c + 1
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	if p < c {
		goto b
	}
a:
	Fn2217(m, 17052869, l1, l2)
	a = m.M
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == q {
		goto f
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, t)
	a = m.M
c:
	m.G0 = b + 16
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	if v != 0 {
		goto c
	}
	d = 28
	if l0 == d {
		goto g
	}
	e = 48
h:
	*(*int32)(unsafe.Add(a, _consts[75])) = e
	goto c
g:
	e = d
	goto h
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	e = -1
	goto b
d:
	Fn12380(m)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	c = -1
	goto c
e:
	Fn12380(m)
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
func Fn2355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, f, l, n, o, p, q, d, r, g, h, i, c, b, s int32
	var j int32
	var t, u, v, w, x, y int64
	_, _, _, _, _ = k, l, q, r, s
	k = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(f)
	if e != 0 {
		l = Fn4595(m, 20244008, -1, 1)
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
	d = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	r = base.B2i32(d == 1)
	if d == 1 {
		goto i
	}
	g = d
j:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(g)
	if d == 1 {
		goto b
	}
	h = 20244008
	i = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if i&1 == 0 {
		goto c
	}
	c = i
k:
	if c&2 == 0 {
		goto l
	}
	Fn4674(m, h, 1904, h)
	a = m.M
b:
	return
d:
	f = e
	goto e
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[78])) = p
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[79])) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[80])) = y
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[81])) = o
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[82])) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[83])) = w
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, _consts[84])) = n
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, _consts[85])) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, _consts[86])) = u
	goto a
i:
	g = 0
	goto j
c:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
l:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	s = base.B2i32(b == c&255)
	if b == c&255 {
		goto n
	}
	j = b
o:
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(j)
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
func Fn2371(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, s, i, d, e, j, k, t, u, l, n, o int32
	var p, q, v, w, r int32
	f = l0 + 41380
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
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
				v = *(*int32)(unsafe.Add(a, _consts[83]))
				w = *(*int32)(unsafe.Add(a, _consts[81]))
				m.T0[w].(func(*base.Module, int32, int32))(m, v, b)
				a = m.M
			} else {
				i = 1
				*(*int32)(unsafe.Add(a, uint32(h))) = c + i
				d = *(*int32)(unsafe.Add(a, uint32(b+c<<4+16)))
				if d&i == 0 {
					t = *(*int32)(unsafe.Add(a, _consts[83]))
					u = *(*int32)(unsafe.Add(a, _consts[81]))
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
							Fn2144(m, e)
							a = m.M
						}
					}
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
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
func Fn2435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, g, h, v, w, i, b, x, j, y, z, k, d, l int32
	var n, A, o, p, q, f, r, s, B, e int32
	_ = A
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u != 20225472 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != -1 {
		s = g
		goto c
	}
d:
	h = Fn2165(m, l1)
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
	Fn2144(m, d)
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
	Fn2144(m, l1)
	a = m.M
	e = f
b:
	m.G0 = c + 16
	return e
c:
	B = Fn2436(m, l0, l1, s)
	a = m.M
	e = B
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	A = Fn4103(m, j, 17037031, c)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn2460(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, h, o, p, q, r, I, J, s, t, K, L, u, i, j int32
	var N, c, O, v, e, P, Q, b, w, k, R, x, S, T, U, y int32
	var V, W, X, f, z, A, B, C, D, E, F, l, G, Y, H, Z int32
	var g int32
	d = 0
	n = 20213584
	h = *(*int32)(unsafe.Add(a, _consts[88]))
	o = 1
	p = int32(uint32(h)>>14)&o + base.B2i32(h&24 != d)
	q = 3
	r = p << (uint(q) % 32)
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	s = (I + J*o + q) & -4
	if h&4 == d {
		i = s
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	K = *(*int32)(unsafe.Add(a, uint32(t+16)))
	L = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = K + L
	i = s + u<<2 + (u+3)&-4 + 4
e:
	j = Fn2372(m, i+r)
	a = m.M
	if j != 0 {
		goto f
	}
	N = Fn4137(m)
	a = m.M
	b = N
g:
	if b == 0 {
		g = d
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = w
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if l0 == w {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20213584 {
		goto b
	}
	if k == 20214160 {
		goto b
	}
	R = Fn2627(m, k, 20213584)
	a = m.M
	if R != 0 {
		goto b
	}
	x = l0 + 4
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = Fn2627(m, S, 20214160)
	a = m.M
	if T == 0 {
		goto h
	}
b:
	U = Fn2476(m, b, l0)
	a = m.M
	f = U
c:
	if f == 0 {
		goto d
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		g = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		g = z
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return g
f:
	if p == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
i:
	c = j + r
	O = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if O&64 == 0 {
		goto j
	}
	Fn4218(m, c)
	a = m.M
j:
	v = i + -8
	if v == 0 {
		goto k
	}
	base.MemoryFill(m, c+8, int32(0), v)
k:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = n
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	P = *(*int32)(unsafe.Add(a, _consts[90]))
	if P != 0 {
		goto l
	}
	if 1073741823 < e {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = e + 1
m:
	Fn2197(m, c)
	a = m.M
n:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if Q&4 == 0 {
		goto o
	}
	Fn1893(m, c, n)
	a = m.M
o:
	b = c
	goto g
l:
	if 1073741823 < e {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = e + 1
p:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	goto n
d:
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = b + -4
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | Y&3
	H = C + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	g = b
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 20190240 {
		V = Fn2477(m, b, l0)
		a = m.M
		f = V
		goto c
	}
	if y == 20193232 {
		W = Fn2477(m, b, l0)
		a = m.M
		f = W
		goto c
	}
	X = Fn2478(m, b, l0)
	a = m.M
	f = X
	goto c
}
func Fn2470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, g, h, u, v, i, b, w, j, x, y, k, e, l int32
	var n, z, o, f, p, q, r, A, d int32
	_ = z
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t != 20225472 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != -1 {
		q = g
		goto c
	}
d:
	h = Fn2165(m, l1)
	a = m.M
	if h != -1 {
		q = h
		goto c
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	i = v + 88
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == j {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	k = y + 88
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	if e == x {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = c + 16
	return d
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
f:
	A = Fn2436(m, l0, l1, q)
	a = m.M
	d = A
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	z = Fn4103(m, j, 17037031, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		d = -1
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		d = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = f
	goto a
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, t, g, h, u, v, w, i, x, K, y, j, k, z, A, l int32
	var n, B, C, D, o, E, L, F, p, q, N, O, G, b, P, Q int32
	var R, e, H, S, f, r, c, s, I, J, T int32
	_, _ = N, R
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20213584 {
		goto a
	}
	if d == 20214160 {
		goto a
	}
	t = 20213584
	g = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if g != 0 {
		goto f
	}
	h = d
g:
	if h != t {
		goto h
	}
	k = 1
d:
	if k != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = 20214160
	l = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if l != 0 {
		goto i
	}
	n = z
j:
	if n != A {
		goto k
	}
	q = 1
e:
	if q == 0 {
		N = 0
		O = m.G0
		G = 16
		b = O - G
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960608
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3147
		P = *(*int32)(unsafe.Add(a, _consts[5]))
		Q = *(*int32)(unsafe.Add(a, _consts[8]))
		R = Fn4108(m, P, Q, 16879944, b)
		a = m.M
		m.G0 = b + G
		return -1
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H < e {
		I = e
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = S + e<<3
	r = e
m:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto n
	}
	if c != 20214372 {
		goto o
	}
n:
	s = r + 1
	if s <= H {
		f = f + 8
		r = s
		goto m
	}
	I = s
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	return 0
b:
	k = j
	goto d
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if w < 1 {
		j = v
		goto b
	}
	i = g + 16
	x = w
p:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K == t {
		goto q
	}
	y = x + -1
	if y == 0 {
		j = v
		goto b
	}
	i = i + 4
	x = y
	goto p
r:
	j = 0
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if u != 0 {
		h = u
		goto g
	}
	goto r
q:
	k = 1
	goto d
c:
	q = p
	goto e
i:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto c
	}
	o = l + 16
	E = D
s:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == A {
		goto t
	}
	F = E + -1
	if F == 0 {
		p = C
		goto c
	}
	o = o + 4
	E = F
	goto s
u:
	p = 0
	goto c
k:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto j
	}
	goto u
t:
	q = 1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	return 1
}
func Fn2473(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, g, h, r, s, t, i, u, D, v, j, k, E, F, w int32
	var b, G, H, I, x, d, y, z, J, l, n, o, A, c, p, e int32
	var B, C, K, L int32
	_, _ = E, I
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20213584 {
		goto d
	}
	q = 20213584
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
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960608
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3162
		G = *(*int32)(unsafe.Add(a, _consts[5]))
		H = *(*int32)(unsafe.Add(a, _consts[8]))
		I = Fn4108(m, G, H, 16879944, b)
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
	if n != 20214372 {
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
	if p == 20214372 {
		o = c
		goto c
	}
	e = c
	B = p
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = 20214372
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
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4116(m, L, 16797009)
	a = m.M
	return K
k:
	c = d
	goto l
}
func Fn2478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, F, e, G, k, l, d, H, n, I, o, g, p, q int32
	var r, J, f, s, t, u, v, w, x, y, z, A, B, h, K, C int32
	var L, D, E, i int32
	_ = I
	c = Fn571(m, l1)
	a = m.M
	if c == 0 {
		return -1
	}
	j = Fn572(m, c)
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
	if G != 20225472 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k != -1 {
		q = k
		goto d
	}
i:
	l = Fn2165(m, b)
	a = m.M
	if l != -1 {
		q = l
		goto d
	}
	d = Fn4125(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if H == n {
		goto j
	}
	Fn4105(m, d)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
g:
	z = Fn572(m, c)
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
	J = Fn2436(m, l0, b, q)
	a = m.M
	f = J
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	I = Fn4103(m, n, 17037031, e)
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
	Fn2144(m, d)
	a = m.M
	f = g
	goto a
m:
	E = -1
	goto n
}
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, H, n, f, g, b, h, I, o, p, q, r, s, t, i int32
	var u, J, v, K, e, w, L, c, j, x, N, O, y, z, A, B int32
	var C, D, E, k, F, P, G, Q int32
	if l2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20213584 {
		f = d
		goto b
	}
	if d == 20214160 {
		f = d
		goto b
	}
	l = 20213584
	H = Fn2627(m, d, l)
	a = m.M
	if H != 0 {
		goto d
	}
	n = 20214160
e:
	f = n
b:
	g = 0
	b = Fn2624(m, f, g)
	a = m.M
	if b == g {
		e = g
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = h
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	I = Fn2476(m, b, l0)
	a = m.M
	if -1 < I {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	w = 0
g:
	return w
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn2482(m, l0, L)
	a = m.M
	if c != 0 {
		goto h
	}
	return 0
d:
	n = l
	goto e
a:
	w = e
	goto g
f:
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | J&3
	v = q + 3824
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	e = b
	goto a
h:
	if l2 < 2 {
		goto i
	}
	j = l1 + 4
	x = l2 + -1
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = Fn2490(m, c, N)
	a = m.M
	if O != 0 {
		goto k
	}
	y = x + -1
	if y != 0 {
		j = j + 4
		x = y
		goto j
	}
i:
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	F = c + -4
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | P&3
	G = B + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	return c
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(z <= 1073741823) {
		return 0
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		return 0
	}
	Fn2144(m, c)
	a = m.M
	return 0
}
func Fn2537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, b, e, u, v, l, n, c, w, i, x, o, p, y, q int32
	var r, z, A, B, s, j, C, d, g, D, E, F, h, f int32
	k = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	e = Fn507(m, l1)
	a = m.M
	if e != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(e+4)))
		if u != 20189268 {
			v = Fn1647(m, e)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = n
				if n != 0 {
				} else {
					Fn2144(m, e)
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
			y = Fn2529(m, l0, c, b+28, b+24, b+20)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
				} else {
					Fn2144(m, c)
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
				s = 17037724
				j = 0
				C = m.G0
				d = C - 16
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d))) = b
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
				g = Fn4648(m, s, j)
				a = m.M
				if g < j {
					h = j
				} else {
					if g != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
						if g != 1 {
							F = Fn4650(m, d+8, d+4, 0, g)
							a = m.M
							h = F
						} else {
							E = Fn4649(m, d+8, d+4)
							a = m.M
							h = E
						}
					} else {
						h = 20198636
					}
				}
				m.G0 = d + 16
				f = h
			}
		} else {
			i = 0
			x = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4116(m, x, 16908981)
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
					Fn2144(m, c)
					a = m.M
					f = i
				}
			}
		}
	}
	m.G0 = b + 32
	return f
}
func Fn2631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, B, i, e, p, b, c, C, D, f, q, j, E, F, G, H int32
	var I, d, J, K, L, N, k, r, s, t, O, l, u, P, v, Q int32
	var n, g, w, R, x, S, y, h, z, T, A int32
	_ = H
	o = 4
	B = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	i = B & -2
	e = *(*int32)(unsafe.Add(a, uint32(i+o)))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	b = *(*int32)(unsafe.Add(a, uint32(e+192)))
	c = p + (b^int32(uint32(l0)>>3))&4095*12
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if C != b {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if D != l0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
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
	if F != 20225472 {
		d = b
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 100 < G {
		d = b
		goto b
	}
	H = Fn2617(m, p, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+192)))
	d = I
b:
	J = Fn2632(m, e, l0, l1)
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
	if K != 20225472 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 100 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = N & -2
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = l0
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, k)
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
	Fn2144(m, h)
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
	Fn2144(m, g)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(1073741823 < S) | n
	goto f
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, c, I, J, g, p, j, K, L, N, O, P, d, Q int32
	var R, S, T, k, q, r, s, t, u, U, V, W, v, w, X, l int32
	var x, Y, n, h, y, Z, z, A, B, aa, ab, C, ac, D, ad, E int32
	var ae, F, i, G, H, af, e int32
	_, _ = O, U
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	b = *(*int32)(unsafe.Add(a, uint32(f+192)))
	c = o + (b^int32(uint32(l1)>>3))&4095*12
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if I != b {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if J != l1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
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
	V = *(*int32)(unsafe.Add(a, _consts[98]))
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4107(m, W, V, l1)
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
	if L != 20225472 {
		d = b
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < N {
		d = b
		goto c
	}
	O = Fn2617(m, o, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f+192)))
	d = P
c:
	Q = Fn2632(m, f, l1, l2)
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
	if R != 20225472 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < S {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = T & -2
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, k)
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
	Fn2144(m, h)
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
	aa = *(*int32)(unsafe.Add(a, _consts[98]))
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	C = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if C == B {
		D = B
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ac
n:
	ad = Fn4118(m, D, aa)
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
	Fn2144(m, i)
	a = m.M
d:
	return -1
m:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(1073741823 < af) | n
	e = l
	goto a
}
func Fn2649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, X, f, Y, u, Z, aa, v, w, ab, x, ac, y, z, h, A int32
	var c, ad, ae, i, b, d, B, j, C, af, ag, ah, D, k, E, F int32
	var ai, G, H, I, g, aj, ak, al, J, l, K, L, am, N, O, P int32
	var Q, n, R, o, p, S, T, U, V, q, r, e, W, s int32
	t = 0
	X = m.G0
	f = X - 16
	m.G0 = f
	Y = Fn2667(m, l0, 1, t)
	a = m.M
	if Y == t {
		goto j
	}
	s = -1
c:
	m.G0 = f + 16
	return s
j:
	if l1 == 0 {
		goto d
	}
	u = 20218128
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	if aa == Z {
		goto d
	}
	v = u
k:
	Fn2696(m, l0, v, f+12, 0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if ab != 0 {
		v = w
		goto k
	}
d:
	x = l0 + 84
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ac | 4096
	y = *(*int32)(unsafe.Add(a, uint32(l0+168)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 1 {
		goto e
	}
	h = y + 16
	A = z
l:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if -1 < ae {
		goto f
	}
	i = -1
	b = Fn1667(m, l0)
	a = m.M
	if b == 0 {
		e = i
		goto a
	}
	d = Fn3363(m, l0, 0)
	a = m.M
	if d != 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		e = i
		goto a
	}
	j = -1
	C = B + j
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		q = j
		r = b
		goto b
	}
	e = j
a:
	if 0 <= e {
		goto f
	}
	s = -1
	goto c
e:
	s = 0
	goto c
f:
	W = A + -1
	if W != 0 {
		h = h + 4
		A = W
		goto l
	}
	goto e
b:
	Fn2144(m, r)
	a = m.M
	e = q
	goto a
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if af&2 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, uint32(c+180)))
	D = ah + -1
	k = ag + D*28
	E = k + 91548
	if 10 < uint32(D) {
		goto o
	}
	F = k + 97240
p:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	if ai == c {
		goto q
	}
	G = F
r:
	H = G + 20
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		o = I
		goto g
	}
	g = Fn1776(m)
	a = m.M
	if g == 0 {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aj&2 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, uint32(c+180)))
	J = al + -1
	l = ak + J*28
	K = l + 91548
	if 10 < uint32(J) {
		goto v
	}
	L = l + 97240
w:
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	if am == c {
		goto x
	}
	N = L
y:
	*(*int32)(unsafe.Add(a, uint32(N+20))) = g
	o = g
g:
	p = Fn1807(m, o, b, d)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		e = p
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		e = p
		goto a
	}
	q = p
	r = b
	goto b
n:
	H = c + 180
	goto s
o:
	F = E
	goto p
q:
	G = E
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(c+180))) = g
	o = g
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		e = i
		goto a
	}
	n = -1
	R = Q + n
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		q = n
		r = d
		goto b
	}
	e = n
	goto a
v:
	L = K
	goto w
x:
	N = K
	goto y
}
func Fn2688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, g, k, u, l, n, o, c, h, v, f int32
	var w, i, j, p, q, x, y int32
	_ = y
	r = m.G0
	b = r - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[99]))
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
	if uint32(c) <= 20218128 {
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
	if 20218128 < uint32(i) {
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
	y = Fn2744(m, l0, l1, b+8)
	a = m.M
a:
	m.G0 = b + 64
	return
c:
	d = b + 16
	e = 20218128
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
func Fn2789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, l, F, G, H, I, J, n, K, L, b, N, o, p, q int32
	var e, r, k, O, P, s, Q, d, g, R, S, t, u, h, T, U int32
	var v, w, x, y, z, i, A, B, C, j, D, E int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto a
	}
	l = 4
	F = *(*int32)(unsafe.Add(a, uint32(f+l)))
	G = *(*int32)(unsafe.Add(a, uint32(F+80)))
	H = *(*int32)(unsafe.Add(a, uint32(G+l)))
	m.T0[H].(func(*base.Module, int32, int32))(m, f, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if I == c {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(J+80)))
	if n == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if K != 1179 {
		goto d
	}
	L = m.G0
	b = L - 48
	m.G0 = b
	N = Fn4125(m)
	a = m.M
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	q = *(*int32)(unsafe.Add(a, uint32(p+o)))
	if q != 20217908 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	d = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	g = Fn2720(m, 20280764, b+36, 2)
	a = m.M
	if g != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	Fn4119(m, 16858902, b+16)
	a = m.M
e:
	if q == 20217908 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	h = Fn873(m, 20297796, b+44, -2147483647, 0)
	a = m.M
	if h != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn4119(m, 16858780, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	Fn4105(m, N)
	a = m.M
	m.G0 = b + 48
d:
	z = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	C = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
a:
	return
h:
	k = Fn1998(m, l1)
	a = m.M
	if k == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(c+4)))
		P = *(*int32)(unsafe.Add(a, uint32(O+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
		Fn4119(m, 16858780, b+32)
		a = m.M
		goto b
	}
	s = k + 20
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q | 32
	d = k
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
}
func Fn2790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, q, r, s, d, t, i, L, N, u, O, c, e, P int32
	var Q, v, w, f, R, S, x, y, z, A, B, g, C, j, k, l int32
	var n, T, D, E, h, o, F, G, U, V, H, p, I int32
	J = m.G0
	b = J - 48
	m.G0 = b
	K = Fn4125(m)
	a = m.M
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	s = *(*int32)(unsafe.Add(a, uint32(r+q)))
	if s != 20217908 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	c = d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	e = Fn2720(m, 20280764, b+36, 2)
	a = m.M
	if e != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn4119(m, 16858902, b+16)
	a = m.M
c:
	if s == 20217908 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	f = Fn873(m, 20297796, b+44, -2147483647, 0)
	a = m.M
	if f != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn4119(m, 16858780, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	Fn4105(m, K)
	a = m.M
	m.G0 = b + 48
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if g == 0 {
		goto d
	}
	C = 1
	j = *(*int32)(unsafe.Add(a, uint32(g+8)))
	k = j + -1
	if k < C {
		h = C
		goto j
	}
	l = g + 16
	n = 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == T {
		E = n
		goto l
	}
	D = n + 1
	if k != D {
		l = l + 4
		n = D
		goto k
	}
	E = k
l:
	h = E + 1
j:
	if j <= h {
		goto d
	}
	o = h<<2 + g + 16
	F = j - h
m:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(G+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if -1 < V {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+80)))
	if H == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if p == 0 {
		goto e
	}
	if p != 1179 {
		goto n
	}
e:
	I = F + -1
	if I != 0 {
		o = o + 4
		F = I
		goto m
	}
d:
	return
g:
	i = Fn1998(m, l1)
	a = m.M
	if i == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		N = *(*int32)(unsafe.Add(a, uint32(L+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
		Fn4119(m, 16858780, b+32)
		a = m.M
		goto a
	}
	u = i + 20
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O | 32
	c = i
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
n:
	m.T0[p].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	goto d
}
func Fn3040(m *base.Module, l0 int32) int32 {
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
	Fn2144(m, l0)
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
	d = 20275416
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
	h = 20275416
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
	c = l*24 + 20302276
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
	c = l<<5 + 20301252
	goto k
}
func Fn3060(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(g))) = 16960939
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2441
		N = *(*int32)(unsafe.Add(a, _consts[5]))
		O = *(*int32)(unsafe.Add(a, _consts[8]))
		P = Fn4108(m, N, O, 16879944, g)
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
	c = 20275416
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, R, 16786371)
	a = m.M
	c = Q
	goto a
u:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Z, 16786321)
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
		S = Fn4137(m)
		a = m.M
		c = S
		goto a
	}
	b = Fn2372(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		T = Fn4137(m)
		a = m.M
		c = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = A + 1
v:
	Fn2197(m, b)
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
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, i, d, f, p, q, j, g, k, b, h, l, n, e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20228640 {
		goto e
	}
	if i != 20228852 {
		goto f
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 20198636 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f < 1 {
		goto b
	}
	if uint32(f) < 1073741824 {
		g = d
		k = f
		goto c
	}
	b = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	h = Fn873(m, 20277300, c+12, -2147483647, 0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		e = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = h
a:
	m.G0 = c + 16
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	b = g
	goto d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		b = l0
		goto d
	}
	g = l0
	k = j
	goto c
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4116(m, q, 16804332)
	a = m.M
	e = p
	goto a
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, i, d, f, p, q, j, g, k, b, h, l, n, e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20228640 {
		goto e
	}
	if i != 20228852 {
		goto f
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 20198636 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f < 1 {
		goto b
	}
	if uint32(f) < 1073741824 {
		g = d
		k = f
		goto c
	}
	b = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	h = Fn873(m, 20280836, c+12, -2147483647, 0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		e = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = h
a:
	m.G0 = c + 16
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	b = g
	goto d
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		b = l0
		goto d
	}
	g = l0
	k = j
	goto c
b:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4116(m, q, 16804332)
	a = m.M
	e = p
	goto a
}
func Fn3432(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, e, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = k
			if k != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = n
			if n != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn3541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, e, l, n, o, p, q, r, f, s, t, g, u, v int32
	var h, i, j, w, x, d int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	e = c + 41388
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	if l == 4 {
		goto b
	}
	n = Fn4604(m, e, 1588, e)
	a = m.M
	if 0 <= n {
		goto b
	}
	d = -1
a:
	m.G0 = b + 32
	return d
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	f = l1 << 2
	s = *(*int32)(unsafe.Add(a, uint32(b+16+f)))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn586(m, t, l0, s)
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
	i = Fn12692(m, h, 46)
	a = m.M
	if i != 0 {
		goto d
	}
	j = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = Fn4103(m, u, 16848355, b)
	a = m.M
	d = -1
	goto a
d:
	j = i + 1
	goto e
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, l, e, n, o, f, p, q, g, r, s int32
	var b int32
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+252)))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn586(m, j, l1, i)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		k = *(*int32)(unsafe.Add(a, uint32(l0+416)))
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		e = Fn586(m, l, l1, k)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			n = *(*int32)(unsafe.Add(a, uint32(l0+532)))
			o = *(*int32)(unsafe.Add(a, _consts[5]))
			f = Fn586(m, o, l1, n)
			a = m.M
			switch f + 1 {
			case 0:
				b = f
			case 1:
				p = *(*int32)(unsafe.Add(a, uint32(l0+540)))
				q = *(*int32)(unsafe.Add(a, _consts[5]))
				g = Fn586(m, q, l1, p)
				a = m.M
				switch g + 1 {
				case 0:
					b = g
				case 1:
					*(*int32)(unsafe.Add(a, uint32(c))) = l1
					r = *(*int32)(unsafe.Add(a, _consts[2]))
					s = Fn4103(m, r, 16980578, c)
					a = m.M
					b = -1
				default:
					*(*int32)(unsafe.Add(a, uint32(l2))) = 4
					b = 0
				}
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
func Fn3634(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16876905
	H = m.G0
	c = H - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	o = c + 12
	Fn2994(m, o)
	a = m.M
	I = Fn3065(m, o, 16896186, e)
	a = m.M
	if -1 < I {
		goto f
	}
	Fn2998(m, c+12)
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
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	Q = Fn3419(m, P, b, p, q, O, r)
	a = m.M
	if -1 < Q {
		h = r
		goto c
	}
	s = 0
	R = *(*int32)(unsafe.Add(a, _consts[112]))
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
	U = Fn4118(m, u, R)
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
	Fn2144(m, f)
	a = m.M
b:
	Fn4161(m, b, p, q, K+g, L, N+g)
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
	Fn2144(m, b)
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
	J = Fn3011(m, c+12)
	a = m.M
	b = J
	goto g
}
func Fn3636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2994(m, n)
	a = m.M
	H = Fn3065(m, n, 16896186, e)
	a = m.M
	if -1 < H {
		goto f
	}
	Fn2998(m, c+12)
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
	O = *(*int32)(unsafe.Add(a, _consts[112]))
	P = Fn3419(m, O, b, o, p, N, q)
	a = m.M
	if -1 < P {
		i = q
		goto c
	}
	r = 0
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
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
	T = Fn4118(m, t, Q)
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
	Fn2144(m, f)
	a = m.M
b:
	Fn4161(m, b, o, p, J+h, K, L+h)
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
	Fn2144(m, b)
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
	I = Fn3011(m, c+12)
	a = m.M
	b = I
	goto g
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, l, n, f, c, o, g, p, d int32
	e = 3
	if l0&e == e {
		b = 20189268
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
	if j == 143 {
		d = l0
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if b != 20180164 {
		goto b
	}
	if l2 != 3 {
		d = l0
		goto a
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, l, 16861713)
	a = m.M
	if l0&1 == k {
		goto e
	}
	return 2
a:
	return d
b:
	c = Fn571(m, l0&-2)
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
	Fn2144(m, l0)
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
	Fn2144(m, l0)
	a = m.M
	return 2
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(1073741823 < p) | c
	goto a
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, o, g, h, i, j, d, k, l, n, p int32
	var q int64
	e = l0 + 164
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l1 & -2
	c = *(*int32)(unsafe.Add(a, uint32(f+24)))
	o = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b + o<<2
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g < 1073741824 {
		*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
		h = c
	} else {
		h = c | 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c + 128
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	q = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(b+12))) = q
	i = c + 48
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + j<<2 + 40
	if j <= l2 {
	} else {
		d = l2<<2 + b + 40
		k = l2
		for {
			l = 1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			n = k + l
			p = *(*int32)(unsafe.Add(a, uint32(i)))
			if n < p {
				d = d + 4
				k = n
				continue
			}
			break
			break
		}
	}
	return b
}
func Fn3874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, C, o, b, D, E, F, G, f, H, I, p, d, J, e, K int32
	var L, N, q, r, h, O, i, P, s, c, t, j, k, Q, R, u int32
	var S, v, w, g, l, x, y, z, A, B int32
	var T, U, V, W, X int64
	n = 0
	C = m.G0
	o = 32
	b = C - o
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	f = Fn2995(m, 256)
	a = m.M
	if f == n {
		p = n
		goto a
	}
	H = Fn3642(m, f, l1, 1)
	a = m.M
	if H != -1 {
		goto e
	}
	Fn2997(m, f)
	a = m.M
	d = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if d == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	e = Fn3916(m, J, d, 1)
	a = m.M
	if e != 0 {
		goto h
	}
	h = -1
i:
	if 0 <= h {
		goto j
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	A = 0
	if x == A {
		B = A
		goto l
	}
g:
	B = -1
l:
	m.G0 = b + 32
	return B
a:
	d = p
	goto f
e:
	I = Fn3012(m, f)
	a = m.M
	p = I
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(O+28)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	P = m.G0
	s = 16
	c = P - s
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	t = i + 8
	V = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	j = -1
	k = i + s
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = Fn3828(m, c, Q+1)
	a = m.M
	if R == j {
		l = j
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = S
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = v + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w == 0 {
		l = j
		goto c
	}
	g = u + v*44
	*(*int32)(unsafe.Add(a, uint32(g))) = 81
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = X
	l = 0
c:
	m.G0 = c + 16
	x = base.B2i32(l == -1)
	goto k
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = *(*int32)(unsafe.Add(a, uint32(K+728)))
	N = Fn3914(m, L, e)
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
	Fn2144(m, e)
	a = m.M
d:
	h = N
	goto i
}
func Fn3879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn3828(m, c, y)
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
	ah = Fn3828(m, e, ag+1)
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
	Fn2365(m, ao)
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
	al = Fn3828(m, d, K)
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
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, d, e, g, h, i, j, k, l, f, n, o, p, q int32
	var c int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn3916(m, l0, r, 0)
	a = m.M
	if b == 0 {
		return -1
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 20216096 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		q = b
		goto c
	}
	c = j
a:
	return c
c:
	Fn2144(m, q)
	a = m.M
	c = 0
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = n
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		c = n
		goto a
	}
	q = f
	goto c
}
func Fn3959(m *base.Module, l0 int32) {
	a := m.M
	var b, c, j, k, d, l, n, e, o, p, f, q, r, g, s, t int32
	var h, u, v, i, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if c == 0 {
		} else {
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
		}
		d = *(*int32)(unsafe.Add(a, uint32(b+12)))
		if d == 0 {
		} else {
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
		e = *(*int32)(unsafe.Add(a, uint32(b+16)))
		if e == 0 {
		} else {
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
		}
		Fn2365(m, b)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = r
			if r != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if g == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = t
			if t != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if h == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = v
			if v != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if i == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = x
			if x != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	Fn2365(m, l0)
	a = m.M
	return
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, B, C, h, l, n, D, o, p, q, d, r, E, F, s int32
	var G, f, t, H, b, i, I, j, u, J, K, L, v, w, k, x int32
	var N, O, e, g, P, y, z int32
	_, _, _, _ = J, K, N, O
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if A < l2 {
		goto e
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	h = Fn3052(m, 16791863)
	a = m.M
	if h == B {
		goto c
	}
	Fn4107(m, c, C, h)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	return 0
e:
	D = Fn3964(m, c, l0)
	a = m.M
	if D != 0 {
		goto b
	}
	o = l2 + -1
	p = 4
	q = l1 + p
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(d+p)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if E&8 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+28)))
	s = *(*int32)(unsafe.Add(a, uint32(d+F)))
	if s != 0 {
		goto g
	}
f:
	G = Fn850(m, c, d, q, o, l3)
	a = m.M
	g = G
h:
	P = Fn3965(m, c, l0)
	a = m.M
	if P != 0 {
		goto i
	}
	return g
b:
	return 0
g:
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, q, o, l3)
	a = m.M
	t = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if f != 0 {
		goto j
	}
	if i == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I != 0 {
		e = 0
		goto a
	}
k:
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	J = Fn4108(m, c, u, 16878702, b+16)
	a = m.M
	e = j
a:
	m.G0 = b + 64
	g = e
	goto h
j:
	if i == 0 {
		e = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L == 0 {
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
	Fn2144(m, f)
	a = m.M
d:
	k = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == k {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	N = Fn4133(m, c, x, 16797469, b+48)
	a = m.M
	e = k
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	K = Fn4108(m, c, u, 16878656, b)
	a = m.M
	e = j
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	O = Fn4133(m, c, x, 16797426, b+32)
	a = m.M
	e = k
	goto a
i:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
}
func Fn4036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	h = Fn3052(m, 16878099)
	a = m.M
	if h == Q {
		goto a
	}
	Fn4107(m, l0, R, h)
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
	Fn2144(m, h)
	a = m.M
a:
	e = -1
b:
	return e
i:
	c = 0
	H = Fn4034(m, l0, l1, 1, l3)
	a = m.M
	if H == c {
		e = c
		goto b
	}
	o = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I != 20184656 {
		goto g
	}
	J = m.G0
	f = J - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 20184656 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	Fn4028(m, l0, 0, f, 16981010, f)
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
	Fn2144(m, b)
	a = m.M
	return 0
h:
	G = Fn4034(m, l0, l1, 0, l3)
	a = m.M
	return G
g:
	P = Fn4037(m, l0, l1, l3)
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
	Fn2144(m, b)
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
	Fn2144(m, j)
	a = m.M
d:
	goto g
j:
	l = -1
	L = Fn1457(m, l0, l1)
	a = m.M
	if l < L {
		goto m
	}
	i = Fn4110(m, l0)
	a = m.M
	g = Fn3052(m, 16928403)
	a = m.M
	if g == 0 {
		goto e
	}
	Fn4024(m, l0, i, 0, g)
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
	Fn2144(m, g)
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
	Fn2144(m, i)
	a = m.M
	d = n
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	O = Fn4025(m, l0, N, l3)
	a = m.M
	if O < 0 {
		d = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1757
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
	Fn2144(m, k)
	a = m.M
f:
	goto a
	goto a
}
func Fn4039(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, K, e, f, j, s, t, n, k, o, u, v, g, w, x, y int32
	var z, A, b, B, p, L, c, l, N, O, P, d, C, D, q, Q int32
	var R, r, E, F, G, H, I, J, h int32
	i = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	f = Fn3052(m, 16783082)
	a = m.M
	if f == i {
		b = i
		goto a
	}
	j = Fn3052(m, 16899197)
	a = m.M
	if j != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		b = i
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	n = 0
	if t == n {
		A = n
		goto e
	}
	b = n
a:
	if b == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16998737
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	B = 17026862
	p = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	l = Fn4648(m, B, p)
	a = m.M
	if l < p {
		d = p
		goto c
	}
	if l != 0 {
		goto j
	}
	d = 20198636
c:
	m.G0 = c + 16
	if d != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		h = i
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = 0
	if D == q {
		I = q
		J = b
		goto f
	}
	h = q
b:
	m.G0 = e + 16
	return h
e:
	Fn2144(m, f)
	a = m.M
	b = A
	goto a
i:
	k = Fn4396(m, f)
	a = m.M
	if k != 0 {
		goto l
	}
	g = 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		b = g
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		b = g
		goto a
	}
	A = g
	goto e
l:
	o = Fn2167(m, k, j)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		g = o
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		g = o
		goto d
	}
	Fn2144(m, k)
	a = m.M
	g = o
	goto d
f:
	Fn2144(m, J)
	a = m.M
	h = I
	goto b
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn860(m, R, b, d, Q)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		h = r
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		h = r
		goto b
	}
	I = r
	J = d
	goto f
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if l == 1 {
		O = Fn4649(m, c+8, c+4)
		a = m.M
		d = O
		goto c
	}
	P = Fn4650(m, c+8, c+4, 0, l)
	a = m.M
	d = P
	goto c
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = 20198636
	D = *(*int32)(unsafe.Add(a, uint32(B+8)))
	d = Fn4346(m, D)
	a = m.M
	if d == l {
		b = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = Fn508(m, d, 20279776, c+12)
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
	Fn2144(m, d)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		b = p
		goto d
	}
	F = Fn4117(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F != 0 {
		goto i
	}
	q = 20198636
j:
	b = q
d:
	m.G0 = c + 16
	if b == 0 {
		goto k
	}
	if b != 20198636 {
		goto l
	}
k:
	H = Fn4117(m)
	a = m.M
	if H != 0 {
		f = -1
		goto a
	}
	I = Fn4146(m, 20279776)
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
	Fn2144(m, b)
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
	if w == 20198044 {
		goto g
	}
	L = Fn2627(m, w, 20198044)
	a = m.M
	if L != 0 {
		goto g
	}
	Fn4147(m, 16960855, 833)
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
	Fn2144(m, b)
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
	if J == 20198044 {
		j = 0
		goto f
	}
	r = -1
	e = Fn3052(m, 16923571)
	a = m.M
	if e == 0 {
		f = r
		goto a
	}
	K = Fn4145(m, e, 20279776, 0)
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
	Fn2144(m, e)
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
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			q = *(*int32)(unsafe.Add(a, _consts[113]))
			Fn4116(m, q, 16954805)
			a = m.M
			f = -1
		}
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1771
	*(*int64)(unsafe.Add(a, uint32(l2+8))) = g
	b = Fn2359(m, 1, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+20))) = 1501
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
func Fn4089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, o, p int32
	var q, r, d int64
	_ = e
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	c = b + 92
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[116])) = q
	f = Fn4809(m)
	a = m.M
	g = Fn2717(m, l1, 20234200, 1, base.B2i32(l1 == f))
	a = m.M
	if g < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))) = 20234200
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[119])) = r
	h = Fn4809(m)
	a = m.M
	i = Fn2717(m, l1, 20234412, 1, base.B2i32(l1 == h))
	a = m.M
	if -1 < i {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117])))
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))) = 0
		k = Fn4809(m)
		a = m.M
		Fn2680(m, l1, 20234412, 1, base.B2i32(l1 == k))
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118])))
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[118]))) = 0
		n = Fn4809(m)
		a = m.M
		Fn2680(m, l1, 20234200, 1, base.B2i32(l1 == n))
		a = m.M
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4836(m, p, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843399
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16843813
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[117]))) = 20234412
	return
}
func Fn4263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, j, u, v, w, x, y, e, z, A, b, f, B, g, C, h int32
	var D, E, F, G, i, k, l, H, I, J, n, K, o, p, L, q int32
	var r, N, O, s, P, Q, R, S, T int32
	var c, d int64
	_, _ = z, J
	if l1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[127]))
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
	Fn3722(m, l0)
	a = m.M
f:
	Fn4268(m, l0)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	n = 8
	K = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	*(*int32)(unsafe.Add(a, _consts[10])) = K
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	o = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&n != 0 {
		s = p
		goto g
	}
	L = 0
	q = *(*int32)(unsafe.Add(a, _consts[126]))
	if q == L {
		goto h
	}
	r = q + 16
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N & -9
h:
	*(*int32)(unsafe.Add(a, _consts[126])) = l0
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	s = O | 8
g:
	*(*int32)(unsafe.Add(a, uint32(o))) = s | 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if P == 0 {
		goto i
	}
	Fn4010(m, l0)
	a = m.M
i:
	return
j:
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	T = Fn12625(m, S)
	a = m.M
	Fn4723(m, T, 1, 16893471, 16953216, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = *(*int32)(unsafe.Add(a, _consts[125]))
	R = Fn12625(m, Q)
	a = m.M
	Fn4723(m, R, 1, 16893471, 16953366, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	x = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if x != 0 {
		goto l
	}
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(y)
l:
	e = 20244208
	z = Fn12477(m, e)
	a = m.M
	A = Fn12478(m, e, 20130272)
	a = m.M
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = e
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	E = Fn12494(m, b+3968, D)
	a = m.M
	if E != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[122]))
	G = Fn12494(m, b+4040, F)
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
	Fn4734(m, 16899731, 16914460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn4734(m, 16899731, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, y, b, f, l, n, j, z, A, g, o, B, C, p, D, q int32
	var E, r, s, F, G, H, I, k, t, c, u, J, v, h, w, x int32
	var i, K int32
	var d, L int64
	e = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l1 == e {
		goto b
	}
	if l2 != 2 {
		goto b
	}
	if l3 == 0 {
		j = l1
		goto d
	}
b:
	f = 0
	l = 2
	n = Fn4244(m, l1, l2, f, l3, 20236896, l, l, f, f, b+48)
	a = m.M
	if n == f {
		i = e
		goto a
	}
	j = n
d:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = m.G0
	g = A - 16
	m.G0 = g
	o = Fn1653(m, z, g+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, C, 16900847)
	a = m.M
e:
	m.G0 = g + 16
	if o != -1 {
		goto f
	}
	p = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if q == p {
		r = p
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = E
g:
	if r != 0 {
		i = e
		goto a
	}
f:
	s = 0
	F = *(*int32)(unsafe.Add(a, uint32(j+4)))
	G = Fn516(m, F, b, s)
	a = m.M
	if G != 0 {
		i = s
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = Fn4707(m, base.I64_extend_i32_s(o), 0, H, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	k = b + 56
	t = 8
	if k != 0 {
	}
	c = Fn2372(m, 25)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < u {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = u + 1
i:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+24))) = uint8(J)
	h = c
j:
	if k == 0 {
		w = h
		goto c
	}
	base.MemoryCopy(m, h+16, k, t)
	x = h
k:
	i = x
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K == 0 {
		goto l
	}
	Fn515(m, b)
	a = m.M
l:
	m.G0 = b + 64
	return i
c:
	x = w
	goto k
h:
	v = Fn4137(m)
	a = m.M
	if v != 0 {
		h = v
		goto j
	}
	w = 0
	goto c
}
func Fn4446(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, c, i, j, k, d, l, n, o, e, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 4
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
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	k = l0 + 8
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
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	o = l0 + 12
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return
}
func Fn4468(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b int32
	var c, f, g, h int64
	d = 0
	base.MemoryFill(m, l0+24, d, int32(268))
	c = -1
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = c
	e = -1
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e
	f = 8589934591
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = f
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+292))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = e
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0+184))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+204))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0+132))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = b
	h = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+140))) = g
	*(*int64)(unsafe.Add(a, uint32(l0+156))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+212))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = b
	return
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, k, l, f, g, n, o, p, q, h, r, s, d, t, u int32
	var v, e, i, w, j int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1+l2<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b)
	c = b & 255
	if !(232 < uint32(c)) {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))))
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		return
	}
	switch b&255 + -253 {
	case 0:
		goto a
	case 1:
		goto b
	default:
		d = c
	}
c:
	if d != 237 {
		e = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	u = *(*int32)(unsafe.Add(a, uint32(t+76)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+l2))))
	e = v
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))))
	if i != 0 {
		j = i
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))))
	j = w
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	return
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	h = *(*int32)(unsafe.Add(a, uint32(q+68)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h+l2*r+1))))
	d = s
	goto c
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	f = 8
	g = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>(uint(f)%32))<<2+f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	return
}
func Fn4528(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = Fn4103(m, j, 17038325, b)
	a = m.M
	c = i
a:
	m.G0 = b + 32
	return c
b:
	if !(uint32(l1) < 524288) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		o = Fn4103(m, n, 16785816, b+16)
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
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4103(m, p, 16783243, e)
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
	r = Fn4511(m, l0, f)
	a = m.M
	if r != 0 {
		goto f
	}
	g = 20198636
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
func Fn4529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, f, j, L, N, O, g, P, Q, R, d, k, S, l, T, n int32
	var o, U, V, W, X, Y, Z, aa, p, q, ab, h, ac, ad, ae, af int32
	var ag, ah, b, c, ai, r, aj, s, ak, t, al, u, am, v, an, w int32
	var ao, x, ap, y, aq, z, ar, A, as, B, at, C, au, D, av, E int32
	var aw, F, ax, e, G, ay, H, az, I, J, aA, i int32
	_, _, _, _ = Y, aa, af, ah
	K = m.G0
	f = K - 16
	m.G0 = f
	if l2 == 2 {
		goto d
	}
	j = 2
	L = Fn4245(m, 16804996, l2, j, j)
	a = m.M
	if L != 0 {
		goto d
	}
	i = 0
a:
	m.G0 = f + 16
	return i
d:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = m.G0
	g = O - 16
	m.G0 = g
	P = Fn1653(m, N, g+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q == 0 {
		d = P
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, R, 16791302)
	a = m.M
	d = -1
f:
	m.G0 = g + 16
	if d != -1 {
		goto g
	}
	k = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if l == k {
		n = k
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = T
h:
	if n == 0 {
		goto i
	}
	i = 0
	goto a
e:
	aA = Fn1648(m, J)
	a = m.M
	i = aA
	goto a
b:
	G = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	H = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if H == G {
		I = G
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = az
j:
	if I == 0 {
		goto k
	}
	i = 0
	goto a
g:
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	ab = m.G0
	h = ab - 16
	m.G0 = h
	ac = *(*int32)(unsafe.Add(a, uint32(q+p)))
	if ac == 20157512 {
		goto l
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn4103(m, ae, 16801168, ad)
	a = m.M
	e = -1
c:
	m.G0 = h + 16
	if e != -1 {
		J = e
		goto e
	}
	goto b
i:
	o = 4
	U = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	V = *(*int32)(unsafe.Add(a, uint32(U+o)))
	if V != 20157512 {
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[2]))
		Y = Fn4103(m, X, 16801168, W)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Fn4103(m, Z, 17038325, f)
	a = m.M
	goto b
l:
	if !(uint32(d) < 6) {
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		ag = *(*int32)(unsafe.Add(a, _consts[1]))
		ah = Fn4103(m, ag, 17038325, h)
		a = m.M
		e = -1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(q+112)))
	if b == 0 {
		e = 0
		goto c
	}
	c = int32(1) << (uint(d) % 32)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&ai != 0 {
		goto m
	}
	r = 0
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&aj != 0 {
		goto o
	}
	s = 0
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&ak != 0 {
		goto q
	}
	t = 0
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&al != 0 {
		goto s
	}
	u = 0
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&am != 0 {
		goto u
	}
	v = 0
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&an != 0 {
		goto w
	}
	w = 0
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&ao != 0 {
		goto y
	}
	x = 0
z:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&ap != 0 {
		goto A
	}
	y = 0
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&aq != 0 {
		goto C
	}
	z = 0
D:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&ar != 0 {
		goto E
	}
	A = 0
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&as != 0 {
		goto G
	}
	B = 0
H:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&at != 0 {
		goto I
	}
	C = 0
J:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&au != 0 {
		goto K
	}
	D = 0
L:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&av != 0 {
		goto M
	}
	E = 0
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&aw != 0 {
		goto O
	}
	F = 0
P:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = r | (s | (t | (u | (v | (w | (x | (y | (z | (A | (B | (C | (D | (E | (F | int32(uint32(ax)>>(uint(d)%32))&1))))))))))))))
	goto c
m:
	r = 32768
	goto n
o:
	s = 16384
	goto p
q:
	t = 8192
	goto r
s:
	u = 4096
	goto t
u:
	v = 2048
	goto v
w:
	w = 1024
	goto x
y:
	x = 512
	goto z
A:
	y = 256
	goto B
C:
	z = 128
	goto D
E:
	A = 64
	goto F
G:
	B = 32
	goto H
I:
	C = 16
	goto J
K:
	D = 8
	goto L
M:
	E = 4
	goto N
O:
	F = 2
	goto P
k:
	J = -1
	goto e
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, f, g, w, x, y, d, z, A, B, h, i, C, j, c, k int32
	var D, E, l, F, n, o, p, b, G, H, I, q, r, J, K, L int32
	var N, s, t, u, e int32
	v = 0
	f = 20198636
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
	z = Fn1653(m, x, d+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		h = z
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, B, 16791302)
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
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, H, 17009428)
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
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, b, K, 20198636)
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
	Fn2144(m, b)
	a = m.M
d:
	if N != 0 {
		goto j
	}
	u = 20198636
k:
	e = u
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if o != 0 {
		b = o
		goto b
	}
	p = Fn4187(m, c)
	a = m.M
	if p != 0 {
		b = p
		goto b
	}
	Fn4127(m)
	a = m.M
	b = 0
	goto b
j:
	u = 0
	goto k
}
func Fn4621(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, s, b, t, j, u, k, v, w, x, e, l, y, z, n, f int32
	var A, B, C, D, d, E, o, g, F, G, p, h, H, q, I, r int32
	var J, K, c int32
	_ = x
	i = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if j == i {
		k = i
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = u
d:
	if k == 0 {
		goto e
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	x = Fn12646(m, 17053893, 41, 1, w)
	a = m.M
	c = v
a:
	m.G0 = b + 16
	return c
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l - e
	y = 0
	z = m.G0
	n = 16
	f = z - n
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	B = Fn5018(m, A, 16846559, 17051485, b)
	a = m.M
	m.G0 = f + n
	if !(0 <= B) {
		c = y
		goto a
	}
b:
	p = Fn4623(m, l0)
	a = m.M
	if p != 0 {
		c = p
		goto a
	}
	h = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	q = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if q == h {
		r = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = I
f:
	if r != 0 {
		c = h
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, K, 16799496)
	a = m.M
	c = J
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if D == 0 {
		goto b
	}
g:
	d = 0
	E = m.G0
	o = 16
	g = E - o
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	G = Fn5018(m, F, 16955022, d, d)
	a = m.M
	m.G0 = g + o
	if G < 0 {
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn4635(m *base.Module, l0 int32) float64 {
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
	p = Fn4618(m, d, l0)
	a = m.M
	if p != 0 {
		goto g
	}
	g = float64(-1)
a:
	m.G0 = b + 256
	return g
h:
	n = Fn4618(m, 1, l0)
	a = m.M
	if n != 0 {
		o = n
		goto e
	}
	g = float64(-1)
	goto a
b:
	z = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4116(m, z, 16949864)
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
	y = Fn12623(m, f)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = q
	J = Fn5202(m, b, c+44)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if C != b {
		k = J
		goto l
	}
	K = Fn5194(m, b, c+44)
	a = m.M
	k = K
l:
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if r != 48 {
		goto m
	}
	D = Fn4137(m)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn4103(m, F, 17045176, c)
	a = m.M
	s = float64(-1)
	goto o
q:
	if j == b {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
		H = *(*int32)(unsafe.Add(a, _consts[1]))
		I = Fn4103(m, H, 17045176, c+16)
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
func Fn4876(m *base.Module, l0 int64, l1 int32) int64 {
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
func Fn5164(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	q = Fn12481(m, p)
	a = m.M
	if q != 0 {
		goto a
	}
	r = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if e != 0 {
		goto d
	}
	g = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(g)
	if e == 0 {
		goto f
	}
	s = Fn4595(m, 20248784, -1, 0)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	if t == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	if h == 0 {
		goto b
	}
	f = Fn4335(m, h, l1)
	a = m.M
	if f == 0 {
		goto b
	}
	u = 5748
	v = *(*int32)(unsafe.Add(a, _consts[135]))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[135])) = v - w
	x = *(*int32)(unsafe.Add(a, _consts[136]))
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[y].(func(*base.Module, int32, int32))(m, x, f)
	a = m.M
b:
	z = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	A = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	i = d
h:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(i)
	if d == 1 {
		goto a
	}
	j = 20248784
	k = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if k&1 == 0 {
		goto c
	}
	c = k
i:
	if c&2 == 0 {
		goto j
	}
	Fn4674(m, j, 1904, j)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	B = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	l = b
m:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(l)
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
func Fn5187(m *base.Module) int32 {
	a := m.M
	var s, b, t, f, g, u, v, h, i, w, x, j, k, y, z, l int32
	var n, A, B, C, D, E, e, F, o, p, q, d, c, G, r, H int32
	_, _, _, _, _, _ = t, u, D, E, F, G
	s = m.G0
	b = s - 16
	m.G0 = b
	t = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if f != 0 {
		goto c
	}
	g = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(g)
	if f == 0 {
		goto e
	}
	u = Fn4595(m, 20248784, -1, 0)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	if v == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[138]))
	i = 4
	w = *(*int32)(unsafe.Add(a, uint32(h+i)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(j+k)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, _consts[134]))
	n = 4
	A = *(*int32)(unsafe.Add(a, uint32(l+n)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w<<2 + x<<(uint(i)%32) + 40 + (y<<2 + z<<(uint(k)%32) + 40) + (A<<2 + B<<(uint(n)%32) + 40)
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	D = Fn4338(m, C, 2032, b+12)
	a = m.M
g:
	E = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	F = base.B2i32(e == 1)
	if e == 1 {
		goto h
	}
	o = e
i:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(o)
	if e == 1 {
		goto a
	}
	p = 20248784
	q = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if q&1 == 0 {
		goto b
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn4674(m, p, 1904, p)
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
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
k:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	G = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	r = c
n:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(r)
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
func Fn5289(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, u, v, b, c, h, i, j, d, k, l, n, e, o, p int32
	var q, f, r, s int32
	_ = u
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto e
	}
	t = Fn2627(m, g, 20198044)
	a = m.M
	if t != 0 {
		goto e
	}
	u = Fn4136(m)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
	a = m.M
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = v
	goto f
}
func Fn5316(m *base.Module, l0 int32) {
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
		x = *(*int32)(unsafe.Add(a, _consts[10]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+88))))
	if A != 1 {
	} else {
		B = Fn8097(m, l0+8)
		a = m.M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	Fn2365(m, C)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn4244(m, l1, l2, e, l3, 20432856, n, n, e, e, i+8)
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
	q = Fn2163(m, A)
	a = m.M
	if q < p {
		g = p
		goto b
	}
	d = o
	l = q
d:
	h = 16864188
	B = m.G0
	b = B - 64
	m.G0 = b
	if d != 0 {
		goto f
	}
	C = Fn4784(m)
	a = m.M
	f = C
g:
	D = Fn4770(m, f)
	a = m.M
	if D == 0 {
		goto h
	}
	if l == 0 {
		c = f
		goto a
	}
	E = Fn4771(m, f)
	a = m.M
	if E == 5 {
		c = f
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	F = Fn4103(m, t, 16865946, b)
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
	g = 20150616
	goto b
f:
	r = Fn4786(m, d)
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
	I = Fn4103(m, t, 16981939, b+16)
	a = m.M
	c = s
	goto a
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
		G = Fn4103(m, v, 17023206, b+32)
		a = m.M
		c = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	H = Fn4103(m, v, 17023248, b+48)
	a = m.M
	c = u
	goto a
k:
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	if c != K {
		goto l
	}
	w = 20150616
m:
	g = w
	goto b
l:
	w = 20150632
	goto m
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		l = Fn3073(m, l2, d, d)
		a = m.M
		if l == 2 {
			p = Fn3073(m, l2, b+44, 1)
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
				o = Fn4103(m, e, 16866710, b+16)
				a = m.M
				c = -1
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
				n = Fn4103(m, e, 16941628, b+32)
				a = m.M
				c = -1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l2
		j = *(*int32)(unsafe.Add(a, _consts[2]))
		k = Fn4103(m, j, 16974783, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 48
	return c
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, j, d, B, C, D, k, E, e, g, l, n, o, p, F int32
	var G, q, r, H, I, s, h, i, J, c, K, t, f, L, N, b int32
	var u, v, w, x, O, P, y int32
	_, _ = z, D
	if !(-1 < l1) {
		z = 0
		A = m.G0
		j = 16
		d = A - j
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16961284
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 807
		B = *(*int32)(unsafe.Add(a, _consts[5]))
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		D = Fn4108(m, B, C, 16879944, d)
		a = m.M
		m.G0 = d + j
		return 0
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	E = base.I32_div_s(int32(2147483647), k)
	if E < l1 {
		goto a
	}
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	l = 1
	n = int32(uint32(g)>>14)&l + base.B2i32(g&24 != e)
	o = 3
	p = n << (uint(o) % 32)
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = (F + G*l + o) & -4
	if g&4 == e {
		h = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	H = *(*int32)(unsafe.Add(a, uint32(r+16)))
	I = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = H + I
	h = q + s<<2 + (s+3)&-4 + 4
d:
	i = Fn2372(m, h+p)
	a = m.M
	if i != 0 {
		goto e
	}
	J = Fn4137(m)
	a = m.M
	b = J
f:
	if b == 0 {
		y = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	return b
b:
	return y
a:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = Fn1132(m, O)
	a = m.M
	y = P
	goto b
e:
	if n == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
i:
	c = i + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if K&64 == 0 {
		goto j
	}
	Fn4218(m, c)
	a = m.M
j:
	t = h + -8
	if t == 0 {
		goto k
	}
	base.MemoryFill(m, c+8, int32(0), t)
k:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if L != 0 {
		goto l
	}
	if 1073741823 < f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
m:
	Fn2197(m, c)
	a = m.M
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if N&4 == 0 {
		goto o
	}
	Fn1893(m, c, l0)
	a = m.M
o:
	b = c
	goto f
l:
	if 1073741823 < f {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
p:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	goto n
g:
	u = k * l1
	if -1 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
q:
	v = Fn2362(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	if v != 0 {
		goto h
	}
	goto c
	goto c
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		H = Fn5438(m, l1, l2)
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
	Fn4116(m, J, 16944742)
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
	j = base.B2i32(l0 == 20217688)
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
	O = Fn1132(m, N)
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
	R = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn4116(m, R, 16811542)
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
		Fn2365(m, V)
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
	D = Fn2364(m, Y, C)
	a = m.M
	if D != 0 {
		goto t
	}
g:
	Z = Fn4137(m)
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
func Fn5463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, s, R, f, S, h, T, t, u, i, v, w, U, j int32
	var V, x, W, X, Y, Z, k, aa, ab, y, l, g, n, z, c, A int32
	var B, ac, o, b, C, D, E, F, ad, G, d, ae, H, I, J, af int32
	var ag, K, L, N, O, p, P, ah, Q, ai int32
	_ = Z
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = 20434968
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
	Z = Fn4103(m, Y, 16923199, f)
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
	Fn4147(m, 16961284, 807)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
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
	b = Fn2624(m, ab, o)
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
	ad = Fn4137(m)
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
	Fn2144(m, b)
	a = m.M
	goto a
s:
	D = Fn2362(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto r
	}
	goto h
	goto h
}
func Fn5465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, s, R, f, S, h, T, t, u, i, v, w, U, j int32
	var V, x, W, X, Y, Z, k, aa, ab, y, l, g, n, z, c, A int32
	var B, ac, o, b, C, D, E, F, ad, G, d, ae, H, I, J, af int32
	var ag, K, L, N, O, p, P, ah, Q, ai int32
	_ = Z
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = 20434968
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
	Z = Fn4103(m, Y, 16923199, f)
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
	Fn4147(m, 16961284, 807)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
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
	b = Fn2624(m, ab, o)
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
	ad = Fn4137(m)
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
	Fn2144(m, b)
	a = m.M
	goto a
s:
	D = Fn2362(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = D
	if D != 0 {
		goto r
	}
	goto h
	goto h
}
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn4116(m, O, 16788324)
		a = m.M
		return N
	}
	l = 20198636
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&2 != 0 {
		goto n
	}
	Fn4147(m, 16960581, 333)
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
	U = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn4116(m, U, 16811542)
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
	al = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn4116(m, al, 16811542)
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
		Fn2365(m, Y)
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
	u = Fn2364(m, ab, t)
	a = m.M
	if u != 0 {
		goto u
	}
h:
	ac = Fn4137(m)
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
	aw = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, aw, 16881473)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ax < 1 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == ay {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, _consts[142]))
	Fn4116(m, az, 16811542)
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
		Fn2365(m, ap)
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
	C = Fn2364(m, as, B)
	a = m.M
	if C != 0 {
		goto y
	}
k:
	at = Fn4137(m)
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
		Fn2365(m, aD)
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
	J = Fn2364(m, aG, I)
	a = m.M
	if J != 0 {
		goto B
	}
m:
	aH = Fn4137(m)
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
func Fn5525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, c, e, i, j, k, l, n, o, p, q, r, g, v int32
	var s, w, t, u, f int32
	d = 0
	b = Fn571(m, l1)
	a = m.M
	if b == d {
		f = d
		goto a
	}
	h = Fn572(m, b)
	a = m.M
	if h == 0 {
		goto b
	}
	c = h
f:
	e = Fn5523(m, l0, c)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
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
	u = 20198636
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
	Fn2144(m, e)
	a = m.M
e:
	p = Fn572(m, b)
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
func Fn5539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn4245(m, 16899383, l2, u, u)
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
	if b != 20198636 {
		goto i
	}
	v = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16899383
	ai = Fn4103(m, af, 16847981, e)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16961312
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 136
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = Fn4108(m, al, am, 16879944, h)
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
	Y = 16929531
	Z = 20162580
p:
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn4116(m, ax, Y)
	a = m.M
q:
	t = -1
a:
	if t != 0 {
		goto r
	}
	aa = 20198636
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
	D = Fn2364(m, aq, n<<2)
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
	ar = Fn4137(m)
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
	Fn2144(m, d)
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
	Q = Fn2162(m, f, g, 0)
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
	Fn2144(m, g)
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
	Fn2144(m, f)
	a = m.M
f:
	if Q < 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I == av {
		goto F
	}
	Y = 16881473
	Z = 20162324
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
func Fn5544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, v, w, i, b, k, j, x, y, z, d, l, n, o, A int32
	var e, p, q, r, g, h, B, s, t, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[29]))
		Fn4116(m, v, 16929531)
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
	Fn4147(m, 16960581, 1095)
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
	Fn2144(m, b)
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
	d = Fn1569(m, l0, 0, z)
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
	A = Fn1574(m, l0, i, c, 0)
	a = m.M
	e = A
	goto b
i:
	l = Fn1574(m, l0, i, c, d)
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
	Fn2144(m, d)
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
	Fn2144(m, g)
	a = m.M
	f = h
	goto a
}
func Fn5545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4245(m, 16936807, l2, q, q)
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
	if b != 20198636 {
		goto g
	}
	r = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(c))) = 16936807
	Y = Fn4103(m, V, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z != 0 {
		goto i
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, ab, 16929531)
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
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, ad, 16929531)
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
	Fn2144(m, h)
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
	E = Fn2162(m, e, d, 0)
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
	Fn2144(m, e)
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
	Fn2144(m, d)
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
	aj = Fn5540(m, b, f, N)
	a = m.M
	O = aj
q:
	p = O
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, ak, 16881473)
	a = m.M
	p = -1
	goto a
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn4245(m, 16785450, l2, u, u)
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
	if b != 20198636 {
		goto i
	}
	v = 16920033
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(e))) = 16785450
	ai = Fn4103(m, af, 16847981, e)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16961312
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 518
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	an = Fn4108(m, al, am, 16879944, h)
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
	Y = 16929531
	Z = 20162580
p:
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn4116(m, ax, Y)
	a = m.M
q:
	t = -1
a:
	if t != 0 {
		goto r
	}
	aa = 20198636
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
	D = Fn2364(m, aq, n<<2)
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
	ar = Fn4137(m)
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
	Fn2144(m, d)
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
	Q = Fn2162(m, g, f, 0)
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
	Fn2144(m, g)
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
	Fn2144(m, f)
	a = m.M
f:
	if Q < 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if I == av {
		goto F
	}
	Y = 16881473
	Z = 20162324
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
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4245(m, 16785463, l2, q, q)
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
	if b != 20198636 {
		goto g
	}
	r = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(c))) = 16785463
	Y = Fn4103(m, V, 16847981, c)
	a = m.M
	m.G0 = c + 16
	return 0
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Z != 0 {
		goto i
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, ab, 16929531)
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
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn4116(m, ad, 16929531)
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
	Fn2144(m, h)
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
	E = Fn2162(m, e, d, 0)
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
	Fn2144(m, e)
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
	Fn2144(m, d)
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
	aj = Fn5549(m, b, f, N)
	a = m.M
	O = aj
q:
	p = O
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, ak, 16881473)
	a = m.M
	p = -1
	goto a
}
func Fn5585(m *base.Module, l0 int32, l1 int32) int32 {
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
	aT = Fn2996(m, l0, 1, k)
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
	bc = Fn2996(m, l0, 1, l)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aQ, 16918817)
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
	b = Fn5562(m, i, aJ, e, j)
	a = m.M
	if b == 0 {
		d = p
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 20225472 {
		goto Y
	}
	bg = Fn3003(m, l0, b)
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
	Fn2144(m, b)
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
	Fn3044(m, a8, aB, l1, aC, c)
	a = m.M
	aD = l0 + 20
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a9 + c
	aE = aC
	goto o
n:
	aA = -1
	a6 = Fn2996(m, l0, c, G)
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
	if aK == 20189268 {
		bh = Fn1684(m, l0, b, 10, 0)
		a = m.M
		h = bh
		goto c
	}
	n = Fn2152(m, b)
	a = m.M
	if n == 0 {
		h = -1
		goto c
	}
	bi = Fn3003(m, l0, n)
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
	Fn2144(m, n)
	a = m.M
q:
	h = bi
	goto c
}
func Fn5586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, h, u, i, v, b, j, w, x, y, z, k, g, l, n int32
	var A, B, e, C, o, p, d, q, r, s, c int32
	_ = z
	t = m.G0
	f = t - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if h == 0 {
		goto e
	}
	u = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = u
a:
	m.G0 = f + 16
	return c
e:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = Fn862(m, v, l2)
	a = m.M
	if b == 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if w&16 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4103(m, y, 16847876, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = i
		goto a
	}
	g = -1
	l = k + g
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		s = g
		goto c
	}
	c = g
	goto a
c:
	Fn2144(m, b)
	a = m.M
	c = s
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n != 20225472 {
		goto g
	}
	A = Fn3003(m, l1, b)
	a = m.M
	d = A
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = d
		goto a
	}
	s = d
	goto c
g:
	if n == 20189268 {
		B = Fn1684(m, l1, b, 10, 0)
		a = m.M
		d = B
		goto b
	}
	e = Fn2152(m, b)
	a = m.M
	if e == 0 {
		d = -1
		goto b
	}
	C = Fn3003(m, l1, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	d = C
	goto b
}
func Fn5798(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn516(m, l1, b+16, d)
	a = m.M
	if v != 0 {
		g = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 20442512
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
	E = Fn4103(m, D, 16923199, f)
	a = m.M
	k = C
c:
	m.G0 = f + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F != 0 {
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, H, 16947183)
	a = m.M
	g = G
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O == 0 {
		goto h
	}
	Fn515(m, b+16)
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
		K = Fn4103(m, J, 16841453, b)
		a = m.M
		g = d
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = Fn5782(m, l0, L, s)
	a = m.M
	g = N
	goto a
}
func Fn5817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4116(m, s, 16870139)
	a = m.M
b:
	l = -1
h:
	m.G0 = c + 16
	return l
a:
	h = 0
	i = Fn1664(m, b, l1, 8, 1, h, h)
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
	Fn2144(m, b)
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
	v = Fn4103(m, t, 16786916, c)
	a = m.M
	goto b
g:
	g = Fn507(m, l2)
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
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4116(m, s, 16870139)
	a = m.M
b:
	l = -1
h:
	m.G0 = c + 16
	return l
a:
	d = 0
	i = Fn1664(m, b, l1, 8, d, d, d)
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
	Fn2144(m, b)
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
	v = Fn4103(m, t, 16786916, c)
	a = m.M
	goto b
g:
	h = Fn507(m, l2)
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
func Fn5913(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3052(m, 16925335)
	a = m.M
	if e == n {
		c = n
		goto b
	}
	i = Fn3052(m, 16863490)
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
	Fn2144(m, J)
	a = m.M
	f = I
	goto a
h:
	k = Fn2166(m, l0, 16925293)
	a = m.M
	if k != 0 {
		goto k
	}
	f = 0
	goto a
j:
	C = 0
	L = Fn4103(m, c, 17010934, C)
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
	Fn2144(m, e)
	a = m.M
	c = B
	goto b
i:
	j = Fn4396(m, e)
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
	Fn2144(m, i)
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
	p = Fn2167(m, j, i)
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
	Fn2144(m, j)
	a = m.M
	g = p
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(s == 1)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	F = 17038053
	r = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = Fn4648(m, F, r)
	a = m.M
	if l < r {
		h = r
		goto d
	}
	if l != 0 {
		goto m
	}
	h = 20198636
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
		Q = Fn4649(m, b+8, b+4)
		a = m.M
		h = Q
		goto d
	}
	R = Fn4650(m, b+8, b+4, 0, l)
	a = m.M
	h = R
	goto d
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, B, g, C, l, D, n, E, o, p, h, F, q, G, r, H int32
	var s, t, I, u, J, v, K, e, i, L, N, f, O, w, d, x int32
	var P, y, b, Q, z, c, A, j float64
	if l2 == 2 {
		goto f
	}
	k = 2
	B = Fn4245(m, 16785395, l2, k, k)
	a = m.M
	if B == 0 {
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C != 20182860 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(g+8)))
	b = P
a:
	p = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	F = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if F != 20182860 {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(h+8)))
	c = Q
b:
	if base.F64_ne(b, b) != 0 {
		A = c
		goto c
	}
	if base.F64_eq(c, c) != 0 {
		goto i
	}
	j = b
j:
	if base.F64_ne(j, float64(-1)) != 0 {
		goto d
	}
	t = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if u == t {
		v = t
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = J
k:
	if v == 0 {
		goto d
	}
	return 0
g:
	y = Fn1341(m, g)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		b = y
		goto a
	}
	l = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if n == l {
		o = l
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = E
l:
	if o == 0 {
		b = float64(-1)
		goto a
	}
	return 0
h:
	z = Fn1341(m, h)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		c = z
		goto b
	}
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == q {
		s = q
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
m:
	if s == 0 {
		c = float64(-1)
		goto b
	}
	return 0
d:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	if i == K {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = N + -1
	d = i
e:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = j
	x = d
o:
	return x
c:
	j = A
	goto j
i:
	A = base.F64_max(b, c)
	goto c
n:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4137(m)
		a = m.M
		x = O
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < w {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = w + 1
	d = f
	goto e
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, B, g, C, l, D, n, E, o, p, h, F, q, G, r, H int32
	var s, t, I, u, J, v, K, e, i, L, N, f, O, w, d, x int32
	var P, y, b, Q, z, c, A, j float64
	if l2 == 2 {
		goto f
	}
	k = 2
	B = Fn4245(m, 16888509, l2, k, k)
	a = m.M
	if B == 0 {
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if C != 20182860 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(g+8)))
	b = P
a:
	p = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	F = *(*int32)(unsafe.Add(a, uint32(h+p)))
	if F != 20182860 {
		goto h
	}
	Q = *(*float64)(unsafe.Add(a, uint32(h+8)))
	c = Q
b:
	if base.F64_ne(b, b) != 0 {
		A = c
		goto c
	}
	if base.F64_eq(c, c) != 0 {
		goto i
	}
	j = b
j:
	if base.F64_ne(j, float64(-1)) != 0 {
		goto d
	}
	t = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	u = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if u == t {
		v = t
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = J
k:
	if v == 0 {
		goto d
	}
	return 0
g:
	y = Fn1341(m, g)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		b = y
		goto a
	}
	l = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if n == l {
		o = l
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = E
l:
	if o == 0 {
		b = float64(-1)
		goto a
	}
	return 0
h:
	z = Fn1341(m, h)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		c = z
		goto b
	}
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == q {
		s = q
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
m:
	if s == 0 {
		c = float64(-1)
		goto b
	}
	return 0
d:
	K = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	if i == K {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = N + -1
	d = i
e:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = j
	x = d
o:
	return x
c:
	j = A
	goto j
i:
	A = base.F64_min(b, c)
	goto c
n:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		O = Fn4137(m)
		a = m.M
		x = O
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20182860
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	if 1073741823 < w {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = w + 1
	d = f
	goto e
}
func Fn5954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, i, A, p, B, q, e, r, j, C, D, k, s, l int32
	var E, b, g, F, G, H, h, t int32
	var I, u, f, d, J, v, n, o float64
	var w, x int64
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 20182860 {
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
	s = 17030214
	l = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	g = Fn4648(m, s, l)
	a = m.M
	if g < l {
		h = l
		goto a
	}
	if g != 0 {
		goto h
	}
	h = 20198636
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
	u = Fn1341(m, l1)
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
	J = Fn12581(m, base.F64_mul(d, float64(1.8446744073709552e+19)), e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + -64
	n = J
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if g == 1 {
		G = Fn4649(m, b+8, b+4)
		a = m.M
		h = G
		goto a
	}
	H = Fn4650(m, b+8, b+4, 0, g)
	a = m.M
	h = H
	goto a
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, e, n, Q, R, S, s, T, U, V, t, f, o, u, v, g int32
	var b, w, h, p, W, X, Y, x, Z, aa, ab, y, i, q, z, A int32
	var j, c, B, C, r, ac, d, D, ad, E, F, G, ae, H, af, ag int32
	var ah, ai, aj, k, I, J, K, L, N, O, l int32
	_ = aj
	if uint32(l2+-1) < 2 {
		goto i
	}
	P = Fn4245(m, 16900173, l2, 1, 2)
	a = m.M
	if P == 0 {
		return 0
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 2608
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&1 == 0 {
		goto j
	}
	S = Fn5996(m, e, n)
	a = m.M
	b = S
d:
	if l2 != 1 {
		goto k
	}
	return b
j:
	s = Fn5927(m, e, n, 0, 16858132)
	a = m.M
	if s != 0 {
		g = s
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4122(m, T)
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
	V = Fn559(m, e)
	a = m.M
	if V == 0 {
		b = 0
		goto d
	}
	Fn4127(m)
	a = m.M
	t = 0
	f = Fn507(m, e)
	a = m.M
	if f == t {
		g = t
		goto a
	}
	o = Fn5996(m, f, n)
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
	Fn2144(m, f)
	a = m.M
	g = o
	goto a
k:
	if b == 0 {
		return b
	}
	w = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	p = 2608
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&1 == 0 {
		goto m
	}
	Y = Fn5996(m, h, p)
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
	Fn2144(m, O)
	a = m.M
	l = N
	goto c
n:
	ac = m.G0
	d = ac - 16
	m.G0 = d
	D = Fn524(m, b, c, 120)
	a = m.M
	if D != 20199428 {
		k = D
		goto p
	}
	ad = 0
	E = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, _consts[146])) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, 20199428)
	a = m.M
g:
	G = 4
	ae = *(*int32)(unsafe.Add(a, uint32(c+G)))
	H = 12
	af = *(*int32)(unsafe.Add(a, uint32(ae+H)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+G)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+H)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003707
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = Fn4103(m, ai, 17045799, d)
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
	Fn2144(m, b)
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
	x = Fn5927(m, h, p, 0, 16858132)
	a = m.M
	if x != 0 {
		j = x
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = Fn4122(m, Z)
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
	ab = Fn559(m, h)
	a = m.M
	if ab == 0 {
		c = 0
		goto e
	}
	Fn4127(m)
	a = m.M
	y = 0
	i = Fn507(m, h)
	a = m.M
	if i == y {
		j = y
		goto b
	}
	q = Fn5996(m, i, p)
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
	Fn2144(m, i)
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
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k == 20158236 {
		goto e
	}
	w = Fn2627(m, k, 20158236)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = q
	Fn6017(m, b+32, S, R)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(b)+40))
	u = float64(2.302585092994046)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_div(T, u)
	U = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_div(U, u)
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, B, 16862517)
	a = m.M
	h = A
b:
	m.G0 = b + 48
	return h
f:
	d = Fn974(m, l1)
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
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = O
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
j:
	x = Fn4117(m)
	a = m.M
	if x != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	Q = Fn1341(m, l1)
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	if j == D {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = F + -1
	e = j
d:
	Fn2197(m, e)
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
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, C, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		G = Fn4137(m)
		a = m.M
		t = G
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = s + 1
	e = g
	goto d
}
func Fn6089(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6260(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, u, ad, e, f, v, w, ae, x, y, z, A, B, C, D int32
	var af, E, h, b, i, ag, F, G, j, ah, H, I, k, ai, J, K int32
	var l, aj, L, N, n, ak, O, P, o, al, Q, R, p, am, S, T int32
	var U, q, an, V, W, r, ao, X, Y, s, ap, Z, aa, t, aq, ab int32
	var ac, c int32
	g = 0
	d = -1
	u = 16893973
	ad = Fn12692(m, u, 46)
	a = m.M
	e = Fn2094(m, u)
	a = m.M
	if e == g {
		h = g
		goto b
	}
	f = Fn3052(m, u)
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
	Fn2144(m, e)
	a = m.M
	b = 0
n:
	if b == 0 {
		c = d
		goto a
	}
	i = Fn3052(m, 17009703)
	a = m.M
	ag = Fn4654(m, b, 16966913, i)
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
	Fn2144(m, i)
	a = m.M
c:
	if ag < 0 {
		c = d
		goto a
	}
	j = Fn1648(m, 1)
	a = m.M
	ah = Fn4654(m, b, 16968460, j)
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
	Fn2144(m, j)
	a = m.M
d:
	if ah < 0 {
		c = d
		goto a
	}
	k = Fn1648(m, 2)
	a = m.M
	ai = Fn4654(m, b, 16968663, k)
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
	Fn2144(m, k)
	a = m.M
e:
	if ai < 0 {
		c = d
		goto a
	}
	l = Fn1648(m, 3)
	a = m.M
	aj = Fn4654(m, b, 16992156, l)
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
	Fn2144(m, l)
	a = m.M
f:
	if aj < 0 {
		c = d
		goto a
	}
	n = Fn1648(m, 4)
	a = m.M
	ak = Fn4654(m, b, 16990830, n)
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
	Fn2144(m, n)
	a = m.M
g:
	if ak < 0 {
		c = d
		goto a
	}
	o = Fn1648(m, 5)
	a = m.M
	al = Fn4654(m, b, 16991582, o)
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
	Fn2144(m, o)
	a = m.M
h:
	if al < 0 {
		c = d
		goto a
	}
	p = Fn1648(m, 6)
	a = m.M
	am = Fn4654(m, b, 16983976, p)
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
	Fn2144(m, p)
	a = m.M
i:
	if am < 0 {
		c = d
		goto a
	}
	U = 0
	q = Fn1648(m, U)
	a = m.M
	an = Fn4654(m, b, 16990578, q)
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
	Fn2144(m, q)
	a = m.M
j:
	if an < 0 {
		c = d
		goto a
	}
	r = Fn1648(m, 1)
	a = m.M
	ao = Fn4654(m, b, 16971516, r)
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
	Fn2144(m, r)
	a = m.M
k:
	if ao < 0 {
		c = d
		goto a
	}
	s = Fn1648(m, 2)
	a = m.M
	ap = Fn4654(m, b, 16984495, s)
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
	Fn2144(m, s)
	a = m.M
l:
	if ap < 0 {
		c = d
		goto a
	}
	t = Fn1648(m, 3)
	a = m.M
	aq = Fn4654(m, b, 16977315, t)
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
	Fn2144(m, t)
	a = m.M
m:
	c = aq >> 31
a:
	return c
b:
	b = h
	goto n
q:
	ae = Fn4348(m, f, e)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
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
	Fn2144(m, f)
	a = m.M
p:
	D = 0
	af = Fn4655(m, l0, ad+1, e)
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
func Fn6261(m *base.Module, l0 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if i == s {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = L + -1
	Fn2197(m, i)
	a = m.M
	e = i
j:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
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
	P = *(*int32)(unsafe.Add(a, _consts[150]))
	if P == 0 {
		goto d
	}
	j = 19567432
m:
	ab = *(*int64)(unsafe.Add(a, uint32(j+-4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	A = 16897745
	n = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	k = Fn4648(m, A, n)
	a = m.M
	if k < n {
		c = n
		goto b
	}
	if k != 0 {
		goto n
	}
	c = 20198636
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
	Fn2144(m, c)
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
	t = Fn4220(m, 20187664)
	a = m.M
	if t == 0 {
		goto q
	}
	e = t
	goto j
d:
	aa = Fn4654(m, l0, 16842927, b)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
	a = m.M
	g = q
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	if k == 1 {
		S = Fn4649(m, d+8, d+4)
		a = m.M
		c = S
		goto b
	}
	T = Fn4650(m, d+8, d+4, 0, k)
	a = m.M
	c = T
	goto b
f:
	Fn4147(m, 16960581, 569)
	a = m.M
	p = -1
	goto g
p:
	Y = Fn1566(m, b, c)
	a = m.M
	p = Y
	goto g
}
func Fn6348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, k, l, B, n, d, o, C, e, p, q, r int32
	var D, s, t, u, E, f, v, w, x, y, F, g, z, A int32
	h = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = i
		if b == i {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if c == 0 {
			} else {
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
			}
			l = b + 4
			B = *(*int32)(unsafe.Add(a, uint32(l)))
			if B < 1 {
			} else {
				n = 0
				d = n
				o = n
				for {
					C = *(*int32)(unsafe.Add(a, uint32(b+12)))
					e = *(*int32)(unsafe.Add(a, uint32(C+d)))
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							Fn2144(m, e)
							a = m.M
						}
					}
					r = o + 1
					D = *(*int32)(unsafe.Add(a, uint32(l)))
					if r < D {
						d = d + 4
						o = r
						continue
					}
					break
					break
				}
			}
			s = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if s == b+16 {
			} else {
				Fn2365(m, s)
				a = m.M
			}
			Fn2365(m, b)
			a = m.M
		}
	}
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < t {
	} else {
		*(*int32)(unsafe.Add(a, _consts[151])) = t + 1
	}
	u = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 20198636
	f = E & -2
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
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < x {
	} else {
		*(*int32)(unsafe.Add(a, _consts[151])) = x + 1
	}
	y = l0 + 16
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 20198636
	g = F & -2
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
	} else {
		A = z + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		if A != 0 {
		} else {
			Fn2144(m, g)
			a = m.M
		}
	}
	return 20198636
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, l, g, t, u, n, v, e, S, T, U, d, V, W, X, w int32
	var Y, o, Z, aa, p, i, x, y, z, A, q, B, ab, C, ac, D int32
	var c, ad, j, ae, E, F, af, ag, ah, ai, aj, G, ak, b, H, I int32
	var J, K, al, am, r, L, an, h, ao, N, O, s, k, P, Q, f int32
	_, _, _ = Y, ai, ao
	R = m.G0
	l = R - 16
	m.G0 = l
	if l2 == 0 {
		goto d
	}
	if l3 != 2 {
		goto d
	}
	if l4 == 0 {
		n = l2
		goto e
	}
d:
	g = 0
	t = 2
	u = Fn4244(m, l2, l3, g, l4, 20458740, t, t, g, g, l+8)
	a = m.M
	if u == g {
		f = g
		goto a
	}
	n = u
e:
	v = 4
	e = *(*int32)(unsafe.Add(a, uint32(n+v)))
	S = *(*int32)(unsafe.Add(a, uint32(e+v)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&32 != 0 {
		goto f
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 20198636 {
		goto g
	}
	w = 16920033
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16798665
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(d))) = 16794216
	Y = Fn4103(m, V, 16847981, d)
	a = m.M
	m.G0 = d + 16
	f = 0
a:
	m.G0 = l + 16
	return f
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if e == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&32 != 0 {
		goto j
	}
i:
	Fn4147(m, 16960634, 4552)
	a = m.M
	c = 0
k:
	if c != 0 {
		goto l
	}
	f = 0
	goto a
g:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	w = X
	goto h
l:
	ad = m.G0
	j = ad - 16
	m.G0 = j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if ae&2 != 0 {
		goto m
	}
	F = 16917258
n:
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = Fn4103(m, ah, F, j)
	a = m.M
	G = ag
o:
	m.G0 = j + 16
	ak = *(*int32)(unsafe.Add(a, uint32(G+52)))
	b = Fn4220(m, ak)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 20198636
	J = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = J + 1
r:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = K
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 20198636
	Fn4215(m, b)
	a = m.M
	if c == K {
		s = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 20190240 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		s = b
		goto c
	}
s:
	r = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	if r == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		h = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	an = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = an
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h+12))) = h + 16
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 17179869184
	k = b
v:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		f = k
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		f = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = k
	goto a
j:
	p = 0
	i = Fn1844(m, e, p)
	a = m.M
	if i == p {
		D = p
		goto w
	}
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	q = i + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	B = i + -4
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | ab&3
	C = x + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = q
	D = i
w:
	c = D
	goto k
x:
	aj = *(*int32)(unsafe.Add(a, uint32(E+12)))
	G = aj
	goto o
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if E != 0 {
		goto x
	}
	F = 16923433
	goto n
c:
	k = s
	goto v
b:
	s = 0
	goto c
t:
	ao = Fn4137(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
}
func Fn6396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, l, f, n, o, p, q, r, s, e int32
	var t, u, v, w, c int32
	_ = q
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
		if l&16 == 0 {
			e = 0
			t = Fn516(m, l1, b+4, e)
			a = m.M
			if t < e {
				c = e
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+4))
				v = *(*int32)(unsafe.Add(a, uint32(b)+12))
				w = Fn6397(m, d, l0, u, v)
				a = m.M
				Fn515(m, b+4)
				a = m.M
				c = w
			}
		} else {
			f = Fn3114(m, l1, b+4)
			a = m.M
			if f != 0 {
				n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				o = *(*int32)(unsafe.Add(a, uint32(d+72)))
				p = *(*int32)(unsafe.Add(a, uint32(o+84)))
				q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, n, 16999566)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+4))
				s = Fn6397(m, d, l0, f, r)
				a = m.M
				c = s
			} else {
				c = 0
			}
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, j, 16952407)
		a = m.M
		c = i
	}
	m.G0 = b + 48
	return c
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = Fn2996(m, l4, 1, b)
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
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	if t == 0 {
		return 1
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h+l))))
	n = K ^ 128
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))))
	if uint32(n) < uint32(u) {
		f = l
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[154]))))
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
	P = Fn2996(m, l4, 1, d)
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
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, g, h, q, b, E, F, r, G, H, c, i, I, J, j, s int32
	var k, t, l, n, u, K, v, d, L, N, w, O, P, e, o, Q int32
	var R, p, x, y, z, S, A, B, C, f int32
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
	G = Fn2996(m, l4, 1, b)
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
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = S + y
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
	k = b << 3
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	if t == 0 {
		return 1
	}
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h+l))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[156]))))
	if uint32(n) < uint32(u) {
		f = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))))
	if uint32(K) < uint32(n) {
		f = l
		goto a
	}
	v = 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(t+(n-u)<<(uint(v)%32)))))
	if d == 65534 {
		f = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(L) < uint32(d) {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < N-w {
		e = w
		goto d
	}
q:
	O = Fn2996(m, l4, 1, d)
	a = m.M
	if 0 <= O {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch Q + -1 {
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
	P = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = P
	goto d
u:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(d)
	p = e
	goto e
t:
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(d)
	R = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = R
	goto e
}
func Fn6604(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, u, v, b, c, h, i, j, d, k, l, n, e, o, p int32
	var q, f, r, s int32
	_ = u
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20198044 {
		goto e
	}
	t = Fn2627(m, g, 20198044)
	a = m.M
	if t != 0 {
		goto e
	}
	u = Fn4136(m)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	Fn2144(m, e)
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
	Fn2144(m, f)
	a = m.M
d:
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = v
	goto f
}
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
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
	cr = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, cr, 16924329)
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
	cv = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4116(m, cv, 16953598)
	a = m.M
	q = cu
	goto c
m:
	cs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ct = Fn4230(m, l1, l1+16, cs, 16877618, A+12, 0)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 5
	l = -1
b:
	if !(-1 < l) {
		av = 0
		c7 = *(*int32)(unsafe.Add(a, _consts[158]))
		c8 = Fn4139(m, c7, av, av)
		a = m.M
		q = av
		goto c
	}
	if l != 0 {
		goto s
	}
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4116(m, da, 16877631)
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
	p = Fn2372(m, 21)
	a = m.M
	if p == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20154224
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ci {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ci + 1
aG:
	Fn2197(m, p)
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
	de = *(*int32)(unsafe.Add(a, _consts[158]))
	Fn4116(m, de, 16783636)
	a = m.M
	q = dd
	goto c
l:
	cl = ck
	goto aI
aF:
	cj = Fn4137(m)
	a = m.M
	if cj != 0 {
		W = cj
		goto aH
	}
	ck = 0
	goto l
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn4244(m, l1, l2, d, l3, 20464500, r, r, d, d, h+12)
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
	B = 20198636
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
	if F == 20213584 {
		goto n
	}
	S = Fn2627(m, F, 20213584)
	a = m.M
	if S == 0 {
		goto o
	}
n:
	T = Fn2470(m, b, c)
	a = m.M
	q = T
f:
	if q < 0 {
		goto p
	}
	O = 20198636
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
	n = base.B2i32(e == 20217688)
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
	if G == 20214160 {
		goto u
	}
	U = Fn2627(m, G, 20214160)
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
	if W != 20214160 {
		goto c
	}
	X = Fn4225(m, b)
	a = m.M
	if X != 0 {
		goto c
	}
	Y = Fn4225(m, c)
	a = m.M
	if Y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ab = Fn2470(m, b, c)
	a = m.M
	q = ab
	goto f
g:
	Fn4147(m, 16960608, 3121)
	a = m.M
	q = -1
	goto f
p:
	O = 0
	goto q
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, f, b, o, p, q, c, g, r, s, d, h, i, t, u, v int32
	var j, w, I, x, k, l, y, z, n, A, B, C, D, E, J, K int32
	var F, G, e int32
	H = m.G0
	f = H - 16
	m.G0 = f
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		q = l1
		goto f
	}
c:
	b = 0
	o = 1
	p = Fn4244(m, l1, l2, b, l3, 20464644, o, o, b, b, f+12)
	a = m.M
	if p == b {
		e = b
		goto a
	}
	q = p
f:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	d = *(*int32)(unsafe.Add(a, uint32(s+r)))
	if g == d {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto h
	}
	i = g
i:
	if i != d {
		goto j
	}
	l = 1
d:
	if l == 0 {
		goto k
	}
g:
	y = 20198636
	z = c + 80
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if n == 0 {
		e = y
		goto a
	}
	A = c + 84
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(n+4))) = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	e = y
a:
	m.G0 = f + 16
	return e
k:
	D = *(*int32)(unsafe.Add(a, uint32(s+28)))
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if E == 20213584 {
		goto e
	}
	J = Fn2627(m, E, 20213584)
	a = m.M
	if J != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	F = -1
l:
	if F < 0 {
		goto m
	}
	G = 20198636
n:
	e = G
	goto a
b:
	l = k
	goto d
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if v < 1 {
		k = u
		goto b
	}
	j = h + 16
	w = v
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == d {
		goto p
	}
	x = w + -1
	if x == 0 {
		k = u
		goto b
	}
	j = j + 4
	w = x
	goto o
q:
	k = base.B2i32(d == 20217688)
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if t != 0 {
		i = t
		goto i
	}
	goto q
p:
	l = 1
	goto d
e:
	K = Fn2468(m, D, c)
	a = m.M
	F = K
	goto l
m:
	G = 0
	goto n
}
func Fn6680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn4244(m, l1, l2, c, l3, 20464872, h, h, c, c, b+8)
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
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	u = Fn4103(m, t, 16874056, b)
	a = m.M
	g = r
b:
	m.G0 = b + 16
	return g
e:
	l = j + 808
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if d != 20198636 {
		goto f
	}
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	if n != 0 {
		goto g
	}
	p = 20198636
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
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn4244(m, l2, l3, c, l4, 20466964, c, c, c, c, b+12)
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
	h = 20198636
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
	s = Fn859(m, r, b+20, 3, 0)
	a = m.M
	k = s
e:
	m.G0 = b + 32
	return k
c:
	i = 20198636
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
	g = 20198636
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
func Fn6779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l int64
	var i, c, f, n, o, j, g, k, p, q, e, r, s, t, u, v int32
	var b, h, w, x, y, z int32
	d = 0
	*(*int64)(unsafe.Add(a, _consts[159])) = d
	*(*int64)(unsafe.Add(a, _consts[160])) = d
	*(*int64)(unsafe.Add(a, _consts[161])) = d
	*(*int64)(unsafe.Add(a, _consts[162])) = d
	*(*int64)(unsafe.Add(a, _consts[163])) = d
	*(*int64)(unsafe.Add(a, _consts[164])) = d
	if l1 == 0 {
		goto b
	}
	i = 0
	c = Fn3052(m, 16868336)
	a = m.M
	if c == i {
		b = i
		goto a
	}
	f = Fn3052(m, 16927598)
	a = m.M
	if f != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = i
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	j = 0
	if o == j {
		v = j
		goto d
	}
	b = j
a:
	if b == 0 {
		goto e
	}
	h = Fn849(m, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if h == 0 {
		goto e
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
	Fn2144(m, h)
	a = m.M
b:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16868319
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795597
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
d:
	Fn2144(m, c)
	a = m.M
	b = v
	goto a
h:
	g = Fn4396(m, c)
	a = m.M
	if g != 0 {
		goto i
	}
	e = 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto g
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		b = e
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		b = e
		goto a
	}
	v = e
	goto d
i:
	k = Fn2167(m, g, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		e = k
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = k
		goto c
	}
	Fn2144(m, g)
	a = m.M
	e = k
	goto c
}
func Fn6813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, f, Q, R, q, d, l, S, r, s, g, t, u, h, v, w int32
	var x, b, y, T, U, z, A, c, i, V, B, C, D, E, F, W int32
	var n, o, G, X, j, H, I, k, J, K, p, L, N, O, Y, Z int32
	var aa, ab, e int32
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 20150792 {
		goto j
	}
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	d = Fn3052(m, 16860708)
	a = m.M
	if d != 0 {
		goto k
	}
	x = -1
l:
	if x != 0 {
		e = R
		goto a
	}
j:
	b = Fn507(m, l0)
	a = m.M
	if b != 0 {
		goto m
	}
	e = 0
a:
	m.G0 = f + 16
	return e
k:
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[165]))
	if q != 0 {
		goto n
	}
	r = S
o:
	s = 0
	g = Fn3416(m, d, r, 1, s, s)
	a = m.M
	if g != 0 {
		goto p
	}
	h = -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	x = h
	goto l
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = l
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		h = l
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = l
	goto b
n:
	r = q
	goto o
m:
	y = f + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if b != 0 {
		goto q
	}
	Fn4147(m, 16960771, 604)
	a = m.M
	p = -1
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O < 1 {
		goto r
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, Z, 16890969)
	a = m.M
	e = Y
	goto a
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+84)))
	z = U & 16777216
	if z != 0 {
		c = b
		goto i
	}
	A = Fn507(m, b)
	a = m.M
	if A != 0 {
		c = A
		goto i
	}
	p = -1
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(i) {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = V * (1 - i&3)
c:
	if z != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	p = k
	goto g
s:
	B = 3
	C = int32(uint32(i) >> (uint(B) % 32))
	D = i & B
	E = 1 - D
	F = C<<2 + c
	W = *(*int32)(unsafe.Add(a, uint32(F+8)))
	n = W
	o = F + 4
	G = C + -1
t:
	if 4 <= uint32(n) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	j = X | n<<30
	H = G + -1
	if 0 < H {
		n = j
		o = o + -4
		G = H
		goto t
	}
	if j < 0 {
		goto u
	}
	k = j * E
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = E
	k = -1
	goto c
u:
	if uint32(D) < 2 {
		goto e
	}
	I = -2147483648
	if j == I {
		k = I
		goto c
	}
	goto e
r:
	if !(-1 < O) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ab, 16891150)
		a = m.M
		e = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	e = 1
	goto a
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn5018(m, N, 16921643, 16897996, c)
	a = m.M
	m.G0 = l + t
	if O < 0 {
		p = K
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4764(m, n)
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
	R = Fn12432(m, f, e)
	a = m.M
	j = R
c:
	y = j
s:
	if n != 0 {
		goto t
	}
	Fn4734(m, 16956018, 17037819)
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
	v = Fn12405(m, f, k+8, 20539876, 20539880, 1)
	a = m.M
	if v == -1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, _consts[166]))
	Z = 20539868
	w = Fn12405(m, e, k+12, Z, 20539872, 1)
	a = m.M
	if w == -1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[167]))
	ab = Fn12391(m, v, Y, w, aa)
	a = m.M
	x = ab
u:
	m.G0 = k + 16
	y = x
	goto s
e:
	W = Fn12391(m, l2, f, l3, e)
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
	V = Fn12436(m, l2, f, e)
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
	T = Fn12437(m, f, l3, e)
	a = m.M
	j = T
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[75])) = 44
	x = -1
	goto u
x:
	if y != 0 {
		goto y
	}
	p = 20198636
	goto b
t:
	Fn4781(m, n)
	a = m.M
	goto x
y:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[158]))
	z = 52
	o = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	ae = m.G0
	b = ae - 64
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	if h == ac {
		goto z
	}
	if h != 27 {
		goto A
	}
	ag = Fn6923(m)
	a = m.M
	if ag != 0 {
		goto a
	}
A:
	ah = Fn5259(m, h)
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
	aj = Fn4647(m, 17037596, b+32)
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
	Fn2144(m, d)
	a = m.M
g:
	if g == 0 {
		goto a
	}
	i = Fn861(m, ad, g, 0)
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
	Fn2144(m, g)
	a = m.M
h:
	if i == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4107(m, af, am, i)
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
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = b + 64
	p = 0
	goto b
z:
	ai = Fn3052(m, 16864160)
	a = m.M
	d = ai
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	al = Fn4647(m, 17037604, b)
	a = m.M
	g = al
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ak = Fn4647(m, 17037609, b+16)
	a = m.M
	g = ak
	goto f
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	am = Fn4245(m, 16895866, l2, H, H)
	a = m.M
	if am == 0 {
		return 0
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = Fn1653(m, an, g+12)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aq == 0 {
		h = ap
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ar, 16791302)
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
	Fn4147(m, 16960771, 1591)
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
	aD = Fn1653(m, aB, j+12)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aE == 0 {
		w = aD
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aF, 16791302)
	a = m.M
	w = -1
n:
	m.G0 = j + 16
	if w == -1 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4764(m, x)
	a = m.M
	aG = m.G0
	k = aG - 16
	m.G0 = k
	y = Fn12357(m, h, s, w&255, k+8)
	a = m.M
	if y == 0 {
		goto p
	}
	if y == 76 {
		goto q
	}
	X = y
r:
	*(*int32)(unsafe.Add(a, _consts[75])) = X
	t = -1
s:
	m.G0 = k + 16
	if x != 0 {
		goto t
	}
	Fn4734(m, 16956018, 17037819)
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
	O = Fn507(m, i)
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
	Fn2144(m, c)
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
	ay = Fn1664(m, c, d+Q, Q, v, v, v)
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
	f = base.I32_wrap_i64(b)<<4 + 20252432
c:
	r = f
	goto a
g:
	B = 0
	aK = *(*int32)(unsafe.Add(a, _consts[158]))
	aL = Fn4139(m, aK, B, B)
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
	Fn4764(m, z)
	a = m.M
	aJ = m.G0
	l = aJ - 16
	m.G0 = l
	A = Fn12357(m, h, s, 255, l+8)
	a = m.M
	if A == 0 {
		goto B
	}
	if A == 76 {
		goto C
	}
	ab = A
D:
	*(*int32)(unsafe.Add(a, _consts[75])) = ab
	u = -1
E:
	m.G0 = l + 16
	if z != 0 {
		goto F
	}
	Fn4734(m, 16956018, 17037819)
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
	Fn4781(m, x)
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
	Fn4781(m, z)
	a = m.M
	goto H
y:
	if 2147483646 < uint64(b+1073741823) {
		goto I
	}
	aO = 0
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if o == aO {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12]))) = aQ + -1
	Fn2197(m, o)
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
	q = Fn1646(m, D)
	a = m.M
	if q != 0 {
		goto N
	}
	f = 0
	goto c
J:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		aR = Fn4137(m)
		a = m.M
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	af = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = af + 1
O:
	Fn2197(m, e)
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
func Fn6851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn4245(m, 16875505, l2, t, t)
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
	T = Fn1653(m, R, k+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == 0 {
		p = T
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, V, 16791302)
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
	Z = Fn516(m, Y, b, 1)
	a = m.M
	if -1 < Z {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	if y != 20198636 {
		goto j
	}
	z = 16920033
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16800617
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(d))) = 16875505
	ae = Fn4103(m, ab, 16847981, d)
	a = m.M
	m.G0 = d + 16
	i = f
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if as == 0 {
		goto l
	}
	Fn515(m, b)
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
	ag = Fn4272(m)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = ah
	q = Fn12333(m, p, af, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4273(m, ag)
	a = m.M
	if -1 < q {
		goto d
	}
	if D != 27 {
		goto d
	}
	ai = Fn6923(m)
	a = m.M
	if ai == 0 {
		goto c
	}
	E = 27
n:
	*(*int32)(unsafe.Add(a, _consts[75])) = E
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
	h = c<<4 + 20252432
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
	aj = *(*int32)(unsafe.Add(a, _consts[158]))
	ak = Fn4141(m, aj)
	a = m.M
	E = D
	goto n
r:
	if 2147483646 < uint32(c+1073741823) {
		goto s
	}
	an = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if n == an {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = ap + -1
	Fn2197(m, n)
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
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto v
	}
	ar = Fn4137(m)
	a = m.M
	h = 0
	goto b
t:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		aq = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = I + 1
w:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	o = g
	goto u
v:
	L = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = N + 1
x:
	Fn2197(m, e)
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
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, c, u, l, i, j, n, o, d, p, q, r, v, s, k int32
	var w, b, g, x, y, z, h, f int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn2158(m, l0, 20278512, c+12)
	a = m.M
	if u < e {
		f = e
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if l == 0 {
			d = 20309452
		} else {
			i = Fn849(m, l)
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
					Fn2144(m, j)
					a = m.M
					d = i
				}
			}
		}
		if d == 0 {
			f = e
		} else {
			p = Fn2703(m, l0, 0)
			a = m.M
			if p != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
				*(*int32)(unsafe.Add(a, uint32(c))) = v
				s = 17037703
				k = 0
				w = m.G0
				b = w - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b))) = c
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
				g = Fn4648(m, s, k)
				a = m.M
				if g < k {
					h = k
				} else {
					if g != 0 {
						x = *(*int32)(unsafe.Add(a, uint32(b)+12))
						*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
						if g != 1 {
							z = Fn4650(m, b+8, b+4, 0, g)
							a = m.M
							h = z
						} else {
							y = Fn4649(m, b+8, b+4)
							a = m.M
							h = y
						}
					} else {
						h = 20198636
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
						Fn2144(m, d)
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
func Fn6987(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn524(m, l0, l1, f)
	a = m.M
	if g != 20199428 {
		b = g
		goto d
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, _consts[146])) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
c:
	j = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	k = 12
	z = *(*int32)(unsafe.Add(a, uint32(y+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	B = *(*int32)(unsafe.Add(a, uint32(A+k)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 17039941
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = Fn4103(m, C, 17045799, e)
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
	H = Fn4103(m, G, 17026925, d)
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
	Fn2144(m, b)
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
	J = Fn4103(m, I, 16942320, d+16)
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
func Fn6990(m *base.Module, l0 int32) int32 {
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
	j = Fn6988(m, l0)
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
		l = *(*int32)(unsafe.Add(a, _consts[6]))
		n = Fn4103(m, l, 16958502, c)
		a = m.M
		e = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g|d|h != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	if o == 20474960 {
		e = 20475268
		goto a
	}
c:
	f = 0
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 20474960, f)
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
func Fn7001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, S, j, k, T, U, V, l, W, aw, X, n, o, p, Y int32
	var q, r, Z, aa, ab, s, ac, ax, ad, t, u, v, ae, w, x, af int32
	var ag, ah, y, ai, ay, aj, z, A, B, ak, C, D, al, am, an, E int32
	var ao, az, ap, F, G, H, aq, I, J, ar, as, at, K, au, aA, av int32
	var L, N, c, g, aB, aC, b, aD, aE, aF, aG, aH, O, P, Q, R int32
	var aI, f, aJ, aK, h, d int32
	e = 20199428
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20477916 {
		d = e
		goto a
	}
	S = 20477916
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto n
	}
	k = i
o:
	if k != S {
		goto p
	}
	o = 1
i:
	if o != 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20477916 {
		d = e
		goto a
	}
	Y = 20477916
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto q
	}
	r = p
r:
	if r != Y {
		goto s
	}
	u = 1
j:
	if u != 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 20475824 {
		goto t
	}
	ae = 20475824
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto u
	}
	x = v
v:
	if x != ae {
		goto w
	}
	A = 1
k:
	if A == 0 {
		goto x
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20474960 {
		goto y
	}
	c = l0
	g = l1
b:
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aC = m.G0
	b = aC - 32
	m.G0 = b
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD<<8 | aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + aG
	aH = Fn6969(m, b+28, b+24, b+20)
	a = m.M
	if aH < 0 {
		h = 0
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if R != 20475824 {
		goto z
	}
	aI = Fn6953(m, Q, P, O, 20475824)
	a = m.M
	h = aI
c:
	m.G0 = b + 32
	d = h
a:
	return d
d:
	o = n
	goto i
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if V < 1 {
		n = U
		goto d
	}
	l = j + 16
	W = V
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw == S {
		goto B
	}
	X = W + -1
	if X == 0 {
		n = U
		goto d
	}
	l = l + 4
	W = X
	goto A
C:
	n = 0
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if T != 0 {
		k = T
		goto o
	}
	goto C
B:
	o = 1
	goto i
e:
	u = t
	goto j
q:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ab < 1 {
		t = aa
		goto e
	}
	s = q + 16
	ac = ab
D:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if ax == Y {
		goto E
	}
	ad = ac + -1
	if ad == 0 {
		t = aa
		goto e
	}
	s = s + 4
	ac = ad
	goto D
F:
	t = 0
	goto e
s:
	Z = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if Z != 0 {
		r = Z
		goto r
	}
	goto F
E:
	u = 1
	goto j
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H != 20474960 {
		goto G
	}
	c = l1
	g = l0
	goto b
f:
	A = z
	goto k
u:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ah < 1 {
		z = ag
		goto f
	}
	y = w + 16
	ai = ah
H:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay == ae {
		goto I
	}
	aj = ai + -1
	if aj == 0 {
		z = ag
		goto f
	}
	y = y + 4
	ai = aj
	goto H
J:
	z = 0
	goto f
w:
	af = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if af != 0 {
		x = af
		goto v
	}
	goto J
I:
	A = 1
	goto k
y:
	ak = 20474960
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto K
	}
	D = B
L:
	if D != ak {
		goto M
	}
	G = 1
l:
	if G != 0 {
		c = l0
		g = l1
		goto b
	}
	d = e
	goto a
g:
	G = F
	goto l
K:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if an < 1 {
		F = am
		goto g
	}
	E = C + 16
	ao = an
N:
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if az == ak {
		goto O
	}
	ap = ao + -1
	if ap == 0 {
		F = am
		goto g
	}
	E = E + 4
	ao = ap
	goto N
P:
	F = 0
	goto g
M:
	al = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if al != 0 {
		D = al
		goto L
	}
	goto P
O:
	G = 1
	goto l
G:
	aq = 20474960
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto Q
	}
	J = H
R:
	if J != aq {
		goto S
	}
	N = 1
m:
	if N == 0 {
		d = e
		goto a
	}
	c = l1
	g = l0
	goto b
h:
	N = L
	goto m
Q:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if at < 1 {
		L = as
		goto h
	}
	K = I + 16
	au = at
T:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if aA == aq {
		goto U
	}
	av = au + -1
	if av == 0 {
		L = as
		goto h
	}
	K = K + 4
	au = av
	goto T
V:
	L = 0
	goto h
S:
	ar = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if ar != 0 {
		J = ar
		goto R
	}
	goto V
U:
	N = 1
	goto m
z:
	if R == 20477916 {
		f = 0
		aJ = Fn6954(m, Q, P, O, f, f, f, f, 20198636, f, 20477916)
		a = m.M
		h = aJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	aK = Fn867(m, R, 16897951, b)
	a = m.M
	h = aK
	goto c
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn4244(m, l1, l2, e, l3, 20476144, j, j, e, e, d+8)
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
	if g != 20198636 {
		goto e
	}
	n = 16920033
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17042684
	*(*int32)(unsafe.Add(a, uint32(b))) = 16920824
	x = Fn4103(m, u, 16847981, b)
	a = m.M
	m.G0 = b + 16
	c = 0
a:
	m.G0 = d + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	h = 0
	f = Fn873(m, 20300948, d+12, -2147483647, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	i = Fn7017(m, l0, g, f, l0)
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
	Fn2144(m, f)
	a = m.M
	c = i
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	n = w
	goto f
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, b, q, r, K, L, N, s, O, P, g, h, t, Q, R, u int32
	var v, w, x, y, z, c, A, B, i, C, D, d, E, F, G, j int32
	var e, H, S, k, l, n, T, I, U, V, o, J, f int32
	if !(4294957297 <= uint32(l0+-10000)) {
		return -4
	}
	p = -53
	if uint32(p) < uint32(l1+p) {
		goto a
	}
	if l1 == 53 {
		goto e
	}
	return -2
b:
	return f
a:
	if 4294967289 <= uint32(l2+-8) {
		goto f
	}
	return -3
e:
	b = -2
	q = l0 + -1
	r = q & 65535
	K = base.I32_div_u_s(r, int32(100))
	L = base.I32_div_u_s(r, int32(400))
	N = base.I32_rem_s(l0*365+int32(uint32(q)>>2)-K+L+-358, int32(7))
	switch N + b {
	case 0:
	case 1:
		goto a
	default:
		f = b
		goto b
	}
	if l0&3 != 0 {
		f = b
		goto b
	}
	s = l0 & 65535
	O = base.I32_rem_u_s(s, int32(400))
	P = base.I32_rem_u_s(s, int32(100))
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = b
		goto b
	}
	goto a
f:
	g = 7
	h = l0 + -1
	t = h & 65535
	Q = base.I32_div_u_s(t, int32(100))
	R = base.I32_div_u_s(t, int32(400))
	u = int32(uint32(h)>>2) + h*365 - Q + R
	v = base.I32_rem_s(u+g, g)
	if 3 < v {
		goto g
	}
	w = 1
h:
	x = l1*g + l2 + (u - v + w) + -9
	y = 146097
	z = base.I32_div_s(x, y)
	c = x - z*y
	A = 36524
	B = base.I32_div_s(c, A)
	i = c - B*A
	C = 1461
	D = base.I32_div_s(i, C)
	d = i - D*C
	E = base.I32_div_s(base.I32_extend16_s(d), int32(365))
	F = base.I32_extend16_s(E) + (D<<2 + (B*100 + z*400))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 1
	if d == 1460 {
		goto i
	}
	if c != 146096 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	*(*int32)(unsafe.Add(a, uint32(l5))) = 31
k:
	f = 0
	goto b
g:
	w = 8
	goto h
j:
	G = 365
	j = base.I32_extend16_s(d - E*G)
	e = (j + 50) >> 5
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	H = 2
	S = *(*int32)(unsafe.Add(a, uint32(e<<(uint(H)%32))+uint32(_consts[171])))
	k = S + base.B2i32(H < e)&base.B2i32(uint32(d+-1095) < uint32(G))&(base.B2i32(i < 35064)|base.B2i32(uint32(c+-109572) < 36524))
	if k <= j {
		J = k
		goto l
	}
	l = e + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	if l != 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n&3 != 0 {
		goto c
	}
	T = base.I32_rem_u_s(n, int32(400))
	I = 29
	U = base.I32_rem_u_s(n, int32(100))
	if U != 0 {
		o = I
		goto d
	}
	if T == 0 {
		o = I
		goto d
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[172])))
	o = V
d:
	J = k - o
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = j - J + 1
	goto k
}
func Fn7054(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn1653(m, l1, j+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if an == 0 {
		w = am
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16791302)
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
	f = Fn740(m, l0+13, 6)
	a = m.M
	if f != 0 {
		goto j
	}
	l = 0
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ax = Fn4647(m, 17037698, e)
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
	g = Fn2372(m, 23)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = N + 1
m:
	Fn2197(m, g)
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
	aj = 17037698
	D = 0
	aM = m.G0
	b = aM - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	u = Fn4648(m, aj, D)
	a = m.M
	if u < D {
		v = D
		goto c
	}
	if u != 0 {
		goto q
	}
	v = 20198636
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
	if G != 20198636 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	av = Fn2572(m, 1, e+16)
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
	Fn2144(m, f)
	a = m.M
	l = k
	goto a
s:
	aw = Fn2573(m, f, G)
	a = m.M
	k = aw
	goto t
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aC == 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o != 20198636 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == aE {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aG + -1
	Fn2197(m, q)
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
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, c)
	a = m.M
	t = s
	goto b
e:
	c = P
	goto o
l:
	O = Fn4137(m)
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
	aL = Fn2574(m, c, o)
	a = m.M
	s = aL
	goto B
E:
	C = 0
	goto g
w:
	S = Fn4222(m, 20216096, Q)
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
		aO = Fn4649(m, b+8, b+4)
		a = m.M
		v = aO
		goto c
	}
	aP = Fn4650(m, b+8, b+4, 0, u)
	a = m.M
	v = aP
	goto c
}
func Fn7055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, Y, r, x, e, y, Z, z, h, A, c, aa, B, ab, ac int32
	var ad, i, C, D, ae, g, af, j, k, ag, ah, E, f, F, s, G int32
	var H, I, l, ai, aj, t, J, K, L, N, O, P, u, Q, ak, R int32
	var al, v, S, T, am, n, U, V, o, W, w, an, b, p, ao, ap int32
	var aq, q int32
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 6
	if r != 0 {
	}
	e = Fn2372(m, 23)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = y + 1
g:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+22))) = uint8(Z)
	h = e
h:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
i:
	if c != 0 {
		goto j
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	W = 17037698
	w = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	p = Fn4648(m, W, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto k
	}
	q = 20198636
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
j:
	if l1 < 4 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if aa == 0 {
		goto d
	}
	B = c + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = ab | 128
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ac)
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if ad == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 20198636 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	C = 1
	D = 16
	ae = m.G0
	g = ae - D
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + D
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if k == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ah + -1
	Fn2197(m, k)
	a = m.M
	f = k
o:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	F = C
	s = f + 16
	G = 0
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H + 4
	I = 1
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		t = I
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+85))))
	t = int32(uint32(aj&64) >> 6)
q:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	K = F + -1
	if K != 0 {
		F = K
		s = s + 4
		G = t
		goto p
	}
	if t == 0 {
		v = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = f + -4
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ak&3
	R = L + 3824
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	v = f
e:
	m.G0 = g + 16
	n = v
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto i
f:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		h = z
		goto h
	}
	A = 0
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
t:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
u:
	am = Fn2574(m, c, i)
	a = m.M
	n = am
	goto s
v:
	v = 0
	goto e
n:
	E = Fn4222(m, 20216096, C)
	a = m.M
	if E != 0 {
		f = E
		goto o
	}
	goto v
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if p == 1 {
		ap = Fn4649(m, b+8, b+4)
		a = m.M
		q = ap
		goto b
	}
	aq = Fn4650(m, b+8, b+4, 0, p)
	a = m.M
	q = aq
	goto b
}
func Fn7100(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = Fn1653(m, l1, j+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if an == 0 {
		w = am
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ao, 16791302)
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
	f = Fn740(m, l0+13, 10)
	a = m.M
	if f != 0 {
		goto j
	}
	l = 0
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ax = Fn4647(m, 17037698, e)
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
	g = Fn2372(m, 27)
	a = m.M
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < N {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = N + 1
m:
	Fn2197(m, g)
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
	aj = 17037698
	D = 0
	aM = m.G0
	b = aM - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	u = Fn4648(m, aj, D)
	a = m.M
	if u < D {
		v = D
		goto c
	}
	if u != 0 {
		goto q
	}
	v = 20198636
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
	if G != 20198636 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	av = Fn2572(m, 1, e+16)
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
	Fn2144(m, f)
	a = m.M
	l = k
	goto a
s:
	aw = Fn2573(m, f, G)
	a = m.M
	k = aw
	goto t
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aC == 0 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if o != 20198636 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	if q == aE {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aG + -1
	Fn2197(m, q)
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
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2144(m, c)
	a = m.M
	t = s
	goto b
e:
	c = P
	goto o
l:
	O = Fn4137(m)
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
	aL = Fn2574(m, c, o)
	a = m.M
	s = aL
	goto B
E:
	C = 0
	goto g
w:
	S = Fn4222(m, 20216096, Q)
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
		aO = Fn4649(m, b+8, b+4)
		a = m.M
		v = aO
		goto c
	}
	aP = Fn4650(m, b+8, b+4, 0, u)
	a = m.M
	v = aP
	goto c
}
func Fn7101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, d, Y, r, x, e, y, Z, z, h, A, c, aa, B, ab, ac int32
	var ad, i, C, D, ae, g, af, j, k, ag, ah, E, f, F, s, G int32
	var H, I, l, ai, aj, t, J, K, L, N, O, P, u, Q, ak, R int32
	var al, v, S, T, am, n, U, V, o, W, w, an, b, p, ao, ap int32
	var aq, q int32
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 10
	if r != 0 {
	}
	e = Fn2372(m, 27)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = y + 1
g:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+26))) = uint8(Z)
	h = e
h:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
i:
	if c != 0 {
		goto j
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	W = 17037698
	w = 0
	an = m.G0
	b = an - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	p = Fn4648(m, W, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto k
	}
	q = 20198636
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
j:
	if l1 < 4 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if aa == 0 {
		goto d
	}
	B = c + 18
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = ab | 128
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ac)
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if ad == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if i != 20198636 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	C = 1
	D = 16
	ae = m.G0
	g = ae - D
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + D
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if k == af {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ah + -1
	Fn2197(m, k)
	a = m.M
	f = k
o:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	F = C
	s = f + 16
	G = 0
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H + 4
	I = 1
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		t = I
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+85))))
	t = int32(uint32(aj&64) >> 6)
q:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	K = F + -1
	if K != 0 {
		F = K
		s = s + 4
		G = t
		goto p
	}
	if t == 0 {
		v = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = f + -4
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ak&3
	R = L + 3824
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	v = f
e:
	m.G0 = g + 16
	n = v
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto i
f:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		h = z
		goto h
	}
	A = 0
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
t:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
u:
	am = Fn2574(m, c, i)
	a = m.M
	n = am
	goto s
v:
	v = 0
	goto e
n:
	E = Fn4222(m, 20216096, C)
	a = m.M
	if E != 0 {
		f = E
		goto o
	}
	goto v
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if p == 1 {
		ap = Fn4649(m, b+8, b+4)
		a = m.M
		q = ap
		goto b
	}
	aq = Fn4650(m, b+8, b+4, 0, p)
	a = m.M
	q = aq
	goto b
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn4244(m, l1, l2, f, l3, 20480460, p, p, f, f, e+8)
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
	if i != 20198636 {
		goto h
	}
	s = 16920033
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(d))) = 16904644
	L = Fn4103(m, I, 16847981, d)
	a = m.M
	m.G0 = d + 16
	h = 0
a:
	m.G0 = e + 16
	return h
g:
	j = Fn3114(m, i, e+12)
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
	b = Fn2362(m, N+1)
	a = m.M
	if b == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[5]))
		P = Fn1132(m, O)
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
	A = Fn12685(m, b)
	a = m.M
	if -1 < A {
		goto n
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, V, 16900328)
	a = m.M
	C = U
o:
	D = C
m:
	Fn2365(m, b)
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
	R = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[173])))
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
	W = Fn3050(m, b, A, 1, B, B)
	a = m.M
	C = W
	goto o
}
func Fn7186(m *base.Module, l0 int32) {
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
		x = *(*int32)(unsafe.Add(a, _consts[10]))
		l = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = z & 1
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if A == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	e = l0 + 12
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
	} else {
		C = Fn7187(m, l0)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		o = l0 + 36
		f = *(*int32)(unsafe.Add(a, uint32(o)))
		if 15 < f {
			Fn2365(m, n)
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
			Fn2365(m, E)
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
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7188(m *base.Module, l0 int32) int32 {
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
	s = Fn4796(m)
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
	I = 16967794
	J = Fn12685(m, I)
	a = m.M
	if -1 < J {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ap, 16900328)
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
	at = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, O, at, 16920368)
	a = m.M
	c = as
f:
	if c != 0 {
		goto o
	}
	au = Fn4125(m)
	a = m.M
	U = Fn4796(m)
	a = m.M
	if U == 0 {
		goto a
	}
	k = Fn1801(m, U, 20276392)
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
	D = Fn1801(m, s, 20276392)
	a = m.M
	if D != 0 {
		n = D
		goto r
	}
	t = -1
	aj = Fn4117(m)
	a = m.M
	if aj != 0 {
		h = t
		goto e
	}
	E = 0
	u = Fn1558(m, E)
	a = m.M
	if u == E {
		h = t
		goto e
	}
	ak = Fn1804(m, s, 20276392, u)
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
	an = Fn1567(m, n, l0)
	a = m.M
	h = an >> 31
e:
	x = h
	goto i
k:
	K = 0
	aq = Fn3050(m, I, J, 1, K, K)
	a = m.M
	L = aq
	goto l
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Y = Fn12692(m, X, 46)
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
	Fn2994(m, Z)
	a = m.M
	aC = Fn3065(m, Z, 17033204, b)
	a = m.M
	if -1 < aC {
		goto x
	}
	Fn2998(m, e+12)
	a = m.M
	aa = 0
y:
	m.G0 = e + 48
	q = aa
z:
	aH = Fn4125(m)
	a = m.M
	ae = Fn4796(m)
	a = m.M
	if ae == 0 {
		goto b
	}
	l = Fn1801(m, ae, 20276392)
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
	d = Fn1558(m, i)
	a = m.M
	if d == i {
		j = i
		goto d
	}
	o = Fn1575(m, d, l0)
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
	Fn2144(m, d)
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
	Fn2144(m, o)
	a = m.M
g:
	j = d
	goto d
D:
	g = 0
	goto c
a:
	Fn4105(m, au)
	a = m.M
	goto D
q:
	az = Fn1573(m, k, p+-1, p, 0)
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
	Fn2994(m, ac)
	a = m.M
	aF = Fn3065(m, ac, 17037326, ab)
	a = m.M
	if -1 < aF {
		goto E
	}
	Fn2998(m, f+12)
	a = m.M
	ad = 0
F:
	m.G0 = f + 48
	q = ad
	goto z
x:
	aD = Fn3011(m, e+12)
	a = m.M
	aa = aD
	goto y
E:
	aG = Fn3011(m, f+12)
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
	Fn2144(m, c)
	a = m.M
	g = q
	goto c
b:
	Fn4105(m, aH)
	a = m.M
	goto G
B:
	aM = Fn1573(m, l, r+-1, r, 0)
	a = m.M
	goto b
}
func Fn7196(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 20480516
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
	I = Fn4103(m, H, 16923199, g)
	a = m.M
	l = G
c:
	m.G0 = g + 16
	J = *(*int32)(unsafe.Add(a, uint32(l+12)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn586(m, L, l1, K)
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
	R = Fn4103(m, Q, 16909320, e)
	a = m.M
	b = P
a:
	m.G0 = e + 16
	return b
h:
	d = Fn7197(m, l0)
	a = m.M
	if d == 0 {
		b = c
		goto a
	}
	h = Fn7193(m, d, l1)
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
	Fn2144(m, d)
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
	Fn2144(m, h)
	a = m.M
e:
	b = d
	goto a
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn873(m, 20298592, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 20150616 {
			if l2 == 20150616 {
				h = *(*int32)(unsafe.Add(a, _consts[174]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[174])) = i
					if i != 0 {
						b = 20150616
					} else {
						j = 20150616
						Fn2144(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 20150616
				}
			} else {
				b = 20150616
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				if g != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4116(m, l, 17015509)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn873(m, 20297448, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 20150616 {
			if l2 == 20150616 {
				h = *(*int32)(unsafe.Add(a, _consts[174]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[174])) = i
					if i != 0 {
						b = 20150616
					} else {
						j = 20150616
						Fn2144(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 20150616
				}
			} else {
				b = 20150616
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				if g != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4116(m, l, 17015541)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, e, c, f, g, l, h, i, j, b int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	c = Fn873(m, 20302092, e+12, -2147483647, d)
	a = m.M
	if c == d {
		b = d
	} else {
		if c == 20150616 {
			if l2 == 20150616 {
				h = *(*int32)(unsafe.Add(a, _consts[174]))
				if h <= 1073741823 {
					i = h + -1
					*(*int32)(unsafe.Add(a, _consts[174])) = i
					if i != 0 {
						b = 20150616
					} else {
						j = 20150616
						Fn2144(m, j)
						a = m.M
						b = j
					}
				} else {
					b = 20150616
				}
			} else {
				b = 20150616
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				if g != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			Fn4116(m, l, 17015477)
			a = m.M
			b = d
		}
	}
	m.G0 = e + 16
	return b
}
func Fn7359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, P, d, o, h, Q, R, g, S, T, U, V, v, W, w, X int32
	var i, x, j, c, k, y, z, Y, Z, p, l, A, B, C, D, q int32
	var E, aa, F, ab, G, r, H, I, J, s, ac, K, t, ad, b, n int32
	var ae, af, ag, e, L, N, O, f int32
	u = 0
	P = m.G0
	d = P - 16
	m.G0 = d
	o = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h != 0 {
		goto g
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, R, 17015398)
	a = m.M
	c = Q
e:
	if c == 0 {
		f = u
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k != 0 {
		goto h
	}
	y = 20198636
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < z {
		s = y
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = z + 1
	s = y
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = 17037685
	t = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	n = Fn4648(m, K, t)
	a = m.M
	if n < t {
		e = t
		goto b
	}
	if n != 0 {
		goto i
	}
	e = 20198636
b:
	m.G0 = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		f = e
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		f = e
		goto a
	}
	O = e
j:
	Fn2144(m, c)
	a = m.M
	f = O
a:
	m.G0 = d + 16
	return f
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g < 2 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if S < 1 {
		goto l
	}
k:
	T = Fn740(m, h+16, g)
	a = m.M
	c = T
	goto e
l:
	U = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if g == U {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 1 {
		goto m
	}
	v = 0
	W = Fn7362(m, l0, g)
	a = m.M
	if v <= W {
		goto c
	}
	j = v
d:
	c = j
	goto e
c:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		j = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
	j = i
	goto d
m:
	w = 0
	X = Fn779(m, o, g)
	a = m.M
	if X < w {
		j = w
		goto d
	}
	goto c
h:
	if k == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if Z&32 != 0 {
		goto o
	}
n:
	Fn4147(m, 16960634, 4552)
	a = m.M
	r = 0
p:
	if r != 0 {
		s = r
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = u
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = 0
	if I != 0 {
		f = J
		goto a
	}
	O = J
	goto j
o:
	p = 0
	l = Fn1844(m, k, p)
	a = m.M
	if l == p {
		G = p
		goto q
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	q = l + -8
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	E = l + -4
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | aa&3
	F = A + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = q
	G = l
q:
	r = G
	goto p
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if n == 1 {
		af = Fn4649(m, b+8, b+4)
		a = m.M
		e = af
		goto b
	}
	ag = Fn4650(m, b+8, b+4, 0, n)
	a = m.M
	e = ag
	goto b
}
func Fn7384(m *base.Module, l0 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if H != 0 {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(I)
e:
	j = 20244208
	J = Fn12477(m, j)
	a = m.M
	K = Fn12478(m, j, 20130272)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[122])) = j
b:
	q = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	m.G0 = i + 16
	if E != q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[113]))
	O = Fn4103(m, N, 16983070, c)
	a = m.M
	p = L
c:
	m.G0 = c + 32
	return p
f:
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, _consts[175]))
	if Q != 0 {
		r = 1
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(P+3724)))
	r = base.B2i32(R != 0)
g:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4764(m, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if r != 0 {
		goto h
	}
	S = Fn4595(m, s, -1, 0)
	a = m.M
	if e != 0 {
		goto i
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ai = Fn4870(m, 1000000)
	a = m.M
	T = Fn4595(m, s, ai, 0)
	a = m.M
	if e != 0 {
		goto j
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = 1
	goto c
i:
	Fn4781(m, e)
	a = m.M
	goto k
l:
	t = 1
	if T == t {
		p = t
		goto c
	}
	k = 0
	b = Fn2153(m, l0)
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
		y = 16998440
		goto o
	}
	W = Fn3114(m, n, 0)
	a = m.M
	y = W
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = 16782082
	A = 16
	B = c + A
	X = m.G0
	C = X - A
	m.G0 = C
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if Y != 0 {
		goto p
	}
	Z = 0
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[176])) = uint8(aa)
	g = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn12625(m, g)
	a = m.M
	ab = Fn5242(m, h, 17052848, 20)
	a = m.M
	ac = Fn12685(m, z)
	a = m.M
	ad = Fn5242(m, h, z, ac)
	a = m.M
	ae = Fn5242(m, h, 17053073, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	af = Fn12717(m, g, 16846685, B)
	a = m.M
	ag = Fn12637(m, 10, g)
	a = m.M
	ah = Fn12620(m, g)
	a = m.M
	o = 0
	Fn4723(m, h, o, o, o, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn4781(m, e)
	a = m.M
	goto l
a:
	n = f
	goto n
m:
	d = Fn3103(m, b, 16936819)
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
	Fn2144(m, b)
	a = m.M
d:
	if d == 0 {
		f = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+8)))
	l = Fn3082(m, d+16, V, 0)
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
	Fn2144(m, d)
	a = m.M
	f = l
	goto a
p:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	y = Fn4103(m, x, 16949578, f)
	a = m.M
	d = -1
a:
	m.G0 = f + 16
	return d
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < z) {
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, A, 16801249)
		a = m.M
		d = -1
		goto a
	}
	B = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != B {
		Fn4116(m, h, 16954031)
		a = m.M
		d = -1
		goto a
	}
	D = m.G0
	g = D - 16
	m.G0 = g
	b = Fn507(m, l1)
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
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, P, 16951321)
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
	j = Fn1656(m, b)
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
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = Fn4118(m, l, G)
	a = m.M
	if H == F {
		goto b
	}
	Fn4109(m, i)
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
	Fn2144(m, b)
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
	L = Fn4108(m, i, h, 16871016, g)
	a = m.M
	goto b
l:
	n = -2147483648
	goto m
}
func Fn7509(m *base.Module, l0 int32) {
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
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2365(m, u)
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
	Fn2144(m, d)
	a = m.M
a:
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	if R != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178]))) = b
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
	Fn2144(m, f)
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
	Fn2144(m, g)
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
	Fn2144(m, h)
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
	Fn2144(m, i)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if T == 0 {
		goto k
	}
	Fn3367(m, l0)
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
	Fn2144(m, c)
	a = m.M
g:
	return
f:
	goto j
i:
	Fn2365(m, b)
	a = m.M
	goto f
}
func Fn7510(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7563(m *base.Module, l0 int32) int32 {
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
		Fn2144(m, b)
		a = m.M
		return 0
	}
a:
	return 0
e:
	j = Fn2163(m, c)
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
	Fn2144(m, c)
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
	Fn2144(m, b)
	a = m.M
c:
	if -1 < j {
		goto d
	}
	goto a
	goto a
}
func Fn7625(m *base.Module, l0 int32) int32 {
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
	d = Fn862(m, s, b)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
d:
	i = Fn2163(m, d)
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
	Fn2144(m, d)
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
	Fn2144(m, b)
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
func Fn7667(m *base.Module, l0 int32) {
	a := m.M
	var f, t, b, g, h, i, j, k, u, c, l, n, d, o, p, q int32
	var r, e, s int32
	f = l0 + 20
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t == 0 {
	} else {
		Fn515(m, f)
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	i = l0 + 104
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
	} else {
		Fn2365(m, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = 0
	k = l0 + 100
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2365(m, u)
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
			Fn2365(m, d)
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
			Fn2365(m, e)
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
func Fn7718(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, x, j, k, y, z, A, l, B, C, n, c int32
	var o, p, q, d, r, e, s, t, u, D, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		j = x & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y&3 | j
		z = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = z
		A = *(*int32)(unsafe.Add(a, _consts[10]))
		l = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = C & 1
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
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < 1 {
	} else {
		d = l0 + 24
		r = q
		for {
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if e == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = 0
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
			u = r + -1
			if u != 0 {
				d = d + 8
				r = u
				continue
			}
			break
			break
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		if w != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, b, E, h, t, F, G, H, I, J, K, u, v, L, N int32
	var O, P, c, i, Q, j, p, R, w, S, T, U, k, V, W, X int32
	var Y, Z, aa, ab, l, n, ac, ad, e, ae, x, o, y, z, d, af int32
	var A, B, q, r, C, f, g int32
	_, _, _, _, _ = O, T, Y, ae, af
	s = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	E = m.G0
	h = E - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 32
	t = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&t != 0 {
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16924329)
	a = m.M
	u = H
f:
	m.G0 = h + 16
	if u == 0 {
		g = s
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		goto d
	}
	if 28671 < v {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 28672
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn4103(m, N, 16841387, b)
	a = m.M
	g = L
a:
	m.G0 = b + 48
	return g
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4230(m, l1, l1+16, J, 16907240, h+12, 0)
	a = m.M
	u = K
	goto f
d:
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	c = *(*int32)(unsafe.Add(a, uint32(P+3712)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = m.G0
	j = Q - 48
	m.G0 = j
	if i == 0 {
		goto g
	}
	p = -1
	if uint32(i) < 32768 {
		k = p
		goto c
	}
	R = Fn12475(m, j+12)
	a = m.M
	if R != 0 {
		k = p
		goto c
	}
	w = j + 12
	S = Fn12476(m, w, i)
	a = m.M
	T = Fn12472(m, w)
	a = m.M
	if S != 0 {
		k = p
		goto c
	}
g:
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(U+3712))) = i
	k = 0
c:
	m.G0 = j + 48
	switch k + 2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if 1029 < uint32(c+5) {
		goto j
	}
	f = c<<4 + 20252432
b:
	g = f
	goto a
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, aa, 16948340)
	a = m.M
	g = Z
	goto a
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn4103(m, X, 16841767, b+16)
	a = m.M
	g = W
	goto a
j:
	if 2147483646 < uint32(c+1073741823) {
		goto k
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if n == ab {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12]))) = ad + -1
	Fn2197(m, n)
	a = m.M
	o = n
m:
	y = c >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(o+z))) = int32(uint32(c)>>30)&2 | z
	f = o
	goto b
k:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	af = Fn4137(m)
	a = m.M
	f = 0
	goto b
l:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		ae = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = x + 1
o:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	o = e
	goto m
n:
	A = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	B = *(*int32)(unsafe.Add(a, _consts[168]))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = B + 1
p:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	q = d + 12
	r = c ^ A - A
q:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	C = int32(uint32(r) >> 30)
	if C != 0 {
		q = q + 4
		r = C
		goto q
	}
	f = d
	goto b
}
func Fn7750(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, l, x, n, y, o, g, z, p, q, e, c, A, r, j int32
	var B, C, k, s, D, t, h, E, u, v, f, d, F, w int32
	_, _, _, _, _, _ = x, z, A, D, E, F
	b = l0 + 36
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 0 {
		goto f
	}
	l = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if i != 0 {
		x = Fn4595(m, b, -1, 1)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if n != 0 {
		goto h
	}
	o = 0
i:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	z = base.B2i32(g == 1)
	if g == 1 {
		goto j
	}
	p = g
k:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if g == 1 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q&1 == 0 {
		goto b
	}
	e = q
l:
	if e&2 == 0 {
		goto m
	}
	Fn4674(m, b, 1904, b)
	a = m.M
a:
	if n == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4764(m, j)
	a = m.M
	B = Fn12715(m, o, 0)
	a = m.M
	if j != 0 {
		goto n
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = i
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	o = y
	goto i
j:
	p = 0
	goto k
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto b
m:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = base.B2i32(c == e&255)
	if c == e&255 {
		goto p
	}
	r = c
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if c == e&255 {
		goto a
	}
	if c&1 != 0 {
		e = c
		goto l
	}
	goto o
p:
	r = 0
	goto q
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto r
	}
	s = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	if k != 0 {
		D = Fn4595(m, b, -1, 1)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 4
	t = l0 + 36
	h = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = base.B2i32(h == 1)
	if h == 1 {
		goto t
	}
	u = h
u:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if h == 1 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v&1 == 0 {
		goto e
	}
	f = v
v:
	if f&2 == 0 {
		goto w
	}
	Fn4674(m, b, 1904, b)
	a = m.M
d:
	return 0
x:
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[113]))
	Fn4116(m, C, 16955969)
	a = m.M
	return -1
n:
	Fn4781(m, j)
	a = m.M
	goto x
r:
	s = k
	goto s
t:
	u = 0
	goto u
e:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto e
w:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = base.B2i32(d == f&255)
	if d == f&255 {
		goto z
	}
	w = d
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	if d == f&255 {
		goto d
	}
	if d&1 != 0 {
		f = d
		goto v
	}
	goto y
z:
	w = 0
	goto A
}
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, H, c, I, j, J, w, x, k, y, z, K, l, L, A, N int32
	var O, P, Q, n, R, o, B, p, q, S, d, C, T, U, V, W int32
	var X, e, D, Y, Z, r, s, aa, f, E, ab, ac, ad, ae, af, g int32
	var ag, h, F, ah, ai, aj, ak, al, i, t, am, b, G int32
	var u int64
	_, _, _, _ = Q, X, af, al
	v = 20495724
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
	Q = Fn4103(m, P, 16923199, c)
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
	if T == 20216096 {
		goto o
	}
	Fn4147(m, 16961155, 2967)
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
	if ah == 20190240 {
		goto p
	}
	Fn4147(m, 16961155, 2949)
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
	if ab == 20216096 {
		goto r
	}
	Fn4147(m, 16961155, 2967)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16896659
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = Fn4103(m, W, 16806393, d)
	a = m.M
	e = V
	goto a
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ac == 0 {
		g = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16896659
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = Fn4103(m, ae, 16806393, f)
	a = m.M
	g = ad
	goto e
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ai == 0 {
		i = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16896659
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = Fn4103(m, ak, 16806929, h)
	a = m.M
	i = aj
	goto d
}
func Fn7786(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = 20495724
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
	J = Fn4103(m, I, 16923199, f)
	a = m.M
	j = H
c:
	m.G0 = f + 16
	K = *(*int32)(unsafe.Add(a, uint32(j+12)))
	b = Fn7788(m, l0, K)
	a = m.M
	if b == 0 {
		c = o
		goto a
	}
	L = Fn2162(m, l1, 20277904, 2)
	a = m.M
	switch L + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto i
	}
	k = Fn2180(m, l0, l1, l2, b)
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
	Fn2144(m, b)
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
	P = *(*int32)(unsafe.Add(a, _consts[98]))
	Q = Fn4103(m, P, 16783524, d)
	a = m.M
	goto e
}
func Fn7793(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960884, 107)
	a = m.M
	i = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if b == 20198636 {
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
	Fn4147(m, 16960884, 107)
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
	if k == 20193232 {
		goto m
	}
	aa = Fn2627(m, k, 20193232)
	a = m.M
	if aa == 0 {
		goto n
	}
m:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ab, 16879578)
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
		Fn4120(m, 16982245, D, 0)
		a = m.M
		m.G0 = n + l
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if o == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if E == 20213584 {
		goto f
	}
	ak = Fn2627(m, E, 20213584)
	a = m.M
	if ak != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3086)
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
		Fn4120(m, 16982245, c, 0)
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
	Fn2144(m, b)
	a = m.M
a:
	m.G0 = c + 32
	return 20198636
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(0 < N) {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[29]))
		Fn4116(m, P, 16929500)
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
		W = *(*int32)(unsafe.Add(a, _consts[29]))
		Fn4116(m, W, 16929500)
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
	Fn4147(m, 16960634, 3288)
	a = m.M
	g = -1
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 20225472 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t != -1 {
		C = t
		goto g
	}
r:
	u = Fn2165(m, d)
	a = m.M
	if u != -1 {
		C = u
		goto g
	}
	e = Fn4125(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae == v {
		goto s
	}
	Fn4105(m, e)
	a = m.M
c:
	g = -1
	goto b
g:
	ai = Fn1821(m, h, d, C, 0)
	a = m.M
	g = ai
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if w != 20193232 {
		goto t
	}
	y = 17036955
	z = v
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	ah = Fn4103(m, z, y, f)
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
t:
	af = Fn2627(m, w, 20193232)
	a = m.M
	if af != 0 {
		goto v
	}
	x = 17036996
w:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	y = x
	z = ag
	goto u
v:
	x = 17036955
	goto w
f:
	al = Fn2468(m, o, l1)
	a = m.M
	F = al
	goto p
}
func Fn7841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, I, e, J, K, L, N, t, u, n, g, O, c, v, P, w int32
	var x, y, b, d, Q, z, o, p, k, j, q, A, B, i, C, D int32
	var E, r, F, G, H, s, h int32
	var R, S, T, U, V, W, X, Y, f int64
	l = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2167(m, l1, 20282204)
	a = m.M
	if e == l {
		h = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == K {
		goto f
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, N, 16917519)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		h = L
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	n = 0
	if u == n {
		s = n
		goto c
	}
	h = n
a:
	return h
c:
	Fn2144(m, e)
	a = m.M
	h = s
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if g == 0 {
		goto d
	}
	O = m.G0
	c = O - 64
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if v == 20213584 {
		goto e
	}
	P = Fn2627(m, v, 20213584)
	a = m.M
	if P != 0 {
		goto e
	}
	Fn4147(m, 16960608, 3052)
	a = m.M
	C = -1
g:
	m.G0 = c + 64
	if -1 < C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		h = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	r = 0
	if E == r {
		s = r
		goto c
	}
	h = r
	goto a
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		h = 20198636
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = 20198636
	if G != 0 {
		h = H
		goto a
	}
	s = H
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = g + 8
	y = g + 20
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	d = g + 32
	if b != d {
		z = b
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1 {
		o = b
		goto i
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	z = c
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(g+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	o = z
i:
	if w < 1 {
		goto j
	}
	p = o
	k = w
k:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if j == 0 {
		i = k
		goto b
	}
	if j == 20214372 {
		i = k
		goto b
	}
	q = k + -1
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		i = q
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		i = q
		goto b
	}
	Fn2144(m, j)
	a = m.M
	i = q
b:
	if 0 < i {
		p = p + 8
		k = i
		goto k
	}
j:
	if b == d {
		goto l
	}
	Fn2365(m, o)
	a = m.M
l:
	C = 0
	goto g
}
func Fn7868(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn4103(m, s, 16936372, h)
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
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	v = Fn4103(m, u, 16801820, k)
	a = m.M
	b = k
	goto a
d:
	l = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	e = 0
	d = Fn859(m, w, c+l, 2, e)
	a = m.M
	if d == e {
		b = e
		goto a
	}
	f = Fn2159(m, d, 20252432, l2)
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
	Fn2144(m, d)
	a = m.M
	b = f
	goto a
}
func Fn8070(m *base.Module) int64 {
	a := m.M
	var i, d, b, j, c, k, e, l, n, o int32
	var f, g, h, p, q, r int64
	_ = l
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = m.G0
	c = j - d
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[179]))
	e = Fn12342(m, k, 1, c+8)
	a = m.M
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		f = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		p = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(p)
	} else {
		*(*int32)(unsafe.Add(a, _consts[75])) = e
	}
	m.G0 = c + 16
	l = 0
	q = *(*int64)(unsafe.Add(a, _consts[180]))
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, _consts[181]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(r-q), float64(1e+09)), base.F64_convert_i32_s(n)), base.F64_convert_i32_s(o)))
}
func Fn8125(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
func Fn8140(m *base.Module, l0 int32, l1 int32) {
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
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn8203(m, l1, l2, s, s, B, int64(uint64(h&(B^-1))>>63)+z, j)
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
	Fn8203(m, l1, l2, 1, u, C, int64(uint64(h&(C^-1))>>63)+z, b)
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
func Fn8236(m *base.Module, l0 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17038886
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961410
		q = *(*int32)(unsafe.Add(a, _consts[125]))
		e = 16
		h = b + e
		r = m.G0
		f = r - e
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
		s = Fn12717(m, q, 17054609, h)
		a = m.M
		m.G0 = f + e
		Fn12460(m)
		a = m.M
		Fn12621(m)
		a = m.M
		Fn12315(m, 255)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		n = *(*int32)(unsafe.Add(a, uint32(c)+4))
		Fn12726(m, n)
		a = m.M
		Fn12726(m, c)
		a = m.M
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if 14 <= uint32(o) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
			*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
			t = *(*int32)(unsafe.Add(a, _consts[125]))
			u = m.G0
			i = 16
			g = u - i
			m.G0 = g
			*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
			v = Fn12717(m, t, 17054609, b)
			a = m.M
			m.G0 = g + i
			Fn12460(m)
			a = m.M
			Fn12621(m)
			a = m.M
			Fn12315(m, 255)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(d)+4))
			Fn12726(m, p)
			a = m.M
			Fn12726(m, d)
			a = m.M
			Fn12726(m, l)
			a = m.M
			Fn12726(m, l0)
			a = m.M
			m.G0 = b + 32
			return
		}
	}
}
func Fn8249(m *base.Module, l0 int32, l1 int32) int32 {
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
					z = *(*int32)(unsafe.Add(a, _consts[125]))
					A = Fn12634(m, z, 17058643, b)
					a = m.M
					m.G0 = b + q
				}
				B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
				m.T0[B].(func(*base.Module, int32))(m, o)
				a = m.M
			}
			if l1 != 0 {
				C = Fn12685(m, l1)
				a = m.M
				f = C + 1
				g = Fn8243(m, l0, f, 8923)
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
func Fn8402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, h, f, i, j, k, l, n, o, p, q, r, b, c, g int32
	d = 4496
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
	c = 4479
	goto a
d:
	e = l4 + 64
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	f = l4 + 24
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+h, l3, 19569079)
	a = m.M
	if j != 0 {
		b = 35
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+k, l3, 19569087)
	a = m.M
	if n != 0 {
		b = 36
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4+64)))
	p = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+o, l3, 19569096)
	a = m.M
	if q == 0 {
		goto b
	}
	b = 33
	c = 4518
	goto a
}
func Fn8679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, u, O, c, e, g, f, v, w, x, h, y, z, A, B int32
	var C, P, Q, D, i, d, E, F, G, H, R, j, k, I, S, l int32
	var J, T, U, n, o, V, p, K, W, X, q, r, Y, s, L, Z int32
	var t int32
	N = m.G0
	b = N - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	O = m.G0
	c = O - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	x = 10000
	h = base.I32_div_u_s(f, x)
	y = f - h*x
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(P)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(Q)
	D = g + w
	if 9999999 < uint32(f) {
		g = D
		f = h
		goto e
	}
	i = D
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	I = k + -1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+I))) = uint8(S)
	l = I
i:
	J = 1
	T = Fn9165(m, l1, J, J, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = T
a:
	m.G0 = b + 16
	return t
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 9
	r = X
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+-2))) = uint8(Y)
	s = q + -1
	L = int32(uint32(r) >> 4)
	if L != 0 {
		q = s
		r = L
		goto j
	}
	Z = Fn9165(m, l1, 1, 20106596, 2, b+8+s+-1, 9-s)
	a = m.M
	t = Z
	goto a
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = U
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+-2))) = uint8(V)
	p = n + -1
	K = int32(uint32(o) >> 4)
	if K != 0 {
		n = p
		o = K
		goto k
	}
	W = Fn9165(m, l1, 1, 20106596, 2, b+8+p+-1, 9-p)
	a = m.M
	t = W
	goto a
f:
	E = i + -2
	F = 65535
	G = 100
	H = base.I32_div_u_s(d&F, G)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((d-H*G)&F<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+E))) = uint16(R)
	j = H
	k = E
	goto g
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, g, v, P, c, e, h, f, w, x, y, i, z, A, B int32
	var C, D, Q, R, E, j, d, F, G, H, I, S, k, l, J, T int32
	var n, K, U, o, p, V, q, L, W, r, s, X, t, N, Y, u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	y = 10000
	i = base.I32_div_u_s(f, y)
	z = f - i*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(R)
	E = h + x
	if 9999999 < uint32(f) {
		h = E
		f = i
		goto e
	}
	j = E
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	J = l + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(T)
	n = J
i:
	K = 1
	U = Fn9165(m, l1, K, K, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	r = g
	s = 9
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(X)
	t = s + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		r = N
		s = t
		goto j
	}
	Y = Fn9165(m, l1, 1, 20106596, 2, b+8+t+-1, 9-t)
	a = m.M
	u = Y
	goto a
b:
	o = g
	p = 9
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+p+-2))) = uint8(V)
	q = p + -1
	L = int32(uint32(o) >> 4)
	if L != 0 {
		o = L
		p = q
		goto k
	}
	W = Fn9165(m, l1, 1, 20106596, 2, b+8+q+-1, 9-q)
	a = m.M
	u = W
	goto a
f:
	F = j + -2
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((d-I*H)&G<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(S)
	k = I
	l = F
	goto g
}
func Fn8686(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, c, g, k, E, l, F, G, H, I, f, h, n, J, o int32
	var p, q, r, s, t, K, i, j, u, v, w, L, N, O, x, P int32
	var Q, R, d, y, S, T, U, V, z, A, W, e, X, Y, B, C int32
	var Z int32
	_ = J
	D = m.G0
	b = D - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto f
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = E
	G = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if G == F {
		goto h
	}
	H = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if h == 1 {
		goto i
	}
	n = h
j:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(n)
	if h != 1 {
		goto b
	}
	J = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(o)
	if o == p {
		goto k
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	if r == q {
		goto l
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[190]))
	K = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = s
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(s)
	i = q
m:
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	w = i + 4
	if r<<2 != w {
		i = w
		goto m
	}
	if K == 0 {
		goto b
	}
	Fn12725(m, t)
	a = m.M
b:
	m.G0 = f + 16
h:
	if -1 < g {
		goto n
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, O, 16907809)
	a = m.M
	d = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto e
	}
	y = b + 12
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = Fn3053(m, T, U, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	if e == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[186]))
	if X < Y {
		goto o
	}
	Fn8601(m, e)
	a = m.M
a:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	m.G0 = b + 16
	return 1
f:
	Fn4781(m, l)
	a = m.M
	goto g
i:
	n = H
	goto j
l:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(L)
	goto b
k:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if k != 0 {
		x = 0
		P = Fn3050(m, k, g, 1, x, x)
		a = m.M
		d = P
		goto c
	}
	if g == 0 {
		d = 20275416
		goto c
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, R, 16907861)
	a = m.M
	d = Q
	goto c
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn8749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, d, e, k, l, n, f, o, x, p, g, h, q, r, b int32
	var s, t, u, i, y, z, A, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 20193232 {
		goto c
	}
	j = 20193232
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto e
	}
	e = c
f:
	if e != j {
		goto g
	}
	h = 1
d:
	if h != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[192]))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = q + 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
i:
	b = Fn12723(m, 8)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 20193232
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		t = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		return
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
j:
	if l1 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 20193232 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if y&536870912 != 0 {
		goto a
	}
	z = Fn2627(m, i, 20193232)
	a = m.M
	if z != 0 {
		goto a
	}
k:
	Fn4147(m, 16960634, 4611)
	a = m.M
	v = -1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	return
b:
	h = g
	goto d
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if n < 1 {
		g = l
		goto b
	}
	f = d + 16
	o = n
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == j {
		goto n
	}
	p = o + -1
	if p == 0 {
		g = l
		goto b
	}
	f = f + 4
	o = p
	goto m
o:
	g = 0
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if k != 0 {
		e = k
		goto f
	}
	goto o
n:
	h = 1
	goto d
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = A
	goto l
}
func Fn8831(m *base.Module, l0 int32) {
	a := m.M
	var f, c, d, g, h, i, j, o, b, e, k, p, q, r, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 2 {
		goto a
	}
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		Fn2144(m, c)
		a = m.M
		return
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto e
	}
	m.T0[k].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto a
	}
	Fn12726(m, e)
	a = m.M
	return
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[186]))
	if !(q < r) {
		Fn8601(m, b)
		a = m.M
		return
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn8979(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, e, z, A, B, C, d, f, l, D, n, o, p, q, r int32
	var s, E, g, h, t, u, v, F, w, G, H, i, j, I, J, x int32
	var K, L, N, c, O, P, Q, R, k int32
	_, _ = D, P
	y = m.G0
	b = y - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[186]))
	if e <= -1 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = e + 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(l)
	if f != 1 {
		goto a
	}
	D = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[189]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[190]))
	E = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = r
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(r)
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
	Fn2144(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12725(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	w = b + 12
	Fn8795(m, w, l0+36)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(w)
	Fn8591(m, b, 17041292, b+24)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G != 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, H)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < j {
		goto k
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, J, 16907809)
	a = m.M
	c = I
b:
	if c != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)))
		if O != 0 {
			Fn12726(m, i)
			a = m.M
		}
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = Q + -1
		m.G0 = b + 32
		return c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G0
	k = R - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(F)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		x = 0
		K = Fn3050(m, i, j, 1, x, x)
		a = m.M
		c = K
		goto b
	}
	if j == 0 {
		c = 20275416
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, N, 16907861)
	a = m.M
	c = L
	goto b
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, n, o, p, e, q, r, s, t, u, f int32
	var v, w, x, g, y, z, A, B, c int32
	var h int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch j {
	default:
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
		d = b + 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		h = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4664))<<(uint(h)%64) | base.I64_extend_i32_u(d)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4665))<<(uint(h)%64) | base.I64_extend_i32_u(b+12)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn8682(m, l, n, 17041736, b+16)
		a = m.M
		c = o
	case 1:
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[193])))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[194]))))
		s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		t = *(*int32)(unsafe.Add(a, uint32(s)+12))
		u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, p, q, r)
		a = m.M
		c = u
	case 2:
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		w = *(*int32)(unsafe.Add(a, uint32(f)+4))
		x = Fn8815(m, l1, v, w)
		a = m.M
		c = x
	case 3:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		z = *(*int32)(unsafe.Add(a, uint32(g)+4))
		A = *(*int32)(unsafe.Add(a, uint32(z)+16))
		B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, l1)
		a = m.M
		c = B
	}
	m.G0 = b + 32
	return c
}
func Fn9134(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, c, t, u, l, v, w, x, h, d, y int32
	var z, n, i, o, j, A, e, k, B, f int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if r == 3 {
		l = 20512832
		goto a
	}
	s = m.G0
	g = 16
	c = s - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20512792, 4622, 19579719, g, c+4)
	a = m.M
	m.G0 = c + g
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = u
a:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if q == v {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	if w == 3 {
		n = 20512832
		goto d
	}
	x = m.G0
	h = 16
	d = x - h
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b+8, 20512792, 4622, 19579719, h, d+4)
	a = m.M
	m.G0 = d + h
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = z
d:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
g:
	m.G0 = b + 48
	return
e:
	k = 16
	B = m.G0
	f = B - k
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579719
	Fn11408(m, b+k)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16963262, f+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 16
	A = m.G0
	e = A - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = 19579719
	Fn11408(m, b+j)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(e)
	Fn8594(m, 16963262, e+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
}
func Fn9170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, b, g, y, h, o, j, z, A, B, k, p, q, C, r int32
	var s, t, e, f, D, i, l, u, E, F, G, v, w, c, d int32
	var H, I, J, K int64
	x = m.G0
	n = 48
	b = x - n
	m.G0 = b
	g = b + 8
	y = m.G0
	h = y - n
	m.G0 = h
	o = Fn2163(m, l1)
	a = m.M
	if -1 < o {
		goto b
	}
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, _consts[196]))
	if A == 2 {
		goto d
	}
	Fn8564(m, h+47)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, _consts[197]))
	if z == B {
		goto e
	}
	Fn8565(m, h+8, j)
	a = m.M
f:
	k = h + 8
	H = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	q = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(q)
	m.G0 = h + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if r != 0 {
		goto i
	}
	s = 19642217
j:
	if r != 0 {
		goto k
	}
	t = 5
l:
	c = s
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	m.G0 = b + 48
	return
e:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(base.B2i32(o != p))
	q = p
	goto g
c:
	Fn8566(m, h+8)
	a = m.M
	goto f
h:
	e = 19642217
	f = 5
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		c = e
		d = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto n
	}
	m.T0[u].(func(*base.Module, int32))(m, l)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if E == 0 {
		c = e
		d = f
		goto a
	}
	Fn12726(m, l)
	a = m.M
	c = e
	d = f
	goto a
i:
	s = 19642222
	goto j
k:
	t = 4
	goto l
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	if !(F < G) {
		Fn8601(m, i)
		a = m.M
		c = e
		d = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		c = e
		d = f
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		c = e
		d = f
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = e
	d = f
	goto a
}
func Fn9297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, u, P, c, g, v, w, x, y, z, A, B, Q, R, C int32
	var h, D, E, F, G, H, S, i, I, T, j, J, U, k, V, l int32
	var W, n, X, o, Y, p int32
	var d, e, K, q, f, r, Z, s, L, aa, t, N int64
	O = m.G0
	b = O - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(d) < 1000 {
		h = 20
		f = d
		goto d
	}
	g = 20
	e = d
e:
	v = c + 12 + g
	w = -4
	K = 10000
	q = base.I64_div_u_s(e, K)
	x = base.I32_wrap_i64(e - q*K)
	y = 65535
	z = 100
	A = base.I32_div_u_s(x&y, z)
	B = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(B)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((x-A*z)&y<<(uint(B)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(R)
	C = g + w
	if 9999999 < uint64(e) {
		g = C
		e = q
		goto e
	}
	h = C
	f = q
d:
	if uint64(f) <= 9 {
		i = h
		r = f
		goto f
	}
	D = h + -2
	E = base.I32_wrap_i64(f)
	F = 65535
	G = 100
	H = base.I32_div_u_s(E&F, G)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((E-H*G)&F<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+D))) = uint16(S)
	i = D
	r = base.I64_extend_i32_u(H)
f:
	if d == 0 {
		goto g
	}
	if r == 0 {
		j = i
		goto h
	}
g:
	I = i + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(r)<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+I))) = uint8(T)
	j = I
h:
	J = 1
	U = Fn9165(m, l1, J, J, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = U
a:
	m.G0 = b + 16
	return p
c:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = 17
	t = aa
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+-2))) = uint8(X)
	o = n + -1
	N = int64(uint64(t) >> 4)
	if N != 0 {
		n = o
		t = N
		goto i
	}
	Y = Fn9165(m, l1, 1, 20106596, 2, b+o+-1, 17-o)
	a = m.M
	p = Y
	goto a
b:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = 17
	s = Z
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+-2))) = uint8(V)
	l = k + -1
	L = int64(uint64(s) >> 4)
	if L != 0 {
		k = l
		s = L
		goto j
	}
	W = Fn9165(m, l1, 1, 20106596, 2, b+l+-1, 17-l)
	a = m.M
	p = W
	goto a
}
func Fn9319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, v, d, P, c, w, g, h, f, x, y, z, i, A, B int32
	var C, D, E, Q, R, F, j, e, G, H, I, J, S, k, l, K int32
	var T, n, U, V, o, p, W, q, L, X, r, s, Y, t, N, Z int32
	var u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	w = d >> 31
	g = d ^ w - w
	if uint32(g) < 1000 {
		j = 10
		e = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(R)
	F = h + y
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	e = i
d:
	if 9 < uint32(e) {
		goto f
	}
	k = j
	l = e
g:
	if d == 0 {
		goto h
	}
	if l == 0 {
		n = k
		goto i
	}
h:
	K = k + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(T)
	n = K
i:
	U = Fn9165(m, l1, int32(uint32(d^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	r = d
	s = 9
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(Y)
	t = s + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		r = N
		s = t
		goto j
	}
	Z = Fn9165(m, l1, 1, 20106596, 2, b+8+t+-1, 9-t)
	a = m.M
	u = Z
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = V
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(W)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	X = Fn9165(m, l1, 1, 20106596, 2, b+8+q+-1, 9-q)
	a = m.M
	u = X
	goto a
f:
	G = j + -2
	H = 65535
	I = 100
	J = base.I32_div_u_s(e&H, I)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((e-J*I)&H<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(S)
	k = G
	l = J
	goto g
}
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, j, k, l, e, n, o, p, q, r, y, z, s, f, b int32
	var t, u, v, w, A, g, h, x, B, i int32
	if uint32(l1) < 1000 {
		f = 10
		b = l1
		goto a
	}
	d = 10
	c = l1
b:
	j = l2 + d
	k = -4
	l = 10000
	e = base.I32_div_u_s(c, l)
	n = c - e*l
	o = 65535
	p = 100
	q = base.I32_div_u_s(n&o, p)
	r = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q<<(uint(r)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(y)
	z = int32(*(*uint16)(unsafe.Add(a, uint32((n-q*p)&o<<(uint(r)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(j+-2))) = uint16(z)
	s = d + k
	if 9999999 < uint32(c) {
		d = s
		c = e
		goto b
	}
	f = s
	b = e
a:
	if 9 < uint32(b) {
		goto c
	}
	g = f
	h = b
d:
	if l1 == 0 {
		goto e
	}
	if h == 0 {
		i = g
		goto f
	}
e:
	x = g + -1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(l2+x))) = uint8(B)
	i = x
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 10 - i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2 + i
	return
c:
	t = f + -2
	u = 65535
	v = 100
	w = base.I32_div_u_s(b&u, v)
	A = int32(*(*uint16)(unsafe.Add(a, uint32((b-w*v)&u<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(l2+t))) = uint16(A)
	g = t
	h = w
	goto d
}
func Fn9472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, o, e, p, q, c, f, g, r, s, t, u, h int32
	var v, w, d, i, j int32
	var x, y, z, A, B, C int64
	_ = k
	k = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	n = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if n == 2 {
		h = 20514148
	} else {
		o = 20514144
		e = b + 48
		p = 0
		q = m.G0
		c = q - 32
		m.G0 = c
		f = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = p
		g = Fn4272(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
		r = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
		y = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
		s = *(*int32)(unsafe.Add(a, _consts[199]))
		if s != 2 {
			Fn8670(m, o, c+8)
			a = m.M
		} else {
			Fn4273(m, g)
			a = m.M
			t = 0
			*(*int32)(unsafe.Add(a, _consts[186])) = f
			u = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
			if u == t {
			} else {
				Fn8563(m)
				a = m.M
			}
		}
		m.G0 = c + 32
		h = 20514148
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+8, v, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		Fn9226(m, l0, b+48, l2, l3)
		a = m.M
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
	} else {
		z = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, o, e, p, q, c, f, g, r, s, t, u, h int32
	var v, w, d, i, j int32
	var x, y, z, A, B, C int64
	_ = k
	k = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	n = *(*int32)(unsafe.Add(a, _consts[201]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if n == 2 {
		h = 20514212
	} else {
		o = 20514208
		e = b + 48
		p = 0
		q = m.G0
		c = q - 32
		m.G0 = c
		f = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = p
		g = Fn4272(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
		r = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
		y = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
		s = *(*int32)(unsafe.Add(a, _consts[201]))
		if s != 2 {
			Fn8670(m, o, c+8)
			a = m.M
		} else {
			Fn4273(m, g)
			a = m.M
			t = 0
			*(*int32)(unsafe.Add(a, _consts[186])) = f
			u = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
			if u == t {
			} else {
				Fn8563(m)
				a = m.M
			}
		}
		m.G0 = c + 32
		h = 20514212
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+8, v, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		Fn9226(m, l0, b+48, l2, l3)
		a = m.M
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
	} else {
		z = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn9478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, b, n, o, e, p, q, c, f, g, r, s, t, u, h int32
	var v, w, d, i, j int32
	var x, y, z, A, B, C int64
	_ = k
	k = 0
	l = m.G0
	b = l - 64
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, _consts[202]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	n = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if n == 2 {
		h = 20512932
	} else {
		o = 20512928
		e = b + 48
		p = 0
		q = m.G0
		c = q - 32
		m.G0 = c
		f = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = p
		g = Fn4272(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
		r = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
		y = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
		s = *(*int32)(unsafe.Add(a, _consts[203]))
		if s != 2 {
			Fn8670(m, o, c+8)
			a = m.M
		} else {
			Fn4273(m, g)
			a = m.M
			t = 0
			*(*int32)(unsafe.Add(a, _consts[186])) = f
			u = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
			if u == t {
			} else {
				Fn8563(m)
				a = m.M
			}
		}
		m.G0 = c + 32
		h = 20512932
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+8, v, h)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		Fn9226(m, l0, b+48, l2, l3)
		a = m.M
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
	} else {
		z = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
		A = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
		C = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 64
	return
}
func Fn9481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, c, q, P, d, r, Q, R, S, t, u, e, T, v, w, U int32
	var x, V, y, z, W, A, B, C, X, h, D, E, F, i, j, k int32
	var G, Y, Z, H, l, aa, ab, ac, ad, f, I, J, ae, af, ag, ah int32
	var ai, n, K, aj, L, b, ak, g, o, N, p, s int32
	var al, am, an, ao, ap, aq, ar, as int64
	_ = W
	O = m.G0
	c = O - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = c + 12
	P = m.G0
	d = P - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 20193232 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if Q&536870912 != 0 {
		goto a
	}
	R = Fn2627(m, r, 20193232)
	a = m.M
	if R != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
d:
	m.G0 = d + 16
	if k < 0 {
		goto i
	}
	if k != 0 {
		goto j
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	s = G
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 64
	return
f:
	p = c + 24
	ap = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	s = 1
	goto e
k:
	g = c + 24
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto l
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = c + 24
	K = 0
	aj = m.G0
	L = 48
	b = aj - L
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(K)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ak)
	Fn11411(m, b+36, b+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = ao
	m.G0 = b + L
	goto f
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	s = 0
	goto e
i:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Z + 88
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	if l == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[196]))
	if ab == 2 {
		goto n
	}
	ac = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = ac
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 63
	ae = *(*int32)(unsafe.Add(a, _consts[196]))
	if ae != 2 {
		goto o
	}
	Fn4273(m, J)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = I
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if ag == af {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = f + 16
n:
	ah = *(*int32)(unsafe.Add(a, _consts[197]))
	if aa != ah {
		goto m
	}
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	S = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if S != 20225472 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if t != -1 {
		C = t
		goto h
	}
p:
	u = Fn2165(m, l2)
	a = m.M
	if u != -1 {
		C = u
		goto h
	}
	e = Fn4125(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if T == v {
		goto q
	}
	Fn4105(m, e)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	k = -1
	goto d
h:
	X = Fn1781(m, l1, l2, C, d+12)
	a = m.M
	if X != -3 {
		goto r
	}
	i = 0
	j = -1
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	k = j
	goto d
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if w != 20193232 {
		goto s
	}
	y = 17036955
	z = v
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	W = Fn4103(m, z, y, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
s:
	U = Fn2627(m, w, 20193232)
	a = m.M
	if U != 0 {
		goto u
	}
	x = 17036996
v:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	y = x
	z = V
	goto t
u:
	x = 17036955
	goto v
r:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		D = 0
		i = D
		j = D
		goto c
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = h
		j = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	i = h
	j = E
	goto c
o:
	Fn11406(m, f+4)
	a = m.M
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	goto f
}
func Fn9675(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, s, c, g, h, t, u, v, w, x, y int32
	var z, A, B, d, i, j, C, D, E, F, G, H, I, J, K, e int32
	var k, l, L, N, O, P, f, Q int32
	var R, S, T, U, V, W int64
	_, _, _ = o, x, G
	n = m.G0
	b = n - 16
	m.G0 = b
	switch l0 & 255 {
	default:
		o = 0
		R = *(*int64)(unsafe.Add(a, _consts[204]))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = R
		p = *(*int32)(unsafe.Add(a, _consts[205]))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if p == 2 {
			f = 20510692
		} else {
			q = 20510688
			r = 0
			s = m.G0
			c = s - 32
			m.G0 = c
			g = *(*int32)(unsafe.Add(a, _consts[186]))
			*(*int32)(unsafe.Add(a, _consts[186])) = r
			h = Fn4272(m)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
			t = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
			S = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
			u = *(*int32)(unsafe.Add(a, _consts[205]))
			if u != 2 {
				Fn8670(m, q, c+8)
				a = m.M
			} else {
				Fn4273(m, h)
				a = m.M
				v = 0
				*(*int32)(unsafe.Add(a, _consts[186])) = g
				w = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
				if w == v {
				} else {
					Fn8563(m)
					a = m.M
				}
			}
			m.G0 = c + 32
			f = 20510692
		}
	case 1:
		x = 0
		T = *(*int64)(unsafe.Add(a, _consts[206]))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = T
		y = *(*int32)(unsafe.Add(a, _consts[207]))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if y == 2 {
			f = 20510660
		} else {
			z = 20510656
			A = 0
			B = m.G0
			d = B - 32
			m.G0 = d
			i = *(*int32)(unsafe.Add(a, _consts[186]))
			*(*int32)(unsafe.Add(a, _consts[186])) = A
			j = Fn4272(m)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
			C = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
			U = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
			D = *(*int32)(unsafe.Add(a, _consts[207]))
			if D != 2 {
				Fn8670(m, z, d+8)
				a = m.M
			} else {
				Fn4273(m, j)
				a = m.M
				E = 0
				*(*int32)(unsafe.Add(a, _consts[186])) = i
				F = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
				if F == E {
				} else {
					Fn8563(m)
					a = m.M
				}
			}
			m.G0 = d + 32
			f = 20510660
		}
	case 2:
		G = 0
		V = *(*int64)(unsafe.Add(a, _consts[208]))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = V
		H = *(*int32)(unsafe.Add(a, _consts[209]))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if H == 2 {
			f = 20510676
		} else {
			I = 20510672
			J = 0
			K = m.G0
			e = K - 32
			m.G0 = e
			k = *(*int32)(unsafe.Add(a, _consts[186]))
			*(*int32)(unsafe.Add(a, _consts[186])) = J
			l = Fn4272(m)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
			L = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
			W = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
			N = *(*int32)(unsafe.Add(a, _consts[209]))
			if N != 2 {
				Fn8670(m, I, e+8)
				a = m.M
			} else {
				Fn4273(m, l)
				a = m.M
				O = 0
				*(*int32)(unsafe.Add(a, _consts[186])) = k
				P = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
				if P == O {
				} else {
					Fn8563(m)
					a = m.M
				}
			}
			m.G0 = e + 32
			f = 20510676
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.G0 = b + 16
	return Q
}
func Fn9820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19613007, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8678(m, b+8, 19595868, 6, b+4, 4688)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19774971, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630533, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19610952, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8678(m, b+8, 19595868, 6, b+4, 4688)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19774971, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630533, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19613833, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8678(m, b+8, 19613855, 10, b+4, 4851)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19774971, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630533, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, e, b, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19611255, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8678(m, b+8, 19595868, 6, b+4, 4688)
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
	m.G0 = b + 16
	return d & 1
}
func Fn9873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, e, b, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19611562, 17)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8678(m, b+8, 19611579, e, b+4, 4686)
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
	m.G0 = b + 16
	return d & 1
}
func Fn9879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, b, f, h, i, j, k, l, n, t, u, o, p, v, d int32
	var e, q, w, g, r, x int32
	s = m.G0
	c = s - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto b
	}
	f = 1
	h = 10000
	i = base.I32_div_u_s(b, h)
	j = b - i*h
	k = 65535
	l = 100
	n = base.I32_div_u_s(j&k, l)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(f)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(t)
	u = int32(*(*uint16)(unsafe.Add(a, uint32((j-n*l)&k<<(uint(f)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(u)
	d = f
	e = i
a:
	if b == 0 {
		goto c
	}
	if e == 0 {
		g = d
		goto d
	}
c:
	q = d + -1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+q))) = uint8(w)
	g = q
d:
	r = 1
	x = Fn9165(m, l1, r, r, 0, c+11+g, 5-g)
	a = m.M
	m.G0 = c + 16
	return x
b:
	if uint32(b) < 10 {
		d = 5
		e = b
		goto a
	}
	o = 100
	p = base.I32_div_u_s(b, o)
	v = int32(*(*uint16)(unsafe.Add(a, uint32((b-p*o)&65535<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(v)
	d = 3
	e = p
	goto a
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, e, f, g, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn8678(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn8678(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn8678(m, p, l11, l12, l13, l14)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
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
	m.G0 = b + 16
	return d & 1
}
func Fn9896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, v, P, c, e, w, g, h, f, x, y, z, i, A, B int32
	var C, D, E, Q, R, F, j, d, G, H, I, J, S, k, l, K int32
	var T, n, U, V, o, p, W, q, L, X, Y, r, s, Z, t, N int32
	var aa, u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(R)
	F = h + y
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(T)
	n = K
i:
	U = Fn9165(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9
	s = Y
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(Z)
	t = r + -1
	N = int32(uint32(s) >> 4)
	if N != 0 {
		r = t
		s = N
		goto j
	}
	aa = Fn9165(m, l1, 1, 20106596, 2, b+8+t+-1, 9-t)
	a = m.M
	u = aa
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = V
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(W)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	X = Fn9165(m, l1, 1, 20106596, 2, b+8+q+-1, 9-q)
	a = m.M
	u = X
	goto a
f:
	G = j + -2
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((d-J*I)&H<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(S)
	k = J
	l = G
	goto g
}
func Fn10074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, j, k, u, v, l, f, w, x, y, z, d, n, o, A int32
	var B, C, D, g, p, E, q, b, F, e, h, r, i, s, G, H int32
	var I int32
	var J, K, L, N, O, P, Q, R int64
	t = m.G0
	c = t - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn2153(m, j)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = Fn8801(m, j, c+8, G, H)
	a = m.M
	m.G0 = c + 96
	return I
d:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	l = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	if f == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[196]))
	if x == 2 {
		goto f
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = y
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 95
	A = *(*int32)(unsafe.Add(a, _consts[196]))
	if A != 2 {
		goto g
	}
	Fn4273(m, o)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = n
	C = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	D = *(*int32)(unsafe.Add(a, _consts[197]))
	if w == D {
		goto d
	}
	g = c + 56
	p = 0
	E = m.G0
	q = 48
	b = E - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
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
	m.G0 = b + q
h:
	i = c + 56
	O = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	s = 1
	goto c
e:
	e = c + 56
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto i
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
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, e, q, r, f, j, g, k, s, c, t, u int32
	var d, v, h, i int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != o {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
		s = m.G0
		c = s - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590536
		t = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19590576
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn11145(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if p == -1 {
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
			u = m.G0
			d = u - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19590479
			v = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(v)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19590520
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn11145(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
			q = Fn1785(m, l2, l1, b+8, b+12, e)
			a = m.M
			if q != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r + -1
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				j = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741824 <= j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
				}
				g = *(*int32)(unsafe.Add(a, uint32(b)+12))
				k = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < k {
					h = g
					i = f
				} else {
					*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
					h = g
					i = f
				}
			} else {
				h = l1
				i = e
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
			*(*int32)(unsafe.Add(a, uint32(l0))) = i
			m.G0 = b + 16
			return
		}
	}
}
func Fn10133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, i, e, j, f, k, g, l, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		if l1 != 0 {
			g = 20504240
			l = int32(*(*uint8)(unsafe.Add(a, _consts[210])))
			if l == 3 {
				c = g
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504240
				Fn9434(m, 20504244, b+12)
				a = m.M
				c = g
			}
		} else {
			f = 20504208
			k = int32(*(*uint8)(unsafe.Add(a, _consts[211])))
			if k == 3 {
				c = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504208
				Fn9434(m, 20504212, b+12)
				a = m.M
				c = f
			}
		}
	} else {
		if l1 != 0 {
			e = 20504232
			j = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
			if j == 3 {
				c = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504232
				Fn9434(m, 20504236, b+12)
				a = m.M
				c = e
			}
		} else {
			d = 20504200
			i = int32(*(*uint8)(unsafe.Add(a, _consts[213])))
			if i == 3 {
				c = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504200
				Fn9434(m, 20504204, b+12)
				a = m.M
				c = d
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, d, i, e, j, f, k, g, l, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 != 0 {
		if l1 != 0 {
			g = 20504256
			l = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
			if l == 3 {
				c = g
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504256
				Fn9434(m, 20504260, b+12)
				a = m.M
				c = g
			}
		} else {
			f = 20504224
			k = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
			if k == 3 {
				c = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504224
				Fn9434(m, 20504228, b+12)
				a = m.M
				c = f
			}
		}
	} else {
		if l1 != 0 {
			e = 20504248
			j = int32(*(*uint8)(unsafe.Add(a, _consts[216])))
			if j == 3 {
				c = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504248
				Fn9434(m, 20504252, b+12)
				a = m.M
				c = e
			}
		} else {
			d = 20504216
			i = int32(*(*uint8)(unsafe.Add(a, _consts[217])))
			if i == 3 {
				c = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20504216
				Fn9434(m, 20504220, b+12)
				a = m.M
				c = d
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, h, d, i, j, b, e, f int32
	var k, l int64
	g = m.G0
	c = g - 16
	m.G0 = c
	Fn10167(m, c, l2, l3, 0, l4)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 2 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[218])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[219]))))
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
c:
	f = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 16
	return
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
}
func Fn10273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, j, g, k, l, n, o, h, x, e, f, y, z, p, c int32
	var q, r, s, t, i, u, A, v, B, d int32
	var C, D, E int64
	w = m.G0
	b = w - 48
	m.G0 = b
	Fn10363(m, b+8, l1, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 48
	return
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g != 0 {
		h = g
		goto a
	}
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < o {
		h = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = o + 1
	h = n
a:
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	if f == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = z + -1
	Fn2197(m, f)
	a = m.M
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = c + -4
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | A&3
	v = q + 3824
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	d = c
h:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
b:
	d = 0
	goto h
f:
	p = Fn4222(m, 20216096, 3)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	goto b
	goto b
}
func Fn10390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, g, B, C, o, h, D, E, F, G, d, p, q, H, I int32
	var J, K, i, r, L, s, b, N, t, e, j, u, O, k, P, f int32
	var v, l, Q, R, S, n, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	A = m.G0
	c = A - 48
	m.G0 = c
	g = Fn2159(m, l1, l2, 1)
	a = m.M
	if g != 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	o = C + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	if E == 2 {
		goto e
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = F
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[196]))
	if H != 2 {
		goto f
	}
	Fn4273(m, q)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = p
	J = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if J == I {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
e:
	K = *(*int32)(unsafe.Add(a, _consts[197]))
	if D == K {
		goto g
	}
	i = c + 8
	r = 0
	L = m.G0
	s = 48
	b = L - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	m.G0 = b + s
h:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	k = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
a:
	m.G0 = c + 48
	return
g:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	f = P - 48
	m.G0 = f
	v = Fn2163(m, g)
	a = m.M
	if -1 < v {
		goto i
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, _consts[196]))
	if R == 2 {
		goto k
	}
	Fn8564(m, f+47)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, _consts[197]))
	if Q == S {
		goto l
	}
	Fn8565(m, f+8, l)
	a = m.M
m:
	n = f + 8
	ab = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	x = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	m.G0 = f + 48
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
d:
	t = 8
	e = c + t
	j = Fn12722(m, t)
	a = m.M
	if j != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto h
l:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(v != w))
	x = w
	goto n
j:
	Fn8566(m, f+8)
	a = m.M
	goto m
}
func Fn10392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, g, B, C, o, h, D, E, F, G, d, p, q, H, I int32
	var J, K, i, r, L, s, b, N, t, e, j, u, O, k, P, f int32
	var v, l, Q, R, S, n, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	A = m.G0
	c = A - 48
	m.G0 = c
	g = Fn2159(m, l1, l2, 0)
	a = m.M
	if g != 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	o = C + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	if E == 2 {
		goto e
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = F
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[196]))
	if H != 2 {
		goto f
	}
	Fn4273(m, q)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = p
	J = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if J == I {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
e:
	K = *(*int32)(unsafe.Add(a, _consts[197]))
	if D == K {
		goto g
	}
	i = c + 8
	r = 0
	L = m.G0
	s = 48
	b = L - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	m.G0 = b + s
h:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	k = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
a:
	m.G0 = c + 48
	return
g:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	f = P - 48
	m.G0 = f
	v = Fn2163(m, g)
	a = m.M
	if -1 < v {
		goto i
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, _consts[196]))
	if R == 2 {
		goto k
	}
	Fn8564(m, f+47)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, _consts[197]))
	if Q == S {
		goto l
	}
	Fn8565(m, f+8, l)
	a = m.M
m:
	n = f + 8
	ab = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	x = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	m.G0 = f + 48
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
d:
	t = 8
	e = c + t
	j = Fn12722(m, t)
	a = m.M
	if j != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto h
l:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(v != w))
	x = w
	goto n
j:
	Fn8566(m, f+8)
	a = m.M
	goto m
}
func Fn10393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, g, B, C, o, h, D, E, F, G, d, p, q, H, I int32
	var J, K, i, r, L, s, b, N, t, e, j, u, O, k, P, f int32
	var v, l, Q, R, S, n, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	A = m.G0
	c = A - 48
	m.G0 = c
	g = Fn2159(m, l1, l2, 5)
	a = m.M
	if g != 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	o = C + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	if E == 2 {
		goto e
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = F
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[196]))
	if H != 2 {
		goto f
	}
	Fn4273(m, q)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = p
	J = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if J == I {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
e:
	K = *(*int32)(unsafe.Add(a, _consts[197]))
	if D == K {
		goto g
	}
	i = c + 8
	r = 0
	L = m.G0
	s = 48
	b = L - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	m.G0 = b + s
h:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	k = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
a:
	m.G0 = c + 48
	return
g:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	f = P - 48
	m.G0 = f
	v = Fn2163(m, g)
	a = m.M
	if -1 < v {
		goto i
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, _consts[196]))
	if R == 2 {
		goto k
	}
	Fn8564(m, f+47)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, _consts[197]))
	if Q == S {
		goto l
	}
	Fn8565(m, f+8, l)
	a = m.M
m:
	n = f + 8
	ab = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	x = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	m.G0 = f + 48
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
d:
	t = 8
	e = c + t
	j = Fn12722(m, t)
	a = m.M
	if j != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto h
l:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(v != w))
	x = w
	goto n
j:
	Fn8566(m, f+8)
	a = m.M
	goto m
}
func Fn10394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, g, B, C, o, h, D, E, F, G, d, p, q, H, I int32
	var J, K, i, r, L, s, b, N, t, e, j, u, O, k, P, f int32
	var v, l, Q, R, S, n, w, x, y, z int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	A = m.G0
	c = A - 48
	m.G0 = c
	g = Fn2159(m, l1, l2, 4)
	a = m.M
	if g != 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	o = C + 88
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, _consts[196]))
	if E == 2 {
		goto e
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = F
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[196]))
	if H != 2 {
		goto f
	}
	Fn4273(m, q)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = p
	J = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if J == I {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
e:
	K = *(*int32)(unsafe.Add(a, _consts[197]))
	if D == K {
		goto g
	}
	i = c + 8
	r = 0
	L = m.G0
	s = 48
	b = L - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = W
	m.G0 = b + s
h:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	k = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
a:
	m.G0 = c + 48
	return
g:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = m.G0
	f = P - 48
	m.G0 = f
	v = Fn2163(m, g)
	a = m.M
	if -1 < v {
		goto i
	}
	l = Fn4125(m)
	a = m.M
	if l == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, _consts[196]))
	if R == 2 {
		goto k
	}
	Fn8564(m, f+47)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, _consts[197]))
	if Q == S {
		goto l
	}
	Fn8565(m, f+8, l)
	a = m.M
m:
	n = f + 8
	ab = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	x = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	m.G0 = f + 48
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
d:
	t = 8
	e = c + t
	j = Fn12722(m, t)
	a = m.M
	if j != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto h
l:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(v != w))
	x = w
	goto n
j:
	Fn8566(m, f+8)
	a = m.M
	goto m
}
func Fn10427(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, u, T, U, c, V, v, W, X, Y, w, x, Z, aa, n, ab int32
	var o, y, f, z, A, ac, ad, ae, af, ag, ah, ai, aj, ak, B, al int32
	var d, C, p, am, D, q, r, an, j, ao, E, ap, g, F, G, h int32
	var k, H, I, J, s, K, aq, ar, L, N, as, i, at, au, av, aw int32
	var ax, e, l, O, P, Q, R int32
	var t, S int64
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if T == 3 {
		goto l
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	if V != v {
		goto e
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = W
	Y = Fn4272(m)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(w)
	if w == x {
		goto m
	}
	Fn4273(m, Y)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = X
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if aa == Z {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	n = *(*int32)(unsafe.Add(a, _consts[222]))
	if 2 < uint32(n) {
		goto o
	}
	ab = Fn11390(m, n)
	a = m.M
	f = ab
p:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + -1
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if z != 1 {
		goto q
	}
	Fn11391(m, f)
	a = m.M
q:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	if t == S {
		goto r
	}
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	ac = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = A
	ad = Fn4272(m)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if ae == 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	Fn11404(m, l0+28, c+8)
	a = m.M
s:
	Fn4273(m, ad)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = ac
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if ag == af {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah != 1 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto f
	}
	m.G0 = c + 16
	B = l0 + 24
u:
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(al)+4))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
v:
	p = 0
	if d == p {
		e = p
		goto a
	}
	if b == 0 {
		e = p
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if D&67108864 == 0 {
		goto w
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	an = Fn3721(m, r, 2)
	a = m.M
	if an == q {
		goto x
	}
	j = r + 88
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Fn3052(m, 16924155)
	a = m.M
	if g == E {
		goto c
	}
	Fn4107(m, r, ap, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	h = 0
	Fn4119(m, 16924106, h)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if k == h {
		e = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		e = h
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		e = h
		goto a
	}
	Fn2144(m, k)
	a = m.M
	l = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
g:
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
	return base.B2i32(l != 0)
i:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ak != 0 {
		goto i
	}
	B = l0 + 24
	goto u
f:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11405(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn10203(m, c+8, 17063712, 20103702, 20103736)
	a = m.M
	goto j
o:
	o = n + -8
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	if y <= -1 {
		goto j
	}
	f = o
	goto p
a:
	l = e
	goto d
w:
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if as&64 != 0 {
		goto y
	}
	i = d
z:
	at = *(*int32)(unsafe.Add(a, uint32(i+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if -1 < au {
		goto b
	}
	if -1 < D {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if av&1073741824 == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if aw&64 == 0 {
		goto b
	}
	ax = Fn2627(m, i, b)
	a = m.M
	l = ax
	goto d
x:
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if J < 1 {
		e = q
		goto a
	}
	s = b + 16
	K = J
A:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = Fn4118(m, d, aq)
	a = m.M
	if ar != 0 {
		goto B
	}
	L = K + -1
	if L == 0 {
		e = q
		goto a
	}
	s = s + 4
	K = L
	goto A
B:
	l = 1
	goto d
b:
	e = base.B2i32(i == b)
	goto a
y:
	i = N
	goto z
}
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, e, h, p, c, i, f, q, r, s, t, g, u, v int32
	var w, d, x, j, y, k int32
	var z, A, B, C, D, E, F, G, H, I, J, K, l, L, N, O int64
	var P int64
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
e:
	e = b + 40
	h = 0
	p = m.G0
	c = p - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = Fn597(m, o, c+8)
	a = m.M
	if i < h {
		goto f
	}
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
a:
	m.G0 = c + 96
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch v {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	w = m.G0
	d = w - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	l = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 80
	return
i:
	k = -1
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = P
	k = j
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = c + 56
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = G
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	goto a
j:
	Fn8566(m, c+56)
	a = m.M
	goto d
k:
	Fn8565(m, c+56, f)
	a = m.M
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
f:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, _consts[196]))
	if r == 2 {
		goto l
	}
	Fn8564(m, c+95)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, _consts[197]))
	if q != s {
		goto k
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn10764(m, b, l2, b+40)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == -1 {
		goto e
	}
	goto c
	goto c
}
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, e, h, p, c, i, f, q, r, s, t, g, u, v int32
	var w, d, x, j, y, k int32
	var z, A, B, C, D, E, F, G, H, I, J, K, l, L, N, O int64
	var P int64
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
e:
	e = b + 40
	h = 0
	p = m.G0
	c = p - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = Fn597(m, o, c+8)
	a = m.M
	if i < h {
		goto f
	}
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
a:
	m.G0 = c + 96
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch v {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	w = m.G0
	d = w - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 19766048
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	l = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19766088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 80
	return
i:
	k = -1
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = P
	k = j
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = c + 56
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = G
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	goto a
j:
	Fn8566(m, c+56)
	a = m.M
	goto d
k:
	Fn8565(m, c+56, f)
	a = m.M
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
f:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, _consts[196]))
	if r == 2 {
		goto l
	}
	Fn8564(m, c+95)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, _consts[197]))
	if q != s {
		goto k
	}
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn10764(m, b, l2, b+40)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == -1 {
		goto e
	}
	goto c
	goto c
}
func Fn10481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, c, j, e, z, A, B, C, D, f, g, k, E, l, n int32
	var o, p, q, r, F, h, i, s, t, u, G, v, d, w, H, b int32
	var I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z int64
	_ = E
	x = 0
	y = m.G0
	c = y - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = x
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4764(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	z = *(*int32)(unsafe.Add(a, _consts[223]))
	if z != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20539516
	if e != 0 {
		goto f
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	v = 24
	d = c + v
	w = c + 12
	H = m.G0
	b = H - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	P = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20539516
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn8596(m, 20539512, b+68, 19577116)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4273(m, L)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = K
	O = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if O == N {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = b + 80
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if V != 1 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = j
	B = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if B == A {
		goto a
	}
	C = 0
	D = m.G0
	f = D - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if g == 1 {
		goto i
	}
	k = g
j:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(k)
	if g != 1 {
		goto b
	}
	E = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(l)
	if l == n {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[189]))
	if p == o {
		goto l
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[190]))
	F = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = q
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(q)
	h = o
m:
	i = *(*int32)(unsafe.Add(a, uint32(r+h)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	u = h + 4
	if p<<2 != u {
		h = u
		goto m
	}
	if F == 0 {
		goto b
	}
	Fn12725(m, r)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4781(m, e)
	a = m.M
	goto h
i:
	k = C
	goto j
l:
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(G)
	goto b
k:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20539516
	goto a
}
func Fn10500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, j, g, k, l, n, o, h, x, e, f, y, z, p, c int32
	var q, r, s, t, i, u, A, v, B, d int32
	var C, D, E int64
	w = m.G0
	b = w - 48
	m.G0 = b
	Fn10574(m, b+8, l1, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 48
	return
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g != 0 {
		h = g
		goto a
	}
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < o {
		h = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = o + 1
	h = n
a:
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	if f == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = z + -1
	Fn2197(m, f)
	a = m.M
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = c + -4
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | A&3
	v = q + 3824
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	d = c
h:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
b:
	d = 0
	goto h
f:
	p = Fn4222(m, 20216096, 3)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	goto b
	goto b
}
func Fn10535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, c, d, y, b, z, A, B, C, D, E, j, o, p, F, k int32
	var q, r, G, s, t, H, u, h, e, I, J, K, L, N, g, v int32
	var O, w, i, l, f, n int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	_ = F
	x = m.G0
	c = x - 48
	m.G0 = c
	d = c + 8
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z != -2147483643 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn9642(m, b, l2, A, B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != -1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = P
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
c:
	m.G0 = b + 128
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == -1 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
j:
	m.G0 = c + 48
	return
k:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto k
	}
	q = b + 112
	Fn10559(m, q, l3)
	a = m.M
	r = b + 40
	Fn10560(m, r, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	base.MemoryCopy(m, k, r, int32(72))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	goto c
g:
	j = Fn12722(m, 72)
	a = m.M
	if j == 0 {
		goto l
	}
	o = b + 112
	Fn10559(m, o, l3)
	a = m.M
	p = b + 40
	Fn10560(m, p, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = -1
	F = 0
	Q = *(*int64)(unsafe.Add(a, _consts[224]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[225]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, _consts[226]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, _consts[227]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, _consts[228]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	base.MemoryCopy(m, j, p, int32(72))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	goto c
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch H {
	default:
	case 1:
		goto m
	case 2:
		u = s
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != -2 {
		goto n
	}
	n = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto j
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(u)
	goto e
m:
	if s&255 != 0 {
		goto e
	}
	u = 0
	goto d
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if -1 < e {
		goto p
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, J, 16907759)
	a = m.M
	f = I
a:
	if f == 0 {
		goto o
	}
	if t < 1 {
		n = f
		goto f
	}
	Fn12726(m, h)
	a = m.M
	n = f
	goto f
p:
	if h == 0 {
		goto q
	}
	if e == 1 {
		K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		f = K*24 + 20268852
		goto a
	}
q:
	if e == 0 {
		f = 20268832
		goto a
	}
	if !(uint32(e) < 2147483631) {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, N, 16928966)
		a = m.M
		f = L
		goto a
	}
	g = Fn2372(m, e+17)
	a = m.M
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = v + 1
s:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = e
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e+16))) = uint8(O)
	i = g
t:
	if h == 0 {
		l = i
		goto b
	}
	if e == 0 {
		l = i
		goto b
	}
	base.MemoryCopy(m, i+16, h, e)
	f = i
	goto a
b:
	f = l
	goto a
r:
	w = Fn4137(m)
	a = m.M
	if w != 0 {
		i = w
		goto t
	}
	l = 0
	goto b
}
func Fn10564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, c, b, r, s, y, z, f, A, g, h, j, t, d, u, B int32
	var k, l, n, o, v, p, w, i, q, e int32
	var C, D, E, F, G, H, I, J int64
	var K float64
	x = m.G0
	c = x - 32
	m.G0 = c
	b = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < 0 {
		goto f
	}
	s = 3
g:
	switch s {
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
	Fn10560(m, c, c+16)
	a = m.M
	if l4 != 0 {
		goto o
	}
	q = 1
b:
	e = Fn12723(m, 48)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = J
	m.G0 = c + 32
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
c:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
	if w < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
	if 0 <= v {
		goto q
	}
	goto c
l:
	t = -1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != t {
		goto t
	}
	l = u
	n = t
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f != 0 {
		goto u
	}
	j = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(y)
	goto a
f:
	s = r ^ -2147483648
	goto g
u:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto s
	}
	if g == 0 {
		j = h
		goto e
	}
	base.MemoryCopy(m, h, A, g)
	j = h
	goto e
t:
	if d == 0 {
		l = 1
		n = 0
		goto d
	}
	k = Fn12722(m, d)
	a = m.M
	if k == 0 {
		goto r
	}
	if d == 0 {
		goto v
	}
	base.MemoryCopy(m, k, u, d)
v:
	l = k
	n = d
	goto d
p:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = Fn12723(m, l4)
	a = m.M
	if i == 0 {
		goto w
	}
	if l4 == 0 {
		q = i
		goto b
	}
	base.MemoryCopy(m, i, l3, l4)
	q = i
	goto b
}
func Fn10572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, c, v, w, x, j, f, y, z, A, B, d, k, l, C, D int32
	var E, F, g, n, G, o, b, H, p, e, h, q, i, r, s int32
	var I, J, K, L, N, O, P, Q, t int64
	u = m.G0
	c = u - 48
	m.G0 = c
	v = Fn2180(m, l1, l2, l3, 0)
	a = m.M
	if v != -1 {
		t = 0
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	j = x + 88
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if f == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, _consts[196]))
	if z == 2 {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = A
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	C = *(*int32)(unsafe.Add(a, _consts[196]))
	if C != 2 {
		goto f
	}
	Fn4273(m, l)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = k
	E = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if E == D {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
e:
	F = *(*int32)(unsafe.Add(a, _consts[197]))
	if y == F {
		goto g
	}
	g = c + 8
	n = 0
	G = m.G0
	o = 48
	b = G - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11411(m, b+36, b+47)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	m.G0 = b + o
h:
	i = c + 8
	N = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	t = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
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
	m.G0 = c + 48
	return
g:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 8
	e = c + p
	h = Fn12722(m, p)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	goto h
}
func Fn10632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, j, u, k, v, w, l, f, x, y, z, A, d, n, o int32
	var B, C, D, E, g, p, F, q, b, G, e, h, r, i, s, H int32
	var I, J, K int32
	var L, N, O, P, Q, R, S, T int64
	t = m.G0
	c = t - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn2153(m, u)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = Fn8801(m, H, c+8, I, J)
	a = m.M
	m.G0 = c + 96
	return K
d:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	l = w + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, _consts[196]))
	if y == 2 {
		goto f
	}
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = z
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 95
	B = *(*int32)(unsafe.Add(a, _consts[196]))
	if B != 2 {
		goto g
	}
	Fn4273(m, o)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = n
	D = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if D == C {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	E = *(*int32)(unsafe.Add(a, _consts[197]))
	if x == E {
		goto d
	}
	g = c + 56
	p = 0
	F = m.G0
	q = 48
	b = F - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(G)
	Fn11411(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	m.G0 = b + q
h:
	i = c + 56
	Q = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	s = 1
	goto c
e:
	e = c + 56
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto i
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
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn10660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, j, g, k, l, n, o, h, x, e, f, y, z, p, c int32
	var q, r, s, t, i, u, A, v, B, d int32
	var C, D, E int64
	w = m.G0
	b = w - 48
	m.G0 = b
	Fn10721(m, b+8, l1, l2, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 48
	return
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g != 0 {
		h = g
		goto a
	}
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < o {
		h = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = o + 1
	h = n
a:
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	if f == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = z + -1
	Fn2197(m, f)
	a = m.M
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = c + -4
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | A&3
	v = q + 3824
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	d = c
h:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
b:
	d = 0
	goto h
f:
	p = Fn4222(m, 20216096, 3)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	goto b
	goto b
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, p, b, q, g, x, d, y, c, k, l, z, A, B, r, s int32
	var C, t, i, e, D, E, F, G, H, h, u, I, v, j, n, f int32
	var o int32
	var J, K, L, N, O, P, Q, R, S, T, U int64
	w = m.G0
	p = 48
	b = w - p
	m.G0 = b
	q = 8
	g = b + q
	x = m.G0
	d = x - p
	m.G0 = d
	Fn9642(m, d+q, l2, l3, l4)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == -1 {
		goto g
	}
	c = Fn12722(m, 72)
	a = m.M
	if c == 0 {
		goto h
	}
	if l4 == 0 {
		l = 1
		goto c
	}
	k = Fn12722(m, l4)
	a = m.M
	if k == 0 {
		goto i
	}
	if l4 == 0 {
		l = k
		goto c
	}
	base.MemoryCopy(m, k, l3, l4)
	l = k
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	J = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967296
j:
	m.G0 = d + 48
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == -1 {
		goto k
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
l:
	m.G0 = b + 48
	return
i:
	Fn8633(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	P = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = P
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto j
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch C {
	default:
	case 1:
		goto m
	case 2:
		t = r
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != -2 {
		goto n
	}
	o = i
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto l
d:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(t)
	goto e
m:
	if r&255 != 0 {
		goto e
	}
	t = 0
	goto d
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < e {
		goto p
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, E, 16907759)
	a = m.M
	f = D
a:
	if f == 0 {
		goto o
	}
	if s < 1 {
		o = f
		goto f
	}
	Fn12726(m, i)
	a = m.M
	o = f
	goto f
p:
	if i == 0 {
		goto q
	}
	if e == 1 {
		F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		f = F*24 + 20268852
		goto a
	}
q:
	if e == 0 {
		f = 20268832
		goto a
	}
	if !(uint32(e) < 2147483631) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, H, 16928966)
		a = m.M
		f = G
		goto a
	}
	h = Fn2372(m, e+17)
	a = m.M
	if h == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < u {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = u + 1
s:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(I)
	j = h
t:
	if i == 0 {
		n = j
		goto b
	}
	if e == 0 {
		n = j
		goto b
	}
	base.MemoryCopy(m, j+16, i, e)
	f = j
	goto a
b:
	f = n
	goto a
r:
	v = Fn4137(m)
	a = m.M
	if v != 0 {
		j = v
		goto t
	}
	n = 0
	goto b
}
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, l, F, G, n, H, I, J, K, L, o, p, q, r, j int32
	var s, N, t, O, P, k, Q, R, u, f, S, T, U, V, d, v int32
	var w, W, X, Y, Z, g, x, aa, y, b, ab, z, e, h, A, i int32
	var B, C int32
	var ac, ad, ae, af, ag, ah, ai, aj, D int64
	E = m.G0
	c = E - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 20213584 {
		goto f
	}
	F = Fn2627(m, l, 20213584)
	a = m.M
	if F == 0 {
		goto g
	}
f:
	G = Fn2470(m, l1, l2)
	a = m.M
	k = G
b:
	if -1 < k {
		D = 0
		goto h
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	u = R + 88
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, _consts[196]))
	if T == 2 {
		goto j
	}
	U = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = U
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	W = *(*int32)(unsafe.Add(a, _consts[196]))
	if W != 2 {
		goto k
	}
	Fn4273(m, w)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = v
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if Y == X {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
j:
	Z = *(*int32)(unsafe.Add(a, _consts[197]))
	if S == Z {
		goto l
	}
	g = c + 8
	x = 0
	aa = m.G0
	y = 48
	b = aa - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(x)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ab)
	Fn11411(m, b+36, b+47)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = af
	m.G0 = b + y
m:
	i = c + 8
	ag = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	D = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	if C != 0 {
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
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20214160 {
		goto n
	}
	H = Fn2627(m, n, 20214160)
	a = m.M
	if H == 0 {
		goto e
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 20214160 {
		goto a
	}
	K = Fn4225(m, l1)
	a = m.M
	if K != 0 {
		goto a
	}
	L = Fn4225(m, l2)
	a = m.M
	if L == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	j = l1 + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	s = l1 + -4
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | N&3
	t = o + 3824
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = j
a:
	P = Fn2470(m, l1, l2)
	a = m.M
	k = P
	goto b
e:
	Fn4147(m, 16960608, 3121)
	a = m.M
	k = -1
	goto b
i:
	z = 8
	e = c + z
	h = Fn12722(m, z)
	a = m.M
	if h != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, d+4)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(A)
	goto m
}
func Fn10838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, j, g, k, l, n, o, h, x, e, f, y, z, p, c int32
	var q, r, s, t, i, u, A, v, B, d int32
	var C, D, E int64
	w = m.G0
	b = w - 48
	m.G0 = b
	Fn10902(m, b+8, l1, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == -1 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
d:
	m.G0 = b + 48
	return
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if g != 0 {
		h = g
		goto a
	}
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if 1073741823 < o {
		h = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = o + 1
	h = n
a:
	x = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	if f == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = z + -1
	Fn2197(m, f)
	a = m.M
	c = f
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = c + -4
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | A&3
	v = q + 3824
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	d = c
h:
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
b:
	d = 0
	goto h
f:
	p = Fn4222(m, 20216096, 3)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	goto b
	goto b
}
func Fn10852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, b, d, e, l int32
	var n, f, g, h, i, j int64
	_ = l
	k = m.G0
	c = k - 48
	m.G0 = c
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		e = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		l = 0
		f = *(*int64)(unsafe.Add(a, _consts[229]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, _consts[230]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, _consts[231]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		i = *(*int64)(unsafe.Add(a, _consts[232]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		j = *(*int64)(unsafe.Add(a, _consts[233]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn10859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, b, d, e, l int32
	var n, f, g, h, i, j int64
	_ = l
	k = m.G0
	c = k - 48
	m.G0 = c
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		e = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		n = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		l = 0
		f = *(*int64)(unsafe.Add(a, _consts[234]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, _consts[235]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, _consts[236]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		i = *(*int64)(unsafe.Add(a, _consts[237]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		j = *(*int64)(unsafe.Add(a, _consts[238]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn10872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, j, k, r, l, f, c, s, t, u, v, w, e, n int32
	var x, o, g, h, d, i int32
	var y, z, A, B, C int64
	p = m.G0
	b = p - 48
	m.G0 = b
	Fn10910(m, b+8, l3, l4, l2)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
g:
	m.G0 = b + 48
	return
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+38)))
	switch r {
	default:
	case 1:
		goto h
	case 2:
		l = j
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != -2 {
		goto i
	}
	i = f
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto g
c:
	*(*uint8)(unsafe.Add(a, uint32(l5)+38)) = uint8(l)
	goto d
h:
	if j&255 != 0 {
		goto d
	}
	l = 0
	goto c
j:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < c {
		goto k
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, t, 16907759)
	a = m.M
	d = s
a:
	if d == 0 {
		goto j
	}
	if k < 1 {
		i = d
		goto e
	}
	Fn12726(m, f)
	a = m.M
	i = d
	goto e
k:
	if f == 0 {
		goto l
	}
	if c == 1 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = u*24 + 20268852
		goto a
	}
l:
	if c == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(c) < 2147483631) {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, w, 16928966)
		a = m.M
		d = v
		goto a
	}
	e = Fn2372(m, c+17)
	a = m.M
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = n + 1
n:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(x)
	g = e
o:
	if f == 0 {
		h = g
		goto b
	}
	if c == 0 {
		h = g
		goto b
	}
	base.MemoryCopy(m, g+16, f, c)
	d = g
	goto a
b:
	d = h
	goto a
m:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		g = o
		goto o
	}
	h = 0
	goto b
}
func Fn10938(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, g, p, V, W, X, Y, l, q, y, Z, z, A, B, C, D int32
	var E, aa, r, s, F, G, H, ab, b, t, u, ac, I, ad, ae, h int32
	var v, c, af, J, n, o, e, d, ag, ah, K, L, ai, aj, ak, N int32
	var al, O, P, am, an, f, Q, R, ao, ap, aq, i, j, S, w, ar int32
	var as, T, at, au, av, k, aw, ax, ay, x int32
	_, _ = Z, aw
	U = m.G0
	g = U - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[186]))
	if p <= -1 {
		goto i
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = p + 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if W == V {
		goto j
	}
	X = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	q = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if q == 1 {
		goto k
	}
	y = q
l:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(y)
	if q != 1 {
		goto c
	}
	Z = 0
	z = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	A = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(z)
	if z == A {
		goto m
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[189]))
	if C == B {
		goto n
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[190]))
	aa = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = D
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(D)
	r = B
o:
	s = *(*int32)(unsafe.Add(a, uint32(E+r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, s)
	a = m.M
f:
	H = r + 4
	if C<<2 != H {
		r = H
		goto o
	}
	if aa == 0 {
		goto c
	}
	Fn12725(m, E)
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
	I = g + 8
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != 1 {
		goto p
	}
	J = l0 + 12
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto b
	}
	if uint32(n) < uint32(e) {
		goto b
	}
	if d == n {
		goto g
	}
	if d == 0 {
		goto r
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(o+d))))
	if ag <= -65 {
		goto b
	}
r:
	if e == n {
		goto g
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o+e))))
	if ah <= -65 {
		goto b
	}
g:
	K = e - d
	L = o + d
s:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai != 1 {
		i = t
		j = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak != 47 {
		i = t
		j = u
		goto a
	}
	N = 76
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if al == 3 {
		i = 80
		j = N
		goto a
	}
	O = 80
	P = l0 + O
	am = 0
	an = m.G0
	f = an - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = am
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if ao == 3 {
		goto t
	}
	Fn9157(m, P, f+4)
	a = m.M
h:
	m.G0 = f + 16
	i = O
	j = N
a:
	S = *(*int32)(unsafe.Add(a, uint32(b+j)))
	w = *(*int32)(unsafe.Add(a, uint32(b+i)))
	if -1 < w {
		goto u
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, as, 16907809)
	a = m.M
	k = ar
d:
	if k != 0 {
		aw = 0
		ax = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = ax + -1
		m.G0 = g + 16
		return k
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = m.G0
	x = ay - 16
	m.G0 = x
	if p != -1 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, x+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = X
	goto l
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(ab)
	goto c
m:
	Fn10203(m, l+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8634(m, o, n, d, e, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae != 0 {
		J = l0 + 20
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto e
	}
	if uint32(c) < uint32(h) {
		goto w
	}
	if h == c {
		goto e
	}
x:
	Fn8634(m, v, h, c, h, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = h - c
	L = v + c
	goto s
w:
	af = int32(*(*int8)(unsafe.Add(a, uint32(v+c))))
	if af < -64 {
		goto x
	}
	goto e
t:
	Fn4273(m, R)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = Q
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if aq == ap {
		goto h
	}
	Fn8563(m)
	a = m.M
	goto h
u:
	if S != 0 {
		T = 0
		at = Fn3050(m, S, w, 1, T, T)
		a = m.M
		k = at
		goto d
	}
	if w == 0 {
		k = 20275416
		goto d
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, av, 16907861)
	a = m.M
	k = au
	goto d
v:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, l, i, j, k, n, o, e, f, p, q, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		goto d
	}
	if b == c {
		goto a
	}
e:
	Fn11158(m, d, b, c, b, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = 1
	j = 0
	if uint32(b-c) < 3 {
		g = i
		h = j
		goto b
	}
	k = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if (n^12090|(o^47))&65535 != 0 {
		g = i
		h = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = c + 3
	if uint32(e) <= uint32(f) {
		g = i
		h = j
		goto b
	}
	if uint32(b) < uint32(e) {
		goto c
	}
	if f == 0 {
		goto f
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if p <= -65 {
		goto c
	}
f:
	if e == b {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	if q <= -65 {
		goto c
	}
g:
	g = d + f
	h = e - f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if l < -64 {
		goto e
	}
	goto a
c:
	Fn11158(m, d, b, f, e, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, c, d, f, q, h, r, s, t, u, v, i, w, x, y int32
	var z, j, e, k, l, n, g, A, B, o int32
	p = m.G0
	b = p - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(d) < uint32(f) {
		goto d
	}
	if d == f {
		goto b
	}
e:
	Fn11158(m, c, f, 0, d, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = 0
	switch d + -2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		j = h
	}
j:
	e = j
a:
	if e == 0 {
		o = h
		goto k
	}
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(k)
	n = 46
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
c:
	Fn9372(m, b, b+8)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(A) < 4 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != 757952120 {
		goto c
	}
l:
	o = base.B2i32(g != 0)
k:
	m.G0 = b + 48
	return o
d:
	q = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if q < -64 {
		goto e
	}
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	j = base.B2i32(z == 1701603686)
	goto j
g:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = c + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if (v^29559|(w^115))&65535 != 0 {
		goto n
	}
	e = 1
	goto a
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	e = base.B2i32(u == 29559)
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	e = base.B2i32(s^1886680168|(t^115) == 0)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1886680168 {
		goto m
	}
	e = 1
	goto a
n:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.B2i32((x^29798|(y^112))&65535 == 0)
	goto a
}
func Fn10956(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, i, a, c, d, j, k, e, l, n, f, g int32
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == 1 {
		goto e
	}
	f = 0
	g = 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	return
e:
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	a = i + 1
	c = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if j != 0 {
		goto f
	}
	if a == 0 {
		goto b
	}
	if uint32(a) < uint32(c) {
		goto g
	}
	if c == a {
		goto b
	}
h:
	Fn11158(m, d, c, a, c, 20105264)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if uint32(e) < uint32(a) {
		goto a
	}
	if uint32(c) < uint32(e) {
		goto a
	}
	if c == a {
		goto d
	}
	if a == 0 {
		goto i
	}
	l = int32(*(*int8)(unsafe.Add(b, uint32(d+a))))
	if l <= -65 {
		goto a
	}
i:
	if e == c {
		goto d
	}
	n = int32(*(*int8)(unsafe.Add(b, uint32(d+e))))
	if n <= -65 {
		goto a
	}
d:
	f = d + a
	g = e - a
	goto c
b:
	f = d + a
	g = c - a
	goto c
g:
	k = int32(*(*int8)(unsafe.Add(b, uint32(d+a))))
	if k < -64 {
		goto h
	}
	goto b
a:
	Fn11158(m, d, c, a, e, 20106344)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10984(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, e, z, A, B, C, d, f, l, D, n, o, p, q, r int32
	var s, E, g, h, t, u, v, F, w, G, H, i, j, I, J, x int32
	var K, L, N, c, O, P, Q, R, k int32
	_, _ = D, P
	y = m.G0
	b = y - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[186]))
	if e <= -1 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = e + 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(l)
	if f != 1 {
		goto a
	}
	D = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[189]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[190]))
	E = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = r
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(r)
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
	Fn2144(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12725(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	w = b + 12
	Fn8944(m, w, l0+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(w)
	Fn8591(m, b, 17040534, b+24)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(G < 1) {
		H = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12726(m, H)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < j {
		goto k
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, J, 16907809)
	a = m.M
	c = I
b:
	if c != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(b)))
		if O != 0 {
			Fn12726(m, i)
			a = m.M
		}
		P = 0
		Q = *(*int32)(unsafe.Add(a, _consts[186]))
		*(*int32)(unsafe.Add(a, _consts[186])) = Q + -1
		m.G0 = b + 32
		return c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = m.G0
	k = R - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(F)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		x = 0
		K = Fn3050(m, i, j, 1, x, x)
		a = m.M
		c = K
		goto b
	}
	if j == 0 {
		c = 20275416
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, N, 16907861)
	a = m.M
	c = L
	goto b
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19623687, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8678(m, b+8, 20087290, 3, b+4, 4870)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19774971, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630533, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, w, x, n, e, g, o, y, h, z, f, i, p, A, q, j int32
	var B, C, D, E, F, k, r, s, G, H, b, I, c, J, d int32
	var t, u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) <= uint32(l2) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+l2*20)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	g = x
c:
	if uint32(e) <= uint32(g) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+g<<3)+4))
	if o != 0 {
		g = o
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e != y {
		k = n
		goto a
	}
	h = l1 + 36
	z = m.G0
	f = z - 16
	m.G0 = f
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = p << 1
	if uint32(i) < uint32(q) {
		goto e
	}
	j = i
f:
	Fn11030(m, f+i, p, A, j, 4, 8)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B != 1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, C, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G0
	d = J - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19623096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	u = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19623080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e + 1
	r = k + e<<3
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = l3
	if g != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(s) <= uint32(l2) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(G+l2*20)+8)) = e
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = F
	goto a
e:
	j = q
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	m.G0 = f + 16
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(k+g<<3)+4)) = e
	goto j
i:
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	t = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19623112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, v, P, c, e, w, g, h, f, x, y, z, i, A, B int32
	var C, D, E, Q, R, F, j, d, G, H, I, J, S, k, l, K int32
	var T, n, U, V, o, p, W, q, L, X, Y, r, s, Z, t, N int32
	var aa, u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((A-D*C)&B<<(uint(E)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(R)
	F = h + y
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(T)
	n = K
i:
	U = Fn9165(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9
	s = Y
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(Z)
	t = r + -1
	N = int32(uint32(s) >> 4)
	if N != 0 {
		r = t
		s = N
		goto j
	}
	aa = Fn9165(m, l1, 1, 20106596, 2, b+8+t+-1, 9-t)
	a = m.M
	u = aa
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = V
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(W)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	X = Fn9165(m, l1, 1, 20106596, 2, b+8+q+-1, 9-q)
	a = m.M
	u = X
	goto a
f:
	G = j + -2
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((d-J*I)&H<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(S)
	k = J
	l = G
	goto g
}
func Fn11207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, a, d, k, e, l, f, n, g, o, h, i, c int32
	j = m.G0
	a = j - 32
	m.G0 = a
	if uint32(l2) < 65536 {
		e = l2
		goto b
	}
	Fn11200(m, a+24, l0, int32(uint32(l2)>>10)+-10304)
	b = m.M
	d = -1
	k = *(*int32)(unsafe.Add(b, uint32(a)+24))
	switch k + d {
	case 0, 2:
		goto d
	default:
		c = d
	}
a:
	m.G0 = a + 32
	return c
b:
	Fn11200(m, a+16, l0, e)
	b = m.M
	l = *(*int32)(unsafe.Add(b, uint32(a)+16))
	if l != 1 {
		c = -1
		goto a
	}
	if uint32(l1) < 65536 {
		g = l1
		goto c
	}
	Fn11200(m, a+8, l0, int32(uint32(l1)>>10)+-10304)
	b = m.M
	f = -1
	n = *(*int32)(unsafe.Add(b, uint32(a)+8))
	switch n + f {
	case 0, 2:
		goto e
	default:
		c = f
		goto a
	}
d:
	e = l2&1023 | -9216
	goto b
c:
	Fn11200(m, a, l0, g)
	b = m.M
	o = *(*int32)(unsafe.Add(b, uint32(a)))
	if o != 2 {
		c = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if uint32(h^55296+-1114112) < 4293855232 {
		goto f
	}
	i = h
g:
	c = i
	goto a
e:
	g = l1&1023 | -9216
	goto c
f:
	i = -1
	goto g
}
func Fn11383(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, p, e, f, q, g, b, h, k, l, n, r, c, s int32
	var o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto c
	}
	b = 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(int32(uint32(h)>>2)) <= uint32(b) {
		goto b
	}
	if uint32(h) < uint32(b) {
		goto d
	}
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
	Fn12726(m, k)
	a = m.M
	o = 4
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = d << 2
	p = *(*int32)(unsafe.Add(a, uint32(i+j+-4)))
	if p != 0 {
		b = d
		goto a
	}
	e = j
	f = d & 1073741823
g:
	if e != 0 {
		goto h
	}
	g = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	b = g
	goto a
j:
	if uint32(d) < uint32(f) {
		b = d
		goto a
	}
	g = f
	goto i
h:
	q = *(*int32)(unsafe.Add(a, uint32(i+-4+e)))
	if q == 0 {
		e = e + -4
		f = f + -1
		goto g
	}
	goto j
b:
	return
d:
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19771872
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = b << 2
	n = Fn12728(m, k, l)
	a = m.M
	if n != 0 {
		o = n
		goto f
	}
	Fn8571(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, j, k, w, x, l, f, y, z, A, B, d, n, o, C int32
	var D, E, F, g, p, G, q, b, H, I, e, h, r, s, i, t int32
	var u, J, K, L int32
	var N, O, P, Q, R, S, T, U int64
	v = m.G0
	c = v - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn2153(m, j)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	t = 0
	u = j
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = Fn8801(m, u, c+8, J, K)
	a = m.M
	m.G0 = c + 96
	return L
d:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	l = x + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	if f == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, _consts[196]))
	if z == 2 {
		goto f
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[186])) = A
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 95
	C = *(*int32)(unsafe.Add(a, _consts[196]))
	if C != 2 {
		goto g
	}
	Fn4273(m, o)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if E == D {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	F = *(*int32)(unsafe.Add(a, _consts[197]))
	if y == F {
		goto d
	}
	g = c + 56
	p = 0
	G = m.G0
	q = 48
	b = G - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11411(m, b+36, b+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	m.G0 = b + q
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = I
h:
	i = c + 56
	R = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	t = 1
	u = s
	goto c
e:
	e = c + 56
	h = Fn12722(m, 8)
	a = m.M
	if h != 0 {
		goto i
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
	s = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto j
}
func Fn11424(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, c, g, k, E, l, F, G, H, I, f, h, n, J, o int32
	var p, q, r, s, t, K, i, j, u, v, w, L, N, O, x, P int32
	var Q, R, d, y, S, T, U, V, z, A, W, e, X, Y, B, C int32
	var Z int32
	_ = J
	D = m.G0
	b = D - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto f
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = E
	G = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if G == F {
		goto h
	}
	H = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if h == 1 {
		goto i
	}
	n = h
j:
	*(*uint8)(unsafe.Add(a, _consts[187])) = uint8(n)
	if h != 1 {
		goto b
	}
	J = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(o)
	if o == p {
		goto k
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	if r == q {
		goto l
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[190]))
	K = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, _consts[191])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[189])) = s
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(s)
	i = q
m:
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	w = i + 4
	if r<<2 != w {
		i = w
		goto m
	}
	if K == 0 {
		goto b
	}
	Fn12725(m, t)
	a = m.M
b:
	m.G0 = f + 16
h:
	if -1 < g {
		goto n
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, O, 16907809)
	a = m.M
	d = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto e
	}
	y = b + 12
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	V = Fn3053(m, T, U, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	if e == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[186]))
	if X < Y {
		goto o
	}
	Fn8601(m, e)
	a = m.M
a:
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	m.G0 = b + 16
	return 1
f:
	Fn4781(m, l)
	a = m.M
	goto g
i:
	n = H
	goto j
l:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[188])) = uint8(L)
	goto b
k:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if k != 0 {
		x = 0
		P = Fn3050(m, k, g, 1, x, x)
		a = m.M
		d = P
		goto c
	}
	if g == 0 {
		d = 20275416
		goto c
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, R, 16907861)
	a = m.M
	d = Q
	goto c
e:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn11515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, u, O, c, e, g, f, v, w, x, h, y, z, A, B int32
	var C, P, Q, D, i, d, E, F, G, H, R, j, k, I, S, l int32
	var J, T, U, n, o, V, p, K, W, X, q, r, Y, s, L, Z int32
	var t int32
	N = m.G0
	b = N - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	O = m.G0
	c = O - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	x = 10000
	h = base.I32_div_u_s(f, x)
	y = f - h*x
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(P)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(Q)
	D = g + w
	if 9999999 < uint32(f) {
		g = D
		f = h
		goto e
	}
	i = D
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	I = k + -1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[185]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+I))) = uint8(S)
	l = I
i:
	J = 1
	T = Fn9165(m, l1, J, J, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = T
a:
	m.G0 = b + 16
	return t
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 9
	r = X
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[183]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+-2))) = uint8(Y)
	s = q + -1
	L = int32(uint32(r) >> 4)
	if L != 0 {
		q = s
		r = L
		goto j
	}
	Z = Fn9165(m, l1, 1, 20106596, 2, b+8+s+-1, 9-s)
	a = m.M
	t = Z
	goto a
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = U
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[182]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+-2))) = uint8(V)
	p = n + -1
	K = int32(uint32(o) >> 4)
	if K != 0 {
		n = p
		o = K
		goto k
	}
	W = Fn9165(m, l1, 1, 20106596, 2, b+8+p+-1, 9-p)
	a = m.M
	t = W
	goto a
f:
	E = i + -2
	F = 65535
	G = 100
	H = base.I32_div_u_s(d&F, G)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((d-H*G)&F<<1)+uint32(_consts[184]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+E))) = uint16(R)
	j = H
	k = E
	goto g
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, z, e, j, h, b, t, d, A, k, u, v, w, B, l, i int32
	var n, o, x, p, y, C, c, D, q, r, f, g int32
	s = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) < uint32(l2) {
		goto e
	}
	if j != 0 {
		goto f
	}
	f = -1
	g = s
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = e + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	f = -1
	g = r
	goto a
e:
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19771872
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		Fn12726(m, h)
		a = m.M
		q = l3
		r = s
		goto c
	}
	b = l4 * l2
	if uint32(l3) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	t = 4
	if uint32(t) < uint32(l3) {
		goto h
	}
	d = t
i:
	if d != 16 {
		goto j
	}
	A = Fn12723(m, b)
	a = m.M
	l = A
k:
	if l != 0 {
		goto l
	}
	n = 48
d:
	if n != 0 {
		f = l3
		g = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 0 {
		f = l3
		g = b
		goto a
	}
	x = j * l4
	if uint32(x) < uint32(b) {
		goto m
	}
	p = b
n:
	if p == 0 {
		goto o
	}
	base.MemoryCopy(m, o, h, p)
o:
	Fn12726(m, h)
	a = m.M
	q = o
	r = b
	goto c
g:
	y = Fn12728(m, h, b)
	a = m.M
	if y != 0 {
		q = y
		r = b
		goto c
	}
	f = l3
	g = b
	goto a
h:
	d = l3
	goto i
b:
	n = i
	goto d
j:
	k = 28
	if d&3 != 0 {
		i = k
		goto b
	}
	u = int32(uint32(d) >> 2)
	if u == 0 {
		i = k
		goto b
	}
	if 1 < uint32(base.I32_popcnt(u)) {
		i = k
		goto b
	}
	if !(uint32(b) <= uint32(-64-d)) {
		n = 48
		goto d
	}
	v = 16
	if uint32(v) < uint32(d) {
		goto p
	}
	w = v
q:
	B = Fn12731(m, w, b)
	a = m.M
	l = B
	goto k
p:
	w = d
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l
	i = 0
	goto b
m:
	p = x
	goto n
}
func Fn11757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, a, d, c, e, k, l, n, o, p, q, f int32
	var g, h, i int64
	j = m.G0
	a = j - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if c == e {
		*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		i = 32
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(int32(4637))<<(uint(i)%64) | base.I64_extend_i32_u(a+4)
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4968))<<(uint(i)%64) | base.I64_extend_i32_u(a+3)
		o = *(*int32)(unsafe.Add(b, uint32(l1)))
		p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		q = Fn8682(m, o, p, 16779204, a+8)
		b = m.M
		f = q
	} else {
		*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(c)
		*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(e)
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		g = 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(int32(4637))<<(uint(g)%64) | base.I64_extend_i32_u(a+4)
		h = base.I64_extend_i32_u(int32(4968)) << (uint(g) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = h | base.I64_extend_i32_u(a+3)
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = h | base.I64_extend_i32_u(a+2)
		k = *(*int32)(unsafe.Add(b, uint32(l1)))
		l = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		n = Fn8682(m, k, l, 16779201, a+8)
		b = m.M
		f = n
	}
	m.G0 = a + 32
	return f
}
func Fn11772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, i, d, f, e, k, l, g, n, o, p, h, q, r, s int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778165, 13)
	a = m.M
	if k != 0 {
		c = i
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	g = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if n != 0 {
		c = g
		goto a
	}
	o = Fn11773(m, l0, d, f)
	a = m.M
	if o == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	q = Fn11773(m, l0, b, 19630584)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn12042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, g, b, c, Y, Z, aa, ab, ac, y, z, s, A, B, f, j int32
	var h, l, C, n, ad, D, ae, t, E, F, G, o, af, H, I, u int32
	var v, w, i, ag, J, K, ah, L, N, x, O, p, ai, P, k, q int32
	var aj, Q, r, R, S, d, T, ak, U, V, W, al, e, am int32
	X = m.G0
	g = X - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(Z) <= uint32(b) {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+b))))
	if aa != ac {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + y
d:
	m.G0 = g + 16
	return
i:
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	z = 4
	s = g + z
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(B) < uint32(c) {
		goto f
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	h = A + b
	l = c - b
	if 3 < uint32(l) {
		goto j
	}
	C = l
	n = h
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if j == ad {
		r = n
		goto b
	}
	D = C + -1
	if D != 0 {
		C = D
		n = n + 1
		goto k
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	T = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak == T {
		W = T
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(V) < uint32(U) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	W = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
b:
	R = r - h + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = R
	S = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R + S
	d = S
	goto a
c:
	if uint32(w) <= uint32(k) {
		d = f
		goto a
	}
	q = k
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == aj {
		r = q
		goto b
	}
	Q = q + 1
	if Q != w {
		q = Q
		goto m
	}
	d = f
	goto a
n:
	if uint32(c) <= uint32(u+b) {
		d = f
		goto a
	}
	O = c + I - b + -4
	p = v
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ai {
		r = p
		goto b
	}
	P = O + -1
	if P != 0 {
		O = P
		p = p + 1
		goto o
	}
	d = f
	goto a
f:
	Fn8618(m, b, c, B, 19776772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	t = j * 16843009
	E = ae ^ t
	F = -2139062144
	if (16843008-E|E)&F == F {
		goto p
	}
	G = l
	o = h
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if j == af {
		r = o
		goto b
	}
	H = G + -1
	if H != 0 {
		G = H
		o = o + 1
		goto q
	}
	d = f
	goto a
p:
	I = h & 3
	u = 4 - I
	v = h + u
	if uint32(l) < 9 {
		goto n
	}
	w = A + c
	if c+-8 < u+b {
		k = v
		goto c
	}
	i = v
r:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ag ^ t
	K = -2139062144
	if (16843008-J|J)&K != K {
		k = i
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	L = ah ^ t
	N = -2139062144
	if (16843008-L|L)&N != N {
		k = i
		goto c
	}
	x = i + 8
	if uint32(x) <= uint32(w+-8) {
		i = x
		goto r
	}
	k = x
	goto c
}
func Fn12045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, h, b, c, aa, ab, ac, ad, ae, A, t, B, C, f, k, i int32
	var n, D, o, af, E, ag, u, F, G, H, p, ah, I, J, v, w int32
	var x, j, ai, K, L, aj, N, O, y, P, q, ak, Q, l, r, al int32
	var R, s, S, T, d, am, U, V, an, e, ao, W, X, z, Y, g int32
	Z = m.G0
	h = Z - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		g = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aa == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ab) <= uint32(b) {
		g = 0
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+b))))
	if ac != ae {
		g = 0
		goto b
	}
	W = b + 1
	X = b
g:
	if l5 != 0 {
		goto h
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = h + 16
	return
f:
	A = 4
	t = h + A
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(C) < uint32(c) {
		goto e
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	i = B + b
	n = c - b
	if 3 < uint32(n) {
		goto i
	}
	D = n
	o = i
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k == af {
		s = o
		goto c
	}
	E = D + -1
	if E != 0 {
		D = E
		o = o + 1
		goto j
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am != 0 {
		goto k
	}
	g = 0
	goto b
c:
	S = s - i + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = S + T
	d = T
	goto a
d:
	if uint32(x) <= uint32(l) {
		d = f
		goto a
	}
	r = l
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k == al {
		s = r
		goto c
	}
	R = r + 1
	if R != x {
		r = R
		goto l
	}
	d = f
	goto a
m:
	if uint32(c) <= uint32(v+b) {
		d = f
		goto a
	}
	P = c + J - b + -4
	q = w
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if k == ak {
		s = q
		goto c
	}
	Q = P + -1
	if Q != 0 {
		P = Q
		q = q + 1
		goto n
	}
	d = f
	goto a
e:
	Fn8618(m, b, c, C, 19776772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	u = k * 16843009
	F = ag ^ u
	G = -2139062144
	if (16843008-F|F)&G == G {
		goto o
	}
	H = n
	p = i
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == ah {
		s = p
		goto c
	}
	I = H + -1
	if I != 0 {
		H = I
		p = p + 1
		goto p
	}
	d = f
	goto a
o:
	J = i & 3
	v = 4 - J
	w = i + v
	if uint32(n) < 9 {
		goto m
	}
	x = B + c
	if c+-8 < v+b {
		l = w
		goto d
	}
	j = w
q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	K = ai ^ u
	L = -2139062144
	if (16843008-K|K)&L != L {
		l = j
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	N = aj ^ u
	O = -2139062144
	if (16843008-N|N)&O != O {
		l = j
		goto d
	}
	y = j + 8
	if uint32(y) <= uint32(x+-8) {
		j = y
		goto q
	}
	l = y
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(U) <= uint32(V) {
		W = V
		X = U
		goto g
	}
	an = m.G0
	e = an - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = X + z
	if l5 == z {
		g = z
		goto b
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = W + Y
	g = Y
	goto b
}
func Fn12187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, g, h, i, j, k, l, w, d, o, p, f, b, q, r int32
	var x, s, t, e, u, v int32
	var y, z, A, B, C int64
	n = 24
	g = l0
	i = l0 + n
	k = 0
	c = g
	h = i
	j = k
a:
	l = *(*int32)(unsafe.Add(a, uint32(c+36)))
	w = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == o {
		goto b
	}
	p = base.B2i32(uint32(d) < uint32(o))
c:
	if p != 1 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	z = *(*int64)(unsafe.Add(a, uint32(c)+28))
	f = j
e:
	b = l0 + f
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = C
	if f != 0 {
		goto f
	}
	e = l0
g:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = d
d:
	u = 24
	v = h + u
	if v != l0+l1*n {
		g = h
		i = v
		k = j + u
		c = g
		h = i
		j = k
		goto a
	}
	return
b:
	p = base.B2i32(uint32(l) < uint32(w))
	goto c
h:
	e = l0 + r + 24
	goto g
f:
	q = -24
	r = f + q
	x = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	s = *(*int32)(unsafe.Add(a, uint32(b+q)))
	if d == s {
		goto i
	}
	t = base.B2i32(uint32(d) < uint32(s))
j:
	if t != 0 {
		f = r
		goto e
	}
	goto h
i:
	t = base.B2i32(uint32(l) < uint32(x))
	goto j
}
func Fn12431(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = 20539876
	af = 20539880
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
	C = *(*int32)(unsafe.Add(a, _consts[239]))
	if C != 0 {
		o = C
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[166]))
	aw = 20539868
	ax = 20539872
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
	Q = *(*int32)(unsafe.Add(a, _consts[239]))
	if Q != 0 {
		w = Q
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	e = -1
d:
	m.G0 = d + 16
	if e == -1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[167]))
	aa = Fn12364(m, c, 0, av, e, aN)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 44
	ac = -1
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, _consts[240]))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = Fn12685(m, J)
	a = m.M
	p = aq + 1
	if uint32(ap) < uint32(p) {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[166]))
	K = J
	L = ar
s:
	au = Fn12681(m, L, K)
	a = m.M
	c = I
	goto b
a:
	I = Fn12443(m, o, f+8, b+12)
	a = m.M
	if I != -1 {
		goto q
	}
	c = -1
	goto b
e:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[241]))
	j = *(*int32)(unsafe.Add(a, _consts[239]))
	g = Fn12685(m, j)
	a = m.M
	aj = Fn12685(m, i)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+g+-1))))
	F = base.B2i32(E != 47)
	k = g + aj + F + 1
	ak = *(*int32)(unsafe.Add(a, _consts[242]))
	if uint32(k) <= uint32(ak) {
		G = D
		H = j
		goto t
	}
	l = Fn12728(m, D, k)
	a = m.M
	if l == 0 {
		goto k
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = k
	*(*int32)(unsafe.Add(a, _consts[241])) = l
	am = *(*int32)(unsafe.Add(a, _consts[239]))
	G = l
	H = am
t:
	n = Fn12681(m, G, H)
	a = m.M
	if E == 47 {
		goto u
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(n+g))) = uint16(an)
u:
	ao = Fn12681(m, n+g+F, i)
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
	as = *(*int32)(unsafe.Add(a, _consts[166]))
	q = Fn12728(m, as, p)
	a = m.M
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[240])) = p
	*(*int32)(unsafe.Add(a, _consts[166])) = q
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = at
	L = q
	goto s
x:
	aH = *(*int32)(unsafe.Add(a, _consts[243]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = Fn12685(m, X)
	a = m.M
	x = aI + 1
	if uint32(aH) < uint32(x) {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[167]))
	Y = X
	Z = aJ
z:
	aM = Fn12681(m, Z, Y)
	a = m.M
	e = W
	goto d
c:
	W = Fn12443(m, w, f+12, d+12)
	a = m.M
	if W != -1 {
		goto x
	}
	e = -1
	goto d
h:
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[241]))
	s = *(*int32)(unsafe.Add(a, _consts[239]))
	h = Fn12685(m, s)
	a = m.M
	aB = Fn12685(m, r)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s+h+-1))))
	T = base.B2i32(S != 47)
	t = h + aB + T + 1
	aC = *(*int32)(unsafe.Add(a, _consts[242]))
	if uint32(t) <= uint32(aC) {
		U = R
		V = s
		goto A
	}
	u = Fn12728(m, R, t)
	a = m.M
	if u == 0 {
		goto m
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = t
	*(*int32)(unsafe.Add(a, _consts[241])) = u
	aE = *(*int32)(unsafe.Add(a, _consts[239]))
	U = u
	V = aE
A:
	v = Fn12681(m, U, V)
	a = m.M
	if S == 47 {
		goto B
	}
	aF = 47
	*(*uint16)(unsafe.Add(a, uint32(v+h))) = uint16(aF)
B:
	aG = Fn12681(m, v+h+T, r)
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
	aK = *(*int32)(unsafe.Add(a, _consts[167]))
	y = Fn12728(m, aK, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = 48
		e = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[243])) = x
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aL
	Z = y
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[75])) = aa
	ab = -1
	goto o
}
func Fn12432(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = 20539876
	af = 20539880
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
	C = *(*int32)(unsafe.Add(a, _consts[239]))
	if C != 0 {
		o = C
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[166]))
	aw = 20539868
	ax = 20539872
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
	Q = *(*int32)(unsafe.Add(a, _consts[239]))
	if Q != 0 {
		w = Q
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, _consts[75])) = 48
	e = -1
d:
	m.G0 = d + 16
	if e == -1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, _consts[167]))
	aa = Fn12368(m, c, av, e, aN)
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
	*(*int32)(unsafe.Add(a, _consts[75])) = 44
	ac = -1
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, _consts[240]))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = Fn12685(m, J)
	a = m.M
	p = aq + 1
	if uint32(ap) < uint32(p) {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[166]))
	K = J
	L = ar
s:
	au = Fn12681(m, L, K)
	a = m.M
	c = I
	goto b
a:
	I = Fn12443(m, o, f+8, b+12)
	a = m.M
	if I != -1 {
		goto q
	}
	c = -1
	goto b
e:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[241]))
	j = *(*int32)(unsafe.Add(a, _consts[239]))
	g = Fn12685(m, j)
	a = m.M
	aj = Fn12685(m, i)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+g+-1))))
	F = base.B2i32(E != 47)
	k = g + aj + F + 1
	ak = *(*int32)(unsafe.Add(a, _consts[242]))
	if uint32(k) <= uint32(ak) {
		G = D
		H = j
		goto t
	}
	l = Fn12728(m, D, k)
	a = m.M
	if l == 0 {
		goto k
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = k
	*(*int32)(unsafe.Add(a, _consts[241])) = l
	am = *(*int32)(unsafe.Add(a, _consts[239]))
	G = l
	H = am
t:
	n = Fn12681(m, G, H)
	a = m.M
	if E == 47 {
		goto u
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(n+g))) = uint16(an)
u:
	ao = Fn12681(m, n+g+F, i)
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
	as = *(*int32)(unsafe.Add(a, _consts[166]))
	q = Fn12728(m, as, p)
	a = m.M
	if q == 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[240])) = p
	*(*int32)(unsafe.Add(a, _consts[166])) = q
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = at
	L = q
	goto s
x:
	aH = *(*int32)(unsafe.Add(a, _consts[243]))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = Fn12685(m, X)
	a = m.M
	x = aI + 1
	if uint32(aH) < uint32(x) {
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[167]))
	Y = X
	Z = aJ
z:
	aM = Fn12681(m, Z, Y)
	a = m.M
	e = W
	goto d
c:
	W = Fn12443(m, w, f+12, d+12)
	a = m.M
	if W != -1 {
		goto x
	}
	e = -1
	goto d
h:
	aA = 0
	R = *(*int32)(unsafe.Add(a, _consts[241]))
	s = *(*int32)(unsafe.Add(a, _consts[239]))
	h = Fn12685(m, s)
	a = m.M
	aB = Fn12685(m, r)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s+h+-1))))
	T = base.B2i32(S != 47)
	t = h + aB + T + 1
	aC = *(*int32)(unsafe.Add(a, _consts[242]))
	if uint32(t) <= uint32(aC) {
		U = R
		V = s
		goto A
	}
	u = Fn12728(m, R, t)
	a = m.M
	if u == 0 {
		goto m
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[242])) = t
	*(*int32)(unsafe.Add(a, _consts[241])) = u
	aE = *(*int32)(unsafe.Add(a, _consts[239]))
	U = u
	V = aE
A:
	v = Fn12681(m, U, V)
	a = m.M
	if S == 47 {
		goto B
	}
	aF = 47
	*(*uint16)(unsafe.Add(a, uint32(v+h))) = uint16(aF)
B:
	aG = Fn12681(m, v+h+T, r)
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
	aK = *(*int32)(unsafe.Add(a, _consts[167]))
	y = Fn12728(m, aK, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = 48
		e = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[243])) = x
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aL
	Z = y
	goto z
n:
	*(*int32)(unsafe.Add(a, _consts[75])) = aa
	ab = -1
	goto o
}
func Fn12441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, i, j, e, k, l, f, d, t, n, u, b, v, o int32
	var w, h, g, x, y, p int32
	var q int64
	_, _ = r, u
	r = 0
	c = *(*int32)(unsafe.Add(a, _consts[244]))
	s = *(*int32)(unsafe.Add(a, _consts[245]))
	if c != s {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[246]))
	j = 8
	if c != 0 {
		goto e
	}
	e = 4
f:
	q = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(e)
	k = base.I32_wrap_i64(q)
	if uint32(e|j) < 65536 {
		f = k
		goto g
	}
	if base.I32_wrap_i64(int64(uint64(q)>>32)) != 0 {
		goto h
	}
	l = k
i:
	f = l
g:
	d = Fn12723(m, f)
	a = m.M
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if t&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), f)
a:
	if d != 0 {
		goto j
	}
	return -1
c:
	b = l1
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch v + -46 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	w = Fn12685(m, b)
	a = m.M
	h = w + 1
	g = Fn12722(m, h)
	a = m.M
	if g == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, g, b, h)
d:
	if g != 0 {
		goto n
	}
	return -1
j:
	n = c << 3
	if n == 0 {
		goto o
	}
	base.MemoryCopy(m, d, i, n)
o:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[245])) = e
	*(*int32)(unsafe.Add(a, _consts[246])) = d
	Fn12726(m, i)
	a = m.M
	goto c
e:
	e = c << 1
	goto f
h:
	l = -1
	goto i
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		b = b + 1
		goto b
	}
	if o != 47 {
		goto m
	}
	b = b + 2
	goto b
l:
	b = b + 1
	goto b
n:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[244])) = c + 1
	y = *(*int32)(unsafe.Add(a, _consts[246]))
	p = y + c<<3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	return x
}
func Fn12490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn12527(m *base.Module, l0 int32) int64 {
	a := m.M
	var au, b, av, e, f, s, C, g, D, E, aw, ax, ay, h, i, F int32
	var j, az, G, aA, H, I, c, J, K, L, aB, k, N, aC, l, t int32
	var O, aD, n, u, P, aE, o, d, Q, v, R, w, S, T, U, x int32
	var V, p, W, aF, X, Y, Z, aa, q, aG, ab, ac, aH, ad, y int32
	var ae, af, aI, aJ, aK, aL, ag, ah, ai, aj, aM, ak, al, am, an, z int64
	var A, ao, B, r, ap, aq, ar, as, aN, aO, aP, aQ, aR, aS, at int64
	_ = aB
	au = m.G0
	b = au - 64
	m.G0 = b
	av = m.G0
	e = av - 16
	m.G0 = e
	ae = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 12 {
		af = ae
		E = f
	} else {
		s = 12
		C = base.I32_div_s(f, s)
		g = f - C*s
		if g < 0 {
			D = g + s
		} else {
			D = g
		}
		af = base.I64_extend_i32_s(C+g>>31) + ae
		E = D
	}
	aI = Fn12524(m, af, e+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = Fn12525(m, E, aw)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	aL = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = e + 16
	h = b + 48
	i = b + 52
	F = b + 12
	j = b + 56
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if F == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 20132022
	}
	ag = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aA == H {
		ah = ag
	} else {
		ah = base.I64_extend_i32_s(az - G)
	}
	if H < 0 {
		ai = ag
	} else {
		ai = ah
	}
	aj = aL + (aI + base.I64_extend_i32_s(ax) + base.I64_extend_i32_s(ay+-1)*86400 + aJ*3600 + aK*60) - (ai + base.I64_extend_i32_s(G))
	I = b + 12
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
	}
	if I == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
	}
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 20132022
	}
	aM = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	ak = aj + aM
	c = b + 16
	J = -1
	if uint64(ak+-67908586878892801) < 18310926899920143615 {
		y = J
	} else {
		K = 3
		al = ak + -951868800
		am = 86400
		an = base.I64_div_s(al, am)
		z = al - an*am
		A = z>>63 + an
		ao = 146097
		B = base.I64_div_s(A, ao)
		r = A - B*ao
		L = base.I32_wrap_i64(r)
		aB = base.B2i32(r < 0)
		if r < 0 {
			k = L + 146097
		} else {
			k = L
		}
		N = 36524
		aC = base.I32_div_u_s(k, N)
		if uint32(k+-146096) < uint32(N) {
			l = K
		} else {
			l = aC
		}
		t = l*-36524 + k
		O = 1461
		aD = base.I32_div_s(t, O)
		if uint32(t+-36525) < uint32(O) {
			n = 24
		} else {
			n = aD
		}
		u = n*-1461 + t
		P = 365
		aE = base.I32_div_s(u, P)
		if uint32(u+-1460) < uint32(P) {
			o = K
		} else {
			o = aE
		}
		d = o*-365 + u
		ap = base.I64_rem_s(A+3, int64(7))
		aq = 32
		if r < 0 {
			ar = (B<<(uint(aq)%64) + -4294967296) >> (uint(aq) % 64)
		} else {
			ar = B
		}
		Q = 0
		if o != 0 {
			v = Q
		} else {
			if n != 0 {
				v = 1
			} else {
				v = base.B2i32(l == 0)
			}
		}
		R = 31
		if d < R {
			p = Q
			W = d
		} else {
			w = 0
			S = R
			T = d
			for {
				U = w + 1
				x = T - S
				V = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[247]))))
				if V <= x {
					w = U
					S = V
					T = x
					continue
				}
				break
				break
			}
			p = U
			W = x
		}
		aF = base.B2i32(9 < uint32(p))
		as = ar*400 + base.I64_extend_i32_s(n<<2+l*100+o) + base.I64_extend_i32_u(aF)
		if uint64(as+-2147483548) < 18446744069414584320 {
			y = J
		} else {
			if d < 306 {
				X = d + v + 59
			} else {
				X = d + -306
			}
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
			Y = base.I32_wrap_i64(ap)
			if ap < 0 {
				Z = Y + 7
			} else {
				Z = Y
			}
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = W + 1
			aa = base.I32_wrap_i64(z)
			if z < 0 {
				q = aa + 86400
			} else {
				q = aa
			}
			aG = base.I32_div_u_s(q, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.I32_wrap_i64(as) + 100
			ab = 60
			ac = base.I32_div_u_s(q, ab)
			aH = base.I32_rem_u_s(ac, ab)
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
			if 9 < uint32(p) {
				ad = -10
			} else {
				ad = 2
			}
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + p
			*(*int32)(unsafe.Add(a, uint32(c))) = q - ac*60
			y = 0
		}
	}
	if y < 0 {
		*(*int32)(unsafe.Add(a, _consts[75])) = 61
		at = -1
	} else {
		aN = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aN
		aO = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
		aP = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aP
		aQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aQ
		aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
		aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aS
		at = aj
	}
	m.G0 = b + 64
	return at
}
func Fn12560(m *base.Module, l0 float64) float64 {
	var d, e, f, g, l int32
	var h, i, c, b, a, j, k float64
	d = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if !(uint32(d) < 2146435072) {
		return base.F64_add(l0, l0)
	}
	if uint32(d) <= 1048575 {
		goto a
	}
	f = d
	g = 715094163
	i = l0
b:
	l = base.I32_div_u_s(f, int32(3))
	c = base.F64_copysign(base.F64_reinterpret_i64(base.I64_extend_i32_u(l+g)<<32), i)
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(c, base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177)))))&-1073741824 + 2147483648)
	j = base.F64_div(l0, base.F64_mul(a, a))
	k = base.F64_add(base.F64_mul(a, base.F64_div(base.F64_sub(j, a), base.F64_add(base.F64_add(a, a), j))), a)
c:
	return k
a:
	h = base.F64_mul(l0, float64(1.8014398509481984e+16))
	e = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if e == 0 {
		k = l0
		goto c
	}
	f = e
	g = 696219795
	i = h
	goto b
}
func Fn12639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = Fn12622(m, l3)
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
	Fn12491(m, u, J, J)
	a = m.M
c:
	W = base.I32_div_u_s(g-l, l1)
	return W
e:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[248]))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if R == 20541328 {
		goto o
	}
	T = Fn12480(m, 20541328)
	a = m.M
o:
	n = *(*int32)(unsafe.Add(a, _consts[249]))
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
	Fn12492(m, b, C, 1)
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
	Fn12491(m, v, O, O)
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
